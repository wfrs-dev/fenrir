package core

import (
	"io/fs"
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
		go worker(&wg, files, replacer, cfg)
	}

	err = filepath.WalkDir(cfg.Root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			if isExcludedDir(d.Name(), cfg) {
				return fs.SkipDir
			}

			return nil
		}

		if !ShouldProcess(path, d, cfg) {
			return nil
		}

		files <- path

		return nil
	})

	close(files)
	wg.Wait()

	return err
}

func RunDiff(cfg Config) error {
	replacer, err := NewReplacer(cfg)
	if err != nil {
		return err
	}

	err = filepath.WalkDir(cfg.Root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			if isExcludedDir(d.Name(), cfg) {
				return fs.SkipDir
			}

			return nil
		}

		if !ShouldProcess(path, d, cfg) {
			return nil
		}

		err = processFile(path, replacer, cfg)
		if err != nil {
			return err
		}

		return nil
	})

	return err

}

func matchesAny(name string, patterns []string) bool {
	for _, pattern := range patterns {
		ok, err := filepath.Match(pattern, name)
		if err != nil {
			continue
		}
		if ok {
			return true
		}
	}

	return false
}

func isExcludedDir(name string, cfg Config) bool {
	for _, dir := range cfg.ExcludeDirs {
		if dir == name {
			return true
		}
	}

	return false
}

func isHidden(name string) bool {
	return strings.HasPrefix(name, ".")
}

func ShouldProcess(path string, d fs.DirEntry, cfg Config) bool {
	name := d.Name()

	if !cfg.Hidden &&
		isHidden(name) {

		return false
	}

	if matchesAny(name, cfg.Excludes) {
		return false
	}

	if len(cfg.Includes) > 0 {
		return matchesAny(name, cfg.Includes)
	}

	return true
}
