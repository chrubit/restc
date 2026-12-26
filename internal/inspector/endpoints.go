// SPDX-License-Identifier: GPL-3.0-or-later

package inspector

import (
	"slices"
	"strings"

	"github.com/chrubit/restc/model"
)

// The notes a list shows about an endpoint.
const (
	deprecatedNote = "deprecated"
	streamNote     = "stream"
	actionNote     = "action"
)

// streamPrefix marks a streamed response.
const streamPrefix = "stream "

func endpointSubject() Subject {
	return Subject{
		Name: "endpoints",
		Filters: []string{
			ACCESS_FILTER, USING_FILTER, PATH_FILTER, RESOURCE_FILTER, SCHEME_FILTER, METHOD_FILTER,
			ACTION_FILTER, DEPRECATED_FILTER, TAG_FILTER, STREAM_FILTER, REQUIRES_FILTER, YIELDS_FILTER,
		},
		List:  listEndpoints,
		Names: (*Index).endpointNames,
		Find:  findEndpoint,
	}
}

type endpointRow struct {
	Method     string   `json:"method"`
	Path       string   `json:"path"`
	Endpoint   string   `json:"endpoint"`
	Access     string   `json:"access"`
	Schemes    []string `json:"schemes"`
	Request    string   `json:"request"`
	Response   string   `json:"response"`
	Notes      []string `json:"notes"`
	Scopes     []string `json:"scopes"`
	Middleware []string `json:"middleware"`
	Errors     []string `json:"errors"`
	Tags       []string `json:"tags"`
}

func (row endpointRow) ID() string { return row.Endpoint }

func (row endpointRow) Columns() []Column {
	return []Column{
		column("METHOD", strings.ToUpper(row.Method)),
		column("PATH", row.Path),
		column("ENDPOINT", row.Endpoint),
		column("ACCESS", row.Access),
		column("REQUEST", row.Request),
		column("RESPONSE", row.Response),
		column("NOTES", row.Notes...),
		wideColumn("SCOPES", row.Scopes...),
		wideColumn("MIDDLEWARE", row.Middleware...),
		wideColumn("ERRORS", row.Errors...),
		wideColumn("TAGS", row.Tags...),
	}
}

func listEndpoints(index *Index, filter Filter) List {
	var rows []endpointRow
	for _, found := range index.endpoints {
		if filter.accepts(found) {
			rows = append(rows, newEndpointRow(found))
		}
	}
	return newList(rows)
}

func newEndpointRow(found endpoint) endpointRow {
	return endpointRow{
		Method:     found.Method,
		Path:       found.route(),
		Endpoint:   found.id(),
		Access:     found.Security.Access,
		Schemes:    nonNil(found.Security.Schemes),
		Request:    requestText(found),
		Response:   responseText(found),
		Notes:      notes(found),
		Scopes:     nonNil(found.Security.Require),
		Middleware: middlewareNames(found),
		Errors:     errorNames(found),
		Tags:       nonNil(found.Tags),
	}
}

func requestText(found endpoint) string {
	if found.Request == nil {
		return ""
	}
	return typeText(*found.Request)
}

func responseText(found endpoint) string {
	switch {
	case found.Response == nil:
		return ""
	case found.Response.Stream:
		return streamPrefix + typeText(found.Response.Type)
	default:
		return typeText(found.Response.Type)
	}
}

func isStream(found endpoint) bool { return found.Response != nil && found.Response.Stream }

func notes(found endpoint) []string {
	written := []string{}
	if found.Deprecated != "" {
		written = append(written, deprecatedNote)
	}
	if isStream(found) {
		written = append(written, streamNote)
	}
	if found.Action {
		written = append(written, actionNote)
	}
	return written
}

func middlewareNames(found endpoint) []string {
	names := []string{}
	for _, use := range found.Middlewares {
		names = append(names, use.Name)
	}
	return names
}

func errorNames(found endpoint) []string {
	names := []string{}
	for _, use := range found.Errors {
		names = append(names, use.Error)
	}
	return names
}

// accepts reports whether the endpoint passes every filter that is set.
func (filter Filter) accepts(found endpoint) bool {
	return filter.acceptsRoute(found) && filter.acceptsSecurity(found) && filter.acceptsTraits(found)
}

func (filter Filter) acceptsRoute(found endpoint) bool {
	return matchesValue(filter.Method, found.Method) &&
		matchesValue(filter.Resource, found.resource.Name) &&
		(filter.Path == "" || isUnderPath(found.Path, filter.Path))
}

func (filter Filter) acceptsSecurity(found endpoint) bool {
	return matchesValue(filter.Access, found.Security.Access) &&
		includes(found.Security.Schemes, filter.Scheme) &&
		includes(found.Security.Require, filter.Requires)
}

func (filter Filter) acceptsTraits(found endpoint) bool {
	return includes(middlewareNames(found), filter.Using) &&
		includes(errorNames(found), filter.Yields) &&
		includes(found.Tags, filter.Tag) &&
		(!filter.Action || found.Action) &&
		(!filter.Deprecated || found.Deprecated != "") &&
		(!filter.Stream || isStream(found))
}

// matchesValue reports whether the value is the wanted one, or none is wanted.
func matchesValue(wanted, value string) bool { return wanted == "" || wanted == value }

// includes reports whether the values have the wanted one, or none is wanted.
func includes(values []string, wanted string) bool {
	return wanted == "" || slices.Contains(values, wanted)
}

// isUnderPath compares whole segments, so /messages does not cover /messages-export.
func isUnderPath(path, prefix string) bool {
	trimmed := strings.TrimSuffix(prefix, "/")
	return path == trimmed || strings.HasPrefix(path, trimmed+"/")
}

type securityView struct {
	Access  string   `json:"access"`
	Schemes []string `json:"schemes"`
	Scopes  []string `json:"scopes"`
}

type useView struct {
	Name   string             `json:"name"`
	Params []model.ParamValue `json:"params"`
}

type bodyView struct {
	Type    string       `json:"type"`
	Stream  bool         `json:"stream"`
	Fields  []fieldView  `json:"fields,omitempty"`
	Members []memberView `json:"members,omitempty"`
}

type endpointErrorView struct {
	Name   string `json:"name"`
	Status int    `json:"status"`
	Type   string `json:"type"`
}

type endpointDetail struct {
	Endpoint    string              `json:"endpoint"`
	Method      string              `json:"method"`
	Path        string              `json:"path"`
	Resource    string              `json:"resource"`
	Tags        []string            `json:"tags"`
	Deprecated  string              `json:"deprecated"`
	Sunset      string              `json:"sunset"`
	Replacement string              `json:"replacement"`
	Security    securityView        `json:"security"`
	Middleware  []useView           `json:"middleware"`
	Request     *bodyView           `json:"request"`
	Response    *bodyView           `json:"response"`
	Errors      []endpointErrorView `json:"errors"`
	Doc         string              `json:"doc"`
}

func findEndpoint(index *Index, name string) Detail {
	position := slices.IndexFunc(index.endpoints, func(found endpoint) bool { return found.id() == name })
	found := index.endpoints[position]
	detail := endpointDetail{
		Endpoint:   found.id(),
		Method:     found.Method,
		Path:       found.route(),
		Resource:   found.resource.Name,
		Tags:       nonNil(found.Tags),
		Deprecated: found.Deprecated,
		Sunset:     found.Sunset,
		Security: securityView{
			Access:  found.Security.Access,
			Schemes: nonNil(found.Security.Schemes),
			Scopes:  nonNil(found.Security.Require),
		},
		Middleware: []useView{},
		Errors:     []endpointErrorView{},
		Doc:        found.Doc,
	}
	if target := found.Replacement; target != nil {
		detail.Replacement = target.Resource + endpointSeparator + target.Endpoint
	}
	for _, use := range found.Middlewares {
		detail.Middleware = append(detail.Middleware, useView{Name: use.Name, Params: nonNil(use.Params)})
	}
	for _, use := range found.Errors {
		detail.Errors = append(detail.Errors, endpointErrorView{Name: use.Error, Status: use.Status, Type: use.Type})
	}
	if found.Request != nil {
		detail.Request = index.body(*found.Request, false)
	}
	if found.Response != nil {
		detail.Response = index.body(found.Response.Type, found.Response.Stream)
	}
	return detail
}

// body describes a request or response, with the fields or members of the type inside it.
func (x *Index) body(reference model.TypeRef, stream bool) *bodyView {
	body := &bodyView{Type: typeText(reference), Stream: stream}
	switch leaf := leafType(reference); leaf.Kind {
	case messageKind:
		body.Fields = fieldViews(x.messages[leaf.Name].Fields)
	case unionKind:
		body.Members = memberViews(x.unions[leaf.Name].Members)
	}
	return body
}

func (detail endpointDetail) ID() string { return detail.Endpoint }

func (detail endpointDetail) Blocks(docs bool) []Block {
	blocks := []Block{
		{Labels: detail.summary(docs)},
		{Title: "Security", Labels: []Label{
			{"Access", detail.Security.Access},
			{"Schemes", joined(detail.Security.Schemes)},
			{"Scopes", joined(detail.Security.Scopes)},
		}},
		{Title: "Middleware (in order)", Table: detail.middlewareTable()},
		bodyBlock("Request", detail.Request, docs),
		bodyBlock("Response", detail.Response, docs),
		{Title: "Errors", Table: detail.errorTable()},
	}
	return blocks
}

func (detail endpointDetail) summary(docs bool) []Label {
	labels := []Label{
		{"Endpoint", detail.Endpoint},
		{"Route", strings.ToUpper(detail.Method) + " " + detail.Path},
		{"Resource", detail.Resource},
		{"Tags", joined(detail.Tags)},
		{"Deprecated", detail.Deprecated},
	}
	if detail.Deprecated == "" {
		labels[len(labels)-1].Value = no
	}
	if detail.Sunset != "" {
		labels = append(labels, Label{"Sunset", detail.Sunset})
	}
	if detail.Replacement != "" {
		labels = append(labels, Label{"Replacement", detail.Replacement})
	}
	return docLabels(labels, docs, detail.Doc)
}

func (detail endpointDetail) middlewareTable() *Table {
	table := &Table{Header: []string{"NAME", "CONFIG"}}
	for _, use := range detail.Middleware {
		table.Rows = append(table.Rows, []string{use.Name, joined(configTexts(use.Params))})
	}
	return table
}

func (detail endpointDetail) errorTable() *Table {
	table := &Table{Header: []string{"NAME", "STATUS", "TYPE"}}
	for _, use := range detail.Errors {
		table.Rows = append(table.Rows, []string{use.Name, count(use.Status), use.Type})
	}
	return table
}

// bodyBlock titles a request or response with its type.
func bodyBlock(title string, body *bodyView, docs bool) Block {
	if body == nil {
		return Block{Title: title + ": -"}
	}
	written := body.Type
	if body.Stream {
		written = streamPrefix + written
	}
	block := Block{Title: title + ": " + written}
	switch {
	case body.Fields != nil:
		block.Table = fieldTable(body.Fields, docs)
	case body.Members != nil:
		block.Table = memberTable(body.Members, docs)
	}
	return block
}
