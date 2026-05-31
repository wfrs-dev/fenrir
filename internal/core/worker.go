package core

import (
	"bytes"
	"fmt"
	"log/slog"
	"os"
	"sync"
)

func worker(wg *sync.WaitGroup, files <-chan string, replacer *Replacer) {
	defer wg.Done()

	for file := range files {
		if err := processFile(file, replacer); err != nil {
			fmt.Fprintf(os.Stderr, "Error procesando archivo `%s`: %s\n", file, err.Error())
		}
	}
}

func processFile(file string, replacer *Replacer) error {
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}

	newContent := replacer.Replace(data)

	if bytes.Equal(data, newContent) {
		return nil
	}

	slog.Debug(fmt.Sprintf("  Archivo `%s` modificado", file))

	tmp := file + ".tmp"

	if err := os.WriteFile(tmp, newContent, 0644); err != nil {
		return err
	}

	return os.Rename(tmp, file)
}
