// SPDX-License-Identifier: GPL-3.0-or-later

package inspector

import (
	"slices"

	"github.com/chrubit/restc/model"
)

func securitySubject() Subject {
	return Subject{Name: "security", List: listSecurity, Names: (*Index).schemeNames, Find: findScheme}
}

type securityRow struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Location    string `json:"location"`
	Scopes      int    `json:"scopes"`
	FormatRealm string `json:"format_realm"`
	UsedBy      int    `json:"used_by"`
}

func (row securityRow) ID() string { return row.Name }

func (row securityRow) Columns() []Column {
	return []Column{
		column("NAME", row.Name),
		column("TYPE", row.Type),
		wideColumn("LOCATION", row.Location),
		column("SCOPES", count(row.Scopes)),
		wideColumn("FORMAT/REALM", row.FormatRealm),
		column("USED BY", count(row.UsedBy)),
	}
}

// location says where a key or cookie travels, and its name there.
func location(scheme model.SecurityScheme) string {
	switch {
	case scheme.In != "":
		return scheme.In + " " + scheme.WireName
	case scheme.WireName != "":
		return scheme.Type + " " + scheme.WireName
	default:
		return ""
	}
}

func (x *Index) securityRow(scheme model.SecurityScheme) securityRow {
	return securityRow{
		Name:        scheme.Name,
		Type:        scheme.Type,
		Location:    location(scheme),
		Scopes:      len(scheme.Scopes),
		FormatRealm: scheme.Format + scheme.Realm,
		UsedBy:      len(x.endpointsUsingScheme(scheme.Name)),
	}
}

func (x *Index) endpointsUsingScheme(name string) []string {
	return x.endpointsWhere(func(found endpoint) bool { return slices.Contains(found.Security.Schemes, name) })
}

// schemeDeclaration returns a scheme that is known to exist.
func (x *Index) schemeDeclaration(name string) model.SecurityScheme {
	position := slices.IndexFunc(x.model.Security, func(scheme model.SecurityScheme) bool { return scheme.Name == name })
	return x.model.Security[position]
}

func listSecurity(index *Index, _ Filter) List {
	var rows []securityRow
	for _, name := range index.schemeNames() {
		rows = append(rows, index.securityRow(index.schemeDeclaration(name)))
	}
	return newList(rows)
}

type schemeScope struct {
	Scope      string `json:"scope"`
	RequiredBy int    `json:"required_by"`
}

type securityDetail struct {
	Name      string        `json:"name"`
	Type      string        `json:"type"`
	In        string        `json:"in"`
	WireName  string        `json:"wire_name"`
	Format    string        `json:"format"`
	Realm     string        `json:"realm"`
	Scopes    []schemeScope `json:"scopes"`
	Endpoints []string      `json:"endpoints"`
	Doc       string        `json:"doc"`
}

func findScheme(index *Index, name string) Detail {
	scheme := index.schemeDeclaration(name)
	detail := securityDetail{
		Name:      scheme.Name,
		Type:      scheme.Type,
		In:        scheme.In,
		WireName:  scheme.WireName,
		Format:    scheme.Format,
		Realm:     scheme.Realm,
		Scopes:    []schemeScope{},
		Endpoints: index.endpointsUsingScheme(name),
		Doc:       scheme.Doc,
	}
	for _, scope := range scheme.Scopes {
		detail.Scopes = append(detail.Scopes, schemeScope{scope, len(index.endpointsRequiring(scope))})
	}
	return detail
}

func (detail securityDetail) ID() string { return detail.Name }

func (detail securityDetail) Blocks(docs bool) []Block {
	labels := []Label{
		{"Scheme", detail.Name},
		{"Type", detail.Type},
		{"In", detail.In},
		{"Wire name", detail.WireName},
		{"Format", detail.Format},
		{"Realm", detail.Realm},
	}
	scopes := &Table{Header: []string{"SCOPE", "REQUIRED BY"}}
	for _, scope := range detail.Scopes {
		scopes.Rows = append(scopes.Rows, []string{scope.Scope, count(scope.RequiredBy)})
	}
	return []Block{
		{Labels: docLabels(labels, docs, detail.Doc)},
		{Title: "Scopes", Table: scopes},
		endpointsBlock("Used by", detail.Endpoints),
	}
}
