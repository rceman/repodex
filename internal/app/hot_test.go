package app

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/memkit/repodex/internal/store"
)

func TestRecordHotAccessCooldown(t *testing.T) {
	root := t.TempDir()
	oldNow := hotNowUnix
	defer func() { hotNowUnix = oldNow }()
	now := int64(1000)
	hotNowUnix = func() int64 { return now }

	recordHotAccess(root, "a.go", hotEventRead)
	_, data1, err := loadHot(root)
	if err != nil {
		t.Fatalf("loadHot: %v", err)
	}
	first := data1.Records["a.go"]
	if first.Score <= 0 {
		t.Fatalf("expected positive score, got %#v", first)
	}

	now += 10 // inside cooldown
	recordHotAccess(root, "a.go", hotEventRead)
	_, data2, err := loadHot(root)
	if err != nil {
		t.Fatalf("loadHot: %v", err)
	}
	second := data2.Records["a.go"]
	if second.Score >= first.Score {
		t.Fatalf("expected no added score during cooldown (decay only): first=%f second=%f", first.Score, second.Score)
	}

	now += 31 // outside cooldown
	recordHotAccess(root, "a.go", hotEventRead)
	_, data3, err := loadHot(root)
	if err != nil {
		t.Fatalf("loadHot: %v", err)
	}
	third := data3.Records["a.go"]
	if third.Score <= second.Score {
		t.Fatalf("expected score bump after cooldown: second=%f third=%f", second.Score, third.Score)
	}
}

func TestRecordHotAccessSearchLowWeightAndCooldown(t *testing.T) {
	root := t.TempDir()
	oldNow := hotNowUnix
	defer func() { hotNowUnix = oldNow }()
	now := int64(2000)
	hotNowUnix = func() int64 { return now }

	recordHotAccess(root, "a.go", hotEventSearch)
	_, data1, err := loadHot(root)
	if err != nil {
		t.Fatalf("loadHot: %v", err)
	}
	first := data1.Records["a.go"]
	if first.Score <= 0.14 || first.Score >= 0.16 {
		t.Fatalf("expected low search bump (~0.15), got %#v", first)
	}

	now += 10 // inside search cooldown
	recordHotAccess(root, "a.go", hotEventSearch)
	_, data2, err := loadHot(root)
	if err != nil {
		t.Fatalf("loadHot: %v", err)
	}
	second := data2.Records["a.go"]
	if second.Score >= first.Score {
		t.Fatalf("expected no added score during search cooldown (decay only): first=%f second=%f", first.Score, second.Score)
	}

	now += hotSearchCooldown + 1
	recordHotAccess(root, "a.go", hotEventSearch)
	_, data3, err := loadHot(root)
	if err != nil {
		t.Fatalf("loadHot: %v", err)
	}
	third := data3.Records["a.go"]
	if third.Score <= second.Score {
		t.Fatalf("expected search score bump after cooldown: second=%f third=%f", second.Score, third.Score)
	}
}

func TestRecordHotAccessSearchSuppressedAfterExplicitRead(t *testing.T) {
	root := t.TempDir()
	oldNow := hotNowUnix
	defer func() { hotNowUnix = oldNow }()
	now := int64(3000)
	hotNowUnix = func() int64 { return now }

	recordHotAccess(root, "a.go", hotEventRead)
	_, data1, err := loadHot(root)
	if err != nil {
		t.Fatalf("loadHot: %v", err)
	}
	afterRead := data1.Records["a.go"].Score

	now += 1
	recordHotAccess(root, "a.go", hotEventSearch)
	_, data2, err := loadHot(root)
	if err != nil {
		t.Fatalf("loadHot: %v", err)
	}
	afterSearch := data2.Records["a.go"].Score
	if afterSearch >= afterRead {
		t.Fatalf("expected search bump suppressed after explicit read (decay only): read=%f search=%f", afterRead, afterSearch)
	}

	now += hotSearchCooldown + 1
	recordHotAccess(root, "a.go", hotEventSearch)
	_, data3, err := loadHot(root)
	if err != nil {
		t.Fatalf("loadHot: %v", err)
	}
	if data3.Records["a.go"].Score <= afterSearch {
		t.Fatalf("expected search bump after explicit-read cooldown elapsed: before=%f after=%f", afterSearch, data3.Records["a.go"].Score)
	}
}

func TestRunHotOutputUsesPopularityAndPaging(t *testing.T) {
	root := t.TempDir()
	oldNow := hotNowUnix
	defer func() { hotNowUnix = oldNow }()
	hotNowUnix = func() int64 { return 5000 }

	if err := savePopularity(root, popularityMeta{Version: popularitySchema, LastProcessedCommit: "abcdef", LastSyncUnix: 1}, popularityData{
		Version: popularitySchema,
		Scores: map[string]uint64{
			"z.go": 5,
			"a.go": 9,
		},
	}); err != nil {
		t.Fatalf("savePopularity: %v", err)
	}
	recordHotAccess(root, "z.go", hotEventRead)
	recordHotAccess(root, "hot_only.go", hotEventSymbol)

	out, err := captureStdout(t, func() error { return runHot(root, "rank", 1) })
	if err != nil {
		t.Fatalf("runHot: %v", err)
	}
	if !strings.Contains(out, ">hot hits=") {
		t.Fatalf("unexpected header:\n%s", out)
	}
	if !strings.Contains(out, "cols=rank hot pop last_ago path") {
		t.Fatalf("expected hot header columns:\n%s", out)
	}
	if !strings.Contains(out, "1.000") || !strings.Contains(out, "0.600") {
		t.Fatalf("unexpected rows:\n%s", out)
	}
	if !strings.Contains(out, "a.go") || !strings.Contains(out, "z.go") || !strings.Contains(out, "hot_only.go") {
		t.Fatalf("expected combined entries from popularity + hot:\n%s", out)
	}
}

func TestMaintainHotStorePrunesExpiredEntries(t *testing.T) {
	root := t.TempDir()
	oldNow := hotNowUnix
	defer func() { hotNowUnix = oldNow }()
	hotNowUnix = func() int64 { return 1000 }

	recordHotAccess(root, "fresh.go", hotEventRead)
	_, data, err := loadHot(root)
	if err != nil {
		t.Fatalf("loadHot: %v", err)
	}
	stale := data.Records["fresh.go"]
	stale.Score = 1.0
	stale.UpdatedAtUnix = 1
	data.Records["stale.go"] = stale
	if err := saveHot(root, hotMeta{Version: hotSchemaVersion}, data); err != nil {
		t.Fatalf("saveHot: %v", err)
	}

	hotNowUnix = func() int64 { return 1 + hotHalfLifeSeconds*20 }
	maintainHotStore(root)

	_, pruned, err := loadHot(root)
	if err != nil {
		t.Fatalf("loadHot after prune: %v", err)
	}
	if _, ok := pruned.Records["stale.go"]; ok {
		t.Fatalf("expected stale.go to be pruned, got %#v", pruned.Records)
	}
}

func TestMaintainHotStoreTimeGatedPrune(t *testing.T) {
	root := t.TempDir()
	oldNow := hotNowUnix
	defer func() { hotNowUnix = oldNow }()
	now := int64(1000)
	hotNowUnix = func() int64 { return now }

	recordHotAccess(root, "seed.go", hotEventRead)
	meta, data, err := loadHot(root)
	if err != nil {
		t.Fatalf("loadHot: %v", err)
	}
	data.Records["stale.go"] = hotRecord{Score: 1, UpdatedAtUnix: 1, LastSeenUnix: 1}
	if err := saveHot(root, meta, data); err != nil {
		t.Fatalf("saveHot: %v", err)
	}

	now = 1 + hotHalfLifeSeconds*20
	hotNowUnix = func() int64 { return now }
	meta, data, err = loadHot(root)
	if err != nil {
		t.Fatalf("reload hot: %v", err)
	}
	meta.LastPruneUnix = now
	if err := saveHot(root, meta, data); err != nil {
		t.Fatalf("saveHot gated meta: %v", err)
	}
	maintainHotStore(root)
	_, still, err := loadHot(root)
	if err != nil {
		t.Fatalf("loadHot after gated skip: %v", err)
	}
	if _, ok := still.Records["stale.go"]; !ok {
		t.Fatalf("expected stale.go to remain when prune is time-gated")
	}

	now += hotPruneEveryS + 1
	maintainHotStore(root)
	_, pruned, err := loadHot(root)
	if err != nil {
		t.Fatalf("loadHot after gated prune: %v", err)
	}
	if _, ok := pruned.Records["stale.go"]; ok {
		t.Fatalf("expected stale.go to be pruned after prune interval")
	}
}

func TestLoadHotMigratesFromBlobKV(t *testing.T) {
	root := t.TempDir()
	meta := hotMeta{Version: hotSchemaVersion, LastPruneUnix: 5}
	data := hotData{
		Version: hotSchemaVersion,
		Records: map[string]hotRecord{
			"a.go": {Score: 1.25, UpdatedAtUnix: 10, LastSeenUnix: 11, LastReadUnix: 10},
		},
	}
	metaRaw, _ := json.Marshal(meta)
	dataRaw, _ := json.Marshal(data)
	dbPath := store.SQLitePath(root)
	if err := store.SQLitePut(dbPath, hotSQLiteBucket, hotMetaKey, metaRaw); err != nil {
		t.Fatalf("seed hot meta blob: %v", err)
	}
	if err := store.SQLitePut(dbPath, hotSQLiteBucket, hotDataKey, dataRaw); err != nil {
		t.Fatalf("seed hot data blob: %v", err)
	}

	gotMeta, gotData, err := loadHot(root)
	if err != nil {
		t.Fatalf("loadHot: %v", err)
	}
	if gotMeta.LastPruneUnix != 5 || gotData.Records["a.go"].Score != 1.25 {
		t.Fatalf("unexpected migrated hot data: meta=%#v data=%#v", gotMeta, gotData)
	}
	gotMeta2, gotData2, err := loadHot(root)
	if err != nil {
		t.Fatalf("loadHot second: %v", err)
	}
	if gotMeta2.LastPruneUnix != 5 || gotData2.Records["a.go"].LastSeenUnix != 11 {
		t.Fatalf("unexpected table-backed hot data: meta=%#v data=%#v", gotMeta2, gotData2)
	}
}

func TestLoadHotIgnoresCorruptBlobFallback(t *testing.T) {
	root := t.TempDir()
	dbPath := store.SQLitePath(root)
	if err := store.SQLitePut(dbPath, hotSQLiteBucket, hotMetaKey, []byte("{")); err != nil {
		t.Fatalf("seed corrupt hot meta blob: %v", err)
	}
	if err := store.SQLitePut(dbPath, hotSQLiteBucket, hotDataKey, []byte("{")); err != nil {
		t.Fatalf("seed corrupt hot data blob: %v", err)
	}

	meta, data, err := loadHot(root)
	if err != nil {
		t.Fatalf("loadHot with corrupt blob: %v", err)
	}
	if meta.Version != hotSchemaVersion {
		t.Fatalf("expected default hot meta version, got %#v", meta)
	}
	if len(data.Records) != 0 {
		t.Fatalf("expected empty records from corrupt blob fallback, got %#v", data.Records)
	}
}
