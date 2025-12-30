package search

import (
	"bufio"
	"io"
	"os"
	"sort"
	"strings"

	"github.com/memkit/repodex/internal/profile"
	"github.com/memkit/repodex/internal/scan"
)

func SearchLiteralScan(root string, q string, opts Options, limit int) ([]Result, bool, error) {
	_, rules, err := loadSearchConfig(root)
	if err != nil {
		return nil, false, err
	}
	effectiveExts := indexedExtSet(rules.IncludeExt)
	if opts.ExtFilter != nil {
		effectiveExts = allowedExtsFromSpec(rules.IncludeExt, *opts.ExtFilter)
	}

	phrase := strings.TrimSpace(q)
	if phrase == "" {
		return nil, false, nil
	}
	if !opts.MatchCase {
		phrase = strings.ToLower(phrase)
	}
	refs, err := walkLiteralRefs(root, rules, effectiveExts)
	if err != nil {
		return nil, false, err
	}

	unlimited := limit <= 0
	capacity := 16
	if limit > 0 && limit < capacity {
		capacity = limit
	}
	results := make([]Result, 0, capacity)
	total := 0
	hasMore := false
	for _, ref := range refs {
		file, err := os.Open(ref.AbsPath)
		if err != nil {
			return nil, false, err
		}
		scanner := bufio.NewScanner(file)
		bufSize := maxScanLineSize(rules.ScanSettings.MaxTextFileSizeBytes)
		scanner.Buffer(make([]byte, 0, 64*1024), bufSize)
		lineNum := 0
		for scanner.Scan() {
			lineNum++
			line := strings.TrimRight(scanner.Text(), "\r")
			if !lineMatchesLiteral(line, phrase, opts.MatchCase) {
				continue
			}
			total++
			if unlimited || total <= limit {
				results = append(results, Result{
					Path:      ref.RelPath,
					StartLine: uint32(lineNum),
					EndLine:   uint32(lineNum),
					MatchLine: uint32(lineNum),
					Snippet:   line,
				})
			} else {
				hasMore = true
				break
			}
		}
		if err := scanner.Err(); err != nil && err != io.EOF {
			_ = file.Close()
			return nil, false, err
		}
		if err := file.Close(); err != nil {
			return nil, false, err
		}
		if hasMore {
			break
		}
	}
	return results, hasMore, nil
}

func walkLiteralRefs(root string, rules profile.EffectiveRules, exts map[string]struct{}) ([]scan.FileRef, error) {
	if len(exts) == 0 {
		return nil, nil
	}
	list := make([]string, 0, len(exts))
	for ext := range exts {
		list = append(list, "."+ext)
	}
	sort.Strings(list)
	return scan.WalkRefsWithExts(root, rules, list)
}

func lineMatchesLiteral(line string, phrase string, matchCase bool) bool {
	if phrase == "" {
		return false
	}
	target := line
	if !matchCase {
		target = strings.ToLower(line)
	}
	return strings.Contains(target, phrase)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
