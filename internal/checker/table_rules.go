// SPDX-License-Identifier: GPL-3.0-or-later

package checker

import (
	"slices"

	"github.com/chrubit/restc/internal/ast"
	"github.com/chrubit/restc/internal/token"
)

// firstProperties keeps the first use of each key, since repeats are reported on their own.
func firstProperties(properties []ast.Property) []ast.Property {
	seen := map[string]bool{}
	var first []ast.Property
	for _, property := range properties {
		if !seen[property.Key] {
			seen[property.Key] = true
			first = append(first, property)
		}
	}
	return first
}

// checkTable applies a key table to a block and returns only the properties that are allowed
// and well formed. Read values from the result so broken ones are not judged twice.
func (c *Checker) checkTable(
	owner token.Pos, block string, properties []ast.Property, table []propertySpec,
) map[string]ast.Property {
	accepted := map[string]ast.Property{}
	for _, property := range firstProperties(properties) {
		spec, known := findSpec(table, property.Key)
		if !known {
			c.report(property.Pos, ErrUnknownProperty, property.Key, block)
			continue
		}
		if spec.replacedBy != "" {
			c.report(property.Pos, ErrReplacedProperty, property.Key, block, spec.replacedBy)
			continue
		}
		if c.checkValueKind(property, spec.kind) {
			accepted[property.Key] = property
		}
	}
	c.checkRequiredProperties(owner, block, properties, table)
	return accepted
}

// findSpec returns the table entry for a key.
func findSpec(table []propertySpec, key string) (propertySpec, bool) {
	index := slices.IndexFunc(table, func(spec propertySpec) bool { return spec.key == key })
	if index < 0 {
		return propertySpec{}, false
	}
	return table[index], true
}

// checkRequiredProperties reports required keys that are not written at all, not even under
// the key they replace.
func (c *Checker) checkRequiredProperties(
	owner token.Pos, block string, properties []ast.Property, table []propertySpec,
) {
	for _, spec := range table {
		if spec.required && findProperty(properties, spec.key) == nil && !isWrittenAsReplaced(properties, table, spec.key) {
			c.report(owner, ErrMissingProperty, spec.key, block)
		}
	}
}

// isWrittenAsReplaced reports a block that sets a key under the one it replaces, which is
// already reported.
func isWrittenAsReplaced(properties []ast.Property, table []propertySpec, key string) bool {
	return slices.ContainsFunc(table, func(spec propertySpec) bool {
		return spec.replacedBy == key && findProperty(properties, spec.key) != nil
	})
}

// checkValueKind reports a value of the wrong shape and returns false for it.
func (c *Checker) checkValueKind(property ast.Property, kind valueKind) bool {
	value := property.Value
	switch kind {
	case STRING_VALUE:
		return c.checkScalarKind(property, token.STRING, stringValueDescription)
	case TEXT_VALUE:
		return c.checkScalarKind(property, token.STRING, stringValueDescription) && c.checkNotBlank(property)
	case IDENT_VALUE:
		return c.checkScalarKind(property, token.IDENT, identValueDescription)
	case INT_VALUE:
		return c.checkScalarKind(property, token.INT, integerValueDescription)
	case STRING_LIST_VALUE:
		return c.checkListKind(property.Key, value, token.STRING, stringListDescription)
	case IDENT_LIST_VALUE:
		return c.checkListKind(property.Key, value, token.IDENT, identListDescription)
	default:
		return true
	}
}

// checkScalarKind requires a single value of one kind.
func (c *Checker) checkScalarKind(property ast.Property, kind token.Kind, expected string) bool {
	value := property.Value
	if value.IsList || value.Kind != kind {
		c.report(value.Pos, ErrPropertyValueKind, property.Key, expected, describeValue(value))
		return false
	}
	return true
}

// checkNotBlank rejects an empty string.
func (c *Checker) checkNotBlank(property ast.Property) bool {
	if property.Value.Text == "" {
		c.report(property.Value.Pos, ErrPropertyValueInvalid, "", property.Key, nonEmptyStringExpectation)
		return false
	}
	return true
}

// checkListKind requires a non-empty list whose items are all of one kind.
func (c *Checker) checkListKind(key string, value ast.Value, kind token.Kind, expected string) bool {
	if !value.IsList {
		c.report(value.Pos, ErrPropertyValueKind, key, expected, describeValue(value))
		return false
	}
	if !c.checkListNotEmpty(key, value) {
		return false
	}
	for _, item := range value.Items {
		if item.IsList || item.Kind != kind {
			c.report(item.Pos, ErrPropertyValueKind, key, expected, describeValue(item))
			return false
		}
	}
	return true
}

// checkListNotEmpty rejects [] and accepts values that are not lists.
func (c *Checker) checkListNotEmpty(key string, value ast.Value) bool {
	if value.IsList && len(value.Items) == 0 {
		c.report(value.Pos, ErrEmptyList, key)
		return false
	}
	return true
}

// describeValue names the shape of a written value for a message.
func describeValue(value ast.Value) string {
	if value.IsList {
		return listValueDescription
	}
	switch value.Kind {
	case token.STRING:
		return stringValueDescription
	case token.IDENT:
		return identValueDescription
	case token.INT:
		return integerValueDescription
	case token.FLOAT:
		return floatValueDescription
	case token.BOOL:
		return booleanValueDescription
	default:
		return unknownValueDescription
	}
}

// checkItemsUnique rejects a repeated list item.
func (c *Checker) checkItemsUnique(property ast.Property) {
	seen := map[string]bool{}
	for _, item := range property.Value.Items {
		if seen[item.Text] {
			c.report(item.Pos, ErrDuplicateListItem, item.Text, property.Key)
		}
		seen[item.Text] = true
	}
}
