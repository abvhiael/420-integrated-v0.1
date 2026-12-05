#!/usr/bin/env python3
"""Fail closed on unapproved provider configurations; no invented live identity."""
import json
from pathlib import Path
root = Path(__file__).resolve().parents[1]
m = json.loads((root / "contracts/config/randomness/random-audit-5-3-providers.json").read_text())
assert m["schema"] == "random-audit-5-3-providers-v1"
assert {x["method"] for x in m["methods"]} == {"NATIVE_THRESHOLD_VRF", "COMMIT_REVEAL", "EXTERNAL_VRF", "MULTI_PROVIDER"}
assert m["fixtureKeysForbidden"] is True and m["wageringFallback"] == "VOID"
for entry in m["methods"]:
    if entry["implementation"]:
        assert (root / entry["implementation"]).is_file()
# No operational key custody or external cryptographic review is established.
# Refuse release until an independently authorized configuration is available.
assert m["releaseAuthorized"] is False
for role in ("primary", "fallback"):
    assert all(v is None for v in m[role].values())
print("Provider inventory valid; production-equivalent release NOT authorized")
