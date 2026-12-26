// SPDX-License-Identifier: GPL-3.0-or-later

package inspector

// Column is one cell of a row in a text list. Several values are shown together.
type Column struct {
	Header string
	Values []string

	// Wide columns are only shown when asked for.
	Wide bool
}

// Row is one entry of a list. Its JSON form has the keys of its columns, in order.
type Row interface {
	// ID names the entry.
	ID() string
	Columns() []Column
}

// List is the result of listing a subject.
type List struct {
	// Header is an empty row, so that an empty result still has its columns.
	Header Row
	Rows   []Row
}

// newList converts typed rows.
func newList[T Row](rows []T) List {
	var header T
	list := List{Header: header, Rows: []Row{}}
	for _, row := range rows {
		list.Rows = append(list.Rows, row)
	}
	return list
}

// Detail is everything about one item. Its JSON form is its exported fields.
type Detail interface {
	ID() string

	// Blocks is the text view, with doc comments when docs is set.
	Blocks(docs bool) []Block
}

// Block is one section of a text detail view.
type Block struct {
	// Title heads the section and indents what follows. The first block has none.
	Title  string
	Labels []Label
	Table  *Table
}

// Label is a name and its value.
type Label struct {
	Name  string
	Value string
}

// Table is a table inside a detail view.
type Table struct {
	Header []string
	Rows   [][]string

	// WholeLast keeps the last column from being truncated, for prose.
	WholeLast bool
}

// column is a column that is always shown.
func column(header string, values ...string) Column {
	return Column{Header: header, Values: values}
}

// wideColumn is a column that is only shown when asked for.
func wideColumn(header string, values ...string) Column {
	return Column{Header: header, Values: values, Wide: true}
}
