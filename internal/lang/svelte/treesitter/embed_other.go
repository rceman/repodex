//go:build !windows

package treesitter

func embeddedBinary() ([]byte, error) {
	return nil, errNoLanguage
}
