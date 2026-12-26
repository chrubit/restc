// SPDX-License-Identifier: GPL-3.0-or-later

package inspector

import "slices"

func unionSubject() Subject {
	return Subject{
		Name:    "unions",
		Filters: []string{STREAMABLE_FILTER, USED_BY_FILTER, UNUSED_FILTER},
		List:    listUnions,
		Names:   (*Index).unionNames,
		Find:    findUnion,
	}
}

type unionRow struct {
	Name     string   `json:"name"`
	Members  []string `json:"members"`
	Stream   bool     `json:"stream"`
	Terminal []string `json:"terminal"`
	UsedBy   int      `json:"used_by"`
}

func (row unionRow) ID() string { return row.Name }

func (row unionRow) Columns() []Column {
	return []Column{
		column("NAME", row.Name),
		column("MEMBERS", row.Members...),
		column("STREAM", yesNo(row.Stream)),
		column("TERMINAL", row.Terminal...),
		column("USED BY", count(row.UsedBy)),
	}
}

func (x *Index) unionNames() []string {
	var names []string
	for _, union := range x.model.Unions {
		names = append(names, union.Name)
	}
	return sortedSet(names)
}

// isStreamed reports whether an endpoint streams the union.
func (x *Index) isStreamed(name string) bool {
	return slices.ContainsFunc(x.endpoints, func(found endpoint) bool {
		return isStream(found) && found.Response.Type.Name == name
	})
}

func (x *Index) unionRow(name string) unionRow {
	row := unionRow{
		Name:     name,
		Members:  []string{},
		Stream:   x.isStreamed(name),
		Terminal: []string{},
		UsedBy:   len(x.endpointsReaching(name)),
	}
	for _, member := range x.unions[name].Members {
		row.Members = append(row.Members, member.Name)
		if member.Terminal {
			row.Terminal = append(row.Terminal, member.Name)
		}
	}
	return row
}

func listUnions(index *Index, filter Filter) List {
	var rows []unionRow
	for _, name := range index.unionNames() {
		row := index.unionRow(name)
		if (!filter.Streamable || row.Stream) && filter.acceptsUse(index, name) {
			rows = append(rows, row)
		}
	}
	return newList(rows)
}

type unionDetail struct {
	Name      string       `json:"name"`
	Stream    bool         `json:"stream"`
	Endpoints []string     `json:"endpoints"`
	Members   []memberView `json:"members"`
	Doc       string       `json:"doc"`
}

func findUnion(index *Index, name string) Detail {
	union := index.unions[name]
	return unionDetail{
		Name:      name,
		Stream:    index.isStreamed(name),
		Endpoints: index.endpointsReaching(name),
		Members:   memberViews(union.Members),
		Doc:       union.Doc,
	}
}

func (detail unionDetail) ID() string { return detail.Name }

func (detail unionDetail) Blocks(docs bool) []Block {
	labels := []Label{{"Union", detail.Name}, {"Stream", yesNo(detail.Stream)}}
	return []Block{
		{Labels: docLabels(labels, docs, detail.Doc)},
		{Title: "Members", Table: memberTable(detail.Members, docs)},
		endpointsBlock("Used by", detail.Endpoints),
	}
}
