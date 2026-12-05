"""Fail-closed operational release gate. No operational approvals are bundled."""
import json
from pathlib import Path

def require_release(manifest):
    if manifest.get("releaseAuthorized") is not True:
        raise RuntimeError("operational release not authorized")
    # Until an independently reviewed custody backend and approval trust root
    # are installed, no reference arithmetic may process operational secrets.
    raise RuntimeError("reviewed operational custody backend not installed")

def main():
    root=Path(__file__).resolve().parents[2]
    require_release(json.loads((root/"contracts/config/randomness/random-audit-5-3-providers.json").read_text()))

if __name__=="__main__":
    main()
