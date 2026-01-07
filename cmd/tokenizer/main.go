// cmd/tokenizer/main.go
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"

	tiktoken "github.com/pkoukk/tiktoken-go"
	// tiktoken_loader "github.com/pkoukk/tiktoken-go-loader"
)

type testCase struct {
	name string
	text string
}

func main() {
	enc := flag.String("enc", "o200k_base", "tiktoken encoding (e.g. o200k_base, cl100k_base)")
	model := flag.String("model", "", "optional: model name (e.g. gpt-4o). If set, overrides -enc")
	casesPath := flag.String("cases", "", "path to cases file (format: === name === blocks)")
	flag.Parse()

	// If you want offline dictionaries (no downloads), enable the loader:
	// tiktoken.SetBpeLoader(tiktoken_loader.NewOfflineLoader())

	tke, err := getEncoding(*enc, *model)
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if strings.TrimSpace(*casesPath) != "" {
		if err := runCases(tke, *casesPath, *enc, *model); err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	// Default mode: read stdin line by line and print token count per line
	in := bufio.NewScanner(os.Stdin)
	for in.Scan() {
		fmt.Println(countTokens(tke, in.Text()))
	}
	if err := in.Err(); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func getEncoding(enc, model string) (*tiktoken.Tiktoken, error) {
	if strings.TrimSpace(model) != "" {
		return tiktoken.EncodingForModel(model)
	}
	return tiktoken.GetEncoding(enc)
}

func countTokens(tke *tiktoken.Tiktoken, s string) int {
	ids := tke.Encode(s, nil, nil)
	return len(ids)
}

func runCases(tke *tiktoken.Tiktoken, path, enc, model string) error {
	cases, err := parseCasesFile(path)
	if err != nil {
		return err
	}
	if len(cases) == 0 {
		return fmt.Errorf("no cases found in %s", path)
	}

	fmt.Printf("Tokenizer: %s\n", effectiveName(enc, model))
	fmt.Printf("Cases: %d\n\n", len(cases))

	total := 0
	bestName := ""
	bestTokens := -1

	for _, tc := range cases {
		n := countTokens(tke, tc.text)
		total += n

		if bestTokens < 0 || n < bestTokens {
			bestTokens = n
			bestName = tc.name
		}

		preview := strings.ReplaceAll(tc.text, "\n", `\n`)
		if len(preview) > 140 {
			preview = preview[:140] + "..."
		}
		fmt.Printf("CASE %-28s tokens=%d chars=%d preview=%s\n", tc.name, n, len(tc.text), preview)
	}

	fmt.Println()
	fmt.Printf("TOTAL tokens=%d\n", total)
	fmt.Printf("BEST  %s tokens=%d\n", bestName, bestTokens)
	return nil
}

func effectiveName(enc, model string) string {
	if strings.TrimSpace(model) != "" {
		return "model=" + model
	}
	return "enc=" + enc
}

func parseCasesFile(path string) ([]testCase, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	lines := strings.Split(string(b), "\n")

	var out []testCase
	var curName string
	var curLines []string

	flush := func() {
		if strings.TrimSpace(curName) == "" {
			curLines = nil
			return
		}
		text := strings.Join(curLines, "\n")
		text = strings.TrimRight(text, "\n")
		out = append(out, testCase{name: curName, text: text})
		curName = ""
		curLines = nil
	}

	for _, line := range lines {
		if name, ok := parseHeader(line); ok {
			flush()
			curName = name
			continue
		}
		curLines = append(curLines, line)
	}
	flush()

	return out, nil
}

func parseHeader(line string) (string, bool) {
	line = strings.TrimSpace(line)
	if !strings.HasPrefix(line, "===") || !strings.HasSuffix(line, "===") {
		return "", false
	}
	name := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(line, "==="), "==="))
	if name == "" {
		return "", false
	}
	return name, true
}
