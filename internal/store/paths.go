package store

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
)

const dirName = ".repodex"

// Dir returns the base directory for Repodex data.
func Dir(root string) string {
	return filepath.Join(root, dirName)
}

func ConfigPath(root string) string {
	return filepath.Join(root, ".repodex.json")
}

func IgnorePath(root string) string {
	return filepath.Join(root, ".repodex.ignore")
}

func MetaPath(root string) string {
	return filepath.Join(Dir(root), "meta.json")
}

func SQLitePath(root string) string {
	return filepath.Join(Dir(root), "state.db")
}

func FilesPath(root string) string {
	return filepath.Join(Dir(root), "files.dat")
}

func MapSnapshotPath(root string) string {
	return filepath.Join(Dir(root), "map.snapshot")
}

func MapSnapshotPathFor(root string, scope string) string {
	sum := sha256.Sum256([]byte(scope))
	return filepath.Join(Dir(root), "map_snapshot_"+hex.EncodeToString(sum[:])[:16]+".snapshot")
}

func ChunksPath(root string) string {
	return filepath.Join(Dir(root), "chunks.dat")
}

func TermsPath(root string) string {
	return filepath.Join(Dir(root), "terms.dat")
}

func PostingsPath(root string) string {
	return filepath.Join(Dir(root), "postings.dat")
}
