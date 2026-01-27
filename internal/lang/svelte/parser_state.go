package svelte

import "sync"

type htmlParser string

const (
	htmlParserTS    htmlParser = "ts"
	htmlParserRegex htmlParser = "regex"
)

var (
	parserMu       sync.RWMutex
	lastHTMLParser htmlParser
)

func setHTMLParser(parser htmlParser) {
	parserMu.Lock()
	lastHTMLParser = parser
	parserMu.Unlock()
}

// HTMLParserUsed reports which parser last produced HTML entries.
func HTMLParserUsed() string {
	parserMu.RLock()
	defer parserMu.RUnlock()
	return string(lastHTMLParser)
}
