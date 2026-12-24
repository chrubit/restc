// SPDX-License-Identifier: GPL-3.0-or-later

package checker

import "github.com/chrubit/restc/internal/ast"

// codeOwner is the error that holds a code, and where it got it.
type codeOwner struct {
	errorName string
	location  string
}

// checkErrorCodesUnique keeps codes distinct, so a client can tell errors apart by code.
func (c *Checker) checkErrorCodesUnique() {
	owners := c.keptBuiltinCodes()
	for _, declared := range c.program.errors {
		c.checkDeclaredCodeUnique(declared, owners)
	}
}

// keptBuiltinCodes returns the built-in codes that no override replaces.
func (c *Checker) keptBuiltinCodes() map[string]codeOwner {
	owners := map[string]codeOwner{}
	for _, builtin := range builtinErrors {
		if !c.overridesCode(builtin.name) {
			owners[builtin.code()] = codeOwner{builtin.name, builtinLocation}
		}
	}
	return owners
}

// overridesCode reports whether the program gives a built-in error another code.
func (c *Checker) overridesCode(errorName string) bool {
	override, declared := c.symbols.find(errorName).declaration.(*ast.Error)
	return declared && findProperty(override.Properties, CODE_KEY) != nil
}

// checkDeclaredCodeUnique claims the code of one error. Broken codes and repeated error
// names are skipped because they are reported elsewhere.
func (c *Checker) checkDeclaredCodeUnique(declared *ast.Error, owners map[string]codeOwner) {
	code := findProperty(declared.Properties, CODE_KEY)
	if code == nil || !isErrorCode(code.Value) || c.symbols.find(declared.Name).declaration != declared {
		return
	}

	first, taken := owners[code.Value.Text]
	if !taken {
		owners[code.Value.Text] = codeOwner{declared.Name, c.positionOf(code.Value.Pos).String()}
		return
	}
	c.report(code.Value.Pos, ErrDuplicateErrorCode, code.Value.Text, first.errorName, first.location)
}
