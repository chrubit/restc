// SPDX-License-Identifier: GPL-3.0-or-later

package checker

import (
	"slices"

	"github.com/chrubit/restc/internal/validation"
)

// checkerFieldKeys are the field settings that are not validations.
var checkerFieldKeys = slices.Concat(
	[]string{VIA_KEY, NAME_KEY, SEPARATOR_KEY, DEFAULT_KEY, EXAMPLE_KEY}, cookieKeys, streamFlagKeys)

// checkValidationNames applies checkValidationName to every custom validation.
func (c *Checker) checkValidationNames() {
	for _, key := range c.validationKeys() {
		c.checkValidationName(key)
	}
}

// checkValidationName stops a custom validation from taking a name that already means
// something on a field.
func (c *Checker) checkValidationName(key namedPosition) {
	if validation.IsBuiltinName(key.name) {
		c.report(key.pos, ErrReservedName, key.name, builtinValidationDescription)
		return
	}
	if slices.Contains(checkerFieldKeys, key.name) {
		c.report(key.pos, ErrReservedName, key.name, checkerKeyDescription)
	}
}
