// SPDX-License-Identifier: GPL-3.0-or-later

// Package validation lists the validations a field can use, and decides what can be
// known about them before any request exists: their argument, conflicts and literal values.
package validation

import (
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// ParamKind says what argument a validation takes.
type ParamKind int

const (
	// VALUE_PARAM is for a comparison with one literal of the field's type, as in eq.
	VALUE_PARAM ParamKind = iota

	// VALUES_PARAM is for a list of literals of the field's type, as in oneof.
	VALUES_PARAM

	// LENGTH_PARAM is for a length or a count, which cannot be negative.
	LENGTH_PARAM

	// STRING_PARAM is for any string, including the empty one.
	STRING_PARAM

	// CHARACTERS_PARAM is for a set of characters, so it cannot be empty.
	CHARACTERS_PARAM

	// CHARACTER_PARAM is for exactly one character.
	CHARACTER_PARAM

	// PATTERN_PARAM is for an RE2 regular expression.
	PATTERN_PARAM

	// FORMAT_PARAM is for the name of a known format.
	FORMAT_PARAM

	// FLAG_PARAM is for a switch that only accepts true; leaving the validation out turns it off.
	FLAG_PARAM

	// CUSTOM_PARAM is for a custom validation, whose argument type comes from its declaration.
	CUSTOM_PARAM

	// ANY_PARAM is for a custom validation with a broken declaration. Its arguments are not
	// checked, so fields that use it get no follow-on errors.
	ANY_PARAM
)

// Level says which part of a field a validation applies to.
type Level string

const (
	// ELEMENT_LEVEL is for a single value: the field itself, or each item of a list or map.
	ELEMENT_LEVEL Level = "element"

	// LIST_LEVEL is for a list as a whole, such as how many items it holds.
	LIST_LEVEL Level = "list"

	// MAP_LEVEL is for a map as a whole, such as how many entries it holds.
	MAP_LEVEL Level = "map"
)

// Definition describes one validation that fields may use, built in or custom.
type Definition struct {
	Name string

	// Targets is the set of field types that accept the validation.
	Targets Target
	Param   ParamKind

	// Docs is a short description, or the doc comment of a custom validation.
	Docs string

	Custom bool

	// CustomType is the scalar type of the argument. Only set for a custom validation whose
	// declaration is valid.
	CustomType string

	// CustomList says the argument is a list of CustomType.
	CustomList bool

	// Message is the failure message of a custom validation; empty when none is written.
	Message string
}

// Validation is one validation applied to one field, with its argument.
type Validation struct {
	// Name is the canonical name, even when the source used an alias.
	Name  string
	Level Level

	// Value is the argument: a string, bool, int64, uint64, float64, or a []any of those.
	Value any

	// Custom marks a validation declared in the validations block, which plugins implement.
	Custom bool
}

// Evaluate reports whether a literal passes a validation. It returns true for the ones it does
// not run, custom and format among them, so a default is never rejected on a guess.
func Evaluate(rule Validation, target Target, value any) bool {
	if rule.Custom {
		return true
	}

	switch rule.Name {
	case EQ:
		return equal(value, rule.Value, target)
	case NEQ:
		return !equal(value, rule.Value, target)
	case ONEOF:
		return isOneOf(value, rule.Value, target)
	case MIN:
		order, ordered := boundOrder(value, rule.Value, target)
		return !ordered || order >= 0
	case MAX:
		order, ordered := boundOrder(value, rule.Value, target)
		return !ordered || order <= 0
	case GT:
		order, ordered := boundOrder(value, rule.Value, target)
		return !ordered || order > 0
	case LT:
		order, ordered := boundOrder(value, rule.Value, target)
		return !ordered || order < 0
	case LEN:
		return compareLength(length(value, target), rule.Value) == 0
	case EQ_IGNORE_CASE:
		return equalIgnoringCase(value, rule.Value)
	case NEQ_IGNORE_CASE:
		return !equalIgnoringCase(value, rule.Value)
	case PATTERN:
		return matchesPattern(value, rule.Value)
	case MIN_LIST_ELEMENTS:
		return compareLength(listLength(value), rule.Value) >= 0
	case MAX_LIST_ELEMENTS:
		return compareLength(listLength(value), rule.Value) <= 0
	case LIST_ELEMENTS:
		return compareLength(listLength(value), rule.Value) == 0
	case UNIQUE_LIST_ELEMENTS:
		return hasUniqueElements(value)
	default:
		return true
	}
}

// equal compares by meaning where it can, so two spellings of one instant are equal.
func equal(value, argument any, target Target) bool {
	order, comparable := compare(value, argument, target)
	if comparable {
		return order == 0
	}
	return value == argument
}

// isOneOf reports whether value equals any item of the argument list.
func isOneOf(value, argument any, target Target) bool {
	choices, _ := argument.([]any)
	return slices.ContainsFunc(choices, func(choice any) bool { return equal(value, choice, target) })
}

// boundOrder compares a value with a bound, using the length for text. The result is false
// when the two have no order, and the bound is then not enforced.
func boundOrder(value, argument any, target Target) (int, bool) {
	if target&TEXT != 0 {
		return compareLength(length(value, target), argument), true
	}
	return compare(value, argument, target)
}

// length counts bytes for bytes fields and characters for strings.
func length(value any, target Target) int {
	text, _ := value.(string)
	if target == BYTES {
		return len(text)
	}
	return utf8.RuneCountInString(text)
}

// listLength returns the number of items, or zero when value is not a list.
func listLength(value any) int {
	elements, _ := value.([]any)
	return len(elements)
}

// compareLength orders a length or count against a length argument.
func compareLength(actual int, argument any) int {
	order, _ := compare(uint64(actual), argument, UINT64)
	return order
}

// equalIgnoringCase compares two strings under Unicode case folding.
func equalIgnoringCase(value, argument any) bool {
	text, _ := value.(string)
	other, _ := argument.(string)
	return strings.EqualFold(text, other)
}

// matchesPattern accepts everything when the pattern does not compile, because CheckPattern
// is what reports a broken pattern.
func matchesPattern(value, argument any) bool {
	text, _ := value.(string)
	source, _ := argument.(string)
	pattern, err := regexp.Compile(source)
	return err != nil || pattern.MatchString(text)
}

// hasUniqueElements reports whether no list item appears twice.
func hasUniqueElements(value any) bool {
	elements, _ := value.([]any)
	seen := map[any]bool{}
	for _, element := range elements {
		if seen[element] {
			return false
		}
		seen[element] = true
	}
	return true
}
