// SPDX-License-Identifier: GPL-3.0-or-later

package checker

import "github.com/chrubit/restc/internal/ast"

// checkMiddlewareParams checks every parameter declared by a middleware.
func (c *Checker) checkMiddlewareParams() {
	for _, middleware := range c.program.middlewares {
		for index := range middleware.Fields {
			c.checkMiddlewareParam(&middleware.Fields[index])
		}
	}
}

// checkMiddlewareParam allows only a default on a parameter.
func (c *Checker) checkMiddlewareParam(field *ast.Field) {
	c.checkMiddlewareParamNotRequired(field)
	for _, property := range firstProperties(field.Properties) {
		if property.Key != DEFAULT_KEY {
			c.report(property.Pos, ErrUnknownProperty, property.Key, describe("middleware field", field.Name))
			continue
		}
		c.checkMiddlewareDefault(field, property)
	}
}

// checkMiddlewareParamNotRequired rejects "!": a parameter without a default is already
// required.
func (c *Checker) checkMiddlewareParamNotRequired(field *ast.Field) {
	if field.Required {
		c.report(field.Pos, ErrMiddlewareFieldRequired, field.Name)
	}
}

// checkMiddlewareDefault records the default when it matches the parameter type.
func (c *Checker) checkMiddlewareDefault(field *ast.Field, property ast.Property) {
	fieldType := c.program.links.fieldTypes[field]
	if fieldType == nil || !c.checkListNotEmpty(property.Key, property.Value) {
		return
	}
	value, matches := convertLiteral(property.Value, fieldType)
	if !matches {
		c.report(property.Value.Pos, ErrLiteralTypeMismatch,
			DEFAULT_KEY, field.Name, typeText(fieldType), property.Value.String())
		return
	}
	c.program.values.defaults[field] = value
}

// checkUseProperties checks every use line against its middleware.
func (c *Checker) checkUseProperties() {
	for _, block := range c.program.blocks() {
		for _, use := range block.Uses {
			c.checkUse(use)
		}
	}
}

// checkUse checks the written and the missing parameters of one use line.
func (c *Checker) checkUse(use ast.Use) {
	middleware := c.program.links.uses[use.Pos]
	if middleware == nil {
		return
	}
	for _, property := range firstProperties(use.Properties) {
		c.checkUseParam(use, middleware, property)
	}
	c.checkRequiredParams(use, middleware)
}

// checkUseParam records a written parameter when the middleware has it and the type fits.
func (c *Checker) checkUseParam(use ast.Use, middleware *ast.Message, property ast.Property) {
	field := findField(middleware, property.Key)
	if field == nil {
		c.report(property.Pos, ErrUnknownProperty, property.Key, describe("use", use.Name))
		return
	}
	fieldType := c.program.links.fieldTypes[field]
	if fieldType == nil || !c.checkListNotEmpty(property.Key, property.Value) {
		return
	}
	value, matches := convertLiteral(property.Value, fieldType)
	if !matches {
		c.report(property.Value.Pos, ErrPropertyValueKind, property.Key, typeText(fieldType), property.Value.String())
		return
	}
	c.program.values.addUseParam(use.Pos, property.Key, value)
}

// checkRequiredParams reports parameters that have no default and are not given.
func (c *Checker) checkRequiredParams(use ast.Use, middleware *ast.Message) {
	for index := range middleware.Fields {
		field := &middleware.Fields[index]
		broken := c.program.links.fieldTypes[field] == nil
		hasDefault := findProperty(field.Properties, DEFAULT_KEY) != nil
		if !broken && !hasDefault && findProperty(use.Properties, field.Name) == nil {
			c.report(use.Pos, ErrMissingProperty, field.Name, describe("use", use.Name))
		}
	}
}

// findField returns the first field with the name, or nil.
func findField(declaration *ast.Message, name string) *ast.Field {
	for index := range declaration.Fields {
		if declaration.Fields[index].Name == name {
			return &declaration.Fields[index]
		}
	}
	return nil
}

// checkValidationFieldProperties checks the keys of every custom validation declaration.
func (c *Checker) checkValidationFieldProperties() {
	for _, block := range c.program.validations {
		for _, field := range block.Fields {
			c.checkTable(field.Pos, describe("validation field", field.Name), field.Properties, validationFieldTable)
		}
	}
}
