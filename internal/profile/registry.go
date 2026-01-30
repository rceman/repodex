package profile

import (
	"fmt"
	"sort"
)

// registry order is stable to keep deterministic rule merging.
var registry = []Profile{
	newNodeProfile(),
	newTypeScriptProfile(),
	newTSJSProfile(),
	newSvelteProfile(),
	newPHPProfile(),
	newPythonProfile(),
	newRustProfile(),
	newGoProfile(),
}

// AvailableProfileIDs returns the registered profile IDs in stable order.
func AvailableProfileIDs() []string {
	out := make([]string, 0, len(registry))
	for _, p := range registry {
		out = append(out, p.ID())
	}
	return out
}

// DetectResult captures detected profiles and contextual facts.
type DetectResult struct {
	Entries []DetectedProfile
}

// DetectedProfile pairs a profile with its detection outcome.
type DetectedProfile struct {
	Profile Profile
	Outcome DetectionOutcome
}

// ResolveProfiles returns profiles in the provided order, validating IDs.
func ResolveProfiles(ids []string) ([]Profile, error) {
	if len(ids) == 0 {
		return nil, fmt.Errorf("profiles list is empty")
	}
	byID := make(map[string]Profile, len(registry))
	for _, p := range registry {
		byID[p.ID()] = p
	}
	out := make([]Profile, 0, len(ids))
	for _, id := range ids {
		p, ok := byID[id]
		if !ok {
			return nil, fmt.Errorf("unknown profile %q", id)
		}
		out = append(out, p)
	}
	return out, nil
}

// DetectProfiles runs detection in registry order.
func DetectProfiles(ctx DetectContext) (DetectResult, error) {
	entries := make([]DetectedProfile, 0, len(registry))
	for _, p := range registry {
		outcome, err := p.Detect(ctx)
		if err != nil {
			return DetectResult{}, fmt.Errorf("%s detect failed: %w", p.ID(), err)
		}
		if outcome.Matched {
			entries = append(entries, DetectedProfile{Profile: p, Outcome: outcome})
		}
	}
	sort.SliceStable(entries, func(i, j int) bool {
		return entries[i].Outcome.MatchCount > entries[j].Outcome.MatchCount
	})
	return DetectResult{Entries: entries}, nil
}
