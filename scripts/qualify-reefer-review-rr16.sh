#!/usr/bin/env bash
# Run only on an isolated local/CI checkout. Never targets deployed endpoints.
set -euo pipefail
: "${RR16_EVIDENCE:?set an empty evidence directory outside the source tree}"
mkdir -p "$RR16_EVIDENCE"
export RR16_EVIDENCE="$(cd "$RR16_EVIDENCE" && pwd)"
test -z "$(ls -A "$RR16_EVIDENCE")"
test -z "$(git status --porcelain --untracked-files=normal)"
git rev-parse HEAD HEAD^{tree} > "$RR16_EVIDENCE/source.txt"
git ls-tree HEAD reefer-review cmd/reefer-review config deployments/reefer-review go.mod go.sum > "$RR16_EVIDENCE/source-components.txt"
go version > "$RR16_EVIDENCE/go-version.txt"
sha256sum go.mod go.sum config/reefer-review.json config/reefer-review-news-sources.json deployments/reefer-review/render-settings.json > "$RR16_EVIDENCE/config-digests.txt"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
export RR16_BINARY="$work/reefer-review"
go build -trimpath -buildvcs=true -o "$RR16_BINARY" ./cmd/reefer-review
go version -m "$RR16_BINARY" > "$RR16_EVIDENCE/build-info.txt"
sha256sum "$RR16_BINARY" | cut -d' ' -f1 > "$RR16_EVIDENCE/binary.sha256"
go test -json -count=1 -timeout=3m ./cmd/reefer-review -run '^(TestRRR16ExecutableLifecycle|TestRRR10IntegratedDependencyOutage)$' | tee "$RR16_EVIDENCE/journeys.jsonl"
python3 scripts/verify-reefer-review-rr16-evidence.py generate "$RR16_EVIDENCE"
python3 scripts/verify-reefer-review-rr16-evidence.py verify "$RR16_EVIDENCE"
