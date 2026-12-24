// SPDX-License-Identifier: GPL-3.0-or-later

package validation

// Target is a set of field types, one bit each, used to say what a validation accepts.
type Target uint32

// One bit for each built-in scalar, plus enums, lists and maps.
const (
	BOOL Target = 1 << iota
	STRING
	INT32
	INT64
	UINT32
	UINT64
	FLOAT32
	FLOAT64
	TIMESTAMP
	BYTES
	DATE
	ENUM
	LIST
	MAP
)

// Sets of types that share validations.
const (
	// TEXT is for validations on content and length. Bytes use the string ones.
	TEXT = STRING | BYTES

	// INTEGER is for validations that need exact whole numbers, such as oneof.
	INTEGER = INT32 | INT64 | UINT32 | UINT64

	// DECIMAL is for floating-point fields.
	DECIMAL = FLOAT32 | FLOAT64

	// NUMBER is for numeric comparisons and bounds.
	NUMBER = INTEGER | DECIMAL

	// TEMPORAL is for comparisons between dates or instants.
	TEMPORAL = DATE | TIMESTAMP

	// ALL_TARGET matches any field, to look a name up whatever its type.
	ALL_TARGET = TEXT | NUMBER | TEMPORAL | BOOL | ENUM | LIST | MAP
)

// scalarTargets maps each built-in scalar name to its bit.
var scalarTargets = map[string]Target{
	"bool":      BOOL,
	"string":    STRING,
	"int32":     INT32,
	"int64":     INT64,
	"uint32":    UINT32,
	"uint64":    UINT64,
	"float32":   FLOAT32,
	"float64":   FLOAT64,
	"timestamp": TIMESTAMP,
	"bytes":     BYTES,
	"date":      DATE,
}

// groupTargets maps the applies_to words that are not scalar names.
var groupTargets = map[string]Target{
	"integer": INTEGER,
	"decimal": DECIMAL,
	"number":  NUMBER,
	"list":    LIST,
	"map":     MAP,
	"enum":    ENUM,
}

// ScalarTarget returns the target of a built-in scalar, or zero for anything else.
func ScalarTarget(name string) Target {
	return scalarTargets[name]
}

// ParseTargets reads one word of applies_to. The result is false for an unknown word.
func ParseTargets(word string) (Target, bool) {
	if target, found := scalarTargets[word]; found {
		return target, true
	}
	target, found := groupTargets[word]
	return target, found
}
