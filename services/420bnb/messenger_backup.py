"""Online SQLite snapshot to an operator-mounted encrypted backup directory."""
import hashlib
import os
from pathlib import Path
import sqlite3
import sys


def snapshot(source, destination):
    source = Path(source).resolve(strict=True)
    destination = Path(destination)
    fd = os.open(destination, os.O_CREAT | os.O_EXCL | os.O_WRONLY, 0o600)
    try:
        with sqlite3.connect(source.as_uri()+"?mode=ro",uri=True) as src, sqlite3.connect(destination) as dst:
            src.backup(dst)
            if dst.execute("PRAGMA integrity_check").fetchall()!=[("ok",)]:
                raise ValueError("backup integrity failure")
            dst.execute("SELECT count(*) FROM envelope")
        dst.close()
        src.close()
        os.fsync(fd)
        with destination.open("rb") as stream:
            return hashlib.file_digest(stream,"sha256").hexdigest()
    except BaseException:
        destination.unlink(missing_ok=True)
        raise
    finally:
        os.close(fd)


if __name__ == "__main__":
    print(snapshot(os.environ["MESSENGER_DB"],sys.argv[1]))
