# SB-14 — Communities, galleries and cannabis culture

## Repository architecture

Communities are application-owned, wallet-independent ShutterBud spaces with public or restricted admission. Migration 011 adds community, membership, collection, contribution-reference, RSVP, public activity reference and moderation-audit tables. Existing migrations 001–010 remain immutable.

Public directory cards include a name, admission type and the current caller's membership state. Public communities permit authenticated viewing and direct membership; restricted descriptions, collections, entries and activity require current active membership. The directory exposes restricted names for discovery and requests, not their descriptions or media. Owner and moderator permissions are separately enforced; only owners appoint or remove moderators. Owners cannot be banned. A banned subject cannot rejoin without unban and a fresh admission. Leaving, banning, hiding, closing, author withdrawal, profile lifecycle and existing block/visibility decisions revoke the affected community access. Moderation cannot change ownership, create an entitlement or modify a source publication.

## Specialized collection workflows

- **Grow Rolls:** collections of owner-consented photographs/carousels ordered by contribution time.
- **Strain Galleries:** named photographic collections for a strain, using titles and descriptions rather than unverifiable strain or medical claims.
- **Independent artist showcases and featured creators:** curator-created collections; artists submit their own public or private publications voluntarily. There is no automatic endorsement or appropriation.
- **Photography challenges:** dated entry windows enforced at submission.
- **Themed Film Rolls:** curated collections of photographs and carousels.
- **Community events:** dated events with member-controlled RSVPs and cancellation.
- **Joint photographic projects:** multiple members contribute their own works to one collection. Existing publication coauthor rules remain in effect. Restricted community contributions reject already-collaborated posts so an independent collaborator grant cannot bypass the restricted audience.

Collections, membership and entries have bounded counts. Mutations use the existing serialized social transaction, active scoped identity, strict JSON and same-origin request boundary. Moderation actions are retained in an append-only audit. Deleted owners close their communities and deleted contributors' references are withdrawn. A deactivated owner makes a community unavailable until reactivation.

## Media, privacy and reward identity

A contribution is a reference to an already-published photograph or carousel; the author must expressly consent and own it. Public collections accept public originals only. A restricted collection accepts private originals only, with one active restricted reference per post and no preexisting collaborators. The existing post visibility function extends the private published audience to current active approved members of that restricted community, intersecting original profile visibility and blocks. Direct metadata, local bytes, canonical-media journal reads and canonical-media delivery all reuse that function. General feed/list discovery excludes this new private-community grant. Users already authorized by independent existing owner access retain it; withdrawal frees an author to change the original audience separately. While a restricted reference remains active or hidden, changing the original audience to public or followers is prohibited. Public originals remain public outside a public community and hiding their community placement does not delete them.

Reward-eligible community placement is not a new contribution type. Public owner submissions may request original-work review via the same source identity and reward request row as the existing publication route. Restricted, sponsored and non-original content cannot independently qualify. The route enforces active membership and visible public placement transactionally, then delegates to the existing rights, consent, age/maturity, provenance, canonical media and source-review checks. Actual grants and canonical settlement remain the responsibility of the existing independent original-work admission and distributor. Multiple collection references cannot mint additional rewards, and the shared cross-application fingerprint guard remains unchanged. Moderating a public placement does not erase an independently eligible original.

## Authorized ecosystem activity

Only deliberately selected finalized public transaction references may be shared. The server resolves the exact hash through the already approved public Search interface over TLS, checks provenance, finality, result identity, nonsponsored status and public Genesis privacy admission. No session, profile, private payload, community identifier or reward state is sent to Search. Only the reference is stored, subject to current community membership and moderation. No transaction authority, private app activity, wallet ownership claim or reward entitlement is imported. A missing resolver or unverifiable activity fails closed. Live operational provisioning is separate.

## Qualification

Candidate `207e18a60e8c0c8dd328659354913eb940f26c1e`; [scoped run 51628041357](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51628041357). Two jobs: actual PostgreSQL, 420ID, community and authenticated Chromium integration; actual existing canonical-media/creator-reward journey with new restricted delivery and source-identity assertions. The canonical job verifies the original SB-10 cross-app duplicate-prevention artifact and byte-for-byte dependency closure; no unchanged Solidity suite is restarted. This is repository qualification, not live activation or operational provider provisioning.
