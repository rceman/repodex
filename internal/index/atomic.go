package index

import (
	"os"
	"path/filepath"
)

// writeFileAtomic writes content to a temporary file in the same directory and
// then replaces the target path. An interrupted write can leave a stray temp
// file but never a truncated target artifact. On Windows os.Rename cannot
// replace an existing file, so the target is removed first; the replacement
// window is small and the next sync validation rebuilds on any inconsistency.
func writeFileAtomic(path string, write func(f *os.File) error) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if err := write(tmp); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return err
	}
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		os.Remove(tmpName)
		return err
	}
	return nil
}
