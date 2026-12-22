#!/usr/bin/env bash
# Operator-owned private node-exporter textfile collector; no public metrics route.
set -euo pipefail
umask 077
: "${DOOBR_METRICS_DIR:?private collector directory required}"
test -d "$DOOBR_METRICS_DIR" && test ! -L "$DOOBR_METRICS_DIR"
for component in api private worker; do
  temp=$(mktemp "$DOOBR_METRICS_DIR/.doobr-$component.XXXXXX")
  if docker compose -f doobr/ops/compose.yml exec -T "$component" python -m doobr.healthcheck metrics > "$temp"; then
    chmod 0640 "$temp"
    mv -f "$temp" "$DOOBR_METRICS_DIR/doobr-$component.prom"
  else
    rm -f "$temp" "$DOOBR_METRICS_DIR/doobr-$component.prom"
  fi
done
