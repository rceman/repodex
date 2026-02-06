package mem

import (
	"net/url"
	"path/filepath"
	"strings"
)

func normalizeRemoteURL(raw string) string {
	remote := strings.TrimSpace(raw)
	if remote == "" {
		return ""
	}

	if strings.HasPrefix(remote, "git@") {
		parts := strings.SplitN(strings.TrimPrefix(remote, "git@"), ":", 2)
		if len(parts) == 2 {
			host := strings.ToLower(strings.TrimSpace(parts[0]))
			path := cleanRemotePath(parts[1])
			if host != "" && path != "" {
				return host + "/" + path
			}
		}
	}

	if u, err := url.Parse(remote); err == nil && u.Host != "" {
		host := strings.ToLower(strings.TrimSpace(u.Hostname()))
		path := cleanRemotePath(u.Path)
		if host != "" && path != "" {
			return host + "/" + path
		}
	}

	parts := strings.SplitN(remote, ":", 2)
	if len(parts) == 2 && !strings.Contains(parts[0], "/") {
		host := strings.ToLower(strings.TrimSpace(parts[0]))
		path := cleanRemotePath(parts[1])
		if host != "" && path != "" {
			return host + "/" + path
		}
	}

	return cleanRemotePath(remote)
}

func cleanRemotePath(path string) string {
	p := strings.TrimSpace(strings.Trim(path, "/"))
	p = strings.TrimSuffix(p, ".git")
	p = strings.ReplaceAll(p, "\\", "/")
	p = strings.Trim(p, "/")
	return p
}

func deriveProjectName(canonicalRemote string, worktreePath string) string {
	if canonicalRemote != "" {
		parts := strings.Split(canonicalRemote, "/")
		if len(parts) > 0 {
			last := strings.TrimSpace(parts[len(parts)-1])
			if last != "" {
				return last
			}
		}
	}
	name := filepath.Base(worktreePath)
	name = strings.TrimSpace(name)
	if name == "" || name == "." || name == string(filepath.Separator) {
		return "project"
	}
	return name
}
