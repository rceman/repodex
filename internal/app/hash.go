package app

import (
	"fmt"
	"os"

	"github.com/memkit/repodex/internal/fetch"
	"github.com/memkit/repodex/internal/hash"
)

func runHash(root string, path string) error {
	fullPath, err := fetch.ResolvePath(root, path)
	if err != nil {
		return err
	}
	file, err := os.Open(fullPath)
	if err != nil {
		return err
	}
	defer func() {
		_ = file.Close()
	}()
	sum, err := hash.Sum64Reader(file)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(os.Stdout, "%016x\n", sum)
	return err
}
