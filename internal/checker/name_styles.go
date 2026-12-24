// SPDX-License-Identifier: GPL-3.0-or-later

package checker

import (
	"regexp"
	"strings"

	"github.com/chrubit/restc/internal/ast"
	"github.com/chrubit/restc/internal/token"
)

// The accepted spellings of names. PascalCase also forbids two capitals in a row, so
// acronyms are written as words.
var (
	pascalCasePattern     = regexp.MustCompile(`^[A-Z][a-z0-9]*([A-Z][a-z0-9]*)*$`)
	consecutiveCapitals   = regexp.MustCompile(`[A-Z]{2}`)
	snakeCasePattern      = regexp.MustCompile(`^[a-z][a-z0-9]*(_[a-z0-9]+)*$`)
	screamingSnakePattern = regexp.MustCompile(`^[A-Z][A-Z0-9]*(_[A-Z0-9]+)*$`)
)

// isPascalCase reports whether name is written like UserId.
func isPascalCase(name string) bool {
	return pascalCasePattern.MatchString(name) && !consecutiveCapitals.MatchString(name)
}

// isErrorName reports whether name is Err followed by PascalCase.
func isErrorName(name string) bool {
	rest, prefixed := strings.CutPrefix(name, errorNamePrefix)
	return prefixed && isPascalCase(rest)
}

// checkNameStyles holds every declared name to one spelling, so generators can convert names
// reliably.
func (c *Checker) checkNameStyles() {
	c.checkDeclarationStyles()
	c.checkFieldStyles()
	c.checkEnumMemberStyles()
	c.checkEndpointStyles()
}

// checkDeclarationStyles applies checkDeclarationStyle to every declaration.
func (c *Checker) checkDeclarationStyles() {
	for _, declaration := range c.program.declarations {
		c.checkDeclarationStyle(declaration)
	}
}

// checkDeclarationStyle skips reserved names, so one name gets one complaint.
func (c *Checker) checkDeclarationStyle(declaration ast.Declaration) {
	// A reserved name has one problem already.
	if c.reservedAs(declaration) != "" {
		return
	}

	name, kind, pos := describeDeclaration(declaration)
	if kind == ERROR_SYMBOL {
		c.checkErrorNameStyle(name, pos)
		return
	}
	c.checkPascalCase(name, pos)
}

// checkErrorNameStyle requires the Err prefix.
func (c *Checker) checkErrorNameStyle(name string, pos token.Pos) {
	if !isErrorName(name) {
		c.report(pos, ErrInvalidNameStyle, name, errorNameStyle)
	}
}

// checkPascalCase is for declarations and endpoints.
func (c *Checker) checkPascalCase(name string, pos token.Pos) {
	if !isPascalCase(name) {
		c.report(pos, ErrInvalidNameStyle, name, pascalCaseStyle)
	}
}

// checkFieldStyles requires snake_case field names.
func (c *Checker) checkFieldStyles() {
	for _, declaration := range c.program.fieldDeclarations() {
		for _, field := range declaration.Fields {
			c.checkSnakeCase(field.Name, field.Pos)
		}
	}
}

// checkSnakeCase reports a name that is not snake_case.
func (c *Checker) checkSnakeCase(name string, pos token.Pos) {
	if !snakeCasePattern.MatchString(name) {
		c.report(pos, ErrInvalidNameStyle, name, snakeCaseStyle)
	}
}

// checkEnumMemberStyles requires SCREAMING_SNAKE enum values.
func (c *Checker) checkEnumMemberStyles() {
	for _, enum := range c.program.enums {
		for _, member := range enum.Members {
			c.checkScreamingSnake(member.Name, member.Pos)
		}
	}
}

// checkScreamingSnake reports a name that is not SCREAMING_SNAKE.
func (c *Checker) checkScreamingSnake(name string, pos token.Pos) {
	if !screamingSnakePattern.MatchString(name) {
		c.report(pos, ErrInvalidNameStyle, name, screamingSnakeStyle)
	}
}

// checkEndpointStyles requires PascalCase endpoint names.
func (c *Checker) checkEndpointStyles() {
	for _, resource := range c.program.resources {
		for _, endpoint := range resource.Endpoints {
			c.checkPascalCase(endpoint.Name, endpoint.Pos)
		}
	}
}
