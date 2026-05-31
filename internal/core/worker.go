package core

import (
	"bytes"
	"fmt"
	"os"
	"sync"

	"github.com/wfrs-dev/fenrir/internal/tui"
)

func worker(wg *sync.WaitGroup, files <-chan string, replacer *Replacer, cfg Config) {
	defer wg.Done()

	for file := range files {
		if err := processFile(file, replacer, cfg); err != nil {
			fmt.Fprintf(os.Stderr, "Error procesando archivo `%s`: %s\n", file, err.Error())
		}
	}
}

func processFile(file string, replacer *Replacer, cfg Config) error {
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}

	newContent := replacer.Replace(data)

	if bytes.Equal(data, newContent) {
		return nil
	}

	if cfg.ShowDiff {
		fmt.Print(tui.Colorize("\n<blue><bold>[DIFF] %s</>", file))
		ShowDiff(file, data, newContent)

		return nil
	}

	if cfg.DryRun {
		fmt.Printf("[DRY RUN] Coincidencia encontrada en `%s`\n", file)
		return nil
	}

	tmp := file + ".tmp"
	if err := os.WriteFile(tmp, newContent, 0644); err != nil {
		return err
	}

	if !cfg.Silent {
		fmt.Fprintln(os.Stderr, tui.Colorize("<blue>> `%s`</>", file))
	}

	return os.Rename(tmp, file)
}
