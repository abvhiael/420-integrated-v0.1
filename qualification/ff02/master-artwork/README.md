# Exact FF-02 source archive

The original ZIP is stored in 28 sequential binary parts to keep individual transfers bounded. Run `node qualification/ff02/master-artwork/reassemble-master.mjs /tmp/FF-02-master-artwork-archive.zip` from the repository root to reconstruct the exact original archive. The script verifies every part and the complete ZIP SHA-256 and Git blob checksum. This source archive is not a runtime publication asset.
