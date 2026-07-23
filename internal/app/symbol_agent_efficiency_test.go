package app

import (
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestPrintBoundedSymbolLinesKeepsSmallSymbolUnchanged(t *testing.T) {
	path := writeSymbolFixture(t, 12)
	out := captureSymbolOutput(t, func() error {
		return printBoundedSymbolLines(path, 1, 12, " ")
	})
	if strings.Contains(out, ">symbol") {
		t.Fatalf("small symbol unexpectedly emitted truncation header: %q", out)
	}
	if !strings.Contains(out, "12 line_012") {
		t.Fatalf("small symbol output is incomplete: %q", out)
	}
}

func TestPrintBoundedSymbolLinesCapsOversizedSymbol(t *testing.T) {
	path := writeSymbolFixture(t, 240)
	out := captureSymbolOutput(t, func() error {
		return printBoundedSymbolLines(path, 1, 240, " ")
	})
	if !strings.Contains(out, ">symbol lines=1-240 returned=1-75,166-240 omitted=90 limit=150") {
		t.Fatalf("missing bounded-symbol header: %q", out)
	}
	if !strings.Contains(out, "75 line_075") || !strings.Contains(out, "166 line_166") {
		t.Fatalf("expected edge ranges are missing: %q", out)
	}
	if strings.Contains(out, "120 line_120") {
		t.Fatalf("middle content should have been omitted: %q", out)
	}
	if !strings.Contains(out, "… +90 lines …") {
		t.Fatalf("missing omission marker: %q", out)
	}
}

func writeSymbolFixture(t *testing.T, lines int) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "fixture.go")
	var b strings.Builder
	for i := 1; i <= lines; i++ {
		_, _ = b.WriteString("line_")
		if i < 10 {
			_, _ = b.WriteString("00")
		} else if i < 100 {
			_, _ = b.WriteString("0")
		}
		_, _ = b.WriteString(strconv.Itoa(i))
		_, _ = b.WriteString("\n")
	}
	if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	return path
}

func captureSymbolOutput(t *testing.T, fn func() error) string {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	os.Stdout = w
	defer func() { os.Stdout = old }()
	if err := fn(); err != nil {
		t.Fatalf("function failed: %v", err)
	}
	_ = w.Close()
	data, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("read output: %v", err)
	}
	_ = r.Close()
	return string(data)
}
