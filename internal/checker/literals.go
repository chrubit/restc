// SPDX-License-Identifier: GPL-3.0-or-later

package checker

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/chrubit/restc/internal/ast"
	"github.com/chrubit/restc/internal/token"
)

// stringQuote delimits a string in the source.
const stringQuote = `"`

// uriSafePrefixPattern matches the leading unreserved characters, reserved characters and
// percent escapes of RFC 3986.
var uriSafePrefixPattern = regexp.MustCompile(`^(?:[A-Za-z0-9._~:/?#\[\]@!$&'()*+,;=-]|%[0-9A-Fa-f]{2})*`)

// scanURISafe reports whether text is not empty and made only of what a URI may hold. When
// it is not, offset is the byte where the first other character starts.
func scanURISafe(text string) (offset int, safe bool) {
	offset = len(uriSafePrefixPattern.FindString(text))
	return offset, text != "" && offset == len(text)
}

// isErrorType reports a quoted string that can serve as an error type.
func isErrorType(value ast.Value) bool {
	_, safe := scanURISafe(value.Text)
	return !value.IsList && value.Kind == token.STRING && safe
}

// isIdent reports a single unquoted word.
func isIdent(value ast.Value) bool {
	return !value.IsList && value.Kind == token.IDENT
}

// stringValue returns the text of a value with escapes decoded. The text is kept as written
// when it cannot be decoded, so regular expressions such as \d survive.
func stringValue(value ast.Value) string {
	decoded, err := strconv.Unquote(stringQuote + value.Text + stringQuote)
	if err != nil {
		return value.Text
	}
	return decoded
}

// convertLiteral turns a written value into a Go value of the expected type. The result is
// false when the value does not fit, including numbers out of range.
func convertLiteral(value ast.Value, expected *resolvedType) (any, bool) {
	switch expected.kind {
	case SCALAR_KIND:
		return convertScalar(value, expected.name)
	case ENUM_KIND:
		return convertEnumMember(value, expected.enum)
	case LIST_KIND:
		return convertList(value, expected.elem)
	default:
		return nil, false
	}
}

// convertList converts every item, and fails if any does not fit.
func convertList(value ast.Value, itemType *resolvedType) (any, bool) {
	if !value.IsList {
		return nil, false
	}
	items := make([]any, len(value.Items))
	for index, item := range value.Items {
		converted, matches := convertLiteral(item, itemType)
		if !matches {
			return nil, false
		}
		items[index] = converted
	}
	return items, true
}

// convertEnumMember accepts the unquoted name of a value of the enum.
func convertEnumMember(value ast.Value, enum *ast.Enum) (any, bool) {
	isMember := slices.ContainsFunc(enum.Members, func(member ast.EnumMember) bool {
		return member.Name == value.Text
	})
	return value.Text, isIdent(value) && isMember
}

// convertScalar converts a single value to the given scalar. Dates and timestamps stay text.
func convertScalar(value ast.Value, scalar string) (any, bool) {
	if value.IsList {
		return nil, false
	}
	switch scalar {
	case BOOL_TYPE:
		return value.Text == "true", value.Kind == token.BOOL
	case INT32_TYPE:
		return convertSigned(value, 32)
	case INT64_TYPE:
		return convertSigned(value, 64)
	case UINT32_TYPE:
		return convertUnsigned(value, 32)
	case UINT64_TYPE:
		return convertUnsigned(value, 64)
	case FLOAT32_TYPE:
		return convertFloat(value, 32)
	case FLOAT64_TYPE:
		return convertFloat(value, 64)
	case STRING_TYPE, BYTES_TYPE:
		return stringValue(value), value.Kind == token.STRING
	case DATE_TYPE:
		return convertTime(value, time.DateOnly)
	case TIMESTAMP_TYPE:
		return convertTime(value, time.RFC3339)
	default:
		return nil, false
	}
}

// convertSigned reads a signed whole number of the given size.
func convertSigned(value ast.Value, bits int) (any, bool) {
	number, err := strconv.ParseInt(value.Text, 10, bits)
	return number, value.Kind == token.INT && err == nil
}

// convertUnsigned reads an unsigned whole number of the given size.
func convertUnsigned(value ast.Value, bits int) (any, bool) {
	number, err := strconv.ParseUint(value.Text, 10, bits)
	return number, value.Kind == token.INT && err == nil
}

// convertFloat also accepts a whole number.
func convertFloat(value ast.Value, bits int) (any, bool) {
	number, err := strconv.ParseFloat(value.Text, bits)
	return number, value.Kind.IsNumber() && err == nil
}

// convertTime accepts a quoted date or time in the given layout.
func convertTime(value ast.Value, layout string) (any, bool) {
	text := stringValue(value)
	_, err := time.Parse(layout, text)
	return text, value.Kind == token.STRING && err == nil
}

// typeText writes a type the way the source does, for messages and comparisons.
func typeText(resolved *resolvedType) string {
	switch resolved.kind {
	case LIST_KIND:
		return typeText(resolved.elem) + "[]"
	case MAP_KIND:
		return "map<" + strings.Join([]string{resolved.key, typeText(resolved.elem)}, ", ") + ">"
	default:
		return resolved.name
	}
}
