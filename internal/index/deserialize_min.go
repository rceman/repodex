package index

import (
	"encoding/binary"
	"io"
	"os"
)

// LoadFileEntries reads minimal file data from files.dat.
func LoadFileEntries(path string) ([]FileEntry, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	remaining := info.Size()

	var count uint32
	if err := binary.Read(f, binary.LittleEndian, &count); err != nil {
		return nil, err
	}
	remaining -= 4
	// Defensive bound: each entry costs at least 4 (FileID) + 4 (path length)
	// + 8 (MTime) + 8 (Size) + 8 (Hash64) = 32 bytes. A corrupt count field
	// must produce a decode error, never a giant allocation.
	const minEntryBytes = 32
	if int64(count)*minEntryBytes > remaining {
		return nil, errCorruptFileTable
	}
	entries := make([]FileEntry, 0, count)
	for i := uint32(0); i < count; i++ {
		var fe FileEntry
		if err := binary.Read(f, binary.LittleEndian, &fe.FileID); err != nil {
			return nil, err
		}
		pathStr, err := readString(f)
		if err != nil {
			return nil, err
		}
		fe.Path = pathStr
		if err := binary.Read(f, binary.LittleEndian, &fe.MTime); err != nil {
			return nil, err
		}
		if err := binary.Read(f, binary.LittleEndian, &fe.Size); err != nil {
			return nil, err
		}
		if err := binary.Read(f, binary.LittleEndian, &fe.Hash64); err != nil {
			return nil, err
		}
		entries = append(entries, fe)
	}
	return entries, nil
}

func readString(r io.Reader) (string, error) {
	var length uint32
	if err := binary.Read(r, binary.LittleEndian, &length); err != nil {
		return "", err
	}
	buf := make([]byte, length)
	if _, err := io.ReadFull(r, buf); err != nil {
		return "", err
	}
	return string(buf), nil
}
