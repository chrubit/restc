// SPDX-License-Identifier: GPL-3.0-or-later

package inspector

import (
	"strings"

	"github.com/chrubit/restc/model"
)

// fieldView is one field of a message.
type fieldView struct {
	Name        string             `json:"name"`
	Type        string             `json:"type"`
	Required    bool               `json:"required"`
	Via         string             `json:"via"`
	WireName    string             `json:"wire_name"`
	Default     any                `json:"default"`
	Validations []model.Validation `json:"validations"`
	Doc         string             `json:"doc"`
}

// memberView is one member of a union.
type memberView struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Terminal bool   `json:"terminal"`
	IsError  bool   `json:"is_error"`
	Doc      string `json:"doc"`
}

func fieldViews(fields []model.Field) []fieldView {
	views := []fieldView{}
	for _, field := range fields {
		wireName := field.WireName
		if wireName == "" {
			wireName = field.Name
		}
		views = append(views, fieldView{
			Name:        field.Name,
			Type:        typeText(field.Type),
			Required:    field.Required,
			Via:         field.Via,
			WireName:    wireName,
			Default:     field.Default,
			Validations: nonNil(field.Validations),
			Doc:         field.Doc,
		})
	}
	return views
}

func memberViews(members []model.Field) []memberView {
	views := []memberView{}
	for _, member := range members {
		views = append(views, memberView{
			Name:     member.Name,
			Type:     typeText(member.Type),
			Terminal: member.Terminal,
			IsError:  member.IsError,
			Doc:      member.Doc,
		})
	}
	return views
}

func fieldTable(fields []fieldView, docs bool) *Table {
	table := Table{Header: []string{"FIELD", "TYPE", "REQUIRED", "VIA", "WIRE NAME", "DEFAULT", "VALIDATIONS"}}
	var rowDocs []string
	for _, field := range fields {
		table.Rows = append(table.Rows, []string{
			field.Name, field.Type, yesNo(field.Required), field.Via, field.WireName,
			valueText(field.Default), validationText(field.Validations),
		})
		rowDocs = append(rowDocs, field.Doc)
	}
	return withDocColumn(table, docs, rowDocs)
}

func memberTable(members []memberView, docs bool) *Table {
	table := Table{Header: []string{"MEMBER", "TYPE", "TERMINAL", "ERROR"}}
	var rowDocs []string
	for _, member := range members {
		table.Rows = append(table.Rows, []string{member.Name, member.Type, yesNo(member.Terminal), yesNo(member.IsError)})
		rowDocs = append(rowDocs, member.Doc)
	}
	return withDocColumn(table, docs, rowDocs)
}

func validationText(validations []model.Validation) string {
	texts := make([]string, len(validations))
	for position, rule := range validations {
		texts[position] = rule.Name + "=" + valueText(rule.Value)
	}
	return strings.Join(texts, ", ")
}
