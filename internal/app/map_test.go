package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/memkit/repodex/internal/config"
	"github.com/memkit/repodex/internal/index"
	"github.com/memkit/repodex/internal/store"
)

func TestRunMap(t *testing.T) {
	root := t.TempDir()
	writeMapFixtureFiles(t, root)
	writeMapIndex(t, root)

	out, err := captureStdout(t, func() error {
		return runMap(root)
	})
	if err != nil {
		t.Fatalf("run map: %v", err)
	}

	expected := "" +
		"-go.mod\n" +
		"-internal/app/app.go\n" +
		"  3-5: type StatusResponse struct { Indexed bool }\n" +
		"  7-9: func Run(args []string) int\n" +
		"-internal/app/app_test.go\n" +
		"  5-7: func TestRun(t *testing.T)\n" +
		"-internal/app/files.go\n" +
		"  3-5: func normalizeGlob(glob string) string\n"
	if out != expected {
		t.Fatalf("unexpected output:\n%s", out)
	}
}

func writeMapFixtureFiles(t *testing.T, root string) {
	t.Helper()
	writeMapFile(t, root, "internal/app/app.go", "package app\n\ntype StatusResponse struct {\n\tIndexed bool\n}\n\nfunc Run(args []string) int {\n\treturn 0\n}\n")
	writeMapFile(t, root, "internal/app/files.go", "package app\n\nfunc normalizeGlob(glob string) string {\n\treturn glob\n}\n")
	writeMapFile(t, root, "internal/app/app_test.go", "package app\n\nimport \"testing\"\n\nfunc TestRun(t *testing.T) {\n\t_ = t\n}\n")
	writeMapFile(t, root, "go.mod", "module example.com/testrepo\n\ngo 1.22\n")
}

func writeMapFile(t *testing.T, root, relPath, content string) {
	t.Helper()
	fullPath := pathJoin(root, relPath)
	if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(fullPath, []byte(content), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
}

func writeMapIndex(t *testing.T, root string) {
	t.Helper()
	if err := os.MkdirAll(store.Dir(root), 0o755); err != nil {
		t.Fatalf("mkdir store: %v", err)
	}
	meta := store.NewMeta(config.IndexVersion, 4, 0, 0, 0, "")
	if err := store.SaveMeta(store.MetaPath(root), meta); err != nil {
		t.Fatalf("write meta: %v", err)
	}
	files := []index.FileEntry{
		{FileID: 2, Path: "internal/app/app.go"},
		{FileID: 1, Path: "go.mod"},
		{FileID: 4, Path: "internal/app/app_test.go"},
		{FileID: 3, Path: "internal/app/files.go"},
	}
	if err := index.Serialize(root, files, nil, map[string][]uint32{}); err != nil {
		t.Fatalf("serialize index: %v", err)
	}
}
