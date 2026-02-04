#!/usr/bin/env bash
set -euo pipefail

# Always run from repo root (works if git is available).
cd "$(git rev-parse --show-toplevel)"

: "${GOTELEMETRY:=off}"
: "${GOTELEMETRYDIR:=}"
: "${GOCACHE:=}"
: "${TEST_GOMAXPROCS:=4}"
: "${TEST_P:=2}"
: "${TEST_BASE_REF:=origin/main}"
: "${TEST_FULL:=0}"

if [[ "${1:-}" == "--full" ]]; then
  TEST_FULL=1
fi

changed_go=""
if [[ "${TEST_FULL}" != "1" ]]; then
  changed_go="$(
    {
      git diff --name-only "${TEST_BASE_REF}...HEAD" -- '*.go' 2>/dev/null || true
      git diff --name-only -- '*.go' 2>/dev/null || true
      git diff --name-only --cached -- '*.go' 2>/dev/null || true
      git ls-files --others --exclude-standard -- '*.go' 2>/dev/null || true
    } | sed '/^$/d' | sort -u
  )"
fi

packages=()
if [[ -n "${changed_go}" ]]; then
  mapfile -t changed_files < <(printf '%s\n' "${changed_go}" | sed '/^$/d')
  mapfile -t dirs < <(printf '%s\n' "${changed_files[@]}" | xargs -n1 dirname | sort -u)
  for dir in "${dirs[@]}"; do
    if pkg="$(go list "./${dir}" 2>/dev/null)"; then
      if [[ -n "${pkg}" ]]; then
        packages+=("${pkg}")
      fi
    fi
  done
  mapfile -t packages < <(printf '%s\n' "${packages[@]}" | sort -u)

  if [[ "${#packages[@]}" -gt 0 ]]; then
    mapfile -t all_packages < <(go list ./... 2>/dev/null || true)
    if [[ "${#all_packages[@]}" -gt 0 ]]; then
      mapfile -t packages < <(
        go list -deps -f '{{.ImportPath}} {{join .Deps " "}}' ./... 2>/dev/null | \
          awk -v changed="$(printf '%s ' "${packages[@]}")" -v all="$(printf '%s ' "${all_packages[@]}")" '
            BEGIN {
              split(all, ap, " ")
              for (i in ap) if (ap[i] != "") allset[ap[i]] = 1
              split(changed, ch, " ")
              for (i in ch) if (ch[i] != "") { want[ch[i]] = 1; queue[++q] = ch[i] }
            }
            {
              pkg = $1
              for (i = 2; i <= NF; i++) {
                dep = $i
                if (dep != "") rev[dep] = rev[dep] " " pkg
              }
            }
            END {
              for (i = 1; i <= q; i++) {
                p = queue[i]
                n = split(rev[p], arr, " ")
                for (j = 1; j <= n; j++) {
                  r = arr[j]
                  if (r != "" && !want[r] && allset[r]) { want[r] = 1; queue[++q] = r }
                }
              }
              for (p in want) print p
            }
          ' | sort -u
      )
    fi
  fi
fi

if [[ "${TEST_FULL}" == "1" ]]; then
  packages=(./...)
fi

if [[ "${#packages[@]}" -eq 0 ]]; then
  echo "OK"
  exit 0
fi

set +e
out="$(
  GOTELEMETRY="${GOTELEMETRY}" \
  GOTELEMETRYDIR="${GOTELEMETRYDIR}" \
  GOCACHE="${GOCACHE}" \
  GOMAXPROCS="${TEST_GOMAXPROCS}" \
  go test "${packages[@]}" -count=1 -timeout=60s -p "${TEST_P}" 2>&1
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
