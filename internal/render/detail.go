// SPDX-License-Identifier: GPL-3.0-or-later

package render

import (
	"fmt"
	"io"
	"strings"

	"github.com/chrubit/restc/internal/inspector"
)

const detailIndent = "  "

// Detail writes the sections of one item, separated by blank lines.
func Detail(output io.Writer, detail inspector.Detail, options Options) error {
	for position, block := range detail.Blocks(options.Docs) {
		if position > 0 {
			fmt.Fprintln(output)
		}
		if err := writeBlock(output, block, options); err != nil {
			return err
		}
	}
	return nil
}

func writeBlock(output io.Writer, block inspector.Block, options Options) error {
	indent := ""
	if block.Title != "" {
		if _, err := fmt.Fprintln(output, block.Title); err != nil {
			return err
		}
		indent = detailIndent
	}
	if err := writeLabels(output, indent, block.Labels); err != nil {
		return err
	}
	if block.Table == nil {
		return nil
	}
	if len(block.Table.Rows) == 0 {
		_, err := fmt.Fprintln(output, indent+emptyCell)
		return err
	}
	return writeTable(output, indent, *block.Table, options)
}

// writeLabels aligns the values after the longest name. Further lines of a value line up
// with its first one.
func writeLabels(output io.Writer, indent string, labels []inspector.Label) error {
	width := 0
	for _, label := range labels {
		width = max(width, len(label.Name))
	}
	for _, label := range labels {
		value := label.Value
		if value == "" {
			value = emptyCell
		}
		continuation := "\n" + indent + strings.Repeat(" ", width+len(":")+cellPadding)
		value = strings.ReplaceAll(value, "\n", continuation)
		line := fmt.Sprintf("%s%-*s%s%s", indent, width+len(":"), label.Name+":", strings.Repeat(" ", cellPadding), value)
		if _, err := fmt.Fprintln(output, strings.TrimRight(line, " ")); err != nil {
			return err
		}
	}
	return nil
}
