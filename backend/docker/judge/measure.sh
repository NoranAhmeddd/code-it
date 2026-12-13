#!/bin/sh
set -u
METRICS_FILE="/tmp/.codearena_mem_$$"
/usr/bin/time -o "$METRICS_FILE" -f "%M" -- "$@"
STATUS=$?
if [ -f "$METRICS_FILE" ]; then
    MEM_KB=$(tr -d '[:space:]' < "$METRICS_FILE")
    rm -f "$METRICS_FILE"
    printf '\n__CODEARENA_MEM_KB__=%s\n' "${MEM_KB:-0}" >&2
fi
exit "$STATUS"
