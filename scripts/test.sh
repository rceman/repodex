#!/usr/bin/env bash
set -euo pipefail

# Always run from repo root (works if git is available).
cd "$(git rev-parse --show-toplevel)"

: "${GOTELEMETRY:=off}"
: "${GOTELEMETRYDIR:=}"
: "${GOCACHE:=}"

set +e
out="$(
  GOTELEMETRY="${GOTELEMETRY}" \
  GOTELEMETRYDIR="${GOTELEMETRYDIR}" \
  GOCACHE="${GOCACHE}" \
  go test ./... -count=1 -timeout=60s 2>&1
)"
status=$?
set -e

if [[ $status -eq 0 ]]; then
  echo "OK"
  exit 0
fi

if [[ "${RAW_TEST_OUTPUT:-}" == "1" ]]; then
  echo "$out"
  exit $status
fi

# Print only the failure-relevant parts. If nothing matched, print full output (do not hide root cause).
filtered="$(
  echo "$out" | awk '
    BEGIN { in_block=0; printed=0 }
    /^# /                   { print; in_block=1; printed=1; next }
    /^--- FAIL: /           { print; in_block=1; printed=1; next }
    /^panic: /              { print; in_block=1; printed=1; next }
    /^fatal error: /        { print; in_block=1; printed=1; next }
    /^go: /                 { print; printed=1; next }
    /^exit status [0-9]+/   { print; printed=1; next }
    /^FAIL([[:space:]]|$)/  { print; in_block=0; printed=1; next }
    { if (in_block) { print; printed=1 } }
    END { if (!printed) exit 2 }
  '
)" || true

if [[ -n "${filtered:-}" ]]; then
  echo "$filtered"
else
  # If it was not a test failure marker, show the raw output to pinpoint what failed (e.g., "bash not found", "git not found").
  echo "$out"
fi

exit $status
