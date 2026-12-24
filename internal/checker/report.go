// SPDX-License-Identifier: GPL-3.0-or-later

package checker

import (
	"fmt"

	"github.com/chrubit/restc/internal/token"
)

// report records a broken rule. The args fill the rule's detail template, in its order.
func (c *Checker) report(pos token.Pos, rule *Rule, args ...any) {
	diagnostic := Diagnostic{Position: c.positionOf(pos), Rule: rule}
	if rule.detail != "" {
		diagnostic.Detail = fmt.Sprintf(rule.detail, args...)
	}
	c.diagnostics = append(c.diagnostics, diagnostic)
}

// positionOf turns a source position into file, line and column.
func (c *Checker) positionOf(pos token.Pos) token.Position {
	return c.fileSet.Position(pos)
}
