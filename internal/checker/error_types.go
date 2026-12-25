// SPDX-License-Identifier: GPL-3.0-or-later

package checker

import "github.com/chrubit/restc/internal/ast"

// typeOwner is the error that holds a type, and where it got it.
type typeOwner struct {
	errorName string
	location  string
}

// checkErrorTypesUnique keeps types distinct, so a client can tell errors apart by type.
func (c *Checker) checkErrorTypesUnique() {
	owners := c.keptBuiltinTypes()
	for _, declared := range c.program.errors {
		c.checkDeclaredTypeUnique(declared, owners)
	}
}

// keptBuiltinTypes returns the built-in types that no override replaces.
func (c *Checker) keptBuiltinTypes() map[string]typeOwner {
	owners := map[string]typeOwner{}
	for _, builtin := range builtinErrors {
		if !c.overridesType(builtin.name) {
			owners[builtin.typeToken()] = typeOwner{builtin.name, builtinLocation}
		}
	}
	return owners
}

// overridesType reports whether the program gives a built-in error another type.
func (c *Checker) overridesType(errorName string) bool {
	override, declared := c.symbols.find(errorName).declaration.(*ast.Error)
	return declared && findProperty(override.Properties, TYPE_KEY) != nil
}

// checkDeclaredTypeUnique claims the type of one error. Broken types and repeated error
// names are skipped because they are reported elsewhere.
func (c *Checker) checkDeclaredTypeUnique(declared *ast.Error, owners map[string]typeOwner) {
	written := findProperty(declared.Properties, TYPE_KEY)
	if written == nil || !isErrorType(written.Value) || c.symbols.find(declared.Name).declaration != declared {
		return
	}

	first, taken := owners[written.Value.Text]
	if !taken {
		owners[written.Value.Text] = typeOwner{declared.Name, c.positionOf(written.Value.Pos).String()}
		return
	}
	c.report(written.Value.Pos, ErrDuplicateErrorType, written.Value.Text, first.errorName, first.location)
}
