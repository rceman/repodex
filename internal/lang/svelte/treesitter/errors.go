package treesitter

import "errors"

var errNoLanguage = errors.New("tree-sitter svelte language not available")

// ErrNoLanguage indicates the tree-sitter language could not be loaded.
var ErrNoLanguage = errNoLanguage
