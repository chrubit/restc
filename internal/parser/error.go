// SPDX-License-Identifier: GPL-3.0-or-later

package parser

import (
	"fmt"

	"github.com/chrubit/restc/internal/token"
)

// Error is a syntax error with a resolved source position.
type Error struct {
	Position token.Position
	Message  string
}

func (err *Error) Error() string {
	return fmt.Sprintf("%s: %s", err.Position, err.Message)
}

// fail aborts parsing with a syntax error. Parse recovers it and returns it.
func (p *parser) fail(pos token.Pos, format string, args ...any) {
	panic(&Error{
		Position: p.fileSet.Position(pos),
		Message:  fmt.Sprintf(format, args...),
	})
}
