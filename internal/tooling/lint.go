// Package tooling contains shared tool-version constants used by scripts/docs.
package tooling

const (
	// GolangCILintVersion is the pinned linter version used by installer/docs.
	GolangCILintVersion = "2.8.0"
)

// GolangCILintFallbackVersions are go-install fallback versions for older toolchains.
var GolangCILintFallbackVersions = []string{
	"1.64.8",
	"1.54.2",
}
