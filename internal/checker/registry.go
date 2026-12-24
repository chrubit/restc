// SPDX-License-Identifier: GPL-3.0-or-later

package checker

import (
	"github.com/chrubit/restc/internal/ast"
	"github.com/chrubit/restc/internal/validation"
)

// buildValidationRegistry adds the custom validations to the built-in ones.
func (c *Checker) buildValidationRegistry() {
	c.validations = validation.NewRegistry()
	for _, block := range c.program.validations {
		for index := range block.Fields {
			c.validations.Register(c.customDefinition(&block.Fields[index]))
		}
	}
}

// customDefinition describes a declared validation. A broken one accepts anything, to avoid
// follow-on errors on the fields that use it.
func (c *Checker) customDefinition(field *ast.Field) validation.Definition {
	broken := validation.Definition{Name: field.Name, Targets: validation.ALL_TARGET, Param: validation.ANY_PARAM}

	fieldType := c.program.links.fieldTypes[field]
	targets, validTargets := appliesToTargets(field)
	if fieldType == nil || !validTargets {
		return broken
	}

	definition := validation.Definition{
		Name:       field.Name,
		Targets:    targets,
		Param:      validation.CUSTOM_PARAM,
		Docs:       field.Doc,
		CustomType: fieldType.name,
	}
	if fieldType.kind == LIST_KIND {
		definition.CustomType = fieldType.elem.name
		definition.CustomList = true
	}
	if message := findProperty(field.Properties, MESSAGE_KEY); message != nil {
		definition.Message = stringValue(message.Value)
	}
	return definition
}

// appliesToTargets combines the applies_to words. The result is false when the list is
// missing or invalid.
func appliesToTargets(field *ast.Field) (validation.Target, bool) {
	appliesTo := findProperty(field.Properties, APPLIES_TO_KEY)
	if appliesTo == nil || appliesToProblem(appliesTo.Value) != "" {
		return 0, false
	}
	var targets validation.Target
	for _, word := range appliesTo.Value.Items {
		target, _ := validation.ParseTargets(word.Text)
		targets |= target
	}
	return targets, true
}
