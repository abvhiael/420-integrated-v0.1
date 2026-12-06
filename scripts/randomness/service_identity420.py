"""Generate distinct service keys inside the service's persistent custody volume."""

import hashlib
import hmac
import os
import tempfile

from cryptography import x509
from cryptography.hazmat.primitives import hashes, serialization
from cryptography.hazmat.primitives.asymmetric import ec, ed25519, x25519
from cryptography.x509.oid import NameOID

from transport420 import raw


def derive_key(master, purpose):
    return hmac.digest(master, b"420-render-custody-v1\0" + purpose, hashlib.sha256)


def _write_once(path, encoded):
    fd, temporary = tempfile.mkstemp(dir=path.parent)
    try:
        with os.fdopen(fd, "wb") as output:
            output.write(encoded)
            output.flush()
            os.fsync(output.fileno())
        try:
            os.link(temporary, path)
        except FileExistsError:
            pass
        directory = os.open(path.parent, os.O_DIRECTORY | os.O_RDONLY)
        try:
            os.fsync(directory)
        finally:
            os.close(directory)
    finally:
        os.unlink(temporary)


def _key(path, password, generate):
    if not path.exists():
        key = generate()
        _write_once(path, key.private_bytes(
            serialization.Encoding.PEM, serialization.PrivateFormat.PKCS8,
            serialization.BestAvailableEncryption(password),
        ))
    return serialization.load_pem_private_key(path.read_bytes(), password)


class ServiceIdentity:
    def __init__(self, directory, hostname, master, provider, epoch=1):
        directory.mkdir(mode=0o700, parents=False, exist_ok=True)
        self.hostname = hostname
        self.epoch = epoch
        self.tls_path = directory / "tls.pem"
        self.tls_password = derive_key(master, b"tls").hex().encode()
        self.tls = _key(self.tls_path, self.tls_password, lambda: ec.generate_private_key(ec.SECP256R1()))
        self.signer = self.exchange = None
        if provider:
            password = derive_key(master, b"committee-identities").hex().encode()
            self.signer = _key(directory / "signing.pem", password, ed25519.Ed25519PrivateKey.generate)
            self.exchange = _key(directory / f"exchange-{epoch}.pem", password, x25519.X25519PrivateKey.generate)

    def public(self):
        csr = (
            x509.CertificateSigningRequestBuilder()
            .subject_name(x509.Name([x509.NameAttribute(NameOID.COMMON_NAME, self.hostname)]))
            .add_extension(x509.SubjectAlternativeName([x509.DNSName(self.hostname)]), critical=False)
            .sign(self.tls, hashes.SHA256())
        )
        result = {"hostname": self.hostname, "csr": csr.public_bytes(serialization.Encoding.PEM).decode()}
        if self.signer is not None:
            result.update(epoch=self.epoch, signing=raw(self.signer.public_key()).hex(), exchange=raw(self.exchange.public_key()).hex())
        return result
