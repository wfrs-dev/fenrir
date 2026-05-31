package core

import (
	"fmt"
	"strings"

	"github.com/sergi/go-diff/diffmatchpatch"
	"github.com/wfrs-dev/fenrir/internal/tui"
)

type ChangeBlock struct {
	Parts []diffmatchpatch.Diff
}

func BuildChangeBlocks(diffs []diffmatchpatch.Diff) []ChangeBlock {
	var blocks []ChangeBlock
	var current ChangeBlock
	for _, d := range diffs {
		switch d.Type {
		case diffmatchpatch.DiffEqual:
			if len(current.Parts) > 0 {
				blocks = append(blocks, current)
				current = ChangeBlock{}
			}
		default:
			current.Parts = append(
				current.Parts,
				d,
			)
		}
	}

	if len(current.Parts) > 0 {
		blocks = append(blocks, current)
	}

	return blocks
}

func PrintBlocks(path string, blocks []ChangeBlock) {
	for i, block := range blocks {
		fmt.Printf("\nCambio #%d:\n", i+1)
		for _, part := range block.Parts {
			switch part.Type {
			case diffmatchpatch.DiffDelete:
				for _, line := range strings.SplitAfter(part.Text, "\n") {
					if line == "" {
						continue
					}
					fmt.Print(tui.Colorize("<red>-%s</>", line))
				}
			case diffmatchpatch.DiffInsert:
				for _, line := range strings.SplitAfter(part.Text, "\n") {
					if line == "" {
						continue
					}
					fmt.Print(tui.Colorize("<green>+%s</>", line))
				}
			}
		}
	}
}

func ShowDiff(path string, oldData []byte, newData []byte) {
	dmp := diffmatchpatch.New()
	a, b, lines := dmp.DiffLinesToChars(
		string(oldData),
		string(newData),
	)

	diffs := dmp.DiffMain(a, b, false)
	diffs = dmp.DiffCharsToLines(diffs, lines)

	blocks := BuildChangeBlocks(diffs)

	PrintBlocks(path, blocks)
}
