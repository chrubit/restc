// SPDX-License-Identifier: GPL-3.0-or-later

package inspector

import (
	"slices"

	"github.com/chrubit/restc/model"
)

func middlewareSubject() Subject {
	return Subject{
		Name:    "middleware",
		Filters: []string{SITES_FILTER},
		List:    listMiddleware,
		Names:   (*Index).middlewareNames,
		Find:    findMiddleware,
	}
}

type middlewareRow struct {
	Name   string   `json:"name"`
	Params []string `json:"params"`
	Sites  int      `json:"sites"`
}

func (row middlewareRow) ID() string { return row.Name }

func (row middlewareRow) Columns() []Column {
	return []Column{
		column("NAME", row.Name),
		wideColumn("PARAMS", row.Params...),
		column("SITES", count(row.Sites)),
	}
}

// siteRow is a middleware on one endpoint.
type siteRow struct {
	Middleware string   `json:"middleware"`
	Target     string   `json:"target"`
	Config     []string `json:"config"`
}

// ID is the endpoint, so that quiet output names what the middleware applies to.
func (row siteRow) ID() string { return row.Target }

func (row siteRow) Columns() []Column {
	return []Column{
		column("MIDDLEWARE", row.Middleware),
		column("TARGET", row.Target),
		column("CONFIG", row.Config...),
	}
}

// middlewareDeclaration returns a middleware that is known to exist.
func (x *Index) middlewareDeclaration(name string) model.Middleware {
	position := slices.IndexFunc(x.model.Middlewares, func(declared model.Middleware) bool { return declared.Name == name })
	return x.model.Middlewares[position]
}

func (x *Index) sites(name string) []siteRow {
	var sites []siteRow
	for _, found := range x.endpoints {
		for _, use := range found.Middlewares {
			if use.Name == name {
				sites = append(sites, siteRow{Middleware: name, Target: found.id(), Config: configTexts(use.Params)})
			}
		}
	}
	return sites
}

// paramText writes a parameter as name:type=default.
func paramText(param model.Param) string {
	text := param.Name + ":" + typeText(param.Type)
	if param.Default != nil {
		text += "=" + valueText(param.Default)
	}
	return text
}

func (x *Index) middlewareRow(declared model.Middleware) middlewareRow {
	params := []string{}
	for _, param := range declared.Params {
		params = append(params, paramText(param))
	}
	return middlewareRow{Name: declared.Name, Params: params, Sites: len(x.sites(declared.Name))}
}

func listMiddleware(index *Index, filter Filter) List {
	if filter.Sites {
		return listSites(index)
	}
	var rows []middlewareRow
	for _, name := range index.middlewareNames() {
		rows = append(rows, index.middlewareRow(index.middlewareDeclaration(name)))
	}
	return newList(rows)
}

func listSites(index *Index) List {
	var rows []siteRow
	for _, name := range index.middlewareNames() {
		rows = append(rows, index.sites(name)...)
	}
	return newList(rows)
}

type paramView struct {
	Name    string `json:"name"`
	Type    string `json:"type"`
	Default any    `json:"default"`
	Doc     string `json:"doc"`
}

type middlewareDetail struct {
	Name   string      `json:"name"`
	Params []paramView `json:"params"`
	Sites  []siteRow   `json:"sites"`
	Doc    string      `json:"doc"`
}

func findMiddleware(index *Index, name string) Detail {
	declared := index.middlewareDeclaration(name)
	detail := middlewareDetail{Name: name, Params: []paramView{}, Sites: nonNil(index.sites(name)), Doc: declared.Doc}
	for _, param := range declared.Params {
		detail.Params = append(detail.Params, paramView{param.Name, typeText(param.Type), param.Default, param.Doc})
	}
	return detail
}

func (detail middlewareDetail) ID() string { return detail.Name }

func (detail middlewareDetail) Blocks(docs bool) []Block {
	params := Table{Header: []string{"PARAM", "TYPE", "DEFAULT"}}
	var paramDocs []string
	for _, param := range detail.Params {
		params.Rows = append(params.Rows, []string{param.Name, param.Type, valueText(param.Default)})
		paramDocs = append(paramDocs, param.Doc)
	}
	sites := &Table{Header: []string{"TARGET", "CONFIG"}}
	for _, site := range detail.Sites {
		sites.Rows = append(sites.Rows, []string{site.Target, joined(site.Config)})
	}
	return []Block{
		{Labels: docLabels([]Label{{"Middleware", detail.Name}}, docs, detail.Doc)},
		{Title: "Params", Table: withDocColumn(params, docs, paramDocs)},
		{Title: "Sites", Table: sites},
	}
}
