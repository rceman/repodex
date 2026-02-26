package app

import (
	"strings"
	"testing"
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
