// SPDX-License-Identifier: GPL-3.0-or-later

package inspector

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/chrubit/restc/model"
)

// The kinds of a type reference.
const (
	messageKind = "message"
	unionKind   = "union"
	enumKind    = "enum"
	listKind    = "list"
	mapKind     = "map"
)

// The words of yes and no cells.
const (
	yes = "yes"
	no  = "no"
)

// typeText writes a type as it is written in a schema.
func typeText(reference model.TypeRef) string {
	switch reference.Kind {
	case listKind:
		return typeText(*reference.Elem) + "[]"
	case mapKind:
		return "map<" + reference.Key + ", " + typeText(*reference.Elem) + ">"
	default:
		return reference.Name
	}
}

// leafType is the type inside any lists and maps.
func leafType(reference model.TypeRef) model.TypeRef {
	for reference.Elem != nil {
		reference = *reference.Elem
	}
	return reference
}

// valueText writes a literal of the model. Text stands for itself, and a list is bracketed.
func valueText(value any) string {
	switch typed := value.(type) {
	case nil:
		return ""
	case string:
		return typed
	default:
		written, err := json.Marshal(typed)
		if err != nil {
			return fmt.Sprint(typed)
		}
		return string(written)
	}
}

// configTexts writes each parameter as name=value.
func configTexts(params []model.ParamValue) []string {
	texts := make([]string, len(params))
	for position, param := range params {
		texts[position] = param.Name + "=" + valueText(param.Value)
	}
	return texts
}

// yesNo writes a flag.
func yesNo(set bool) string {
	if set {
		return yes
	}
	return no
}

// count writes a number.
func count(number int) string { return strconv.Itoa(number) }

// joined writes several values in one cell of a detail view.
func joined(values []string) string { return strings.Join(values, ", ") }

// nonNil keeps empty lists from being written as null.
func nonNil[T any](values []T) []T {
	if values == nil {
		return []T{}
	}
	return values
}

// sortedSet returns the values sorted and without repeats.
func sortedSet(values []string) []string {
	sorted := slices.Sorted(slices.Values(values))
	return nonNil(slices.Compact(sorted))
}

// docLabels adds the doc comment when it is asked for and there is one.
func docLabels(labels []Label, docs bool, doc string) []Label {
	if !docs || doc == "" {
		return labels
	}
	return append(labels, Label{"Doc", doc})
}

// withDocColumn adds a column of doc comments to a table when they are asked for.
func withDocColumn(table Table, docs bool, rowDocs []string) *Table {
	if !docs {
		return &table
	}
	table.Header = append(table.Header, "DOC")
	for position := range table.Rows {
		table.Rows[position] = append(table.Rows[position], strings.ReplaceAll(rowDocs[position], "\n", " "))
	}
	table.WholeLast = true
	return &table
}
