package app

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/memkit/repodex/internal/profile"
)

const initNoPromptEnv = "REPODEX_INIT_NO_PROMPT"

func selectInitProfiles(detected profile.DetectResult) ([]string, error) {
	if !shouldPromptInit() {
		profiles, err := profilesFromDetected(detected)
		if err != nil {
			return nil, err
		}
		printDetectedProfiles(detected)
		return profiles, nil
	}

	printDetectedProfiles(detected)
	available := profile.AvailableProfileIDs()
	if len(detected.Entries) == 0 {
		_, _ = fmt.Fprintln(os.Stdout, "No languages detected.")
	}
	printAvailableProfiles(available)

	selected, err := profilesFromDetected(detected)
	if err != nil && len(detected.Entries) > 0 {
		return nil, err
	}
	printSelectedProfiles(selected)
	printInitInputHelp()

	reader := bufio.NewReader(os.Stdin)
	for {
		_, _ = fmt.Fprint(os.Stdout, "Select profiles:\n> ")
		line, readErr := reader.ReadString('\n')
		if readErr != nil && !errors.Is(readErr, io.EOF) {
			return nil, readErr
		}
		eof := errors.Is(readErr, io.EOF)
		input := strings.TrimSpace(line)
		if input == "" {
			if len(selected) == 0 {
				_, _ = fmt.Fprintln(os.Stdout, "Select at least one profile.")
				if eof {
					return nil, fmt.Errorf("no profiles selected")
				}
				continue
			}
			return selected, nil
		}
		selection, err := applyProfileSelection(input, available, selected)
		if err != nil {
			_, _ = fmt.Fprintf(os.Stdout, "Invalid selection: %v\n", err)
			if eof {
				return nil, err
			}
			continue
		}
		if len(selection) == 0 {
			_, _ = fmt.Fprintln(os.Stdout, "Select at least one profile.")
			if eof {
				return nil, fmt.Errorf("no profiles selected")
			}
			continue
		}
		return selection, nil
	}
}

func shouldPromptInit() bool {
	if os.Getenv(initNoPromptEnv) != "" {
		return false
	}
	info, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}

func profilesFromDetected(detected profile.DetectResult) ([]string, error) {
	if len(detected.Entries) == 0 {
		return nil, fmt.Errorf("no supported profiles were detected; add files for a supported language or configure .repodex.json manually")
	}
	profiles := make([]string, 0, len(detected.Entries))
	for _, entry := range detected.Entries {
		profiles = append(profiles, entry.Profile.ID())
	}
	return profiles, nil
}

func printDetectedProfiles(detected profile.DetectResult) {
	_, _ = fmt.Fprintln(os.Stdout, "Auto-detect:")
	if len(detected.Entries) == 0 {
		_, _ = fmt.Fprintln(os.Stdout, "  (none)")
		return
	}
	for _, entry := range detected.Entries {
		_, _ = fmt.Fprintf(os.Stdout, "  + %s  (%s)\n", entry.Profile.ID(), entry.Outcome.Reason)
	}
	_, _ = fmt.Fprintln(os.Stdout)
}

func printSelectedProfiles(selected []string) {
	_, _ = fmt.Fprintln(os.Stdout, "\nSelected profiles (will be applied):")
	_, _ = fmt.Fprintf(os.Stdout, "  %s\n\n", formatProfileList(selected))
}

func printInitInputHelp() {
	_, _ = fmt.Fprintln(os.Stdout, "Input:")
	_, _ = fmt.Fprintln(os.Stdout, "  - Press Enter to continue with selected profiles")
	_, _ = fmt.Fprintln(os.Stdout, "  - Add more:     1,4   or   node,svelte   or   1,svelte")
	_, _ = fmt.Fprintln(os.Stdout, "  - Remove:       -python  or  -6")
	_, _ = fmt.Fprintln(os.Stdout, "  - Examples:     1,4,-python   |   node,go   |   2,3")
	_, _ = fmt.Fprintln(os.Stdout)
}

func printAvailableProfiles(available []string) {
	if len(available) == 0 {
		return
	}
	_, _ = fmt.Fprintln(os.Stdout, "Available profiles:")
	rows := 3
	if len(available) < rows {
		rows = len(available)
	}
	if rows == 0 {
		return
	}
	cols := (len(available) + rows - 1) / rows
	cells := make([]string, len(available))
	maxWidth := 0
	for i, id := range available {
		cell := fmt.Sprintf("%d) %s", i+1, id)
		cells[i] = cell
		if len(cell) > maxWidth {
			maxWidth = len(cell)
		}
	}
	for r := 0; r < rows; r++ {
		first := true
		for c := 0; c < cols; c++ {
			idx := c*rows + r
			if idx >= len(cells) {
				continue
			}
			if first {
				_, _ = fmt.Fprintf(os.Stdout, "  %-*s", maxWidth, cells[idx])
				first = false
				continue
			}
			_, _ = fmt.Fprintf(os.Stdout, "  %-*s", maxWidth, cells[idx])
		}
		_, _ = fmt.Fprintln(os.Stdout)
	}
}

func applyProfileSelection(input string, available []string, selected []string) ([]string, error) {
	if len(available) == 0 {
		return nil, fmt.Errorf("no available profiles")
	}
	parts := strings.FieldsFunc(input, func(r rune) bool {
		return r == ',' || r == ' ' || r == '\t'
	})
	if len(parts) == 0 {
		return selected, nil
	}
	selection := append([]string(nil), selected...)
	for _, part := range parts {
		if part == "" {
			continue
		}
		remove := strings.HasPrefix(part, "-")
		token := strings.TrimPrefix(part, "-")
		if token == "" {
			return nil, fmt.Errorf("invalid token %q", part)
		}
		id, ok, err := resolveProfileToken(token, available)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, fmt.Errorf("unknown profile %q", token)
		}
		if remove {
			selection = removeProfile(selection, id)
			continue
		}
		if !containsProfile(selection, id) {
			selection = append(selection, id)
		}
	}
	return dedupeProfiles(selection), nil
}

func resolveProfileToken(token string, available []string) (string, bool, error) {
	if value, err := strconv.Atoi(token); err == nil {
		if value < 1 || value > len(available) {
			return "", false, fmt.Errorf("value %d is out of range", value)
		}
		return available[value-1], true, nil
	}
	lower := strings.ToLower(token)
	for _, id := range available {
		if strings.ToLower(id) == lower {
			return id, true, nil
		}
	}
	return "", false, nil
}

func dedupeProfiles(profiles []string) []string {
	if len(profiles) == 0 {
		return profiles
	}
	seen := make(map[string]struct{}, len(profiles))
	out := make([]string, 0, len(profiles))
	for _, id := range profiles {
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

func containsProfile(profiles []string, id string) bool {
	for _, existing := range profiles {
		if existing == id {
			return true
		}
	}
	return false
}

func removeProfile(profiles []string, id string) []string {
	out := profiles[:0]
	for _, existing := range profiles {
		if existing == id {
			continue
		}
		out = append(out, existing)
	}
	return out
}

func formatProfileList(profiles []string) string {
	if len(profiles) == 0 {
		return "[]"
	}
	parts := make([]string, 0, len(profiles))
	for _, id := range profiles {
		parts = append(parts, strconv.Quote(id))
	}
	return "[" + strings.Join(parts, ", ") + "]"
}
