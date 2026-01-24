package app

import (
	_ "embed"
	"io"
	"os"
)

//go:embed rules.md
var embeddedRules string

func runRules(_ string) error {
	_, err := io.WriteString(os.Stdout, embeddedRules)
	return err
}
