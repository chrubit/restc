// SPDX-License-Identifier: GPL-3.0-or-later

package inspector

import (
	"slices"

	"github.com/chrubit/restc/model"
)

// nameSet holds declaration names, which are unique across messages, unions and enums.
type nameSet map[string]bool

// reachable collects what the request and response of an endpoint lead to through fields,
// list elements, map values and union members.
func (x *Index) reachable(found endpoint) nameSet {
	reached := nameSet{}
	if found.Request != nil {
		x.reach(*found.Request, reached)
	}
	if found.Response != nil {
		x.reach(found.Response.Type, reached)
	}
	return reached
}

// reach adds the declaration behind a type and everything inside it. A declaration is
// followed once, since types may refer to themselves.
func (x *Index) reach(reference model.TypeRef, reached nameSet) {
	leaf := leafType(reference)
	switch leaf.Kind {
	case messageKind, unionKind, enumKind:
	default:
		return
	}
	if reached[leaf.Name] {
		return
	}
	reached[leaf.Name] = true
	for _, field := range x.fieldsOf(leaf) {
		x.reach(field.Type, reached)
	}
}

// fieldsOf returns the fields of a message or the members of a union.
func (x *Index) fieldsOf(leaf model.TypeRef) []model.Field {
	switch leaf.Kind {
	case messageKind:
		return x.messages[leaf.Name].Fields
	case unionKind:
		return x.unions[leaf.Name].Members
	default:
		return nil
	}
}

// endpointsReaching returns the endpoints whose request or response lead to the declaration.
func (x *Index) endpointsReaching(name string) []string {
	return x.endpointsWhere(func(found endpoint) bool { return x.reached[found.id()][name] })
}

// isReachedBy reports whether the endpoint leads to the declaration, or none is wanted.
func (x *Index) isReachedBy(name, endpointName string) bool {
	return endpointName == "" || x.reached[endpointName][name]
}

// allFields returns the fields of every message.
func (x *Index) allFields() []model.Field {
	var fields []model.Field
	for _, message := range x.model.Messages {
		fields = append(fields, message.Fields...)
	}
	return fields
}

// usesValidation reports whether one of the fields has the validation.
func usesValidation(fields []model.Field, name string) bool {
	return slices.ContainsFunc(fields, func(field model.Field) bool {
		return slices.ContainsFunc(field.Validations, func(rule model.Validation) bool { return rule.Name == name })
	})
}
