package core

import (
	"fmt"
	"strings"

	"github.com/sergi/go-diff/diffmatchpatch"
)

func ShowDiff(path string, oldData []byte, newData []byte) {
	dmp := diffmatchpatch.New()
	a, b, lines := dmp.DiffLinesToChars(
		string(oldData),
		string(newData),
	)

	diffs := dmp.DiffMain(a, b, false)
	diffs = dmp.DiffCharsToLines(diffs, lines)

	fmt.Printf("\n--- %s\n+++ %s\n\n", path, path)

	for _, d := range diffs {
		switch d.Type {
		case diffmatchpatch.DiffDelete:
			for _, line := range strings.SplitAfter(d.Text, "\n") {
				if line != "" {
					fmt.Printf("-%s", line)
				}
			}
		case diffmatchpatch.DiffInsert:
			for _, line := range strings.SplitAfter(d.Text, "\n") {
				if line != "" {
					fmt.Printf("+%s", line)
				}
			}
		case diffmatchpatch.DiffEqual:
			// No mostramos contexto.
		}
	}
}
