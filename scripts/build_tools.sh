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
os_name="$(uname -s)"
arch_name="$(uname -m)"
if [[ "${OS:-}" == "Windows_NT" ]]; then
  exe=".exe"
else
  case "${os_name}" in
    MINGW*|MSYS*|CYGWIN*)
      exe=".exe"
      ;;
  esac
fi

bin_dir="internal/lang/svelte/treesitter/bin"
mkdir -p "$bin_dir"
bin_path="${bin_dir}/repodex-tree-sitter-svelte${exe}"

if [[ "${FORCE_BUILD_TOOLS:-}" != "1" && -f "$bin_path" ]]; then
  if "$bin_path" < /dev/null >"$tmp" 2>&1; then
    if printf '<div class="x"></div>\n' | "$bin_path" >"$tmp" 2>&1; then
      if grep -q '"elements"' "$tmp" && grep -q '"name":"div"' "$tmp"; then
        exit 0
      fi
    fi
  fi
fi

if ! command -v cargo >/dev/null 2>&1; then
  if [[ "${os_name}" == "Darwin" && "${arch_name}" == "arm64" ]]; then
    echo "missing cargo for tree sitter builds using regex fallback"
    exit 0
  fi
  echo "cargo not found; install Rust toolchain (https://rustup.rs) or set FORCE_BUILD_TOOLS=0 with an existing binary"
  exit 1
fi

run_quiet cargo build --release -p repodex-tree-sitter-svelte -q --manifest-path tools/tree_sitter/Cargo.toml
run_quiet cp "tools/tree_sitter/target/release/repodex-tree-sitter-svelte${exe}" "$bin_path"

run_quiet "$bin_path" < /dev/null
printf '<div class="x"></div>\n' | "$bin_path" >"$tmp" 2>&1 || {
  cat "$tmp"
  exit 1
}
if ! grep -q '"elements"' "$tmp" || ! grep -q '"name":"div"' "$tmp"; then
  cat "$tmp"
  exit 1
fi

rm -rf tools/tree_sitter/target
