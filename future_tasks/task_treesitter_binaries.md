# Task: Tree-sitter Binaries Distribution (Future)

## Goal
Remove local Rust/Cargo requirement for end users by downloading prebuilt `repodex-tree-sitter-svelte` binaries during `make install`, while keeping secure verification and a local fallback path.

## Plan
1. [ ] Create a public artifacts repo for tree-sitter binaries (release-based distribution).
2. [ ] Define target matrix for first rollout:
   - `darwin/arm64`
   - `darwin/amd64`
   - `linux/amd64`
   - `windows/amd64`
3. [ ] Build binaries in CI from pinned source/toolchain and publish as release assets.
4. [ ] Generate and publish SHA256 checksums for each asset.
5. [ ] Add manifest file to this repo (example: `tools/tree_sitter/manifest.json`) with:
   - version
   - os/arch
   - URL
   - sha256
6. [ ] Implement installer bootstrap step to:
   - resolve current OS/arch
   - download matching asset
   - verify SHA256
   - store in global cache
   - copy/sync to project-local `internal/lang/svelte/treesitter/bin/`
7. [ ] Keep `cargo build` as fallback only when download is unavailable and `cargo` exists.
8. [ ] If neither download nor cargo is available, keep current regex fallback with clear warning.
9. [ ] Add tests for installer path selection, checksum validation, and fallback behavior.
10. [ ] Document release/update workflow for maintainers (how to publish new binary set and bump manifest).

## Acceptance Criteria
1. [ ] Fresh machine without Rust can run `make install` and gets working tree-sitter binary.
2. [ ] Installer rejects tampered or mismatched binaries (checksum failure).
3. [ ] Runtime does not attempt cargo build when valid binary already exists.
4. [ ] Existing behavior remains functional when tree-sitter binary is unavailable (regex fallback).
