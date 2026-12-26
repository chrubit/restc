// SPDX-License-Identifier: GPL-3.0-or-later

package inspector

import (
	"slices"

	"github.com/chrubit/restc/model"
)

// The kinds of a validator.
const (
	builtinKind = "builtin"
	customKind  = "custom"
)

func validatorSubject() Subject {
	return Subject{
		Name:    "validators",
		Filters: []string{BUILTIN_FILTER, CUSTOM_FILTER},
		List:    listValidators,
		Names:   (*Index).validatorNames,
		Find:    findValidator,
	}
}

type validatorRow struct {
	Name      string   `json:"name"`
	Kind      string   `json:"kind"`
	AppliesTo []string `json:"applies_to"`
	Message   string   `json:"message"`
	UsedBy    int      `json:"used_by"`
}

func (row validatorRow) ID() string { return row.Name }

func (row validatorRow) Columns() []Column {
	return []Column{
		column("NAME", row.Name),
		column("KIND", row.Kind),
		column("APPLIES TO", row.AppliesTo...),
		wideColumn("MESSAGE", row.Message),
		column("USED BY", count(row.UsedBy)),
	}
}

// validatorNames are the custom validations and the built-in ones that fields use.
func (x *Index) validatorNames() []string {
	var names []string
	for _, definition := range x.model.Validations {
		names = append(names, definition.Name)
	}
	for _, field := range x.allFields() {
		for _, rule := range field.Validations {
			names = append(names, rule.Name)
		}
	}
	return sortedSet(names)
}

// customDefinition returns the declaration of a custom validation, or nil for a built-in one.
func (x *Index) customDefinition(name string) *model.ValidationDef {
	position := slices.IndexFunc(x.model.Validations, func(definition model.ValidationDef) bool {
		return definition.Name == name
	})
	if position < 0 {
		return nil
	}
	return &x.model.Validations[position]
}

func (x *Index) endpointsValidating(name string) []string {
	return x.endpointsWhere(func(found endpoint) bool {
		for _, message := range x.model.Messages {
			if x.reached[found.id()][message.Name] && usesValidation(message.Fields, name) {
				return true
			}
		}
		return false
	})
}

// validatorRow describes a built-in validation by its name, which is all the model says.
func (x *Index) validatorRow(name string) validatorRow {
	row := validatorRow{
		Name:      name,
		Kind:      builtinKind,
		AppliesTo: []string{},
		Message:   name,
		UsedBy:    len(x.endpointsValidating(name)),
	}
	if definition := x.customDefinition(name); definition != nil {
		row.Kind, row.AppliesTo, row.Message = customKind, nonNil(definition.AppliesTo), definition.Message
	}
	return row
}

func listValidators(index *Index, filter Filter) List {
	var rows []validatorRow
	for _, name := range index.validatorNames() {
		row := index.validatorRow(name)
		if (!filter.Builtin || row.Kind == builtinKind) && (!filter.Custom || row.Kind == customKind) {
			rows = append(rows, row)
		}
	}
	return newList(rows)
}

type validatorDetail struct {
	validatorRow
	Argument  string   `json:"argument"`
	Fields    []string `json:"fields"`
	Endpoints []string `json:"endpoints"`
	Doc       string   `json:"doc"`
}

func findValidator(index *Index, name string) Detail {
	detail := validatorDetail{
		validatorRow: index.validatorRow(name),
		Fields:       []string{},
		Endpoints:    index.endpointsValidating(name),
	}
	if definition := index.customDefinition(name); definition != nil {
		detail.Argument, detail.Doc = typeText(definition.Type), definition.Doc
	}
	for _, message := range index.model.Messages {
		for _, field := range message.Fields {
			if usesValidation([]model.Field{field}, name) {
				detail.Fields = append(detail.Fields, message.Name+endpointSeparator+field.Name)
			}
		}
	}
	slices.Sort(detail.Fields)
	return detail
}

func (detail validatorDetail) Blocks(docs bool) []Block {
	labels := []Label{
		{"Validator", detail.Name},
		{"Kind", detail.Kind},
		{"Applies to", joined(detail.AppliesTo)},
		{"Argument", detail.Argument},
		{"Message", detail.Message},
	}
	fields := &Table{Header: []string{"FIELD"}}
	for _, field := range detail.Fields {
		fields.Rows = append(fields.Rows, []string{field})
	}
	return []Block{
		{Labels: docLabels(labels, docs, detail.Doc)},
		{Title: "Fields", Table: fields},
		endpointsBlock("Used by", detail.Endpoints),
	}
}
