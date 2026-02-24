package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/memkit/repodex/internal/store"
)

const (
	popularitySQLiteBucket = "popularity"
	popularityMetaKey      = "meta"
	popularityDataKey      = "scores"
	popularitySchema       = 1
	popularityDefaultTopN  = 20
)

type popularityMeta struct {
	Version             int    `json:"version"`
	LastProcessedCommit string `json:"last_processed_commit,omitempty"`
	LastSyncUnix        int64  `json:"last_sync_unix,omitempty"`
}

type popularityData struct {
	Version int               `json:"version"`
	Scores  map[string]uint64 `json:"scores,omitempty"`
}

type popularityEntry struct {
	Path  string
	Score uint64
}

type popularitySyncResult struct {
	Mode        string
	Head        string
	LastCommit  string
	FilesCount  int
	CommitCount int
}

func runPopularity(root string, subcommand string, page int) error {
	if err := os.MkdirAll(store.Dir(root), 0o755); err != nil {
		return err
	}
	if page < 1 {
		page = 1
	}
	switch subcommand {
	case "sync":
		res, err := runPopularitySync(root)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(os.Stdout, ">popularity sync=%s commits=%d files=%d head=%s\n", res.Mode, res.CommitCount, res.FilesCount, shortSHA(res.Head))
		return err
	case "":
		meta, data, err := loadPopularity(root)
		if err != nil {
			return err
		}
		entries := popularityEntries(data)
		startIdx := (page - 1) * popularityDefaultTopN
		if startIdx > len(entries) {
			startIdx = len(entries)
		}
		endIdx := startIdx + popularityDefaultTopN
		if endIdx > len(entries) {
			endIdx = len(entries)
		}
		pageEntries := entries[startIdx:endIdx]
		syncState := "ready"
		if meta.LastProcessedCommit == "" {
			syncState = "empty"
		}
		show := "0/0"
		if len(entries) > 0 && len(pageEntries) > 0 {
			show = fmt.Sprintf("%d-%d/%d", startIdx+1, endIdx, len(entries))
		} else if len(entries) > 0 {
			show = fmt.Sprintf("0/%d", len(entries))
		}
		if _, err := fmt.Fprintf(os.Stdout, ">popularity hits=%d show=%s state=%s head=%s synced=%d", len(entries), show, syncState, shortSHA(meta.LastProcessedCommit), meta.LastSyncUnix); err != nil {
			return err
		}
		if endIdx < len(entries) {
			if _, err := fmt.Fprintf(os.Stdout, " next=page:%d", page+1); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprintln(os.Stdout); err != nil {
			return err
		}
		for _, entry := range pageEntries {
			if _, err := fmt.Fprintf(os.Stdout, "%d %s\n", entry.Score, entry.Path); err != nil {
				return err
			}
		}
		return nil
	default:
		return fmt.Errorf("unknown popularity subcommand %s", subcommand)
	}
}

func runPopularitySync(root string) (popularitySyncResult, error) {
	head, err := gitOutputTrim(root, "rev-parse", "HEAD")
	if err != nil {
		return popularitySyncResult{}, err
	}
	meta, data, err := loadPopularity(root)
	if err != nil {
		return popularitySyncResult{}, err
	}
	if meta.LastProcessedCommit != "" && meta.LastProcessedCommit == head {
		return popularitySyncResult{
			Mode:       "noop",
			Head:       head,
			LastCommit: meta.LastProcessedCommit,
			FilesCount: len(data.Scores),
		}, nil
	}

	mode := "full"
	var (
		commitCount int
		touches     map[string]uint64
	)
	if meta.LastProcessedCommit != "" {
		ancestor, ancErr := gitIsAncestor(root, meta.LastProcessedCommit, head)
		if ancErr != nil {
			return popularitySyncResult{}, ancErr
		}
		if ancestor {
			mode = "incremental"
			touches, commitCount, err = scanGitHistoryTouches(root, meta.LastProcessedCommit+".."+head)
			if err != nil {
				return popularitySyncResult{}, err
			}
			if data.Scores == nil {
				data.Scores = make(map[string]uint64)
			}
			for p, n := range touches {
				data.Scores[p] += n
			}
		}
	}
	if mode == "full" {
		touches, commitCount, err = scanGitHistoryTouches(root, "")
		if err != nil {
			return popularitySyncResult{}, err
		}
		data = popularityData{Version: popularitySchema, Scores: touches}
	}

	pruneMissingFiles(root, data.Scores)
	meta.Version = popularitySchema
	meta.LastProcessedCommit = head
	meta.LastSyncUnix = time.Now().Unix()
	data.Version = popularitySchema
	if err := savePopularity(root, meta, data); err != nil {
		return popularitySyncResult{}, err
	}
	return popularitySyncResult{
		Mode:        mode,
		Head:        head,
		LastCommit:  meta.LastProcessedCommit,
		FilesCount:  len(data.Scores),
		CommitCount: commitCount,
	}, nil
}

func loadPopularity(root string) (popularityMeta, popularityData, error) {
	meta := popularityMeta{Version: popularitySchema}
	data := popularityData{Version: popularitySchema, Scores: map[string]uint64{}}
	dbPath := store.SQLitePath(root)
	if raw, ok, err := store.SQLiteGet(dbPath, popularitySQLiteBucket, popularityMetaKey); err == nil && ok {
		if err := json.Unmarshal(raw, &meta); err != nil {
			return popularityMeta{}, popularityData{}, err
		}
	}
	if raw, ok, err := store.SQLiteGet(dbPath, popularitySQLiteBucket, popularityDataKey); err == nil && ok {
		if err := json.Unmarshal(raw, &data); err != nil {
			return popularityMeta{}, popularityData{}, err
		}
	}
	if data.Scores == nil {
		data.Scores = make(map[string]uint64)
	}
	if meta.Version == 0 {
		meta.Version = popularitySchema
	}
	if data.Version == 0 {
		data.Version = popularitySchema
	}
	return meta, data, nil
}

func savePopularity(root string, meta popularityMeta, data popularityData) error {
	metaRaw, err := json.Marshal(meta)
	if err != nil {
		return err
	}
	dataRaw, err := json.Marshal(data)
	if err != nil {
		return err
	}
	if err := store.SQLitePut(store.SQLitePath(root), popularitySQLiteBucket, popularityMetaKey, metaRaw); err != nil {
		return err
	}
	return store.SQLitePut(store.SQLitePath(root), popularitySQLiteBucket, popularityDataKey, dataRaw)
}

func popularityEntries(data popularityData) []popularityEntry {
	entries := make([]popularityEntry, 0, len(data.Scores))
	for path, score := range data.Scores {
		if path == "" || score == 0 {
			continue
		}
		entries = append(entries, popularityEntry{Path: path, Score: score})
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].Score != entries[j].Score {
			return entries[i].Score > entries[j].Score
		}
		return entries[i].Path < entries[j].Path
	})
	return entries
}

func pruneMissingFiles(root string, scores map[string]uint64) {
	for p := range scores {
		if strings.HasPrefix(p, ".repodex/") {
			delete(scores, p)
			continue
		}
		full := filepath.Join(root, filepath.FromSlash(p))
		info, err := os.Stat(full)
		if err != nil || info.IsDir() {
			delete(scores, p)
		}
	}
}

func scanGitHistoryTouches(root string, revRange string) (map[string]uint64, int, error) {
	args := []string{"log", "--name-only", "--pretty=format:__COMMIT__:%H"}
	if revRange != "" {
		args = append(args, revRange)
	}
	out, err := gitCombinedOutput(root, args...)
	if err != nil {
		return nil, 0, err
	}
	lines := strings.Split(strings.ReplaceAll(string(out), "\r\n", "\n"), "\n")
	scores := make(map[string]uint64)
	seenInCommit := make(map[string]struct{})
	commitCount := 0
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "__COMMIT__:") {
			commitCount++
			clear(seenInCommit)
			continue
		}
		if strings.HasPrefix(line, ".repodex/") {
			continue
		}
		if _, ok := seenInCommit[line]; ok {
			continue
		}
		seenInCommit[line] = struct{}{}
		scores[line]++
	}
	return scores, commitCount, nil
}

func gitIsAncestor(root, older, newer string) (bool, error) {
	cmd := exec.Command("git", "-C", root, "merge-base", "--is-ancestor", older, newer)
	err := cmd.Run()
	if err == nil {
		return true, nil
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		if exitErr.ExitCode() == 1 {
			return false, nil
		}
	}
	return false, fmt.Errorf("git merge-base --is-ancestor failed: %w", err)
}

func gitOutputTrim(root string, args ...string) (string, error) {
	out, err := gitCombinedOutput(root, args...)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func gitCombinedOutput(root string, args ...string) ([]byte, error) {
	cmd := exec.Command("git", append([]string{"-C", root}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("git %s failed: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return out, nil
}

func shortSHA(sha string) string {
	if len(sha) > 12 {
		return sha[:12]
	}
	return sha
}
