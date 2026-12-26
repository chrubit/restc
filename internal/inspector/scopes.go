// SPDX-License-Identifier: GPL-3.0-or-later

package inspector

import "slices"

func scopeSubject() Subject {
	return Subject{Name: "scopes", List: listScopes, Names: (*Index).scopes, Find: findScope}
}

type scopeRow struct {
	Scope      string   `json:"scope"`
	DeclaredBy []string `json:"declared_by"`
	RequiredBy int      `json:"required_by"`
	Endpoints  []string `json:"endpoints"`
}

func (row scopeRow) ID() string { return row.Scope }

func (row scopeRow) Columns() []Column {
	return []Column{
		column("SCOPE", row.Scope),
		column("DECLARED BY", row.DeclaredBy...),
		column("REQUIRED BY", count(row.RequiredBy)),
		wideColumn("ENDPOINTS", row.Endpoints...),
	}
}

func (x *Index) endpointsRequiring(scope string) []string {
	return x.endpointsWhere(func(found endpoint) bool { return slices.Contains(found.Security.Require, scope) })
}

func (x *Index) scopeRow(scope string) scopeRow {
	declaredBy := []string{}
	for _, name := range x.schemeNames() {
		if slices.Contains(x.schemeDeclaration(name).Scopes, scope) {
			declaredBy = append(declaredBy, name)
		}
	}
	endpoints := x.endpointsRequiring(scope)
	return scopeRow{Scope: scope, DeclaredBy: declaredBy, RequiredBy: len(endpoints), Endpoints: endpoints}
}

func listScopes(index *Index, _ Filter) List {
	var rows []scopeRow
	for _, scope := range index.scopes() {
		rows = append(rows, index.scopeRow(scope))
	}
	return newList(rows)
}

type scopeDetail struct {
	scopeRow
}

func findScope(index *Index, scope string) Detail {
	return scopeDetail{index.scopeRow(scope)}
}

func (detail scopeDetail) Blocks(bool) []Block {
	return []Block{
		{Labels: []Label{{"Scope", detail.Scope}, {"Declared by", joined(detail.DeclaredBy)}}},
		endpointsBlock("Required by", detail.Endpoints),
	}
}
