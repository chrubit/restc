// SPDX-License-Identifier: GPL-3.0-or-later

// Package render writes the results of inspector as text.
package render

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/chrubit/restc/internal/inspector"
)

const (
	// cellPadding is the number of spaces between columns.
	cellPadding = 3

	// cellLimit is the most characters a cell shows when it is truncated.
	cellLimit = 48

	ellipsis  = "…"
	emptyCell = "-"
)

// Options selects what a text view shows.
type Options struct {
	Wide    bool
	NoTrunc bool
	Docs    bool
}

// List writes the rows under a header.
func List(output io.Writer, list inspector.List, options Options) error {
	header := []string{}
	for _, column := range visible(list.Header, options) {
		header = append(header, column.Header)
	}

	var rows [][]string
	for _, row := range list.Rows {
		var cells []string
		for _, column := range visible(row, options) {
			cells = append(cells, strings.Join(column.Values, ", "))
		}
		rows = append(rows, cells)
	}
	return writeTable(output, "", inspector.Table{Header: header, Rows: rows}, options)
}

// Names writes the name of every row once, one per line.
func Names(output io.Writer, names []string) error {
	written := map[string]bool{}
	for _, name := range names {
		if written[name] {
			continue
		}
		written[name] = true
		if _, err := fmt.Fprintln(output, name); err != nil {
			return err
		}
	}
	return nil
}

func visible(row inspector.Row, options Options) []inspector.Column {
	var columns []inspector.Column
	for _, column := range row.Columns() {
		if options.Wide || !column.Wide {
			columns = append(columns, column)
		}
	}
	return columns
}

// writeTable aligns the header and the rows, each line starting with the indent.
func writeTable(output io.Writer, indent string, table inspector.Table, options Options) error {
	writer := tabwriter.NewWriter(output, 0, 0, cellPadding, ' ', 0)
	fmt.Fprintln(writer, indent+strings.Join(table.Header, "\t"))
	for _, row := range table.Rows {
		cells := make([]string, len(row))
		for position, value := range row {
			whole := options.NoTrunc || (table.WholeLast && position == len(row)-1)
			cells[position] = cell(value, whole)
		}
		fmt.Fprintln(writer, indent+strings.Join(cells, "\t"))
	}
	return writer.Flush()
}

// cell keeps a value on one line, marks an empty one and truncates a long one.
func cell(value string, whole bool) string {
	value = strings.NewReplacer("\t", " ", "\n", " ").Replace(value)
	if value == "" {
		return emptyCell
	}
	characters := []rune(value)
	if whole || len(characters) <= cellLimit {
		return value
	}
	return string(characters[:cellLimit-1]) + ellipsis
}
