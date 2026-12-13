#!/usr/bin/env python3
"""Qualify the pinned RS-1 PNG inventory without third-party dependencies."""
import hashlib
import json
import struct
import zlib
from pathlib import Path

repo = Path(__file__).resolve().parents[3]
manifest = json.loads((repo / "docs/games/classics/RS-1-ARTWORK-INVENTORY.json").read_text())
root = repo / manifest["root"]
assets = manifest["assets"]
excluded = manifest["excluded"]
def require(condition, message):
    if not condition:
        raise ValueError(message)

def blob(data):
    return hashlib.sha1(b"blob " + str(len(data)).encode() + b"\0" + data).hexdigest()

expected = [x["path"] for x in assets + excluded]
require(len(expected) == len(set(expected)), "duplicate paths")
actual = sorted(p.relative_to(root).as_posix() for p in root.rglob("*") if p.is_file())
require(sorted(expected) == actual, "inventory membership mismatch")
require(len({x["gitBlob"] for x in assets}) == len(assets), "duplicate PNG blobs")
report = []
groups = {}
for entry in assets + excluded:
    path = entry["path"]
    data = (root / path).read_bytes()
    require(len(data) == entry["bytes"] and blob(data) == entry["gitBlob"], path + ": size/blob mismatch")
    if entry in excluded:
        require(not path.lower().endswith(".png"), path + ": PNG excluded")
        continue
    require(path.endswith(".png") and data[:8] == bytes.fromhex("89504e470d0a1a0a"), path + ": signature")
    offset = 8
    chunks = []
    ihdr = None
    while offset < len(data):
        require(offset + 12 <= len(data), path + ": truncated chunk")
        size, kind = struct.unpack_from(">I4s", data, offset)
        end = offset + 12 + size
        require(end <= len(data), path + ": truncated payload")
        payload = data[offset+8:end-4]
        require(zlib.crc32(kind + payload) == struct.unpack_from(">I", data, end-4)[0], path + ": CRC")
        if not chunks:
            require(kind == b"IHDR" and size == 13, path + ": IHDR")
            ihdr = struct.unpack(">IIBBBBB", payload)
        chunks.append(kind)
        offset = end
        if kind == b"IEND":
            require(size == 0 and offset == len(data), path + ": IEND")
            break
    require(chunks[-1] == b"IEND" and chunks.count(b"IHDR") == 1 and b"IDAT" in chunks, path + ": required chunks")
    w, h, depth, color, compression, filtering, interlace = ihdr
    valid_depths = {0:{1,2,4,8,16},2:{8,16},3:{1,2,4,8},4:{8,16},6:{8,16}}
    require(0 < w < 2**31 and 0 < h < 2**31 and depth in valid_depths.get(color,set()) and compression == filtering == 0 and interlace in (0,1), path + ": invalid IHDR")
    report.append(dict(path=path, width=w, height=h, bitDepth=depth, colorType=color, alphaChannel=color in (4,6), transparencyChunk=b"tRNS" in chunks, bytes=len(data), gitBlob=entry["gitBlob"]))
    group = path.split("/")[0] if "/" in path else "wallpaper"
    g = groups.setdefault(group, {"count":0,"bytes":0})
    g["count"] += 1
    g["bytes"] += len(data)
require(groups == manifest["groups"], "group totals mismatch")
require(sum(x["bytes"] for x in report) == manifest["totalBytes"], "total bytes mismatch")
print(json.dumps({"status":"PASS","count":len(report),"totalBytes":manifest["totalBytes"],"groups":groups,"assets":report},indent=2))
