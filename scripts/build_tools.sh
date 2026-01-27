#!/usr/bin/env bash
set -euo pipefail

# Always run from repo root (works if git is available).
cd "$(git rev-parse --show-toplevel)"

tmp="$(mktemp)"
cleanup() {
  rm -f "$tmp"
}
trap cleanup EXIT

run_quiet() {
  if ! "$@" >"$tmp" 2>&1; then
    cat "$tmp"
    return 1
  fi
}

exe=""
if [[ "${OS:-}" == "Windows_NT" ]]; then
  exe=".exe"
else
  case "$(uname -s)" in
    MINGW*|MSYS*|CYGWIN*)
      exe=".exe"
      ;;
  esac
fi

run_quiet cargo build --release -p repodex-tree-sitter-svelte -q --manifest-path tools/tree_sitter/Cargo.toml

bin_dir="internal/lang/svelte/treesitter/bin"
mkdir -p "$bin_dir"
run_quiet cp "tools/tree_sitter/target/release/repodex-tree-sitter-svelte${exe}" "${bin_dir}/repodex-tree-sitter-svelte${exe}"

run_quiet "${bin_dir}/repodex-tree-sitter-svelte${exe}" < /dev/null
printf '<div class="x"></div>\n' | "${bin_dir}/repodex-tree-sitter-svelte${exe}" >"$tmp" 2>&1 || {
  cat "$tmp"
  exit 1
}
if ! grep -q '"elements"' "$tmp" || ! grep -q '"name":"div"' "$tmp"; then
  cat "$tmp"
  exit 1
fi

rm -rf tools/tree_sitter/target
