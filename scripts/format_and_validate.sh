#!/usr/bin/env bash
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

: "${TEST_BASE_REF:=origin/main}"

changed_go="$(
  {
    git diff --name-only "${TEST_BASE_REF}...HEAD" -- '*.go' 2>/dev/null || true
    git diff --name-only -- '*.go' 2>/dev/null || true
    git diff --name-only --cached -- '*.go' 2>/dev/null || true
    git ls-files --others --exclude-standard -- '*.go' 2>/dev/null || true
  } | sed '/^$/d' | sort -u
)"

if [[ -z "${changed_go}" ]]; then
  echo "OK"
  exit 0
fi

mapfile -t changed_files < <(printf '%s\n' "${changed_go}")

gofmt_targets=()
for file in "${changed_files[@]}"; do
  if [[ -f "${file}" ]]; then
    gofmt_targets+=("${file}")
  fi
done

if [[ "${#gofmt_targets[@]}" -gt 0 ]]; then
  gofmt -w "${gofmt_targets[@]}"
fi

packages=()
mapfile -t dirs < <(printf '%s\n' "${changed_files[@]}" | xargs -n1 dirname | sort -u)
for dir in "${dirs[@]}"; do
  if go list "./${dir}" >/dev/null 2>&1; then
    packages+=("./${dir}")
  fi
done
if [[ "${#packages[@]}" -gt 0 ]]; then
  mapfile -t packages < <(printf '%s\n' "${packages[@]}" | sort -u)
fi

if [[ "${#packages[@]}" -eq 0 ]]; then
  echo "OK"
  exit 0
fi

golangci-lint run "${packages[@]}"
