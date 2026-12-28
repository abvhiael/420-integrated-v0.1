"""Bounded, review-only PNG archive importer. Never execute archive content."""
import argparse
import hashlib
import io
import json
import re
import stat
import warnings
import zipfile
from pathlib import Path

from PIL import Image

MAX_ARCHIVE = 512 * 1024 * 1024
MAX_FILE = 50 * 1024 * 1024
MAX_TOTAL = 1024 * 1024 * 1024
MAX_ENTRIES = 2048
MAX_PIXELS = 25_000_000
Image.MAX_IMAGE_PIXELS = MAX_PIXELS
PNG_END = bytes.fromhex("0000000049454e44ae426082")
PART = re.compile(r"[a-z0-9][a-z0-9._-]{0,127}\Z")
RESERVED = {"con", "prn", "aux", "nul", *(f"com{i}" for i in range(1, 10)),
            *(f"lpt{i}" for i in range(1, 10))}


def parts(value):
    result = value.split("/")
    if len(value) > 512 or not all(
        PART.fullmatch(p) and not p.endswith(".") and
        p.split(".")[0] not in RESERVED for p in result
    ):
        raise ValueError(f"Unsafe or noncanonical path: {value!r}")
    return result


def checked_path(root, relative):
    current = root
    for part in parts(relative):
        if current.exists():
            if not current.is_dir():
                raise ValueError(f"Not a directory: {current}")
            for child in current.iterdir():
                if child.name.casefold() == part.casefold() and child.name != part:
                    raise ValueError(f"Case collision: {child.name!r} and {part!r}")
        current = current / part
        if current.is_symlink():
            raise ValueError(f"Symlink not permitted: {current}")
    return current


def validate_png(data, require_alpha=False, size=None):
    if not data.startswith(b"\x89PNG\r\n\x1a\n") or not data.endswith(PNG_END):
        raise ValueError("Not a complete PNG")
    with warnings.catch_warnings():
        warnings.simplefilter("error", Image.DecompressionBombWarning)
        with Image.open(io.BytesIO(data), formats=["PNG"]) as image:
            if image.width * image.height > MAX_PIXELS or image.is_animated:
                raise ValueError("Image exceeds pixel limit or is animated")
            if size and image.size != size:
                raise ValueError(f"Expected {size}, got {image.size}")
            dimensions = list(image.size)
            image.verify()
        with Image.open(io.BytesIO(data), formats=["PNG"]) as image:
            image.load()
            alpha = image.convert("RGBA").getchannel("A").getextrema()
            if require_alpha and not (alpha[0] < 255 and alpha[1] > 0):
                raise ValueError("Expected visible artwork with transparency")
    return {"dimensions": dimensions, "transparent": alpha[0] < 255}


def import_archive(root, archive, destination, mode="add", dry_run=True,
                   require_alpha=False, size=None):
    root = Path(root).resolve(strict=True)
    archive = Path(archive)
    policy = json.loads((root / "scripts/artwork/import-policy.json").read_text())
    dest_parts = parts(destination)
    approved = False
    for prefix in policy["asset_roots"]:
        base = parts(prefix)
        if dest_parts[:len(base)] == base and len(dest_parts) > len(base):
            game = checked_path(root, "/".join(dest_parts[:len(base) + 1]))
            if game.is_dir():
                approved = True
    if not approved:
        raise ValueError("Destination must belong to an existing approved asset directory")
    checked_path(root, destination)
    if mode not in ("add", "replace"):
        raise ValueError("Unknown import mode")
    if archive.is_symlink() or not archive.is_file() or archive.stat().st_size > MAX_ARCHIVE:
        raise ValueError("Archive missing, unsafe or too large")
    report = {"destination": destination, "mode": mode, "dry_run": dry_run,
              "archive_sha256": file_digest(archive), "files": []}
    planned = []
    seen = {}
    total = 0
    with zipfile.ZipFile(archive) as z:
        infos = z.infolist()
        if not infos or len(infos) > MAX_ENTRIES:
            raise ValueError("Empty archive or too many entries")
        for info in infos:
            original = info.orig_filename
            name = original.rstrip("/") if info.is_dir() else original
            if original != info.filename or (info.is_dir() and original != name + "/"):
                raise ValueError("Invalid archive member")
            segments = parts(name)
            kind = stat.S_IFMT(info.external_attr >> 16)
            if kind not in (0, stat.S_IFDIR if info.is_dir() else stat.S_IFREG):
                raise ValueError("Special file or symlink in archive")
            if info.flag_bits & 1 or info.compress_type not in (zipfile.ZIP_STORED, zipfile.ZIP_DEFLATED):
                raise ValueError("Encrypted or unsupported archive member")
            for i in range(1, len(segments) + 1):
                key = "/".join(segments[:i])
                is_dir = i < len(segments) or info.is_dir()
                prior = seen.get(key.casefold())
                if prior and (prior != (key, is_dir) or not is_dir):
                    raise ValueError(f"Duplicate or file/directory collision: {name}")
                seen[key.casefold()] = (key, is_dir)
            target = checked_path(root, destination + "/" + name)
            if info.is_dir():
                if info.file_size or (target.exists() and not target.is_dir()):
                    raise ValueError("Invalid directory entry")
                continue
            if not name.endswith(".png"):
                raise ValueError(f"Only lowercase .png assets supported: {name}")
            total += info.file_size
            if not 0 < info.file_size <= MAX_FILE or total > MAX_TOTAL:
                raise ValueError("Archive exceeds uncompressed limits")
            if info.file_size > 1000 * max(1, info.compress_size):
                raise ValueError("Archive member exceeds compression ratio limit")
            if target.exists() and not target.is_file():
                raise ValueError("Destination is not a regular file")
            with z.open(info) as member:
                data = member.read(MAX_FILE + 1)
            if len(data) != info.file_size:
                raise ValueError("Archive member size mismatch")
            metadata = validate_png(data, require_alpha, size)
            digest = hashlib.sha256(data).hexdigest()
            prior_digest = file_digest(target) if target.exists() else None
            action = "unchanged" if prior_digest == digest else "replace" if prior_digest else "add"
            if action == "replace" and mode == "add":
                raise ValueError(f"Existing file conflict: {name}")
            report["files"].append({"path": destination + "/" + name,
                                    "action": action, "bytes": len(data),
                                    "sha256": digest, "previous_sha256": prior_digest,
                                    **metadata})
            planned.append((info, target, action))
        if not planned:
            raise ValueError("Archive contains no PNG assets")
        # Complete validation before any repository writes; runner workspace is disposable.
        if not dry_run:
            for info, target, action in planned:
                if action == "unchanged":
                    continue
                target.parent.mkdir(parents=True, exist_ok=True)
                with z.open(info) as member:
                    data = member.read(MAX_FILE + 1)
                target.write_bytes(data)
    return report


def file_digest(path):
    with path.open("rb") as stream:
        return hashlib.file_digest(stream, "sha256").hexdigest()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, default=Path.cwd())
    parser.add_argument("--archive", type=Path, required=True)
    parser.add_argument("--destination", required=True)
    parser.add_argument("--mode", choices=["add", "replace"], default="add")
    parser.add_argument("--apply", action="store_true")
    parser.add_argument("--require-alpha", action="store_true")
    parser.add_argument("--dimensions", default="")
    parser.add_argument("--report", type=Path, required=True)
    args = parser.parse_args()
    size = None
    if args.dimensions:
        if not re.fullmatch(r"[1-9]\d{0,4}x[1-9]\d{0,4}", args.dimensions):
            parser.error("Dimensions must be WIDTHxHEIGHT")
        size = tuple(map(int, args.dimensions.split("x")))
    report = import_archive(args.root, args.archive, args.destination, args.mode,
                            not args.apply, args.require_alpha, size)
    args.report.write_text(json.dumps(report, indent=2) + "\n")
    print(f"Validated {len(report['files'])} PNG assets; dry-run={report['dry_run']}")


if __name__ == "__main__":
    main()
