// SPDX-License-Identifier: GPL-3.0-or-later

package inspector

import (
	"slices"

	"github.com/chrubit/restc/model"
)

// The sources of an error.
const (
	customSource   = "custom"
	builtinSource  = "builtin"
	overrideSource = "override"
)

func errorSubject() Subject {
	return Subject{
		Name:    "errors",
		Filters: []string{BUILTIN_FILTER, CUSTOM_FILTER, OVERRIDDEN_FILTER},
		List:    listErrors,
		Names:   (*Index).errorNames,
		Find:    findError,
	}
}

type errorRow struct {
	Name   string `json:"name"`
	Status int    `json:"status"`
	Type   string `json:"type"`
	URI    string `json:"uri"`
	Title  string `json:"title"`
	Source string `json:"source"`
	UsedBy int    `json:"used_by"`
}

func (row errorRow) ID() string { return row.Name }

func (row errorRow) Columns() []Column {
	return []Column{
		column("NAME", row.Name),
		column("STATUS", count(row.Status)),
		column("TYPE", row.Type),
		wideColumn("URI", row.URI),
		wideColumn("TITLE", row.Title),
		column("SOURCE", row.Source),
		column("USED BY", count(row.UsedBy)),
	}
}

// errorSource tells an override by its declaration, which an untouched built-in lacks.
func errorSource(declared model.Error) string {
	switch {
	case !declared.Builtin:
		return customSource
	case declared.Pos != nil:
		return overrideSource
	default:
		return builtinSource
	}
}

func (x *Index) errorRow(declared model.Error) errorRow {
	return errorRow{
		Name:   declared.Name,
		Status: declared.Status,
		Type:   declared.Type,
		URI:    x.model.Service.ErrorBaseURI + declared.Type,
		Title:  declared.Title,
		Source: errorSource(declared),
		UsedBy: len(x.endpointsYielding(declared.Name)),
	}
}

func (x *Index) endpointsYielding(name string) []string {
	return x.endpointsWhere(func(found endpoint) bool { return slices.Contains(errorNames(found), name) })
}

func listErrors(index *Index, filter Filter) List {
	var rows []errorRow
	for _, name := range index.errorNames() {
		row := index.errorRow(index.errorDeclaration(name))
		if filter.acceptsSource(row.Source) {
			rows = append(rows, row)
		}
	}
	return newList(rows)
}

func (filter Filter) acceptsSource(source string) bool {
	return (!filter.Builtin || source == builtinSource) &&
		(!filter.Custom || source == customSource) &&
		(!filter.Overridden || source == overrideSource)
}

// errorDeclaration returns an error that is known to exist.
func (x *Index) errorDeclaration(name string) model.Error {
	position := slices.IndexFunc(x.model.Errors, func(declared model.Error) bool { return declared.Name == name })
	return x.model.Errors[position]
}

type errorDetail struct {
	errorRow
	Endpoints []string `json:"endpoints"`
	Doc       string   `json:"doc"`
}

func findError(index *Index, name string) Detail {
	declared := index.errorDeclaration(name)
	return errorDetail{
		errorRow:  index.errorRow(declared),
		Endpoints: index.endpointsYielding(name),
		Doc:       declared.Doc,
	}
}

func (detail errorDetail) Blocks(docs bool) []Block {
	labels := []Label{
		{"Error", detail.Name},
		{"Status", count(detail.Status)},
		{"Type", detail.Type},
		{"URI", detail.URI},
		{"Title", detail.Title},
		{"Source", detail.Source},
	}
	return []Block{
		{Labels: docLabels(labels, docs, detail.Doc)},
		endpointsBlock("Used by", detail.Endpoints),
	}
}
