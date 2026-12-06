#!/usr/bin/env python3
"""Check compiled Randomness runtime sizes and supported deployment initcode."""
import argparse
import json
from pathlib import Path

# Dynamic constructors have a two-word head/length or three-word head/length.
CONSTRUCTOR_BYTES = {
    "RandomnessRegistry": 32,
    "RandomnessRouteRegistry420": 32,
    "RandomnessProfileRegistry420": 32,
    "RandomnessRouter420": 3 * 32,
    "Bn254RandomnessVerifier420": 2 * 32,
    "Bn254Threshold420": (3 + 16 * 2) * 32,
    "Bn254MultiProvider420": (2 + 8 * 2) * 32,
}
RUNTIME_LIMIT = 24_576
INITCODE_LIMIT = 49_152


def byte_count(artifact, field):
    return len(bytes.fromhex(artifact[field]["object"].removeprefix("0x")))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("artifacts", type=Path)
    args = parser.parse_args()
    sizes = []
    for name, constructor in CONSTRUCTOR_BYTES.items():
        artifact = json.loads((args.artifacts / f"{name}.sol" / f"{name}.json").read_text())
        runtime = byte_count(artifact, "deployedBytecode")
        creation = byte_count(artifact, "bytecode")
        initcode = creation + constructor
        sizes.append({
            "contract": name,
            "runtime_bytes": runtime,
            "creation_bytes": creation,
            "max_constructor_bytes": constructor,
            "max_initcode_bytes": initcode,
            "passes": 0 < runtime <= RUNTIME_LIMIT and 0 < creation and initcode <= INITCODE_LIMIT,
        })
    print(json.dumps({"runtime_limit": RUNTIME_LIMIT, "initcode_limit": INITCODE_LIMIT, "contracts": sizes}, indent=2))
    return 0 if all(size["passes"] for size in sizes) else 1


if __name__ == "__main__":
    raise SystemExit(main())
