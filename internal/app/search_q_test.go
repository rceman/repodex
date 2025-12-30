package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/memkit/repodex/internal/config"
	"github.com/memkit/repodex/internal/index"
	"github.com/memkit/repodex/internal/store"
)

func TestRunSearchQNextAndPaging(t *testing.T) {
	root := t.TempDir()
	paths := []string{"a.go", "b.go", "c.go"}
	for _, path := range paths {
		writeLineFile(t, root, path, 2)
	}
	writeQIndex(t, root, paths, 2)

	out, err := captureStdout(t, func() error {
		return runSearch(root, "alpha", 0, 1, true, "", false, false, false, false, true, "never", "", false, false, "", false)
	})
	if err != nil {
		t.Fatalf("run search: %v", err)
	}
	header := firstLine(out)
	if !strings.Contains(header, "next=p:2") {
		t.Fatalf("expected next in header, got %q", header)
	}
	if !strings.Contains(header, ">hits=6 topk=5") {
		t.Fatalf("expected stable hits in header, got %q", header)
	}
	idxLine := findLinePrefix(out, ">idx ")
	if idxLine != ">idx 5/6" {
		t.Fatalf("expected idx section header, got %q", idxLine)
	}
	grepLine := findLinePrefix(out, ">grep ")
	if grepLine != ">grep 0/0" {
		t.Fatalf("expected grep section header, got %q", grepLine)
	}
	if strings.Contains(grepLine, "next=") {
		t.Fatalf("expected no next in grep header, got %q", grepLine)
	}

	outPage2, err := captureStdout(t, func() error {
		return runSearch(root, "alpha", 0, 2, true, "", false, false, false, false, false, "never", "", false, false, "", false)
	})
	if err != nil {
		t.Fatalf("run search page 2: %v", err)
	}
	headerPage2 := firstLine(outPage2)
	if strings.Contains(headerPage2, "next=") {
		t.Fatalf("expected no next in header, got %q", headerPage2)
	}
	baseHeader := strings.Split(header, " next=")[0]
	baseHeaderPage2 := strings.Split(headerPage2, " next=")[0]
	if strings.TrimSpace(baseHeader) != strings.TrimSpace(baseHeaderPage2) {
		t.Fatalf("expected stable header hits, got %q and %q", header, headerPage2)
	}
	idxLinePage2 := findLinePrefix(outPage2, ">idx ")
	if idxLinePage2 != ">idx 1/6" {
		t.Fatalf("expected idx section header page 2, got %q", idxLinePage2)
	}
	grepLinePage2 := findLinePrefix(outPage2, ">grep ")
	if grepLinePage2 != ">grep 0/0" {
		t.Fatalf("expected grep section header page 2, got %q", grepLinePage2)
	}
	if !strings.Contains(outPage2, "alpha-6") {
		t.Fatalf("expected page 2 to include alpha-6, got %q", outPage2)
	}
}

func TestRunSearchQLiteralOnly(t *testing.T) {
	root := t.TempDir()
	lines := []string{
		"package main",
		"lines=211",
	}
	if err := writeFileText(filepath.Join(root, "literal.go"), strings.Join(lines, "\n")+"\n"); err != nil {
		t.Fatalf("write file: %v", err)
	}
	writeQIndex(t, root, []string{"literal.go"}, 0)

	out, err := captureStdout(t, func() error {
		return runSearch(root, "lines=", 0, 1, true, "", false, false, false, false, false, "never", "", false, false, "", false)
	})
	if err != nil {
		t.Fatalf("run search: %v", err)
	}
	header := firstLine(out)
	if strings.Contains(header, "next=") {
		t.Fatalf("expected no next in header, got %q", header)
	}
	if !strings.Contains(header, ">hits=1 topk=5") {
		t.Fatalf("expected stable hits in header, got %q", header)
	}
	idxLine := findLinePrefix(out, ">idx ")
	if idxLine != ">idx 0/0" {
		t.Fatalf("expected idx section header, got %q", idxLine)
	}
	grepLine := findLinePrefix(out, ">grep ")
	if grepLine != ">grep 1/1" {
		t.Fatalf("expected grep section header, got %q", grepLine)
	}
	if strings.Contains(grepLine, "next=") {
		t.Fatalf("expected no next in grep header, got %q", grepLine)
	}
	if !strings.Contains(out, "2: lines=211") {
		t.Fatalf("expected literal line match, got %q", out)
	}
}

func TestRunSearchQIdxOnly(t *testing.T) {
	root := t.TempDir()
	if err := writeFileText(filepath.Join(root, "alpha.go"), "alpha\n"); err != nil {
		t.Fatalf("write file: %v", err)
	}
	writeQIndex(t, root, []string{"alpha.go"}, 1)

	out, err := captureStdout(t, func() error {
		return runSearch(root, "alpha", 0, 1, true, "idx", false, false, false, false, false, "never", "", false, false, "", false)
	})
	if err != nil {
		t.Fatalf("run search: %v", err)
	}
	if findLinePrefix(out, ">idx ") == "" {
		t.Fatalf("expected idx section header, got %q", out)
	}
	if findLinePrefix(out, ">grep ") != "" {
		t.Fatalf("expected no grep section header, got %q", out)
	}
	if !strings.Contains(out, "1: alpha") {
		t.Fatalf("expected indexed match, got %q", out)
	}
}

func TestRunSearchQGrepOnly(t *testing.T) {
	root := t.TempDir()
	if err := writeFileText(filepath.Join(root, "alpha.go"), "alpha\n"); err != nil {
		t.Fatalf("write file: %v", err)
	}
	writeQIndex(t, root, []string{"alpha.go"}, 1)

	out, err := captureStdout(t, func() error {
		return runSearch(root, "alpha", 0, 1, true, "grep", false, false, false, false, false, "never", "", false, false, "", false)
	})
	if err != nil {
		t.Fatalf("run search: %v", err)
	}
	if findLinePrefix(out, ">idx ") != "" {
		t.Fatalf("expected no idx section header, got %q", out)
	}
	if findLinePrefix(out, ">grep ") == "" {
		t.Fatalf("expected grep section header, got %q", out)
	}
	if !strings.Contains(out, "1: alpha") {
		t.Fatalf("expected literal match, got %q", out)
	}
}

func TestRunSearchQGrepPhrase(t *testing.T) {
	root := t.TempDir()
	lines := []string{
		"package main",
		"git failed here",
		"failed to write gitignore",
		`if cmd.Q != "git failed" {`,
		`return fmt.Errorf("git failed")`,
		"terms := tok.Text(\"git failed\")",
		`Parse([]string{"q", "git", "failed"})`,
		`t.Fatalf("git %v failed", err)`,
	}
	if err := writeFileText(filepath.Join(root, "phrase.go"), strings.Join(lines, "\n")+"\n"); err != nil {
		t.Fatalf("write file: %v", err)
	}
	writeQIndex(t, root, []string{"phrase.go"}, 0)

	out, err := captureStdout(t, func() error {
		return runSearch(root, "git failed", 0, 1, true, "grep", false, false, false, false, false, "never", "", false, false, "", false)
	})
	if err != nil {
		t.Fatalf("run search: %v", err)
	}
	if !strings.Contains(out, "2: git failed here") {
		t.Fatalf("expected phrase match, got %q", out)
	}
	if !strings.Contains(out, `4: if cmd.Q != "git failed" {`) {
		t.Fatalf("expected phrase match, got %q", out)
	}
	if !strings.Contains(out, `5: return fmt.Errorf("git failed")`) {
		t.Fatalf("expected phrase match, got %q", out)
	}
	if !strings.Contains(out, `6: terms := tok.Text("git failed")`) {
		t.Fatalf("expected phrase match, got %q", out)
	}
	if strings.Contains(out, "failed to write gitignore") {
		t.Fatalf("unexpected non-phrase match, got %q", out)
	}
	if strings.Contains(out, `Parse([]string{"q", "git", "failed"})`) {
		t.Fatalf("unexpected non-phrase match, got %q", out)
	}
	if strings.Contains(out, `t.Fatalf("git %v failed", err)`) {
		t.Fatalf("unexpected non-phrase match, got %q", out)
	}
}

func TestRunSearchQHybridGrepDedup(t *testing.T) {
	root := t.TempDir()
	lines := []string{
		"git failed one",
		"git failed two",
		"git failed three",
		"git failed four",
		"git failed five",
		"git failed six",
		"git failed seven",
		"git failed eight",
	}
	if err := writeFileText(filepath.Join(root, "hybrid.go"), strings.Join(lines, "\n")+"\n"); err != nil {
		t.Fatalf("write file: %v", err)
	}
	if err := config.SaveUserConfig(store.ConfigPath(root), config.UserConfig{Profiles: []string{"go"}}); err != nil {
		t.Fatalf("config save failed: %v", err)
	}
	files := []index.FileEntry{{FileID: 1, Path: "hybrid.go"}}
	chunks := []index.ChunkEntry{
		{
			ChunkID:   1,
			FileID:    1,
			Path:      "hybrid.go",
			StartLine: 1,
			EndLine:   3,
			Snippet:   "git failed one",
		},
	}
	postings := map[string][]uint32{"git": {1}, "failed": {1}}
	if err := index.Serialize(root, files, chunks, postings); err != nil {
		t.Fatalf("serialize failed: %v", err)
	}

	out, err := captureStdout(t, func() error {
		return runSearch(root, "git failed", 0, 1, true, "", false, false, false, false, false, "never", "", false, false, "", false)
	})
	if err != nil {
		t.Fatalf("run search: %v", err)
	}
	if findLinePrefix(out, ">grep ") != ">grep 5/7" {
		t.Fatalf("expected grep section header to reflect deduped totals, got %q", out)
	}
	grepLines := strings.Join(sectionLines(out, ">grep "), "\n")
	if strings.Contains(grepLines, "1: git failed one") {
		t.Fatalf("expected grep to exclude idx overlap, got %q", out)
	}
	if !strings.Contains(grepLines, "2: git failed two") || !strings.Contains(grepLines, "6: git failed six") {
		t.Fatalf("expected grep to backfill with later matches, got %q", out)
	}

	outPage2, err := captureStdout(t, func() error {
		return runSearch(root, "git failed", 0, 2, true, "", false, false, false, false, false, "never", "", false, false, "", false)
	})
	if err != nil {
		t.Fatalf("run search page 2: %v", err)
	}
	grepLinesPage2 := strings.Join(sectionLines(outPage2, ">grep "), "\n")
	if strings.Contains(grepLinesPage2, "2: git failed two") {
		t.Fatalf("expected grep page 2 to avoid page 1 entries, got %q", outPage2)
	}
	if !strings.Contains(grepLinesPage2, "7: git failed seven") || !strings.Contains(grepLinesPage2, "8: git failed eight") {
		t.Fatalf("expected grep page 2 to include remaining matches, got %q", outPage2)
	}
}

func TestRunSearchQIdxEntryCap(t *testing.T) {
	root := t.TempDir()
	lines := []string{
		"package main",
		"func f() {",
		"  alpha one",
		"  alpha two",
		"  alpha three",
		"  alpha four",
		"  alpha five",
		"  alpha six",
		"}",
	}
	if err := writeFileText(filepath.Join(root, "cap.go"), strings.Join(lines, "\n")+"\n"); err != nil {
		t.Fatalf("write file: %v", err)
	}
	if err := config.SaveUserConfig(store.ConfigPath(root), config.UserConfig{Profiles: []string{"go"}}); err != nil {
		t.Fatalf("config save failed: %v", err)
	}
	files := []index.FileEntry{{FileID: 1, Path: "cap.go"}}
	chunks := []index.ChunkEntry{
		{
			ChunkID:   1,
			FileID:    1,
			Path:      "cap.go",
			StartLine: 2,
			EndLine:   8,
			Snippet:   "alpha one",
		},
	}
	postings := map[string][]uint32{"alpha": {1}}
	if err := index.Serialize(root, files, chunks, postings); err != nil {
		t.Fatalf("serialize failed: %v", err)
	}

	out, err := captureStdout(t, func() error {
		return runSearch(root, "alpha", 0, 1, true, "", false, false, false, false, true, "never", "", false, false, "", false)
	})
	if err != nil {
		t.Fatalf("run search: %v", err)
	}
	idxEntries := countEntryLines(sectionLines(out, ">idx "))
	if idxEntries > 5 {
		t.Fatalf("expected idx entries capped to 5, got %d: %q", idxEntries, out)
	}
}

func writeQIndex(t *testing.T, root string, paths []string, chunksPerFile int) {
	t.Helper()
	if err := config.SaveUserConfig(store.ConfigPath(root), config.UserConfig{Profiles: []string{"go"}}); err != nil {
		t.Fatalf("config save failed: %v", err)
	}
	files := make([]index.FileEntry, 0, len(paths))
	chunks := make([]index.ChunkEntry, 0, len(paths)*chunksPerFile)
	postings := make(map[string][]uint32)
	chunkID := 1
	for i, path := range paths {
		fileID := uint32(i + 1)
		files = append(files, index.FileEntry{FileID: fileID, Path: path})
		for line := 1; line <= chunksPerFile; line++ {
			chunks = append(chunks, index.ChunkEntry{
				ChunkID:   uint32(chunkID),
				FileID:    fileID,
				Path:      path,
				StartLine: uint32(line),
				EndLine:   uint32(line),
				Snippet:   fmt.Sprintf("alpha-%d", chunkID),
			})
			postings["alpha"] = append(postings["alpha"], uint32(chunkID))
			chunkID++
		}
	}
	if err := index.Serialize(root, files, chunks, postings); err != nil {
		t.Fatalf("serialize failed: %v", err)
	}
}

func writeFileText(path string, content string) error {
	return os.WriteFile(path, []byte(content), 0o644)
}

func findLinePrefix(out string, prefix string) string {
	lines := strings.Split(out, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, prefix) {
			return line
		}
	}
	return ""
}

func sectionLines(out string, header string) []string {
	lines := strings.Split(out, "\n")
	start := -1
	for i, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), header) {
			start = i + 1
			break
		}
	}
	if start == -1 {
		return nil
	}
	end := len(lines)
	for i := start; i < len(lines); i++ {
		trimmed := strings.TrimSpace(lines[i])
		if strings.HasPrefix(trimmed, ">idx ") || strings.HasPrefix(trimmed, ">grep ") {
			end = i
			break
		}
	}
	return lines[start:end]
}

func countEntryLines(lines []string) int {
	count := 0
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "-") || strings.HasPrefix(trimmed, ">") || strings.HasPrefix(trimmed, "… +") {
			continue
		}
		if trimmed[0] >= '0' && trimmed[0] <= '9' {
			count++
		}
	}
	return count
}
