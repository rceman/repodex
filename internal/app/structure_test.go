package app

import (
	"os"
	"strings"
	"testing"

	"github.com/memkit/repodex/internal/config"
	"github.com/memkit/repodex/internal/store"
)

func TestRunStructureUnsupportedFile(t *testing.T) {
	root := t.TempDir()
	path := "sample.txt"
	if err := os.WriteFile(pathJoin(root, path), []byte("plain"), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	writeStructureConfig(t, root)

	err := runStructure(root, path)
	if err == nil {
		t.Fatalf("expected error")
	}
	if err.Error() != "structure: unsupported file type: "+path {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRunStructureFormatting(t *testing.T) {
	root := t.TempDir()
	path := "sample.go"
	lines := make([]string, 160)
	lines[0] = "package sample"
	lines[4] = "type S struct {"
	lines[5] = "\tA int"
	lines[6] = "}"
	lines[49] = "func A() {"
	lines[50] = "}"
	lines[149] = "func (s *S) B() {"
	lines[150] = "}"
	content := strings.Join(lines, "\n") + "\n"
	if err := os.WriteFile(pathJoin(root, path), []byte(content), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	writeStructureConfig(t, root)

	out, err := captureStdout(t, func() error {
		return runStructure(root, path)
	})
	if err != nil {
		t.Fatalf("run structure: %v", err)
	}

	expected := "" +
		"5-7: type S struct { A int }\n" +
		"50-51: func A()\n" +
		"150-151: func (s *S) B()\n"
	if out != expected {
		t.Fatalf("unexpected output:\n%s", out)
	}
}

func TestRunStructurePHPFormatting(t *testing.T) {
	root := t.TempDir()
	path := "sample.php"
	content := "<?php\nnamespace Sample;\n\nclass Foo {\n\tpublic function Bar($x) {\n\t}\n}\n\nfunction Top($a, $b) {\n}\n"
	if err := os.WriteFile(pathJoin(root, path), []byte(content), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	writeStructureConfig(t, root)

	out, err := captureStdout(t, func() error {
		return runStructure(root, path)
	})
	if err != nil {
		t.Fatalf("run structure: %v", err)
	}

	expected := "" +
		"2-2: namespace Sample;\n" +
		"4-7: class Foo\n" +
		"5-6: public function Bar($x)\n" +
		"9-10: function Top($a, $b)\n"
	if out != expected {
		t.Fatalf("unexpected output:\n%s", out)
	}
}

func writeStructureConfig(t *testing.T, root string) {
	t.Helper()
	if err := config.SaveUserConfig(store.ConfigPath(root), config.UserConfig{Profiles: []string{"go"}}); err != nil {
		t.Fatalf("write config: %v", err)
	}
}
