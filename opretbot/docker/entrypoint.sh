#!/bin/sh
set -euo pipefail
if [ -n "${WIF_FILE:-}" ] && [ -f "$WIF_FILE" ]; then
  export WIF="$(cat "$WIF_FILE")"
fi
exec /app/opretbot

