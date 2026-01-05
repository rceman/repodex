package search

// AllowedExtsFromSpec exposes the internal extension filter normalization.
func AllowedExtsFromSpec(defaultExts []string, spec ExtFilterSpec) map[string]struct{} {
	return allowedExtsFromSpec(defaultExts, spec)
}
