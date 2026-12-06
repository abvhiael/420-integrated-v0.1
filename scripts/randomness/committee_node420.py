"""Run one member of an authenticated DKG without handling plaintext contributions."""

import json

from committee420 import CommitteeJournal
from custody420 import ShareIdentity
from network420 import synchronize
from transport420 import canonical, certify, context, hash_bytes, raw


class CommitteeNode:
    """Persist one dealer contribution and certify only validated transcripts."""

    def __init__(self, journal_path, session, epoch, roster, member, threshold,
                 signer, custody, *, checkpoint_witness=None, checkpoint_namespace=None):
        if type(epoch) is not int or not 0 < epoch < 2**61:
            raise ValueError("epoch")
        if not isinstance(session, bytes) or len(session) != 32:
            raise ValueError("session")
        if member not in roster or raw(signer.public_key()) != raw(roster[member][0]):
            raise ValueError("local member identity")
        session_epoch = hash_bytes(b"420-dkg-epoch-v1" + session + epoch.to_bytes(8, "big"))
        self.ctx = context(session_epoch, roster, threshold)
        self.path, self.epoch, self.member = journal_path, epoch, member
        self.roster, self.signer, self.custody = dict(roster), signer, custody
        self.checkpoint = None
        if checkpoint_witness is not None or checkpoint_namespace is not None:
            if (checkpoint_witness is None or not isinstance(checkpoint_namespace, bytes)
                    or len(checkpoint_namespace) != 32):
                raise ValueError("committee checkpoint configuration")
            self.checkpoint = (checkpoint_witness, checkpoint_namespace, epoch)

    def open_journal(self):
        return CommitteeJournal(self.path, self.ctx, self.roster, self.member, self.checkpoint)

    def synchronize(self, host, port, tls_context, peer_fingerprint):
        if not isinstance(peer_fingerprint, bytes) or len(peer_fingerprint) != 32:
            raise ValueError("peer fingerprint")
        journal = self.open_journal()
        try:
            synchronize(journal, host, port, tls_context, peer_fingerprint=peer_fingerprint)
        finally:
            journal.close()

    def perform_active(self, operation):
        journal = self.open_journal()
        try:
            return journal.perform_active(operation)
        finally:
            journal.close()

    def _generate(self):
        commitments, envelopes = self.custody.dealer(self.ctx)
        if set(envelopes) != set(self.roster):
            raise ValueError("dealer recipient set")
        packed = {str(member): envelope.hex() for member, envelope in envelopes.items()}
        return canonical(commitments), canonical(packed)

    def advance(self, *, install=True):
        """Persist progress and return the local identity and handle once certified."""
        journal = self.open_journal()
        try:
            if install:
                journal.publish_dealer(self.signer, self._generate)
            rows = {(sender, kind): body for sender, kind, body, _ in journal.export()}
            if any((i, kind) not in rows for i in self.roster
                   for kind in ("commitment", "contributions")):
                return None

            commitments = {i: json.loads(rows[i, "commitment"]) for i in self.roster}
            envelopes = []
            for dealer in sorted(self.roster):
                destinations = json.loads(rows[dealer, "contributions"])
                if not isinstance(destinations, dict) or set(destinations) != set(map(str, self.roster)):
                    raise ValueError("dealer recipient set")
                envelopes.append(bytes.fromhex(destinations[str(self.member)]))
            envelopes = tuple(envelopes)

            def validate():
                self.custody.validate_contributions(self.ctx, commitments, envelopes)
                return True

            if (self.member, "certificate") not in rows:
                if not install:
                    return None
                vote = journal.vote(commitments, self.signer, validate)
                journal.ingest(
                    self.member, "certificate", vote,
                    self.signer.sign(journal.message(self.member, "certificate", vote)),
                )
                rows[self.member, "certificate"] = vote

            if any((i, "certificate") not in rows for i in self.roster):
                return None

            signatures = {i: rows[i, "certificate"] for i in self.roster}
            digest = certify(self.ctx, commitments, self.roster, signatures)
            certificate = canonical({
                "commitments": {str(i): value for i, value in commitments.items()},
                "signatures": {str(i): vote.hex() for i, vote in signatures.items()},
            })
            identity = ShareIdentity(self.ctx, digest, self.member, self.epoch)
            if not install:
                return journal.perform_active(lambda: (identity, None))
            handle = journal.perform_active(
                lambda: self.custody.import_encrypted_contributions(identity, envelopes, certificate)
            )
            return identity, handle
        finally:
            journal.close()
