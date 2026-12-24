#!/usr/bin/env bash
set -euo pipefail
out="$(realpath -m "${1:?evidence directory required}")"
mkdir -p "$out"
profile=services/complianceauth/deploy/strict-postgres.mod
export GOTOOLCHAIN=local GOPROXY=https://proxy.golang.org GOSUMDB=sum.golang.org GOFLAGS=-mod=readonly
test "$(go env GOVERSION)" = go1.27.5
go version > "$out/go-version.txt"
sha256sum go.mod go.sum "$profile" "${profile%.mod}.sum" > "$out/module-checksums.txt"
go mod download
go mod verify | tee "$out/root-module-verification.txt"
go mod download -modfile="$profile"
go mod verify -modfile="$profile" | tee "$out/strict-module-verification.txt"
go list -m -json all > "$out/root-module-inventory.jsonl"
go list -modfile="$profile" -m -json all > "$out/strict-module-inventory.jsonl"
git diff --exit-code -- go.mod go.sum "$profile" "${profile%.mod}.sum"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
export GOBIN="$work/bin"
go install golang.org/x/vuln/cmd/govulncheck@v1.11.0
go version -m "$GOBIN/govulncheck" > "$out/govulncheck-version.txt"
bash services/complianceauth/deploy/package.sh "$work/package" > "$out/package-build.txt"
cp "$work/package/SHA256SUMS" "$out/package-checksums.txt"
go build -modfile="$profile" -tags=compliance_strict_postgres -trimpath -o "$work/420compliance-recover" ./cmd/420compliance-recover
go version -m "$work/package/420compliance" > "$out/runtime-build-inventory.txt"
go version -m "$work/420compliance-recover" > "$out/recovery-build-inventory.txt"
failure=0
"$GOBIN/govulncheck" ./services/complianceauth ./cmd/420compliance ./cmd/420compliance-recover > "$out/govuln-root.txt" 2>&1 || failure=1
GOFLAGS="-mod=readonly -modfile=$profile" "$GOBIN/govulncheck" -tags=compliance_strict_postgres ./services/complianceauth ./cmd/420compliance ./cmd/420compliance-recover > "$out/govuln-strict.txt" 2>&1 || failure=1
"$GOBIN/govulncheck" -mode=binary "$work/package/420compliance" > "$out/govuln-runtime-binary.txt" 2>&1 || failure=1
"$GOBIN/govulncheck" -mode=binary "$work/420compliance-recover" > "$out/govuln-recovery-binary.txt" 2>&1 || failure=1
# Production JavaScript is served directly; these are the pinned R12 qualification-only packages.
if [[ "${COMP_R13_CAPACITY_ONLY:-0}" != 1 ]]; then
mkdir "$work/node"
printf '%s\n' '{"private":true,"dependencies":{"playwright":"1.57.0","axe-core":"4.10.3"}}' > "$work/node/package.json"
(cd "$work/node"; npm install --package-lock-only --ignore-scripts --no-audit --no-fund; npm audit --json > "$out/npm-audit.json") || failure=1
cp "$work/node/package-lock.json" "$out/browser-tool-package-lock.json"
node --version > "$out/node-version.txt"; npm --version >> "$out/node-version.txt"
else
  printf '%s\n' 'Unchanged browser tools: retained npm audit from run 51479710412' > "$out/retained-browser-audit.txt"
fi
# Record the exact action pins and reject mutable refs in the active release workflows.
python3 - <<'PY' > "$out/action-inventory.txt"
import pathlib,re
for p in [pathlib.Path(".github/workflows/420compliance-comp-r13.yml"),pathlib.Path(".github/workflows/420compliance-comp-r12.yml")]:
    for line in p.read_text().splitlines():
        m=re.search(r"\buses:\s*([^\s#]+)",line)
        if m:
            name=m.group(1)
            assert re.fullmatch(r"[^@]+@[0-9a-f]{40}",name),(p,name)
            print(p,name)
PY
# Build the actual scratch runtime image and inspect its user and entrypoint.
image="comp-r13:${EXPECTED_SHA:-local}"
docker build --network=none --build-arg "REVISION=${EXPECTED_SHA:-local}" -t "$image" "$work/package" > "$out/image-build.txt"
docker image inspect "$image" > "$out/image-inspect.json"
python3 - "$out/image-inspect.json" <<'PY'
import json,sys
x=json.load(open(sys.argv[1]))[0]["Config"]
assert x["User"]=="65532:65532" and x["Entrypoint"]==["/420compliance"]
assert not any("SECRET" in v or "TOKEN" in v or "PASSWORD" in v for v in x.get("Env") or [])
PY
# Pin the scanner version and validate the upstream release archive checksum before execution.
version=0.119.0
asset="grype_${version}_linux_amd64.tar.gz"
url="https://github.com/anchore/grype/releases/download/v$version"
curl -fsSL "$url/$asset" -o "$work/$asset"
curl -fsSL "$url/grype_${version}_checksums.txt" -o "$work/grype-checksums.txt"
(cd "$work"; grep -E "[[:space:]]+$asset$" grype-checksums.txt > "$out/grype-checksum.txt"; sha256sum -c "$out/grype-checksum.txt"; tar -xzf "$asset" grype)
"$work/grype" version > "$out/grype-version.txt"
"$work/grype" db update > "$out/grype-db-update.txt" 2>&1
"$work/grype" db status -o json > "$out/grype-db-status.json"
"$work/grype" "docker:$image" -o json --fail-on high > "$out/image-vulnerabilities.json" || failure=1
# Preserve low/medium matches for disposition, never suppress the scanner result.
python3 - "$out/image-vulnerabilities.json" <<'PY' > "$out/image-scan-summary.txt"
import json,sys,collections
x=json.load(open(sys.argv[1])); assert "matches" in x and "descriptor" in x
print(dict(collections.Counter(m["vulnerability"]["severity"] for m in x["matches"])))
PY
git diff --exit-code -- go.mod go.sum "$profile" "${profile%.mod}.sum"
test "$failure" = 0
echo COMP_R13_SUPPLY_CHAIN_PASS
