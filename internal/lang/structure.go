package lang

// StructureEntry describes a symbol entry for a file structure view.
type StructureEntry struct {
	StartLine  int
	EndLine    int
	Signature  string
	ReturnType string
	Name       string
	Kind       string
}

// StructureExtractor extracts structure entries for a source file.
type StructureExtractor interface {
	Structure(path string, src []byte) ([]StructureEntry, error)
}
