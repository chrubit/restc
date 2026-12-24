// SPDX-License-Identifier: GPL-3.0-or-later

package checker

import (
	"strconv"

	"github.com/chrubit/restc/internal/ast"
)

// An error status must be a client or server error.
const (
	minErrorStatus = 400
	maxErrorStatus = 599
)

// checkErrorProperties checks every declared error.
func (c *Checker) checkErrorProperties() {
	for _, declared := range c.program.errors {
		c.checkErrorDeclaration(declared)
	}
}

// checkErrorDeclaration applies the rules for a fresh error or for an override.
func (c *Checker) checkErrorDeclaration(declared *ast.Error) {
	builtin, isOverride := findBuiltinError(declared.Name)
	table := newErrorTable
	if isOverride {
		table = errorOverrideTable
	}
	block := describe("error", declared.Name)
	accepted := c.checkTable(declared.Pos, block, declared.Properties, table)

	c.checkCodeShape(accepted)
	if isOverride {
		c.checkBuiltinStatus(accepted, builtin)
		return
	}
	c.checkStatusRange(accepted)
}

// checkCodeShape requires codes written like NOT_FOUND.
func (c *Checker) checkCodeShape(accepted map[string]ast.Property) {
	code, found := accepted[CODE_KEY]
	if found && !isErrorCode(code.Value) {
		c.report(code.Value.Pos, ErrInvalidErrorCode, code.Value.Text)
	}
}

// checkStatusRange keeps the status within 400 to 599.
func (c *Checker) checkStatusRange(accepted map[string]ast.Property) {
	status, value, found := c.writtenStatus(accepted)
	if found && (status < minErrorStatus || status > maxErrorStatus) {
		c.report(value.Pos, ErrInvalidStatus, status)
	}
}

// checkBuiltinStatus keeps the status of a built-in error, which its name promises.
func (c *Checker) checkBuiltinStatus(accepted map[string]ast.Property, builtin builtinError) {
	status, value, found := c.writtenStatus(accepted)
	if found && status != builtin.status {
		c.report(value.Pos, ErrBuiltinStatusChanged, builtin.name, builtin.status, status)
	}
}

// writtenStatus returns the status number and its value. The result is false when there is
// none to judge.
func (c *Checker) writtenStatus(accepted map[string]ast.Property) (int, ast.Value, bool) {
	property, found := accepted[STATUS_KEY]
	if !found {
		return 0, ast.Value{}, false
	}
	status, err := strconv.Atoi(property.Value.Text)
	if err != nil {
		c.report(property.Value.Pos, ErrPropertyValueInvalid, property.Value.Text, STATUS_KEY, errorStatusExpectation)
		return 0, ast.Value{}, false
	}
	return status, property.Value, true
}

// checkYieldProperties checks the overrides on yields lines. Their codes may repeat.
func (c *Checker) checkYieldProperties() {
	for _, block := range c.program.blocks() {
		for _, yield := range block.Yields {
			accepted := c.checkTable(yield.Pos, describe("yields", yield.Name), yield.Properties, yieldTable)
			c.checkCodeShape(accepted)
		}
	}
}
