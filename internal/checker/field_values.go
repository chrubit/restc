// SPDX-License-Identifier: GPL-3.0-or-later

package checker

import (
	"fmt"

	"github.com/chrubit/restc/internal/ast"
	"github.com/chrubit/restc/internal/validation"
)

// checkDefault records the default when the field can have one and the value fits.
func (c *Checker) checkDefault(field *ast.Field) {
	property := findProperty(field.Properties, DEFAULT_KEY)
	if property == nil {
		return
	}
	if field.Required {
		c.report(property.Pos, ErrDefaultOnRequired, field.Name)
		return
	}
	if c.holdsPersonalDocument(field) {
		c.report(property.Pos, ErrDefaultNotAllowed, field.Name, personalDefaultReason)
		return
	}

	fieldType := c.program.links.fieldTypes[field]
	if fieldType == nil {
		return
	}
	if !isPlainValue(fieldType) {
		c.report(property.Pos, ErrDefaultNotAllowed, field.Name, fmt.Sprintf(defaultTypeReason, typeText(fieldType)))
		return
	}
	if value, valid := c.checkFieldLiteral(field, *property, fieldType); valid {
		c.program.values.defaults[field] = value
	}
}

// holdsPersonalDocument reports a format that identifies a person. It needs the validations
// to be checked first.
func (c *Checker) holdsPersonalDocument(field *ast.Field) bool {
	for _, rule := range c.program.values.validations[field] {
		format, _ := rule.Value.(string)
		if rule.Name == validation.FORMAT && validation.IsPersonalFormat(format) {
			return true
		}
	}
	return false
}

// checkExample records the example when the value fits the field.
func (c *Checker) checkExample(field *ast.Field) {
	property := findProperty(field.Properties, EXAMPLE_KEY)
	fieldType := c.program.links.fieldTypes[field]
	if property == nil || fieldType == nil {
		return
	}
	if !hasExampleLiteral(fieldType) {
		block := fmt.Sprintf(typedFieldDescription, field.Name, typeText(fieldType))
		c.report(property.Pos, ErrUnknownProperty, EXAMPLE_KEY, block)
		return
	}
	if !c.checkListNotEmpty(property.Key, property.Value) {
		return
	}
	if value, valid := c.checkFieldLiteral(field, *property, fieldType); valid {
		c.program.values.examples[field] = value
	}
}

// hasExampleLiteral reports whether an example of the type can be written.
func hasExampleLiteral(fieldType *resolvedType) bool {
	if fieldType.kind == LIST_KIND {
		fieldType = fieldType.elem
	}
	return fieldType.kind == SCALAR_KIND || fieldType.kind == ENUM_KIND
}

// checkFieldLiteral checks a default or example against the type and the validations.
func (c *Checker) checkFieldLiteral(
	field *ast.Field, property ast.Property, fieldType *resolvedType,
) (any, bool) {
	value, matches := convertLiteral(property.Value, fieldType)
	if !matches {
		c.report(property.Value.Pos, ErrLiteralTypeMismatch,
			property.Key, field.Name, typeText(fieldType), property.Value.String())
		return nil, false
	}
	// No value can pass contradicting validations, and those are already reported.
	if c.program.values.conflicting[field] {
		return value, true
	}
	return value, c.checkPassesValidations(field, property, value)
}

// checkPassesValidations reports every validation the value fails.
func (c *Checker) checkPassesValidations(field *ast.Field, property ast.Property, value any) bool {
	target := elementTarget(c.program.links.fieldTypes[field])
	passes := true
	for _, rule := range c.program.values.validations[field] {
		if !satisfies(rule, target, value) {
			problem := fmt.Sprintf(failedValueProblem, property.Key, property.Value.String())
			c.report(property.Value.Pos, ErrInvalidValidationValue, rule.Name, problem)
			passes = false
		}
	}
	return passes
}

// satisfies applies element rules to each item of a list, and list rules to the list.
func satisfies(rule validation.Validation, target validation.Target, value any) bool {
	items, isList := value.([]any)
	if !isList || rule.Level != validation.ELEMENT_LEVEL {
		return validation.Evaluate(rule, target, value)
	}
	for _, item := range items {
		if !validation.Evaluate(rule, target, item) {
			return false
		}
	}
	return true
}
