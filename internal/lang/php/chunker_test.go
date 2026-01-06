package php

import (
	"strings"
	"testing"

	"github.com/memkit/repodex/internal/config"
)

func TestChunkerGroupsUseStatements(t *testing.T) {
	content := "<?php\nuse Foo\\Bar;\nuse Foo\\Baz;\nfunction helper() {}\n"
	cfg := config.ChunkingConfig{MaxLines: 50, OverlapLines: 5, MinChunkLines: 1}
	limits := config.LimitsConfig{MaxSnippetBytes: 200}

	chunks, err := ChunkFile("sample.php", []byte(content), cfg, limits)
	if err != nil {
		t.Fatalf("chunk error: %v", err)
	}
	if len(chunks) != 2 {
		t.Fatalf("expected 2 chunks, got %d", len(chunks))
	}
	if chunks[0].StartLine != 2 || chunks[0].EndLine != 3 {
		t.Fatalf("unexpected use chunk range %d-%d", chunks[0].StartLine, chunks[0].EndLine)
	}
	if chunks[1].StartLine != 4 || chunks[1].EndLine != 5 {
		t.Fatalf("unexpected function chunk range %d-%d", chunks[1].StartLine, chunks[1].EndLine)
	}
}

func TestChunkerClassAndFunctionBlocks(t *testing.T) {
	content := "<?php\nclass Demo {\n public function A() {\n  return 1;\n }\n}\nfunction helper() {}\n"
	cfg := config.ChunkingConfig{MaxLines: 50, OverlapLines: 5, MinChunkLines: 1}
	limits := config.LimitsConfig{MaxSnippetBytes: 200}

	chunks, err := ChunkFile("sample.php", []byte(content), cfg, limits)
	if err != nil {
		t.Fatalf("chunk error: %v", err)
	}
	if len(chunks) != 2 {
		t.Fatalf("expected 2 chunks, got %d", len(chunks))
	}
	if chunks[0].StartLine != 2 || chunks[0].EndLine != 6 {
		t.Fatalf("unexpected class chunk range %d-%d", chunks[0].StartLine, chunks[0].EndLine)
	}
	if chunks[1].StartLine != 7 {
		t.Fatalf("unexpected function chunk start %d", chunks[1].StartLine)
	}
}

func TestUpdateDepthSkipsHashComments(t *testing.T) {
	braceDepth := 0
	parenDepth := 0
	inBlock := false

	updateDepth("# comment with {", &braceDepth, &parenDepth, &inBlock)
	if braceDepth != 0 || parenDepth != 0 || inBlock {
		t.Fatalf("unexpected depth after hash comment brace=%d paren=%d block=%v", braceDepth, parenDepth, inBlock)
	}

	updateDepth("function foo() {", &braceDepth, &parenDepth, &inBlock)
	if braceDepth != 1 || parenDepth != 0 || inBlock {
		t.Fatalf("unexpected depth after function brace=%d paren=%d block=%v", braceDepth, parenDepth, inBlock)
	}
	updateDepth("}", &braceDepth, &parenDepth, &inBlock)
	if braceDepth != 0 {
		t.Fatalf("expected brace depth reset, got %d", braceDepth)
	}
}

func TestChunkerNormalizesCRLF(t *testing.T) {
	content := "<?php\r\nuse Foo\\Bar;\r\nfunction helper() {}\r\n"
	cfg := config.ChunkingConfig{MaxLines: 50, OverlapLines: 5, MinChunkLines: 1}
	limits := config.LimitsConfig{MaxSnippetBytes: 200}

	chunks, err := ChunkFile("sample.php", []byte(content), cfg, limits)
	if err != nil {
		t.Fatalf("chunk error: %v", err)
	}
	if len(chunks) != 2 {
		t.Fatalf("expected 2 chunks, got %d", len(chunks))
	}
	expectedEnd := uint32(len(strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")))
	if chunks[1].EndLine != expectedEnd {
		t.Fatalf("unexpected last chunk end %d", chunks[1].EndLine)
	}
}
