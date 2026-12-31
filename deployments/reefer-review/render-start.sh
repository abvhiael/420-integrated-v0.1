#!/bin/sh
# Explicit, non-provisioning Render startup for the selected hosting profile.
# The existing free preview can adopt this command without a new service.
set -eu
umask 077
: "${PORT:?Render PORT is required}"
: "${REEFER_REVIEW_HOSTING_PROFILE:?Select render-preview or render-integrated}"
case "$REEFER_REVIEW_HOSTING_PROFILE" in
  render-preview)
    export REEFER_REVIEW_DEPLOYMENT_MODE=news-only
    export REEFER_REVIEW_STATE_ROOT="${REEFER_REVIEW_STATE_ROOT:-/tmp/reefer-review-preview}"
    test -z "${REEFER_REVIEW_NEWS_ADMIN_KEY:-}" && test -z "${REEFER_REVIEW_EDGE_TOKEN:-}"
    mkdir -p "$REEFER_REVIEW_STATE_ROOT"
    ;;
  render-integrated)
    export REEFER_REVIEW_DEPLOYMENT_MODE=integrated
    : "${REEFER_REVIEW_STATE_ROOT:?An approved mounted persistent disk is required}"
    : "${REEFER_REVIEW_RUNTIME_CONFIG:?Private runtime configuration required}"
    : "${REEFER_REVIEW_EDGE_TOKEN:?Distinct edge secret required}"
    test -d "$REEFER_REVIEW_STATE_ROOT"
    command -v mountpoint >/dev/null
    mountpoint -q "$REEFER_REVIEW_STATE_ROOT"
    ;;
  *) echo "Unsupported hosting profile" >&2; exit 1;;
esac
root="$REEFER_REVIEW_STATE_ROOT"
test -d "$root" && test ! -L "$root"
test "$(realpath "$root")" = "$root"
test "$(stat -c '%a' "$root")" = 700
export REEFER_REVIEW_FEED_MODE=poll REEFER_REVIEW_EMBEDDED_POLLING=true
export REEFER_REVIEW_NEWS_DB="$root/news.json"
export REEFER_REVIEW_NEWS_SOURCES="$root/news-sources.json"
export REEFER_REVIEW_FEED_CHECKPOINT="$root/feed-operations.json"
# Seed only on first boot; preserve administrator-reviewed registry across restarts.
if [ ! -e "$REEFER_REVIEW_NEWS_SOURCES" ]; then
  (set -C; cat config/reefer-review-news-sources.json > "$REEFER_REVIEW_NEWS_SOURCES") || exit 1
fi
exec ./bin/reefer-review-api
