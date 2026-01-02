package app

import (
	"path/filepath"
	"testing"
)

func TestRunList(t *testing.T) {
	path := filepath.Join("testdata", "list_sample.go")
	output, err := captureStdout(t, func() error {
		return runList(path)
	})
	if err != nil {
		t.Fatalf("runList failed: %v", err)
	}
	expected := "5-7: func (w Widget) Run(x int) int {\n9-10: func Plain() {\n"
	if output != expected {
		t.Fatalf("unexpected output:\n%s", output)
	}
}
