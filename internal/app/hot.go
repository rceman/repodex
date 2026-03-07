package app

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/memkit/repodex/internal/store"
)

const (
	hotSQLiteBucket    = "hot"
	hotMetaKey         = "meta"
	hotDataKey         = "data"
	hotSchemaVersion   = 1
	hotDefaultPageSize = 20
	hotHalfLifeSeconds = 3 * 60 * 60
	hotMaxScore        = 8.0
	hotMinScore        = 0.05
	hotPopWeight       = 0.35
	hotMaxRecords      = 512
	hotCooldownSeconds = 30
	hotSearchCooldown  = 60
	hotPruneEveryS     = 300
)

const (
	hotEventRead   = "read"
	hotEventSymbol = "symbol"
	hotEventSearch = "search"
)

type hotMeta struct {
	Version       int   `json:"version"`
	LastPruneUnix int64 `json:"last_prune_unix,omitempty"`
}

type hotRecord struct {
	Score          float64 `json:"score"`
	UpdatedAtUnix  int64   `json:"updated_at_unix"`
	LastSeenUnix   int64   `json:"last_seen_unix"`
	LastReadUnix   int64   `json:"last_read_unix,omitempty"`
	LastSymbolUnix int64   `json:"last_symbol_unix,omitempty"`
	LastSearchUnix int64   `json:"last_search_unix,omitempty"`
}

type hotData struct {
	Version int                  `json:"version"`
	Records map[string]hotRecord `json:"records,omitempty"`
}

type hotEntry struct {
	Path     string
	Rank     float64
	Hot      float64
	Pop      uint64
	LastSeen int64
}

func runHot(root string, sortBy string, page int) error {
	if err := os.MkdirAll(store.Dir(root), 0o755); err != nil {
		return err
	}
	if page < 1 {
		page = 1
	}
	if sortBy == "" {
		sortBy = "rank"
	}
	_, hd, err := loadHot(root)
	if err != nil {
		return err
	}
	_, pd, err := loadPopularity(root)
	if err != nil {
		return err
	}
	now := nowUnix()
	entries := buildHotEntries(hd, pd, now)
	sortHotEntries(entries, sortBy)
	startIdx := (page - 1) * hotDefaultPageSize
	if startIdx > len(entries) {
		startIdx = len(entries)
	}
	endIdx := startIdx + hotDefaultPageSize
	if endIdx > len(entries) {
		endIdx = len(entries)
	}
	pageEntries := entries[startIdx:endIdx]
	show := "0/0"
	if len(entries) > 0 && len(pageEntries) > 0 {
		show = fmt.Sprintf("%d-%d/%d", startIdx+1, endIdx, len(entries))
	} else if len(entries) > 0 {
		show = fmt.Sprintf("0/%d", len(entries))
	}
	if _, err := fmt.Fprintf(os.Stdout, ">hot hits=%d show=%s by=%s cols=rank hot pop last_ago path", len(entries), show, sortBy); err != nil {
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
	for _, e := range pageEntries {
		if _, err := fmt.Fprintf(os.Stdout, "%.3f %.3f %d %s %s\n", e.Rank, e.Hot, e.Pop, formatHotLastSeenAgo(e.LastSeen, now), e.Path); err != nil {
			return err
		}
	}
	return nil
}

func recordHotAccess(root, path, event string) {
	if path == "" {
		return
	}
	if err := os.MkdirAll(store.Dir(root), 0o755); err != nil {
		return
	}
	_, data, err := loadHot(root)
	if err != nil {
		return
	}
	now := nowUnix()
	norm := normalizeHotPath(path)
	rec := data.Records[norm]
	rec.LastSeenUnix = now
	if rec.UpdatedAtUnix > 0 {
		rec.Score = decayHotScore(rec.Score, rec.UpdatedAtUnix, now)
	}
	addWeight := 0.0
	switch event {
	case hotEventRead:
		if now-rec.LastReadUnix >= hotCooldownSeconds {
			addWeight = 1.0
		}
		rec.LastReadUnix = now
	case hotEventSymbol:
		if now-rec.LastSymbolUnix >= hotCooldownSeconds {
			addWeight = 0.6
		}
		rec.LastSymbolUnix = now
	case hotEventSearch:
		recentExplicit := (rec.LastReadUnix > 0 && now-rec.LastReadUnix < hotCooldownSeconds) ||
			(rec.LastSymbolUnix > 0 && now-rec.LastSymbolUnix < hotCooldownSeconds)
		if !recentExplicit && now-rec.LastSearchUnix >= hotSearchCooldown {
			addWeight = 0.15
		}
		rec.LastSearchUnix = now
	default:
		return
	}
	if addWeight > 0 {
		rec.Score += addWeight
		if rec.Score > hotMaxScore {
			rec.Score = hotMaxScore
		}
		rec.UpdatedAtUnix = now
	} else if rec.UpdatedAtUnix == 0 {
		rec.UpdatedAtUnix = now
	}
	if rec.Score < hotMinScore && rec.LastSeenUnix == 0 {
		delete(data.Records, norm)
	} else {
		data.Records[norm] = rec
	}
	pruneHotData(&data, now)
	_ = saveHot(root, hotMeta{Version: hotSchemaVersion}, data)
}

func maintainHotStore(root string) {
	if err := os.MkdirAll(store.Dir(root), 0o755); err != nil {
		return
	}
	meta, data, err := loadHot(root)
	if err != nil {
		return
	}
	now := nowUnix()
	if !shouldRunPrune(meta.LastPruneUnix, now, hotPruneEveryS) {
		return
	}
	before := len(data.Records)
	pruneHotData(&data, now)
	meta.LastPruneUnix = now
	if len(data.Records) == before {
		_ = saveHot(root, meta, data)
		return
	}
	_ = saveHot(root, meta, data)
}

func loadHot(root string) (hotMeta, hotData, error) {
	meta, data, hasTable, err := loadHotFromTables(root)
	if err == nil && hasTable {
		return meta, data, nil
	}
	meta, data, err = loadHotBlob(root)
	if err != nil {
		return hotMeta{}, hotData{}, err
	}
	_ = saveHotToTables(root, meta, data)
	return meta, data, nil
}

func saveHot(root string, meta hotMeta, data hotData) error {
	if err := saveHotToTables(root, meta, data); err != nil {
		return err
	}
	return nil
}

func loadHotBlob(root string) (hotMeta, hotData, error) {
	meta := hotMeta{Version: hotSchemaVersion}
	data := hotData{Version: hotSchemaVersion, Records: map[string]hotRecord{}}
	dbPath := store.SQLitePath(root)
	if raw, ok, err := store.SQLiteGet(dbPath, hotSQLiteBucket, hotMetaKey); err == nil && ok {
		if err := json.Unmarshal(raw, &meta); err != nil {
			meta = hotMeta{Version: hotSchemaVersion}
		}
	}
	if raw, ok, err := store.SQLiteGet(dbPath, hotSQLiteBucket, hotDataKey); err == nil && ok {
		if err := json.Unmarshal(raw, &data); err != nil {
			data = hotData{Version: hotSchemaVersion, Records: map[string]hotRecord{}}
		}
	}
	if data.Records == nil {
		data.Records = map[string]hotRecord{}
	}
	if meta.Version == 0 {
		meta.Version = hotSchemaVersion
	}
	if data.Version == 0 {
		data.Version = hotSchemaVersion
	}
	return meta, data, nil
}

func saveHotToTables(root string, meta hotMeta, data hotData) error {
	db, err := openStateDB(root)
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()
	if meta.Version == 0 {
		meta.Version = hotSchemaVersion
	}
	if data.Version == 0 {
		data.Version = hotSchemaVersion
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec("DELETE FROM hot_meta"); err != nil {
		return err
	}
	if _, err := tx.Exec("DELETE FROM hot_records"); err != nil {
		return err
	}
	metaRows := []struct {
		k string
		v int64
	}{
		{"version", int64(meta.Version)},
		{"last_prune_unix", meta.LastPruneUnix},
	}
	for _, r := range metaRows {
		if _, err := tx.Exec("INSERT INTO hot_meta(k, v_int) VALUES(?, ?)", r.k, r.v); err != nil {
			return err
		}
	}
	for p, rec := range data.Records {
		if p == "" {
			continue
		}
		if _, err := tx.Exec(
			"INSERT INTO hot_records(path, score, updated_at_unix, last_seen_unix, last_read_unix, last_symbol_unix, last_search_unix) VALUES(?, ?, ?, ?, ?, ?, ?)",
			p, rec.Score, rec.UpdatedAtUnix, rec.LastSeenUnix, rec.LastReadUnix, rec.LastSymbolUnix, rec.LastSearchUnix,
		); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func loadHotFromTables(root string) (hotMeta, hotData, bool, error) {
	meta := hotMeta{Version: hotSchemaVersion}
	data := hotData{Version: hotSchemaVersion, Records: map[string]hotRecord{}}
	db, err := openStateDB(root)
	if err != nil {
		return hotMeta{}, hotData{}, false, err
	}
	defer func() { _ = db.Close() }()
	var metaCount, recCount int
	if err := db.QueryRow("SELECT COUNT(1) FROM hot_meta").Scan(&metaCount); err != nil {
		return hotMeta{}, hotData{}, false, err
	}
	if err := db.QueryRow("SELECT COUNT(1) FROM hot_records").Scan(&recCount); err != nil {
		return hotMeta{}, hotData{}, false, err
	}
	if metaCount == 0 && recCount == 0 {
		return meta, data, false, nil
	}
	rows, err := db.Query("SELECT k, v_int FROM hot_meta")
	if err != nil {
		return hotMeta{}, hotData{}, false, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var k string
		var v int64
		if err := rows.Scan(&k, &v); err != nil {
			return hotMeta{}, hotData{}, false, err
		}
		switch k {
		case "version":
			meta.Version = int(v)
		case "last_prune_unix":
			meta.LastPruneUnix = v
		}
	}
	recRows, err := db.Query("SELECT path, score, updated_at_unix, last_seen_unix, last_read_unix, last_symbol_unix, last_search_unix FROM hot_records")
	if err != nil {
		return hotMeta{}, hotData{}, false, err
	}
	defer func() { _ = recRows.Close() }()
	for recRows.Next() {
		var p string
		var rec hotRecord
		if err := recRows.Scan(&p, &rec.Score, &rec.UpdatedAtUnix, &rec.LastSeenUnix, &rec.LastReadUnix, &rec.LastSymbolUnix, &rec.LastSearchUnix); err != nil {
			return hotMeta{}, hotData{}, false, err
		}
		if p != "" {
			data.Records[p] = rec
		}
	}
	if meta.Version == 0 {
		meta.Version = hotSchemaVersion
	}
	data.Version = hotSchemaVersion
	return meta, data, true, nil
}

func buildHotEntries(hd hotData, pd popularityData, now int64) []hotEntry {
	seen := make(map[string]struct{}, len(hd.Records)+len(pd.Scores))
	entries := make([]hotEntry, 0, len(hd.Records)+len(pd.Scores))
	for p := range pd.Scores {
		seen[p] = struct{}{}
	}
	for p := range hd.Records {
		seen[p] = struct{}{}
	}
	for p := range seen {
		rec := hd.Records[p]
		hotScore := decayHotScore(rec.Score, rec.UpdatedAtUnix, now)
		popScore := pd.Scores[p]
		if hotScore < hotMinScore && popScore == 0 {
			continue
		}
		entries = append(entries, hotEntry{
			Path:     p,
			Hot:      round3(hotScore),
			Pop:      popScore,
			Rank:     round3(hotScore + float64(popScore)*hotPopWeight),
			LastSeen: rec.LastSeenUnix,
		})
	}
	return entries
}

func sortHotEntries(entries []hotEntry, sortBy string) {
	sort.Slice(entries, func(i, j int) bool {
		a, b := entries[i], entries[j]
		switch sortBy {
		case "hot":
			if a.Hot != b.Hot {
				return a.Hot > b.Hot
			}
		case "pop":
			if a.Pop != b.Pop {
				return a.Pop > b.Pop
			}
		case "recent":
			if a.LastSeen != b.LastSeen {
				return a.LastSeen > b.LastSeen
			}
		default: // rank
			if a.Rank != b.Rank {
				return a.Rank > b.Rank
			}
		}
		if a.Rank != b.Rank {
			return a.Rank > b.Rank
		}
		if a.Pop != b.Pop {
			return a.Pop > b.Pop
		}
		if a.Hot != b.Hot {
			return a.Hot > b.Hot
		}
		if a.LastSeen != b.LastSeen {
			return a.LastSeen > b.LastSeen
		}
		return a.Path < b.Path
	})
}

func pruneHotData(data *hotData, now int64) {
	if data.Records == nil {
		data.Records = map[string]hotRecord{}
		return
	}
	for p, rec := range data.Records {
		if decayHotScore(rec.Score, rec.UpdatedAtUnix, now) < hotMinScore {
			delete(data.Records, p)
		}
	}
	if len(data.Records) <= hotMaxRecords {
		return
	}
	type kv struct {
		path string
		rank float64
	}
	list := make([]kv, 0, len(data.Records))
	for p, rec := range data.Records {
		list = append(list, kv{path: p, rank: decayHotScore(rec.Score, rec.UpdatedAtUnix, now)})
	}
	sort.Slice(list, func(i, j int) bool { return list[i].rank > list[j].rank })
	keep := make(map[string]struct{}, hotMaxRecords)
	for i := 0; i < hotMaxRecords && i < len(list); i++ {
		keep[list[i].path] = struct{}{}
	}
	for p := range data.Records {
		if _, ok := keep[p]; !ok {
			delete(data.Records, p)
		}
	}
}

func decayHotScore(score float64, updatedAt, now int64) float64 {
	if score <= 0 {
		return 0
	}
	if updatedAt <= 0 || now <= updatedAt {
		return score
	}
	dt := float64(now - updatedAt)
	decay := math.Pow(0.5, dt/float64(hotHalfLifeSeconds))
	return score * decay
}

func normalizeHotPath(path string) string {
	p := filepath.ToSlash(filepath.Clean(path))
	p = strings.TrimPrefix(p, "./")
	if p == "." {
		return ""
	}
	return p
}

func round3(v float64) float64 {
	return math.Round(v*1000) / 1000
}

func formatHotLastSeenAgo(lastSeen, now int64) string {
	if lastSeen <= 0 || now <= 0 || now < lastSeen {
		return "never"
	}
	d := now - lastSeen
	switch {
	case d < 60:
		return fmt.Sprintf("%ds", d)
	case d < 3600:
		return fmt.Sprintf("%dm", d/60)
	case d < 86400:
		return fmt.Sprintf("%dh", d/3600)
	default:
		return fmt.Sprintf("%dd", d/86400)
	}
}

func nowUnix() int64 { return hotNowUnix() }

var hotNowUnix = func() int64 { return time.Now().Unix() }
