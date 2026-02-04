package buildinfo

import "runtime/debug"

// Version is the product SemVer (for example "v0.0.1").
// It should be injected at build time via:
//
//	-ldflags "-X 'github.com/memkit/repodex/internal/buildinfo.Version=v0.0.1'"
var Version = "dev"

// BuildTime is the compilation time in RFC3339 UTC (for example "2025-12-28T13:40:47Z").
// Inject via:
//
//	-ldflags "-X 'github.com/memkit/repodex/internal/buildinfo.BuildTime=2025-12-28T13:40:47Z'"
var BuildTime = ""

// SourceRoot is the absolute path to the repo used to build this binary.
// Inject via:
//
//	-ldflags "-X 'github.com/memkit/repodex/internal/buildinfo.SourceRoot=/path/to/repodex'"
var SourceRoot = ""

// Info captures build-time metadata embedded by the Go toolchain.
type Info struct {
	Version    string
	BuildTime  string
	VcsTime    string
	Commit     string
	Dirty      bool
	SourceRoot string
}

// Read returns build metadata when available, falling back to defaults.
func Read() Info {
	info := Info{
		Version:    Version,
		BuildTime:  BuildTime,
		SourceRoot: SourceRoot,
	}

	bi, ok := debug.ReadBuildInfo()
	if !ok {
		return info
	}

	// Prefer module version only when no explicit Version was injected.
	if info.Version == "" || info.Version == "dev" {
		if bi.Main.Version != "" && bi.Main.Version != "(devel)" {
			info.Version = bi.Main.Version
		}
	}

	for _, setting := range bi.Settings {
		switch setting.Key {
		case "vcs.revision":
			info.Commit = setting.Value
		case "vcs.time":
			info.VcsTime = setting.Value
		case "vcs.modified":
			info.Dirty = setting.Value == "true"
		}
	}

	return info
}
