// SPDX-License-Identifier: GPL-3.0-or-later

package checker

// Names of the built-in scalar types.
const (
	BOOL_TYPE      = "bool"
	STRING_TYPE    = "string"
	INT32_TYPE     = "int32"
	INT64_TYPE     = "int64"
	UINT32_TYPE    = "uint32"
	UINT64_TYPE    = "uint64"
	FLOAT32_TYPE   = "float32"
	FLOAT64_TYPE   = "float64"
	TIMESTAMP_TYPE = "timestamp"
	BYTES_TYPE     = "bytes"
	DATE_TYPE      = "date"
)

// scalarNames lists every built-in scalar.
var scalarNames = []string{
	BOOL_TYPE, STRING_TYPE, INT32_TYPE, INT64_TYPE, UINT32_TYPE, UINT64_TYPE,
	FLOAT32_TYPE, FLOAT64_TYPE, TIMESTAMP_TYPE, BYTES_TYPE, DATE_TYPE,
}

// mapKeyTypes are the scalars whose values can be written as a map key in JSON.
var mapKeyTypes = []string{STRING_TYPE, INT32_TYPE, INT64_TYPE, UINT32_TYPE, UINT64_TYPE}
