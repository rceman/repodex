package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func disableInitPrompt(t *testing.T) {
	t.Helper()
	t.Setenv(initNoPromptEnv, "1")
}

func TestRunInitDoesNotCreateAgents(t *testing.T) {
	disableInitPrompt(t)
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "tsconfig.json"), []byte("{}"), 0o644); err != nil {
		t.Fatalf("write tsconfig: %v", err)
	}
	runGit(t, root, "init")

	if err := runInit(root, false); err != nil {
		t.Fatalf("runInit failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "AGENTS.md")); !os.IsNotExist(err) {
		t.Fatalf("expected AGENTS.md to remain absent, got err=%v", err)
	}
}

func TestRunInitKeepsAgentsUnchangedIfPresent(t *testing.T) {
	disableInitPrompt(t)
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "tsconfig.json"), []byte("{}"), 0o644); err != nil {
		t.Fatalf("write tsconfig: %v", err)
	}
	runGit(t, root, "init")
	original := "# AGENTS.md\n\ncustom content\n"
	if err := os.WriteFile(filepath.Join(root, "AGENTS.md"), []byte(original), 0o644); err != nil {
		t.Fatalf("write agents: %v", err)
	}
	if err := runInit(root, false); err != nil {
		t.Fatalf("runInit failed: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(root, "AGENTS.md"))
	if err != nil {
		t.Fatalf("read agents: %v", err)
	}
	if string(data) != original {
		t.Fatalf("agents content changed: %q", string(data))
	}
}

func TestRunInitAddsRepodexToGitignore(t *testing.T) {
	disableInitPrompt(t)
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "tsconfig.json"), []byte("{}"), 0o644); err != nil {
		t.Fatalf("write tsconfig: %v", err)
	}
	runGit(t, root, "init")
	if err := os.WriteFile(filepath.Join(root, ".gitignore"), []byte("node_modules\n"), 0o644); err != nil {
		t.Fatalf("write gitignore: %v", err)
	}
	if err := runInit(root, false); err != nil {
		t.Fatalf("runInit failed: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(root, ".gitignore"))
	if err != nil {
		t.Fatalf("read gitignore: %v", err)
	}
	if !strings.Contains(string(data), "\n.repodex\n") && !strings.HasSuffix(string(data), "\n.repodex\n") {
		t.Fatalf("expected .repodex to be added, got: %q", string(data))
	}
}

func TestRunInitKeepsRepodexInGitignore(t *testing.T) {
	disableInitPrompt(t)
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "tsconfig.json"), []byte("{}"), 0o644); err != nil {
		t.Fatalf("write tsconfig: %v", err)
	}
	runGit(t, root, "init")
	original := "node_modules\n.repodex\n"
	if err := os.WriteFile(filepath.Join(root, ".gitignore"), []byte(original), 0o644); err != nil {
		t.Fatalf("write gitignore: %v", err)
	}
	if err := runInit(root, false); err != nil {
		t.Fatalf("runInit failed: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(root, ".gitignore"))
	if err != nil {
		t.Fatalf("read gitignore: %v", err)
	}
	if string(data) != original {
		t.Fatalf("gitignore content changed: %q", string(data))
	}
}

func TestRunInitCreatesGitignore(t *testing.T) {
	disableInitPrompt(t)
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "tsconfig.json"), []byte("{}"), 0o644); err != nil {
		t.Fatalf("write tsconfig: %v", err)
	}
	runGit(t, root, "init")
	if err := runInit(root, false); err != nil {
		t.Fatalf("runInit failed: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(root, ".gitignore"))
	if err != nil {
		t.Fatalf("read gitignore: %v", err)
	}
	if string(data) != ".repodex\n" {
		t.Fatalf("unexpected gitignore content: %q", string(data))
	}
}
