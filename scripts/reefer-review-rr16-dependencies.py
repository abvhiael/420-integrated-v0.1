#!/usr/bin/env python3
"""Expand sparse checkout for the local Go import closure only."""
import pathlib
import re
import subprocess

pattern = re.compile(r'"github\.com/420integrated/420-integrated/([^"\s]+)"')
seen = set()
while True:
    dirs = set()
    for f in pathlib.Path(".").rglob("*.go"):
        if ".git" in f.parts or f in seen:
            continue
        seen.add(f)
        for p in pattern.findall(f.read_text(errors="replace")):
            d = pathlib.Path(p)
            if not d.is_dir() or not any(d.glob("*.go")):
                dirs.add(p)
    valid = [p for p in sorted(dirs) if subprocess.run(["git", "cat-file", "-e", "HEAD:" + p], capture_output=True).returncode == 0]
    if not valid:
        break
    subprocess.run(["git", "sparse-checkout", "add", *valid], check=True)
    if not any(any(pathlib.Path(p).glob("*.go")) for p in valid):
        break
