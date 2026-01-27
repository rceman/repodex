package treesitter

// Tree is a placeholder for tree-sitter state (not used in CLI mode).
type Tree struct{}

// Span references a slice in the original source.
type Span struct {
	Start int
	End   int
}

// ElementAttr captures a name and raw value span.
type ElementAttr struct {
	Name      string `json:"name"`
	Value     string `json:"value"`
	ValueSpan Span   `json:"value_span"`
}

// ElementEvent captures on:* handlers and modifiers.
type ElementEvent struct {
	Name      string   `json:"name"`
	Modifiers []string `json:"modifiers"`
	Handler   string   `json:"handler"`
	Span      Span     `json:"span"`
}

// ElementNode represents an HTML element.
type ElementNode struct {
	Name      string         `json:"name"`
	Span      Span           `json:"span"`
	Attrs     []ElementAttr  `json:"attrs"`
	Events    []ElementEvent `json:"events"`
	CloseSpan Span           `json:"close_span"`
	SelfClose bool           `json:"self_close"`
	StartTag  Span           `json:"start_tag"`
}

// Result is the parsed tree plus extracted nodes.
type Result struct {
	Tree     *Tree
	Elements []ElementNode `json:"elements"`
}
