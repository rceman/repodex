package php

import (
	"strings"
	"testing"

	"github.com/memkit/repodex/internal/config"
)

func TestTokenizerHandlesVariablesAndNamespaces(t *testing.T) {
	cfg := config.TokenizationConfig{
		MinTokenLen:            2,
		MaxTokenLen:            64,
		DropHexLen:             16,
		AllowShortTokens:       []string{},
		StopWords:              []string{},
		TokenizeStringLiterals: true,
		MaxFileBytesCode:       1024,
	}
	text := "$serviceName = new Foo\\Bar\\Baz();"
	tokens := Tokenize("sample.php", text, cfg)

	expect := []string{"service", "name", "foo", "bar", "baz"}
	for _, e := range expect {
		if !contains(tokens, e) {
			t.Fatalf("expected token %s", e)
		}
	}
}

func contains(list []string, token string) bool {
	for _, t := range list {
		if strings.EqualFold(t, token) {
			return true
		}
	}
	return false
}
