// Package store persists Repodex runtime state and index artifacts.
package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

// CacheMeta captures persisted cache metadata.
type CacheMeta struct {
	CacheVersion  string
	SchemaVersion int
	ConfigHash    uint64
	Profiles      []string
}

// Meta captures persisted index metadata.
type Meta struct {
	IndexVersion   int        `json:"IndexVersion"`
	IndexedAtUnix  int64      `json:"IndexedAtUnix"`
	FileCount      int        `json:"FileCount"`
	ChunkCount     int        `json:"ChunkCount"`
	TermCount      int        `json:"TermCount"`
	ConfigHash     uint64     `json:"ConfigHash"`
	SchemaVersion  int        `json:"SchemaVersion"`
	RepoHead       string     `json:"RepoHead"`
	RepodexVersion string     `json:"RepodexVersion"`
	Cache          *CacheMeta `json:"Cache,omitempty"`
}

// SchemaVersion tracks the on-disk metadata schema version.
const SchemaVersion = 3

// RepodexVersion records the build/version string written into metadata.
var RepodexVersion = "dev"

const (
	sqliteMetaBucket = "meta"
	sqliteMetaKey    = "index_meta_v1"
)

// NewMeta builds a Meta with the supplied counts and current timestamp.
func NewMeta(indexVersion int, fileCount, chunkCount, termCount int, configHash uint64, repoHead string) Meta {
	return Meta{
		IndexVersion:   indexVersion,
		IndexedAtUnix:  time.Now().Unix(),
		FileCount:      fileCount,
		ChunkCount:     chunkCount,
		TermCount:      termCount,
		ConfigHash:     configHash,
		SchemaVersion:  SchemaVersion,
		RepoHead:       repoHead,
		RepodexVersion: RepodexVersion,
	}
}

// SaveMeta writes the metadata to disk.
func SaveMeta(path string, meta Meta) error {
	data, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return err
	}
	dbErr := SQLitePut(sqlitePathFromMetaPath(path), sqliteMetaBucket, sqliteMetaKey, data)
	fileErr := writeFileAtomic(path, data, 0o644)
	if fileErr != nil {
		return fileErr
	}
	_ = dbErr
	return nil
}

// LoadMeta reads metadata from disk.
func LoadMeta(path string) (Meta, error) {
	var meta Meta
	if data, ok, err := SQLiteGet(sqlitePathFromMetaPath(path), sqliteMetaBucket, sqliteMetaKey); err == nil && ok {
		if unmarshalErr := json.Unmarshal(data, &meta); unmarshalErr == nil {
			return meta, nil
		}
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return meta, err
	}
	if err := json.Unmarshal(data, &meta); err != nil {
		_ = os.Remove(path)
		return meta, os.ErrNotExist
	}
	_ = SQLitePut(sqlitePathFromMetaPath(path), sqliteMetaBucket, sqliteMetaKey, data)
	return meta, nil
}

func sqlitePathFromMetaPath(path string) string {
	metaDir := filepath.Dir(path)
	return filepath.Join(metaDir, "state.db")
}

func writeFileAtomic(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmpFile, err := os.CreateTemp(dir, filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	tmp := tmpFile.Name()
	if _, err := tmpFile.Write(data); err != nil {
		_ = tmpFile.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err := tmpFile.Close(); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if err := os.Chmod(tmp, perm); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		if _, statErr := os.Stat(path); statErr == nil {
			if removeErr := os.Remove(path); removeErr == nil {
				retryErr := os.Rename(tmp, path)
				if retryErr == nil {
					return nil
				}
				_ = os.Remove(tmp)
				return retryErr
			}
		}
		_ = os.Remove(tmp)
		return err
	}
	return nil
}
