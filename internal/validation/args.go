// SPDX-License-Identifier: GPL-3.0-or-later

package validation

import (
	"regexp"
	"unicode/utf8"
)

// Scalar names of the argument types that do not depend on the field.
const (
	boolType   = "bool"
	stringType = "string"
	lengthType = "uint32"
)

// ArgumentType returns the scalar type the argument must have, given the field's element type,
// and whether a list of them is expected.
func (d Definition) ArgumentType(fieldType string) (scalar string, isList bool) {
	switch d.Param {
	case VALUE_PARAM:
		return fieldType, false
	case VALUES_PARAM:
		return fieldType, true
	case LENGTH_PARAM:
		return lengthType, false
	case FLAG_PARAM:
		return boolType, false
	case CUSTOM_PARAM:
		return d.CustomType, d.CustomList
	default:
		return stringType, false
	}
}

// AcceptsArgument applies the limits the argument type does not express. It does not check
// patterns: use CheckPattern, which also says what is wrong.
func (d Definition) AcceptsArgument(argument any) bool {
	text, _ := argument.(string)
	switch d.Param {
	case CHARACTERS_PARAM:
		return text != ""
	case CHARACTER_PARAM:
		return utf8.RuneCountInString(text) == 1
	case FORMAT_PARAM:
		return IsFormat(text)
	case FLAG_PARAM:
		return argument == true
	default:
		return true
	}
}

// CheckPattern returns why source is not a valid RE2 regular expression, or nil.
func CheckPattern(source string) error {
	_, err := regexp.Compile(source)
	return err
}
