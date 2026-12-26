// SPDX-License-Identifier: GPL-3.0-or-later

package inspector

import (
	"slices"
	"strings"
)

// mixed stands for a setting that differs between the endpoints of a resource.
const mixed = "mixed"

func resourceSubject() Subject {
	return Subject{Name: "resources", List: listResources, Names: (*Index).resourceNames, Find: findResource}
}

type resourceRow struct {
	Name       string   `json:"name"`
	Base       string   `json:"base"`
	Endpoints  int      `json:"endpoints"`
	Access     string   `json:"access"`
	Schemes    []string `json:"schemes"`
	Middleware []string `json:"middleware"`
	Tags       []string `json:"tags"`
}

func (row resourceRow) ID() string { return row.Name }

func (row resourceRow) Columns() []Column {
	return []Column{
		column("NAME", row.Name),
		column("BASE", row.Base),
		column("ENDPOINTS", count(row.Endpoints)),
		column("ACCESS", row.Access),
		wideColumn("MIDDLEWARE", row.Middleware...),
		wideColumn("TAGS", row.Tags...),
	}
}

func (x *Index) resourceNames() []string {
	names := make([]string, len(x.model.Resources))
	for position, resource := range x.model.Resources {
		names[position] = resource.Name
	}
	slices.Sort(names)
	return names
}

func listResources(index *Index, _ Filter) List {
	var rows []resourceRow
	for _, name := range index.resourceNames() {
		rows = append(rows, index.resourceRow(name))
	}
	return newList(rows)
}

// resourceRow sums up the endpoints of a resource.
func (x *Index) resourceRow(name string) resourceRow {
	var endpoints []endpointRow
	for _, found := range x.endpoints {
		if found.resource.Name == name {
			endpoints = append(endpoints, newEndpointRow(found))
		}
	}

	var tags []string
	for _, row := range endpoints {
		tags = append(tags, row.Tags...)
	}
	position := x.resourcePosition(name)
	return resourceRow{
		Name:      name,
		Base:      x.model.Resources[position].Path,
		Endpoints: len(endpoints),
		Access: strings.Join(shared(endpoints, func(row endpointRow) []string {
			return []string{row.Access}
		}), ""),
		Schemes:    shared(endpoints, func(row endpointRow) []string { return row.Schemes }),
		Middleware: shared(endpoints, func(row endpointRow) []string { return row.Middleware }),
		Tags:       sortedSet(tags),
	}
}

// shared returns the setting every endpoint has, or mixed when they differ.
func shared(rows []endpointRow, setting func(endpointRow) []string) []string {
	if len(rows) == 0 {
		return []string{}
	}
	first := setting(rows[0])
	for _, row := range rows[1:] {
		if !slices.Equal(first, setting(row)) {
			return []string{mixed}
		}
	}
	return first
}

type resourceDetail struct {
	resourceRow
	Routes []routeRow `json:"routes"`
	Doc    string     `json:"doc"`
}

func findResource(index *Index, name string) Detail {
	position := index.resourcePosition(name)
	detail := resourceDetail{
		resourceRow: index.resourceRow(name),
		Routes:      []routeRow{},
		Doc:         index.model.Resources[position].Doc,
	}
	for _, found := range index.endpoints {
		if found.resource.Name == name {
			detail.Routes = append(detail.Routes, newRouteRow(found))
		}
	}
	return detail
}

func (detail resourceDetail) ID() string { return detail.Name }

func (detail resourceDetail) Blocks(docs bool) []Block {
	labels := []Label{
		{"Resource", detail.Name},
		{"Base", detail.Base},
		{"Access", detail.Access},
		{"Schemes", joined(detail.Schemes)},
		{"Middleware", joined(detail.Middleware)},
		{"Tags", joined(detail.Tags)},
	}
	table := &Table{Header: []string{"METHOD", "PATH", "ENDPOINT"}}
	for _, route := range detail.Routes {
		table.Rows = append(table.Rows, []string{strings.ToUpper(route.Method), route.Path, route.Endpoint})
	}
	return []Block{{Labels: docLabels(labels, docs, detail.Doc)}, {Title: "Endpoints", Table: table}}
}
