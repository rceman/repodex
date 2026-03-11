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

// ConfigPath returns the repository config file path.
func ConfigPath(root string) string {
	return filepath.Join(root, ".repodex.json")
}

// IgnorePath returns the repository ignore file path.
func IgnorePath(root string) string {
	return filepath.Join(root, ".repodex.ignore")
}

// MetaPath returns the metadata file path.
func MetaPath(root string) string {
	return filepath.Join(Dir(root), "meta.json")
}

// SQLitePath returns the SQLite state database path.
func SQLitePath(root string) string {
	return filepath.Join(Dir(root), "state.db")
}

// FilesPath returns the files table path.
func FilesPath(root string) string {
	return filepath.Join(Dir(root), "files.dat")
}

// MapSnapshotPath returns the default map snapshot path.
func MapSnapshotPath(root string) string {
	return filepath.Join(Dir(root), "map.snapshot")
}

// MapSnapshotPathFor returns the scoped map snapshot path.
func MapSnapshotPathFor(root string, scope string) string {
	sum := sha256.Sum256([]byte(scope))
	return filepath.Join(Dir(root), "map_snapshot_"+hex.EncodeToString(sum[:])[:16]+".snapshot")
}

// ChunksPath returns the chunk index path.
func ChunksPath(root string) string {
	return filepath.Join(Dir(root), "chunks.dat")
}

// TermsPath returns the term table path.
func TermsPath(root string) string {
	return filepath.Join(Dir(root), "terms.dat")
}

// PostingsPath returns the postings table path.
func PostingsPath(root string) string {
	return filepath.Join(Dir(root), "postings.dat")
}
