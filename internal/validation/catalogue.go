// SPDX-License-Identifier: GPL-3.0-or-later

package validation

// Names of the string validations that code refers to. Several also apply to other types.
const (
	EQ              = "eq"
	NEQ             = "neq"
	ONEOF           = "oneof"
	MIN             = "min"
	MAX             = "max"
	LEN             = "len"
	EQ_IGNORE_CASE  = "eq_ignore_case"
	NEQ_IGNORE_CASE = "neq_ignore_case"
	PATTERN         = "pattern"
	FORMAT          = "format"
)

// stringDefinitions are the built-ins for string and bytes fields.
var stringDefinitions = []Definition{
	{Name: EQ, Targets: TEXT, Param: VALUE_PARAM, Docs: "equal to"},
	{Name: NEQ, Targets: TEXT, Param: VALUE_PARAM, Docs: "not equal to"},
	{Name: ONEOF, Targets: TEXT, Param: VALUES_PARAM, Docs: "one of"},
	{Name: MIN, Targets: TEXT, Param: LENGTH_PARAM, Docs: "minimum length"},
	{Name: MAX, Targets: TEXT, Param: LENGTH_PARAM, Docs: "maximum length"},
	{Name: LEN, Targets: TEXT, Param: LENGTH_PARAM, Docs: "exactly N runes, or N bytes for bytes"},
	{Name: EQ_IGNORE_CASE, Targets: TEXT, Param: STRING_PARAM, Docs: "equal ignoring case"},
	{Name: NEQ_IGNORE_CASE, Targets: TEXT, Param: STRING_PARAM, Docs: "not equal ignoring case"},
	{Name: "contains", Targets: TEXT, Param: STRING_PARAM, Docs: "substring is present"},
	{Name: "excludes", Targets: TEXT, Param: STRING_PARAM, Docs: "substring is absent"},
	{Name: "contains_any", Targets: TEXT, Param: CHARACTERS_PARAM, Docs: "any of the characters is present"},
	{Name: "excludes_all", Targets: TEXT, Param: CHARACTERS_PARAM, Docs: "all of the characters are absent"},
	{Name: "contains_rune", Targets: TEXT, Param: CHARACTER_PARAM, Docs: "character is present"},
	{Name: "excludes_rune", Targets: TEXT, Param: CHARACTER_PARAM, Docs: "character is absent"},
	{Name: "starts_with", Targets: TEXT, Param: STRING_PARAM, Docs: "has the prefix"},
	{Name: "ends_with", Targets: TEXT, Param: STRING_PARAM, Docs: "has the suffix"},
	{Name: "starts_not_with", Targets: TEXT, Param: STRING_PARAM, Docs: "lacks the prefix"},
	{Name: "ends_not_with", Targets: TEXT, Param: STRING_PARAM, Docs: "lacks the suffix"},
	{Name: PATTERN, Targets: TEXT, Param: PATTERN_PARAM, Docs: "matches the RE2 regular expression"},
	{Name: FORMAT, Targets: TEXT, Param: FORMAT_PARAM, Docs: "has the named format"},
}

// Names of the comparisons that exclude the bound itself.
const (
	GT = "gt"
	LT = "lt"
)

// numberDefinitions are the built-ins for numeric and bool fields. Floats have no oneof,
// because exact equality on them is unreliable.
var numberDefinitions = []Definition{
	{Name: EQ, Targets: NUMBER | BOOL, Param: VALUE_PARAM, Docs: "equal to"},
	{Name: NEQ, Targets: NUMBER | BOOL, Param: VALUE_PARAM, Docs: "not equal to"},
	{Name: ONEOF, Targets: INTEGER, Param: VALUES_PARAM, Docs: "one of"},
	{Name: MIN, Targets: NUMBER, Param: VALUE_PARAM, Docs: "minimum value"},
	{Name: MAX, Targets: NUMBER, Param: VALUE_PARAM, Docs: "maximum value"},
	{Name: GT, Targets: NUMBER, Param: VALUE_PARAM, Docs: "greater than"},
	{Name: LT, Targets: NUMBER, Param: VALUE_PARAM, Docs: "less than"},
}

// timeDefinitions are the built-ins for date and timestamp fields. Their bounds compare
// against the given instant, not against the time of the request.
var timeDefinitions = []Definition{
	{Name: EQ, Targets: TEMPORAL, Param: VALUE_PARAM, Docs: "equal to"},
	{Name: NEQ, Targets: TEMPORAL, Param: VALUE_PARAM, Docs: "not equal to"},
	{Name: MIN, Targets: TEMPORAL, Param: VALUE_PARAM, Docs: "not before"},
	{Name: MAX, Targets: TEMPORAL, Param: VALUE_PARAM, Docs: "not after"},
	{Name: GT, Targets: TEMPORAL, Param: VALUE_PARAM, Docs: "after"},
	{Name: LT, Targets: TEMPORAL, Param: VALUE_PARAM, Docs: "before"},
}

// Names of the validations on a list or map as a whole.
const (
	MIN_LIST_ELEMENTS    = "min_list_elements"
	MAX_LIST_ELEMENTS    = "max_list_elements"
	LIST_ELEMENTS        = "list_elements"
	UNIQUE_LIST_ELEMENTS = "unique_list_elements"
	MIN_MAP_ENTRIES      = "min_map_entries"
	MAX_MAP_ENTRIES      = "max_map_entries"
	MAP_ENTRIES          = "map_entries"
)

// collectionDefinitions are the built-ins that count or compare the items of a list or map.
var collectionDefinitions = []Definition{
	{Name: MIN_LIST_ELEMENTS, Targets: LIST, Param: LENGTH_PARAM, Docs: "minimum number of elements"},
	{Name: MAX_LIST_ELEMENTS, Targets: LIST, Param: LENGTH_PARAM, Docs: "maximum number of elements"},
	{Name: LIST_ELEMENTS, Targets: LIST, Param: LENGTH_PARAM, Docs: "exact number of elements"},
	{Name: UNIQUE_LIST_ELEMENTS, Targets: LIST, Param: FLAG_PARAM, Docs: "elements are unique"},
	{Name: MIN_MAP_ENTRIES, Targets: MAP, Param: LENGTH_PARAM, Docs: "minimum number of entries"},
	{Name: MAX_MAP_ENTRIES, Targets: MAP, Param: LENGTH_PARAM, Docs: "maximum number of entries"},
	{Name: MAP_ENTRIES, Targets: MAP, Param: LENGTH_PARAM, Docs: "exact number of entries"},
}
