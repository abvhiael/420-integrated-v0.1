#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../.."
export LC_ALL=C TZ=UTC SOURCE_DATE_EPOCH=0
unset NODE_ENV
test "$(node --version)" = v24.22.3 || { echo 'Node v24.22.3 required' >&2; exit 1; }
mode="${1:-}"
case "$mode" in backend|pages|qualify) ;; *) echo 'usage: build.sh backend|pages|qualify' >&2; exit 2;; esac
out="$PWD/.hsm-deploy"; mkdir -p "$out"
# All installations use exact checked-in locks. Never run dependency lifecycle scripts.
install() { npm ci --prefix "$1" --ignore-scripts --no-audit --no-fund "${@:2}"; }
build_sdk(){ rm -rf packages/420-sdk/dist; npm run build --prefix packages/420-sdk; }
build_indexer(){ rm -rf 420-indexer/dist; npm run build --prefix 420-indexer; }
package_backend(){
  local dst="$out/backend"
  mkdir -p "$dst/commerce" "$dst/420-indexer/dist"
  rm -rf "$dst/commerce/src" "$dst/commerce/sql" "$dst/420-indexer/dist"
  mkdir -p "$dst/420-indexer/dist"
  cp -a commerce/src commerce/sql commerce/package.json commerce/package-lock.json "$dst/commerce/"
  cp -a 420-indexer/package.json 420-indexer/package-lock.json "$dst/420-indexer/"
  cp -a 420-indexer/dist/src 420-indexer/dist/sql 420-indexer/dist/descriptors "$dst/420-indexer/dist/"
  if [[ ! -d "$dst/commerce/node_modules" ]]; then install "$dst/commerce" --omit=dev; fi
  if [[ ! -d "$dst/420-indexer/node_modules" ]]; then install "$dst/420-indexer" --omit=dev; fi
  tar --sort=name --mtime=@0 --owner=0 --group=0 --numeric-owner --format=gnu -C "$dst" -cf - . | gzip -n > "$out/backend.tar.gz"
}
build_pages(){
  local manifest_tmp=""
  if [[ -n "${COMMERCE_WEB_MANIFEST_JSON:-}" ]]; then
    test -z "${COMMERCE_WEB_MANIFEST:-}" || { echo 'multiple public manifests supplied' >&2; return 1; }
    manifest_tmp="$(mktemp)"; chmod 600 "$manifest_tmp"; printf '%s' "$COMMERCE_WEB_MANIFEST_JSON" > "$manifest_tmp"
    export COMMERCE_WEB_MANIFEST="$manifest_tmp"
  fi
  # Build in a subshell so injected manifest file cleanup occurs on failure too.
  (
    trap 'if [[ -n "$manifest_tmp" ]]; then rm -f "$manifest_tmp"; fi' EXIT
    unset COMMERCE_WEB_MANIFEST_JSON COMMERCE_PROXY_TOKEN COMMERCE_DELIVERY_KEY_HEX COMMERCE_COMPLIANCE_TOKEN COMMERCE_NOTIFICATIONS_TOKEN
    node commerce/deploy/validate-web-manifest.mjs
    npm run build --prefix commerce/web
    printf '%s\n' '{"version":1,"include":["/v1/*"],"exclude":[]}' > commerce/web/dist/_routes.json
  )
  if [[ -n "$manifest_tmp" ]]; then unset COMMERCE_WEB_MANIFEST; fi
  rm -rf "$out/pages"; mkdir -p "$out/pages"
  cp -a commerce/web/dist commerce/web/functions commerce/web/wrangler.toml commerce/web/.node-version commerce/web/package.json "$out/pages/"
  tar --sort=name --mtime=@0 --owner=0 --group=0 --numeric-owner --format=gnu -C "$out/pages" -cf - . | gzip -n > "$out/pages.tar.gz"
}
if [[ "$mode" != pages ]]; then
  rm -rf "$out/backend"
  install 420-indexer
  build_indexer
  package_backend
fi
if [[ "$mode" != backend ]]; then
  install packages/420-sdk
  install commerce/web
  build_sdk
  build_pages
fi
if [[ "$mode" == qualify ]]; then
  (cd "$out" && sha256sum backend.tar.gz pages.tar.gz > reproducible.sha256)
  build_indexer; package_backend; build_sdk; build_pages
  (cd "$out" && sha256sum -c reproducible.sha256)
fi
