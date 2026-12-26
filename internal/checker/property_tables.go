// SPDX-License-Identifier: GPL-3.0-or-later

package checker

import "slices"

// valueKind says what a property value must look like.
type valueKind int

const (
	// STRING_VALUE is for quoted text that a rule of its own checks further.
	STRING_VALUE valueKind = iota

	// TEXT_VALUE is for quoted text that must not be empty.
	TEXT_VALUE // a non-empty string

	// IDENT_VALUE is for an unquoted word, such as a keyword or a name.
	IDENT_VALUE

	// INT_VALUE is for a whole number.
	INT_VALUE

	// BOOL_VALUE is for true or false.
	BOOL_VALUE

	// STRING_LIST_VALUE is for a non-empty list of quoted strings.
	STRING_LIST_VALUE

	// IDENT_LIST_VALUE is for a non-empty list of unquoted words.
	IDENT_LIST_VALUE

	// ANY_VALUE is for a key that is allowed here and whose value is checked elsewhere.
	ANY_VALUE // checked elsewhere
)

// propertySpec says that a key is allowed in a block, and what its value must be.
type propertySpec struct {
	key      string
	kind     valueKind
	required bool
}

// securityBindingTable holds the keys that service, resource and endpoint share.
var securityBindingTable = []propertySpec{
	{key: ACCESS_KEY, kind: IDENT_VALUE},
	{key: SCHEMA_KEY, kind: IDENT_LIST_VALUE},
	{key: REQUIRE_KEY, kind: STRING_LIST_VALUE},
}

// serviceTable lists the keys of a service.
var serviceTable = slices.Concat([]propertySpec{
	{key: TITLE_KEY, kind: TEXT_VALUE, required: true},
	{key: VERSION_KEY, kind: TEXT_VALUE, required: true},
	{key: RESTC_KEY, kind: STRING_VALUE, required: true},
	{key: HOST_KEY, kind: STRING_VALUE},
	{key: BASE_KEY, kind: STRING_VALUE},
	{key: ERROR_BASE_URI_KEY, kind: STRING_VALUE},
	{key: TERMS_KEY, kind: STRING_VALUE},
	{key: CONTACT_EMAIL_KEY, kind: STRING_VALUE},
	{key: LICENSE_NAME_KEY, kind: TEXT_VALUE},
	{key: LICENSE_URL_KEY, kind: STRING_VALUE},
	{key: EXTERNAL_DOCS_TITLE_KEY, kind: TEXT_VALUE},
	{key: EXTERNAL_DOCS_URL_KEY, kind: STRING_VALUE},
}, securityBindingTable)

// resourceTable lists the keys of a resource.
var resourceTable = slices.Concat([]propertySpec{
	{key: BASE_KEY, kind: STRING_VALUE, required: true},
}, securityBindingTable)

// endpointTable lists the keys of an endpoint.
var endpointTable = slices.Concat([]propertySpec{
	{key: PATH_KEY, kind: STRING_VALUE},
	{key: TAGS_KEY, kind: STRING_LIST_VALUE},
	{key: DEPRECATED_KEY, kind: STRING_VALUE},
	{key: SUNSET_KEY, kind: STRING_VALUE},
	{key: REPLACEMENT_KEY, kind: IDENT_VALUE},
}, securityBindingTable)

// The values of type in a security block.
const (
	COOKIE_SECURITY = "cookie"
	APIKEY_SECURITY = "apikey"
	BEARER_SECURITY = "bearer"
	BASIC_SECURITY  = "basic"
)

// securityTypes lists every supported security type.
var securityTypes = []string{COOKIE_SECURITY, APIKEY_SECURITY, BEARER_SECURITY, BASIC_SECURITY}

// securityTypeSpec is the type key, which every security block needs.
var securityTypeSpec = propertySpec{key: TYPE_KEY, kind: IDENT_VALUE, required: true}

// securityTables lists the keys of a security block for each type.
var securityTables = map[string][]propertySpec{
	COOKIE_SECURITY: {securityTypeSpec, {key: NAME_KEY, kind: TEXT_VALUE, required: true}},
	APIKEY_SECURITY: {
		securityTypeSpec,
		{key: NAME_KEY, kind: TEXT_VALUE, required: true},
		{key: IN_KEY, kind: IDENT_VALUE, required: true},
	},
	BEARER_SECURITY: {
		securityTypeSpec,
		{key: FORMAT_KEY, kind: IDENT_VALUE},
		{key: SCOPES_KEY, kind: STRING_LIST_VALUE},
	},
	BASIC_SECURITY: {securityTypeSpec, {key: REALM_KEY, kind: TEXT_VALUE}},
}

// unknownSecurityTable accepts every security key when the type is missing or unknown,
// since the type decides which keys apply.
// unknownSecurityTable accepts every security key, since the type decides which apply.
var unknownSecurityTable = []propertySpec{
	securityTypeSpec,
	{key: NAME_KEY, kind: ANY_VALUE},
	{key: IN_KEY, kind: ANY_VALUE},
	{key: FORMAT_KEY, kind: ANY_VALUE},
	{key: SCOPES_KEY, kind: ANY_VALUE},
	{key: REALM_KEY, kind: ANY_VALUE},
}

// newErrorTable is for errors that are not built in, which must say everything.
var newErrorTable = []propertySpec{
	{key: STATUS_KEY, kind: INT_VALUE, required: true},
	{key: TYPE_KEY, kind: STRING_VALUE, required: true},
	{key: TITLE_KEY, kind: TEXT_VALUE, required: true},
}

// errorOverrideTable is for overrides of built-in errors, which keep the built-in status.
var errorOverrideTable = []propertySpec{
	{key: STATUS_KEY, kind: INT_VALUE},
	{key: TYPE_KEY, kind: STRING_VALUE, required: true},
	{key: TITLE_KEY, kind: TEXT_VALUE, required: true},
}

// cookieTable lists the attributes of a cookie that a response sets.
var cookieTable = []propertySpec{
	{key: HTTP_ONLY_KEY, kind: BOOL_VALUE, required: true},
	{key: SECURE_KEY, kind: BOOL_VALUE, required: true},
	{key: SAME_SITE_KEY, kind: IDENT_VALUE, required: true},
	{key: PATH_KEY, kind: STRING_VALUE, required: true},
	{key: MAX_AGE_KEY, kind: INT_VALUE},
}

// streamMemberTable lists the flags of a member of a streamed union.
var streamMemberTable = []propertySpec{
	{key: TERMINAL_KEY, kind: BOOL_VALUE},
	{key: IS_ERROR_KEY, kind: BOOL_VALUE},
}

// validationFieldTable lists the keys of a custom validation declaration.
var validationFieldTable = []propertySpec{
	{key: APPLIES_TO_KEY, kind: ANY_VALUE, required: true},
	{key: MESSAGE_KEY, kind: TEXT_VALUE, required: true},
}
