package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunInitWritesAgentsLine(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "tsconfig.json"), []byte("{}"), 0o644); err != nil {
		t.Fatalf("write tsconfig: %v", err)
	}

	if err := runInit(root, false); err != nil {
		t.Fatalf("runInit failed: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(root, "AGENTS.md"))
	if err != nil {
		t.Fatalf("read agents: %v", err)
	}
	first := strings.SplitN(string(data), "\n", 2)[0]
	if first != "MANDATORY: before proceeding further call `repodex rules`" {
		t.Fatalf("unexpected first line: %s", first)
	}
}

func TestRunInitKeepsAgentsLineIfPresent(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "tsconfig.json"), []byte("{}"), 0o644); err != nil {
		t.Fatalf("write tsconfig: %v", err)
	}
	original := "foo\nMANDATORY: before proceeding further call `repodex rules`\nbar\n"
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

func TestRunInitInsertsAfterHeader(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "tsconfig.json"), []byte("{}"), 0o644); err != nil {
		t.Fatalf("write tsconfig: %v", err)
	}
	original := "# AGENTS.md\n\nExisting line\n"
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
	expected := "# AGENTS.md\n\nMANDATORY: before proceeding further call `repodex rules`\n\nExisting line\n"
	if string(data) != expected {
		t.Fatalf("unexpected agents content: %q", string(data))
	}
}
