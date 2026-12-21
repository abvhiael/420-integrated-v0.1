#!/usr/bin/env bash
# RM03: explicit distinct, empty recovery database, ownership and RLS verification.
set -euo pipefail
umask 077
exec python3 -m doobr.storage.persistence restore
