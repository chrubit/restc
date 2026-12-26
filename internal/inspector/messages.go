// SPDX-License-Identifier: GPL-3.0-or-later

package inspector

import (
	"slices"

	"github.com/chrubit/restc/model"
)

// The ways a message is used.
const (
	requestUse  = "request"
	responseUse = "response"
	fieldUse    = "field"
	memberUse   = "member"
)

func messageSubject() Subject {
	return Subject{
		Name:    "messages",
		Filters: []string{REQUESTS_FILTER, RESPONSES_FILTER, USED_BY_FILTER, UNUSED_FILTER, VIA_FILTER},
		List:    listMessages,
		Names:   (*Index).messageNames,
		Find:    findMessage,
	}
}

type messageRow struct {
	Name   string   `json:"name"`
	Fields int      `json:"fields"`
	UsedAs []string `json:"used_as"`
	Via    []string `json:"via"`
	UsedBy int      `json:"used_by"`
}

func (row messageRow) ID() string { return row.Name }

func (row messageRow) Columns() []Column {
	return []Column{
		column("NAME", row.Name),
		column("FIELDS", count(row.Fields)),
		column("USED AS", row.UsedAs...),
		wideColumn("VIA", row.Via...),
		column("USED BY", count(row.UsedBy)),
	}
}

func (x *Index) messageNames() []string {
	var names []string
	for _, message := range x.model.Messages {
		names = append(names, message.Name)
	}
	return sortedSet(names)
}

// refersTo reports whether the type is the declaration, or a list or map of it.
func refersTo(reference model.TypeRef, name string) bool { return leafType(reference).Name == name }

func anyRefersTo(fields []model.Field, name string) bool {
	return slices.ContainsFunc(fields, func(field model.Field) bool { return refersTo(field.Type, name) })
}

// usedAs says where a message is named directly.
func (x *Index) usedAs(name string) []string {
	uses := []string{}
	if slices.ContainsFunc(x.endpoints, func(found endpoint) bool {
		return found.Request != nil && refersTo(*found.Request, name)
	}) {
		uses = append(uses, requestUse)
	}
	if slices.ContainsFunc(x.endpoints, func(found endpoint) bool {
		return found.Response != nil && refersTo(found.Response.Type, name)
	}) {
		uses = append(uses, responseUse)
	}
	if anyRefersTo(x.allFields(), name) {
		uses = append(uses, fieldUse)
	}
	if slices.ContainsFunc(x.model.Unions, func(union model.Union) bool { return anyRefersTo(union.Members, name) }) {
		uses = append(uses, memberUse)
	}
	return uses
}

// locations are the places the fields of a message travel.
func locations(fields []model.Field) []string {
	var found []string
	for _, field := range fields {
		found = append(found, field.Via)
	}
	return sortedSet(found)
}

func (x *Index) messageRow(name string) messageRow {
	message := x.messages[name]
	return messageRow{
		Name:   name,
		Fields: len(message.Fields),
		UsedAs: x.usedAs(name),
		Via:    locations(message.Fields),
		UsedBy: len(x.endpointsReaching(name)),
	}
}

func listMessages(index *Index, filter Filter) List {
	var rows []messageRow
	for _, name := range index.messageNames() {
		row := index.messageRow(name)
		if filter.acceptsMessage(row) && filter.acceptsUse(index, name) {
			rows = append(rows, row)
		}
	}
	return newList(rows)
}

func (filter Filter) acceptsMessage(row messageRow) bool {
	return (!filter.Requests || slices.Contains(row.UsedAs, requestUse)) &&
		(!filter.Responses || slices.Contains(row.UsedAs, responseUse)) &&
		includes(row.Via, filter.Via)
}

// acceptsUse applies --used-by and --unused to a declaration.
func (filter Filter) acceptsUse(index *Index, name string) bool {
	return index.isReachedBy(name, filter.UsedBy) &&
		(!filter.Unused || len(index.endpointsReaching(name)) == 0)
}

type messageDetail struct {
	Name      string      `json:"name"`
	UsedAs    []string    `json:"used_as"`
	Endpoints []string    `json:"endpoints"`
	Fields    []fieldView `json:"fields"`
	Doc       string      `json:"doc"`
}

func findMessage(index *Index, name string) Detail {
	message := index.messages[name]
	return messageDetail{
		Name:      name,
		UsedAs:    index.usedAs(name),
		Endpoints: index.endpointsReaching(name),
		Fields:    fieldViews(message.Fields),
		Doc:       message.Doc,
	}
}

func (detail messageDetail) ID() string { return detail.Name }

func (detail messageDetail) Blocks(docs bool) []Block {
	labels := []Label{{"Message", detail.Name}, {"Used as", joined(detail.UsedAs)}}
	return []Block{
		{Labels: docLabels(labels, docs, detail.Doc)},
		{Title: "Fields", Table: fieldTable(detail.Fields, docs)},
		endpointsBlock("Used by", detail.Endpoints),
	}
}
