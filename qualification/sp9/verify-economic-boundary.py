#!/usr/bin/env python3
"""Inspect actual Spades import declarations and absolute API paths, not prose."""
from pathlib import Path
import re

files = list(Path("packages/spadesdeck").glob("*.go"))
files += list(Path("services/bong-goggles-account-social").glob("spades*.go"))
files += list(Path("bong-goggles/web/core").glob("spades*.js"))
files = sorted(p for p in files if not p.name.endswith("_test.go"))
forbidden = re.compile(r"420bet|wager|escrow|wallet|token[-_/]?transfer", re.I)
quoted = r"""["']([^"'\n]+)["']"""
for p in files:
    source = p.read_text()
    if p.suffix == ".go":
        declarations = re.findall(r'(?ms)^\s*import\s*(\([^)]*\)|"[^"\n]+")', source)
        imports = [value for decl in declarations for value in re.findall(quoted, decl)]
    else:
        imports = re.findall(r"""(?m)^\s*(?:import|export)\b[^\n;]*?\bfrom\s*["']([^"'\n]+)["']""", source)
        imports += re.findall(r"""(?m)^\s*import\s*["']([^"'\n]+)["']""", source)
        imports += re.findall(r"""\bimport\s*\(\s*["']([^"'\n]+)["']""", source)
    # Only actual root-relative path literals, not HTML or display text.
    routes = re.findall(r"""["'](/(?:v1|social-api|api|auth)/[^"'\s<>]*)["']""", source)
    for value in imports + routes:
        assert not forbidden.search(value), (str(p), value)
assert '"wager":false' in Path("services/bong-goggles-account-social/spades_social_http.go").read_text()
print("SP9 ECONOMIC BOUNDARY PASS", len(files), "Spades source files; no forbidden import or API path")
