package golang

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGoStructureExtractor(t *testing.T) {
	path := filepath.Join("testdata", "structure_fixture.go")
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}

	entries, err := GoStructureExtractor{}.Structure(path, src)
	if err != nil {
		t.Fatalf("extract structure: %v", err)
	}
	if len(entries) != 6 {
		t.Fatalf("unexpected entry count %d", len(entries))
	}

	expected := map[string]struct {
		kind  string
		start int
		end   int
		sig   string
	}{
		"StatusResponse": {"type", 3, 6, "type StatusResponse struct { Indexed bool; FileCount int }"},
		"Handler":        {"type", 8, 10, "type Handler interface { ServeHTTP(w int) error }"},
		"ID":             {"type", 12, 12, "type ID = string"},
		"Plain":          {"func", 14, 16, "func Plain(a int) int"},
		"Server":         {"type", 18, 18, "type Server struct { }"},
		"Serve":          {"method", 20, 21, "func (s *Server) Serve()"},
	}

	for _, entry := range entries {
		want, ok := expected[entry.Name]
		if !ok {
			t.Fatalf("unexpected entry %s", entry.Name)
		}
		if entry.Kind != want.kind {
			t.Fatalf("entry %s kind mismatch: %s", entry.Name, entry.Kind)
		}
		if entry.StartLine != want.start || entry.EndLine != want.end {
			t.Fatalf("entry %s range mismatch: %d-%d", entry.Name, entry.StartLine, entry.EndLine)
		}
		if entry.Signature != want.sig {
			t.Fatalf("entry %s signature mismatch: %s", entry.Name, entry.Signature)
		}
		if strings.Contains(entry.Signature, "[more]") {
			t.Fatalf("entry %s signature contains truncation marker: %s", entry.Name, entry.Signature)
		}
	}

	for i := 1; i < len(entries); i++ {
		if entries[i].StartLine < entries[i-1].StartLine {
			t.Fatalf("entries are not ordered by start line")
		}
	}
}

func TestGoStructureExtractorShortening(t *testing.T) {
	src := []byte(`package fixture

type Huge struct {
	VeryLongFieldNameToTriggerShorteningOne int
	VeryLongFieldNameToTriggerShorteningTwo string
	VeryLongFieldNameToTriggerShorteningThree []string
	VeryLongFieldNameToTriggerShorteningFour map[string]int
}

func VeryLongFunctionName(paramOne VeryLongParameterTypeName, paramTwo AnotherVeryLongParameterTypeName, paramThree YetAnotherVeryLongParameterTypeName, paramFour map[string]VeryLongParameterTypeName) error {
	return nil
}
`)
	entries, err := GoStructureExtractor{}.Structure("fixture.go", src)
	if err != nil {
		t.Fatalf("extract structure: %v", err)
	}

	var structSig string
	var funcSig string
	for _, entry := range entries {
		switch entry.Name {
		case "Huge":
			structSig = entry.Signature
		case "VeryLongFunctionName":
			funcSig = entry.Signature
		}
	}
	if structSig == "" || funcSig == "" {
		t.Fatalf("expected entries for Huge and VeryLongFunctionName")
	}
	if !strings.Contains(structSig, "VeryLongFieldNameToTriggerShorteningOne int") {
		t.Fatalf("expected struct signature to include field one, got %s", structSig)
	}
	if !strings.Contains(structSig, "VeryLongFieldNameToTriggerShorteningTwo string") {
		t.Fatalf("expected struct signature to include field two, got %s", structSig)
	}
	if !strings.Contains(structSig, "VeryLongFieldNameToTriggerShorteningThree []string") {
		t.Fatalf("expected struct signature to include field three, got %s", structSig)
	}
	if !strings.Contains(structSig, "VeryLongFieldNameToTriggerShorteningFour map[string]int") {
		t.Fatalf("expected struct signature to include field four, got %s", structSig)
	}
	if strings.Contains(structSig, "…") {
		t.Fatalf("expected struct signature to avoid truncation, got %s", structSig)
	}
	if !strings.Contains(funcSig, "paramOne VeryLongParameterTypeName") {
		t.Fatalf("expected function signature to keep initial params, got %s", funcSig)
	}
	if !strings.Contains(funcSig, "paramTwo AnotherVeryLongParameterTypeName") {
		t.Fatalf("expected function signature to include paramTwo, got %s", funcSig)
	}
	if !strings.Contains(funcSig, "paramThree YetAnotherVeryLongParameterTypeName") {
		t.Fatalf("expected function signature to include paramThree, got %s", funcSig)
	}
	if !strings.Contains(funcSig, "paramFour map[string]VeryLongParameterTypeName") {
		t.Fatalf("expected function signature to include paramFour, got %s", funcSig)
	}
	if strings.Contains(funcSig, ", …") || strings.Contains(funcSig, "(…") {
		t.Fatalf("expected function signature to avoid parameter truncation, got %s", funcSig)
	}
	if strings.Contains(funcSig, "{") || strings.Contains(funcSig, "}") {
		t.Fatalf("expected function signature to omit body, got %s", funcSig)
	}
	if strings.Contains(funcSig, "ParameterTypeName…") {
		t.Fatalf("function signature contains mid-token truncation: %s", funcSig)
	}
}
