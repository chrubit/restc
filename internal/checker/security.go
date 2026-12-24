// SPDX-License-Identifier: GPL-3.0-or-later

package checker

import (
	"context"
	"slices"

	"github.com/chrubit/restc/internal/ast"
)

// CheckSecurity checks that the security settings fit together. It needs the results of
// CheckReferences.
func (c *Checker) CheckSecurity(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	c.checkSecurityBlocksExist()
	c.checkServiceSchema()
	c.checkRequiredScopes()
	return nil
}

// checkSecurityBlocksExist warns that without any scheme every endpoint denies access.
func (c *Checker) checkSecurityBlocksExist() {
	if len(c.program.securities) > 0 {
		return
	}
	pos := c.startOfProgram()
	if service := c.program.service(); service != nil {
		pos = service.Pos
	}
	c.report(pos, WarnNoSecurityBlocks)
}

// checkServiceSchema requires the service to choose a scheme once any is declared, so every
// endpoint inherits one.
func (c *Checker) checkServiceSchema() {
	service := c.program.service()
	if service == nil || len(c.program.securities) == 0 {
		return
	}
	if findProperty(service.Properties, SCHEMA_KEY) == nil {
		c.report(service.Pos, ErrMissingServiceSchema, service.Name)
	}
}

// checkRequiredScopes checks the combined settings of each endpoint.
func (c *Checker) checkRequiredScopes() {
	for _, ref := range c.program.endpoints() {
		security := c.effectiveSecurity(ref)
		for _, scheme := range security.schemes {
			c.checkScopesDeclared(security.require, scheme)
		}
	}
}

// checkScopesDeclared skips schemes without scopes, for which require is documentary.
func (c *Checker) checkScopesDeclared(require []ast.Value, scheme *ast.Security) {
	scopes := findProperty(scheme.Properties, SCOPES_KEY)
	if scopes == nil || securityType(scheme) != BEARER_SECURITY {
		return
	}
	for _, required := range require {
		declared := slices.ContainsFunc(scopes.Value.Items, func(scope ast.Value) bool {
			return scope.Text == required.Text
		})
		if !declared {
			c.report(required.Pos, ErrUndeclaredScope, required.Text, scheme.Name)
		}
	}
}
