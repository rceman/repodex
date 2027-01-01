package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/memkit/repodex/internal/index"
	"github.com/memkit/repodex/internal/store"
)

// setupConvergenceRepo creates a git repo with one committed TypeScript file.
func setupConvergenceRepo(t *testing.T, rel string, content string) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
	t.Setenv(initNoPromptEnv, "1")
	root := t.TempDir()
	runGit(t, root, "init")
	runGit(t, root, "config", "user.email", "test@example.com")
	runGit(t, root, "config", "user.name", "Test User")
	runGit(t, root, "config", "core.autocrlf", "false")
	if err := os.WriteFile(filepath.Join(root, ".gitignore"), []byte(".repodex\n.repodex.ignore\n.repodex.json\n"), 0o644); err != nil {
		t.Fatalf("gitignore: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "tsconfig.json"), []byte("{}\n"), 0o644); err != nil {
		t.Fatalf("tsconfig: %v", err)
	}
	full := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	runGit(t, root, "add", ".")
	runGit(t, root, "commit", "-m", "initial")
	if err := runIndexSync(root); err != nil {
		t.Fatalf("initial sync: %v", err)
	}
	return root
}

func fileHash64(t *testing.T, root string, rel string) (uint64, bool) {
	t.Helper()
	entries, err := index.LoadFileEntries(store.FilesPath(root))
	if err != nil {
		t.Fatalf("load files.dat: %v", err)
	}
	for _, e := range entries {
		if e.Path == filepath.ToSlash(rel) {
			return e.Hash64, true
		}
	}
	return 0, false
}

// Regression: edit -> sync -> git restore -> sync must converge the index back
// to generation A even though git status is clean at the final sync.
func TestSyncConvergesAfterGitRestore(t *testing.T) {
	rel := "src/m.ts"
	genA := "export function alphaGen() { return 1 }\n"
	genB := "export function betaGen() { return 2 }\n"
	root := setupConvergenceRepo(t, rel, genA)

	hashA, ok := fileHash64(t, root, rel)
	if !ok {
		t.Fatalf("file not indexed initially")
	}

	if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(rel)), []byte(genB), 0o644); err != nil {
		t.Fatalf("edit: %v", err)
	}
	if err := runIndexSync(root); err != nil {
		t.Fatalf("sync after edit: %v", err)
	}
	hashB, _ := fileHash64(t, root, rel)
	if hashB == hashA {
		t.Fatalf("expected hash to change after edit")
	}

	runGit(t, root, "restore", filepath.FromSlash(rel))
	if err := runIndexSync(root); err != nil {
		t.Fatalf("sync after restore: %v", err)
	}
	hashAfter, _ := fileHash64(t, root, rel)
	if hashAfter != hashA {
		t.Fatalf("index must converge back to generation A after restore: got %x want %x", hashAfter, hashA)
	}
}

// Regression: editing an already-indexed Cyrillic-path file must be detected
// and reindexed (git porcelain -z parsing, no octal mangling).
func TestSyncDetectsUnicodePathEdit(t *testing.T) {
	rel := "src/ёж.ts"
	root := setupConvergenceRepo(t, rel, "export function alphaUni() { return 1 }\n")

	if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(rel)), []byte("export function betaUni() { return 2 }\n"), 0o644); err != nil {
		t.Fatalf("edit: %v", err)
	}
	if err := runIndexSync(root); err != nil {
		t.Fatalf("sync: %v", err)
	}
	entries, err := index.LoadChunkEntries(store.ChunksPath(root))
	if err != nil {
		t.Fatalf("load chunks: %v", err)
	}
	foundBeta := false
	foundAlpha := false
	for _, c := range entries {
		if c.Path == filepath.ToSlash(rel) {
			if containsString(c.Snippet, "betaUni") {
				foundBeta = true
			}
			if containsString(c.Snippet, "alphaUni") {
				foundAlpha = true
			}
		}
	}
	if !foundBeta || foundAlpha {
		t.Fatalf("unicode edit not converged: betaUni=%v alphaUni=%v", foundBeta, foundAlpha)
	}
}

func containsString(haystack, needle string) bool {
	return len(haystack) >= len(needle) && (haystack == needle || len(needle) == 0 || indexOf(haystack, needle) >= 0)
}

func indexOf(haystack, needle string) int {
	for i := 0; i+len(needle) <= len(haystack); i++ {
		if haystack[i:i+len(needle)] == needle {
			return i
		}
	}
	return -1
}
