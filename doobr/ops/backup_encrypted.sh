#!/usr/bin/env bash
# RM03: explicit TLS target, dedicated schema only, encrypted output.
set -euo pipefail
umask 077
exec python3 -m doobr.storage.persistence backup
