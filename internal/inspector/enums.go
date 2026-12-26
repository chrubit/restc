// SPDX-License-Identifier: GPL-3.0-or-later

package inspector

import (
	"slices"

	"github.com/chrubit/restc/model"
)

func enumSubject() Subject {
	return Subject{
		Name:    "enums",
		Filters: []string{USED_BY_FILTER, UNUSED_FILTER},
		List:    listEnums,
		Names:   (*Index).enumNames,
		Find:    findEnum,
	}
}

type enumRow struct {
	Name    string   `json:"name"`
	Members int      `json:"members"`
	UsedBy  int      `json:"used_by"`
	Values  []string `json:"values"`
}

func (row enumRow) ID() string { return row.Name }

func (row enumRow) Columns() []Column {
	return []Column{
		column("NAME", row.Name),
		column("MEMBERS", count(row.Members)),
		column("USED BY", count(row.UsedBy)),
		wideColumn("VALUES", row.Values...),
	}
}

func (x *Index) enumNames() []string {
	var names []string
	for _, enum := range x.model.Enums {
		names = append(names, enum.Name)
	}
	return sortedSet(names)
}

// enumDeclaration returns an enum that is known to exist.
func (x *Index) enumDeclaration(name string) model.Enum {
	position := slices.IndexFunc(x.model.Enums, func(enum model.Enum) bool { return enum.Name == name })
	return x.model.Enums[position]
}

func listEnums(index *Index, filter Filter) List {
	var rows []enumRow
	for _, name := range index.enumNames() {
		if !filter.acceptsUse(index, name) {
			continue
		}
		values := []string{}
		for _, member := range index.enumDeclaration(name).Members {
			values = append(values, member.Name)
		}
		rows = append(rows, enumRow{
			Name:    name,
			Members: len(values),
			UsedBy:  len(index.endpointsReaching(name)),
			Values:  values,
		})
	}
	return newList(rows)
}

type enumValue struct {
	Name string `json:"name"`
	Doc  string `json:"doc"`
}

type enumDetail struct {
	Name      string      `json:"name"`
	Values    []enumValue `json:"values"`
	Endpoints []string    `json:"endpoints"`
	Doc       string      `json:"doc"`
}

func findEnum(index *Index, name string) Detail {
	enum := index.enumDeclaration(name)
	detail := enumDetail{Name: name, Values: []enumValue{}, Endpoints: index.endpointsReaching(name), Doc: enum.Doc}
	for _, member := range enum.Members {
		detail.Values = append(detail.Values, enumValue{member.Name, member.Doc})
	}
	return detail
}

func (detail enumDetail) ID() string { return detail.Name }

func (detail enumDetail) Blocks(docs bool) []Block {
	values := Table{Header: []string{"VALUE"}}
	var valueDocs []string
	for _, value := range detail.Values {
		values.Rows = append(values.Rows, []string{value.Name})
		valueDocs = append(valueDocs, value.Doc)
	}
	return []Block{
		{Labels: docLabels([]Label{{"Enum", detail.Name}}, docs, detail.Doc)},
		{Title: "Values", Table: withDocColumn(values, docs, valueDocs)},
		endpointsBlock("Used by", detail.Endpoints),
	}
}
