package core

import (
	"fmt"
	"io/fs"
	"log/slog"
	"path/filepath"
	"strings"
	"sync"
)

func Run(cfg Config) error {
	files := make(chan string, cfg.Workers*2)

	var wg sync.WaitGroup
	replacer, err := NewReplacer(cfg)
	if err != nil {
		return err
	}

	for i := 0; i < cfg.Workers; i++ {
		wg.Add(1)
		go worker(&wg, files, replacer)
	}

	err = filepath.WalkDir(cfg.Root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		name := d.Name()

		if strings.HasPrefix(name, ".") {
			if d.IsDir() {
				return fs.SkipDir
			}

			return nil
		}

		if d.IsDir() {
			return nil
		}

		slog.Debug(fmt.Sprintf("`%s`", path))
		files <- path

		return nil
	})

	close(files)
	wg.Wait()

	return err
}
