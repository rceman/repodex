//go:build windows

package treesitter

import (
	_ "embed"
)

//go:embed bin/repodex-tree-sitter-svelte.exe
var embeddedBinaryData []byte

func embeddedBinary() ([]byte, error) {
	if len(embeddedBinaryData) == 0 {
		return nil, errNoLanguage
	}
	return embeddedBinaryData, nil
}
