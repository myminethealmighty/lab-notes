#!/usr/bin/env bash
set -euo pipefail

SCENARIO="${1:-smoke}"
ROOT="$(cd "$(dirname "$0")" && pwd)"
FAILED=0

for RUNTIME in php go rust; do
  echo "===== $RUNTIME / $SCENARIO ====="
  if ! "$ROOT/run.sh" "$SCENARIO" "$RUNTIME"; then
    echo "SKIP/FAIL: $RUNTIME (app down or k6 failed)" >&2
    FAILED=1
  fi
  echo
done

exit "$FAILED"
