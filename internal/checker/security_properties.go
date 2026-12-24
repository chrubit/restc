// SPDX-License-Identifier: GPL-3.0-or-later

package checker

import (
	"slices"
	"strings"

	"github.com/chrubit/restc/internal/ast"
)

// The accepted values of in and format.
var (
	apiKeyLocations = []string{"header", "query", "cookie"}
	bearerFormats   = []string{"jwt", "opaque"}
)

// checkSecurityProperties checks every security block.
func (c *Checker) checkSecurityProperties() {
	for _, security := range c.program.securities {
		c.checkSecurityBlock(security)
	}
}

// checkSecurityBlock applies the key table of the block type.
func (c *Checker) checkSecurityBlock(security *ast.Security) {
	table, knownType := securityTables[securityType(security)]
	if !knownType {
		table = unknownSecurityTable
	}
	block := describe("security", security.Name)
	accepted := c.checkTable(security.Pos, block, security.Properties, table)

	c.checkSecurityType(accepted)
	c.checkOneOfNames(accepted, IN_KEY, apiKeyLocations)
	c.checkOneOfNames(accepted, FORMAT_KEY, bearerFormats)
	c.checkScopes(accepted)
}

// securityType returns the written type, or "" when there is none to read.
func securityType(security *ast.Security) string {
	written := findProperty(security.Properties, TYPE_KEY)
	if written == nil || !isIdent(written.Value) {
		return ""
	}
	return written.Value.Text
}

// checkSecurityType rejects an unsupported type.
func (c *Checker) checkSecurityType(accepted map[string]ast.Property) {
	written, found := accepted[TYPE_KEY]
	if found && !slices.Contains(securityTypes, written.Value.Text) {
		c.report(written.Value.Pos, ErrUnknownSecurityType, written.Value.Text, strings.Join(securityTypes, ", "))
	}
}

// checkOneOfNames rejects a word outside the allowed list.
func (c *Checker) checkOneOfNames(accepted map[string]ast.Property, key string, allowed []string) {
	property, found := accepted[key]
	if found && !slices.Contains(allowed, property.Value.Text) {
		c.report(property.Value.Pos, ErrPropertyValueInvalid,
			property.Value.Text, key, strings.Join(allowed, ", "))
	}
}

// checkScopes checks the scopes a scheme declares.
func (c *Checker) checkScopes(accepted map[string]ast.Property) {
	scopes, found := accepted[SCOPES_KEY]
	if !found {
		return
	}
	c.checkScopeShapes(scopes)
	c.checkItemsUnique(scopes)
}
