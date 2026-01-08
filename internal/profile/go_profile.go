package profile

import (
	"fmt"
	"os"
	"strings"
)

type goProfile struct{}

func newGoProfile() Profile {
	return goProfile{}
}

func (goProfile) ID() string {
	return "go"
}

func (goProfile) Detect(ctx DetectContext) (DetectionOutcome, error) {
	const goCountLimit = 1000
	modFound := false
	workFound := false
	if _, err := os.Stat(ctx.Join("go.mod")); err == nil {
		modFound = true
	} else if !os.IsNotExist(err) {
		return DetectionOutcome{}, err
	}
	if !modFound {
		if _, err := os.Stat(ctx.Join("go.work")); err == nil {
			workFound = true
		} else if !os.IsNotExist(err) {
			return DetectionOutcome{}, err
		}
	}

	goSkips := append([]string(nil), DefaultProfileDetectionSkipDirs...)
	goSkips = append(goSkips, "bin", "tmp")
	count, err := countFilesWithExtensions(ctx.Root, map[string]struct{}{".go": {}}, goCountLimit, skipDirNames(goSkips...))
	if err != nil {
		return DetectionOutcome{}, err
	}

	parts := make([]string, 0, 2)
	if modFound {
		parts = append(parts, "go.mod present")
	} else if workFound {
		parts = append(parts, "go.work present")
	} else if count > 0 {
		parts = append(parts, fmt.Sprintf("%d .go files found", count))
	}
	if len(parts) == 0 {
		return DetectionOutcome{Matched: false, MatchCount: count}, nil
	}
	if count > 0 {
		parts = append(parts, fmt.Sprintf("%d .go files counted", count))
	}
	reason := strings.Join(parts, "; ")
	return DetectionOutcome{Matched: true, Reason: reason, MatchCount: count}, nil
}

func (goProfile) Rules() Rules {
	return Rules{
		ScanIgnore: []string{
			"vendor/",
			"bin/",
			"dist/",
			"build/",
			"out/",
			"coverage/",
			"tmp/",
			".cache/",
			".idea/",
			".vscode/",
			".DS_Store",
			"**/*.test",
			"**/*.out",
			"**/*.prof",
			"**/*.trace",
			"**/*.coverprofile",
			"**/*.gen.go",
			"**/*_gen.go",
			"**/*_generated.go",
			"**/*.pb.go",
			"**/*.pb.gw.go",
			"**/*.pb.grpc.go",
			"**/*.pb.validate.go",
			"**/*.mock.go",
			"go.sum",
			"go.work.sum",
		},
		IncludeExt: []string{".go", ".mod", ".work"},
		Tokenize: TokenizeRules{
			PathStripExts: []string{".go", ".mod", ".work"},
			StopWords: []string{
				"break", "case", "chan", "const", "continue", "default", "defer",
				"else", "fallthrough", "for", "func", "go", "goto", "if", "import",
				"interface", "map", "package", "range", "return", "select", "struct",
				"switch", "type", "var", "true", "false", "nil",
			},
		},
	}
}
