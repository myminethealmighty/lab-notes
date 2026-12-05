#!/usr/bin/env bash
set -euo pipefail

SCENARIO="${1:-smoke}"
RUNTIME="${2:-php}"
ROOT="$(cd "$(dirname "$0")" && pwd)"
RESULTS_ROOT="$(cd "$ROOT/../results" && pwd)"
TS="$(date +%Y%m%d-%H%M%S)"

case "$RUNTIME" in
  php) BASE_URL="${BASE_URL:-http://127.0.0.1:8001}" ;;
  go) BASE_URL="${BASE_URL:-http://127.0.0.1:8002}" ;;
  rust) BASE_URL="${BASE_URL:-http://127.0.0.1:8003}" ;;
  *)
    echo "usage: $0 <smoke|load|stress|spike|endurance> <php|go|rust>" >&2
    exit 1
    ;;
esac

SCRIPT="$ROOT/${SCENARIO}.js"
if [[ ! -f "$SCRIPT" ]]; then
  echo "missing script: $SCRIPT" >&2
  exit 1
fi

OUT_DIR="$RESULTS_ROOT/$RUNTIME"
mkdir -p "$OUT_DIR"
LABEL="${LABEL:-}"
PREFIX="${LABEL:+$LABEL-}"
OUT_JSON="$OUT_DIR/${PREFIX}${SCENARIO}-${TS}.json"
OUT_LOG="$OUT_DIR/${PREFIX}${SCENARIO}-${TS}.log"

if ! curl -fsS -o /dev/null --max-time 2 "$BASE_URL/health"; then
  echo "health check failed for $BASE_URL — start the $RUNTIME app first" >&2
  exit 2
fi

echo "runtime=$RUNTIME scenario=$SCENARIO base=$BASE_URL"
echo "writing $OUT_JSON"

BASE_URL="$BASE_URL" RUNTIME="$RUNTIME" INCLUDE_CPU="${INCLUDE_CPU:-0}" \
  k6 run --summary-export="$OUT_JSON" "$SCRIPT" | tee "$OUT_LOG"

echo "done: $OUT_JSON"
echo "log:  $OUT_LOG"
