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

	reader := bufio.NewReader(os.Stdin)
	for {
		if len(detected.Entries) == 0 {
			_, _ = fmt.Fprint(os.Stdout, "Pick profiles by number or name: ")
		} else {
			_, _ = fmt.Fprint(os.Stdout, "Press Enter to accept detected profiles, or pick by number or name: ")
		}
		line, readErr := reader.ReadString('\n')
		if readErr != nil && !errors.Is(readErr, io.EOF) {
			return nil, readErr
		}
		eof := errors.Is(readErr, io.EOF)
		input := strings.TrimSpace(line)
		if input == "" {
			if len(detected.Entries) == 0 {
				_, _ = fmt.Fprintln(os.Stdout, "Select at least one profile.")
				if eof {
					return nil, fmt.Errorf("no profiles selected")
				}
				continue
			}
			return profilesFromDetected(detected)
		}
		if len(detected.Entries) > 0 && isYes(input) {
			return profilesFromDetected(detected)
		}
		selection, err := parseProfileSelection(input, available)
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
		return dedupeProfiles(selection), nil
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
	if len(detected.Entries) == 0 {
		return
	}
	for _, entry := range detected.Entries {
		_, _ = fmt.Fprintf(os.Stdout, "Detected profile %s: %s\n", entry.Profile.ID(), entry.Outcome.Reason)
	}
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

func parseProfileSelection(input string, available []string) ([]string, error) {
	if len(available) == 0 {
		return nil, fmt.Errorf("no available profiles")
	}
	parts := strings.FieldsFunc(input, func(r rune) bool {
		return r == ',' || r == ' ' || r == '\t'
	})
	if len(parts) == 0 {
		return nil, nil
	}
	selection := make([]string, 0, len(parts))
	for _, part := range parts {
		if part == "" {
			continue
		}
		if value, err := strconv.Atoi(part); err == nil {
			if value < 1 || value > len(available) {
				return nil, fmt.Errorf("value %d is out of range", value)
			}
			selection = append(selection, available[value-1])
			continue
		}
		id, ok := resolveProfileID(part, available)
		if !ok {
			return nil, fmt.Errorf("unknown profile %q", part)
		}
		selection = append(selection, id)
	}
	return selection, nil
}

func isYes(input string) bool {
	switch strings.ToLower(input) {
	case "y", "yes":
		return true
	default:
		return false
	}
}

func resolveProfileID(token string, available []string) (string, bool) {
	lower := strings.ToLower(token)
	for _, id := range available {
		if strings.ToLower(id) == lower {
			return id, true
		}
	}
	return "", false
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
