// SPDX-License-Identifier: GPL-3.0-or-later

package checker

// The rules that reject a program. Pass report the arguments listed above a rule, in that
// order: nothing else checks them against its template.
var (
	// Args: name, firstPos.
	ErrDuplicateName = newError("name is already declared", "%q, first declared at %s")

	// Args: name, what.
	ErrReservedName = newError("name is reserved", "%q is reserved as %s")

	// Args: name, style.
	ErrInvalidNameStyle = newError("name does not follow the naming style", "%q should be %s")

	ErrMissingService = newError("no service is declared", "")

	// Args: name, firstPos.
	ErrMultipleServices = newError("more than one service is declared", "%q, first declared at %s")

	// Args: key, firstPos.
	ErrDuplicateProperty = newError("property is repeated", "%q, first set at %s")

	// Args: method, name, otherName, otherPos.
	ErrDuplicateMethod = newError("resource already has an endpoint for this path and method", "%s %q duplicates %q at %s")

	// Args: name.
	ErrEmptyEnum = newError("enum has no members", "%q")

	// Args: name.
	ErrEmptyUnion = newError("union has no members", "%q")

	// Args: name, level, pos.
	ErrRepeatedMiddleware = newError("middleware is already declared", "%q is already declared by %s at %s")

	// Args: type, errorName, pos.
	ErrDuplicateErrorType = newError("error type is already used", "%q is used by %q at %s")

	// Args: name.
	ErrUnknownName = newError("name is not declared", "%q")

	// Args: name, actualKind, expectedKind.
	ErrWrongKind = newError("name refers to the wrong kind of declaration", "%q is %s, expected %s")

	// Args: type.
	ErrInvalidMapKey = newError("map key must be a string or an integer type", "got %q")

	// Args: outer, inner.
	ErrInvalidNesting = newError("collection nesting is not allowed", "a %s cannot hold a %s")

	// Args: endpoint, type.
	ErrInvalidRequestType = newError("request must be a message, union or list of those", "endpoint %q has %q")

	// Args: endpoint, type.
	ErrInvalidResponseType = newError("response must be a message, union or list of those", "endpoint %q has %q")

	// Args: endpoint, type, kind.
	ErrStreamNotUnion = newError("stream response must be a union", "endpoint %q streams %q, which is %s")

	// Args: union, endpoint.
	ErrStreamWithoutTerminal = newError("streamed union needs a terminal member", "union %q, streamed by endpoint %q, has no member with terminal: true")

	// Args: endpoint.
	ErrReplacementSelf = newError("endpoint cannot replace itself", "%q")

	// Args: the chain of names, such as "A -> B -> A".
	ErrReplacementCycle = newError("replacement chain loops back", "%s")

	// Args: field, type.
	ErrValidationFieldType = newError("validation field must be a scalar or a list of scalars", "field %q has type %q")

	// Args: field.
	ErrValidationFieldRequired = newError("validation field cannot be required", "%q")

	// Args: problem.
	ErrInvalidApplyTo = newError("applies_to must list valid targets", "%s")

	// Args: field, type.
	ErrMiddlewareFieldType = newError("middleware field must be a scalar, enum or list of scalars", "field %q has type %q")

	// Args: key, block.
	ErrUnknownProperty = newError("property is not allowed here", "%q in %s")

	// Args: key, block.
	ErrMissingProperty = newError("required property is missing", "%q in %s")

	// Args: key, expected, got.
	ErrPropertyValueKind = newError("property has the wrong kind of value", "%q expects %s, got %s")

	// Args: value, key, allowed.
	ErrPropertyValueInvalid = newError("property value is not allowed", "%q is not valid for %q, expected %s")

	// Args: key.
	ErrEmptyList = newError("list must not be empty", "%q")

	// Args: item, key.
	ErrDuplicateListItem = newError("list item is repeated", "%q in %q")

	// Args: value.
	ErrInvalidScope = newError("scopes must be non-empty strings without whitespace", "%q")

	// Args: key, otherKey.
	ErrPropertyNeedsOther = newError("property requires another property", "%q needs %q")

	// Args: value.
	ErrInvalidDate = newError("value is not a valid date", "%q")

	// Args: sunset, deprecated.
	ErrSunsetBeforeDeprecated = newError("sunset is earlier than deprecated", "sunset %s is before deprecated %s")

	// Args: value.
	ErrInvalidRestcVersion = newError("restc is not a valid version", "%q")

	// Args: value, supported.
	ErrRestcTooNew = newError("restc is newer than this compiler", "%s, this compiler supports up to %s")

	// Args: value.
	ErrInvalidHost = newError("host must be a hostname with an optional port", "%q")

	// Args: status.
	ErrInvalidStatus = newError("status must be between 400 and 599", "got %d")

	// Args: error, builtinStatus, got.
	ErrBuiltinStatusChanged = newError("built-in error status cannot change", "%q is %d, not %d")

	// Args: value, allowed.
	ErrUnknownSecurityType = newError("security type is not supported", "%q, expected one of %s")

	// Args: value, allowed.
	ErrInvalidVia = newError("via is not a known location", "%q, expected one of %s")

	// Args: field, via, reason.
	ErrViaNotAllowedHere = newError("via is not allowed in this position", "field %q uses via %q, but %s")

	// Args: field, type, via.
	ErrTypeNotAllowedForVia = newError("field type is not allowed for this location", "field %q of type %q cannot use via %q")

	// Args: field.
	ErrPathFieldNotRequired = newError("path field must be required", "field %q")

	// Args: field.
	ErrMissingSeparator = newError("query list needs a separator", "field %q")

	// Args: field.
	ErrUnexpectedSeparator = newError("separator is only for query lists", "field %q")

	// Args: field, via.
	ErrNameNotAllowed = newError("name is only for header and cookie fields", "field %q uses via %q")

	// Args: field.
	ErrDefaultOnRequired = newError("required field cannot have a default", "field %q")

	// Args: field, reason.
	ErrDefaultNotAllowed = newError("field cannot have a default", "field %q: %s")

	// Args: key, field, expected, got.
	ErrLiteralTypeMismatch = newError("value does not match the field type", "%s of field %q expects %s, got %s")

	// Args: endpoint, kindA, kindB.
	ErrMixedBodyKinds = newError("request mixes body, form and multipart fields", "endpoint %q uses %s and %s")

	// Args: member.
	ErrUnionMemberRequired = newError("union member cannot be required", "member %q")

	// Args: member, kind.
	ErrUnionMemberType = newError("union member must be a message", "member %q is %s")

	// Args: message, firstDeclaredAt.
	ErrRepeatedUnionMember = newError("message is already a member of this union", "%q, first used at %s")

	// Args: field.
	ErrMiddlewareFieldRequired = newError("middleware field cannot be required", "field %q")

	// Args: validation, type.
	ErrUnknownValidation = newError("validation does not apply to this type", "%q on %s")

	// Args: validation, problem.
	ErrInvalidValidationValue = newError("validation value is not valid", "%q: %s")

	// Args: validation, other.
	ErrValidationConflict = newError("validations conflict", "%q conflicts with %q")

	// Args: pattern, problem.
	ErrInvalidPattern = newError("pattern is not a valid regular expression", "%q: %s")

	// Args: path.
	ErrPathMissingSlash = newError("path must start with a slash", "%q")

	// Args: path.
	ErrPathTrailingSlash = newError("path must not end with a slash", "%q")

	// Args: level, path.
	ErrPathEmptyElement = newError("path has an empty element", "level %d of %q")

	// Args: element, level.
	ErrPathDotSegment = newError("path element cannot be only dots", "%q at level %d")

	// Args: element, level.
	ErrPathUppercase = newError("path must be lowercase", "%q at level %d")

	// Args: character, element, level.
	ErrPathInvalidCharacter = newError("path has a character that is not allowed", "%q in %q at level %d")

	// Args: element, level.
	ErrPathBadPlaceholder = newError("path has a malformed placeholder", "%q at level %d")

	// Args: element, level.
	ErrPathManyPlaceholders = newError("path element has more than one placeholder", "%q at level %d")

	// Args: name, path.
	ErrPathDuplicateParam = newError("path parameter appears twice", "{%s} in %q")

	// Args: base.
	ErrPathServiceDynamic = newError("service base cannot have placeholders", "%q")

	// Args: service.
	ErrMissingServiceSchema = newError("service must name a security schema", "service %q has security blocks but no schema")

	// Args: scope, scheme.
	ErrUndeclaredScope = newError("scope is not declared by the security scheme", "%q is not declared by %q")

	// Args: method, endpoint, field.
	ErrBodyOnBodylessMethod = newError("method does not accept a body", "%s endpoint %q has body field %q")

	// Args: name, path, message.
	ErrPathParamWithoutField = newError("path parameter has no field", "{%s} in %q has no via: path field in %q")

	// Args: field, path.
	ErrPathFieldWithoutParam = newError("path field has no parameter in the path", "field %q is not a parameter of %q")

	// Args: path, request.
	ErrPathParamsNeedMessage = newError("path parameters need a message request", "%q has parameters but its request is %s")

	// Args: name, type, otherType, otherPos.
	ErrPathParamTypeMismatch = newError("path parameter type differs between endpoints", "{%s} is %q here but %q at %s")

	// Args: resource, other, pos.
	ErrDuplicateRoute = newError("path is already used by another resource", "resource %q uses the same path as %q at %s")

	// Args: resource, path, other, otherPath, pos.
	ErrOverlappingResourcePaths = newError("resource paths overlap", "resource %q at %q overlaps %q at %q, declared at %s")

	// Args: level, path, name, otherName, pos.
	ErrConflictingDynamicElement = newError("path level already has a different dynamic element", "level %d of %q has {%s}, already {%s} at %s")

	// Args: elementA, elementB.
	ErrAmbiguousDynamicElements = newError("dynamic elements can match the same request", "%q and %q")

	// Args: setting, attribute.
	ErrCookieRequirement = newError("cookie requires another attribute value", "%s requires %s")

	// Args: description of the declaration.
	ErrUnusedDeclaration = newError("declaration is never used", "%s")

	// Args: message, field, message, the chain of fields, such as "A.b -> B.a -> A".
	ErrUnconstructibleMessage = newError("message can never be constructed", "%q: required field %q refers back to %q (%s)")
)

// The rules that only warn.
var (
	WarnNoSecurityBlocks = newWarning("no security block is declared, all endpoints deny access", "")

	// Args: field, cookie, scheme.
	WarnExposedCredentialCookie = newWarning("credential cookie should be http_only and secure", "field %q sets cookie %q of security scheme %q")

	// Args: field, suggestedName.
	WarnUnderscoreHeaderName = newWarning("header name contains an underscore", "field %q: set name explicitly, for example name: %q")
)

// Words and phrases that fill the detail templates, kept here so all message text is in one
// place.
const (
	builtinTypeDescription       = "a built-in type"
	builtinErrorDescription      = "a built-in error"
	builtinValidationDescription = "a built-in validation"
	checkerKeyDescription        = "a checker property"
	builtinLocation              = "<built-in>"
	pascalCaseStyle              = "PascalCase"
	errorNameStyle               = "Err followed by PascalCase"
	snakeCaseStyle               = "snake_case"
	screamingSnakeStyle          = "SCREAMING_SNAKE"
	typeDescription              = "a type"
	listDescription              = "a list"
	listNestingLabel             = "list"
	mapNestingLabel              = "map"
	listValueDescription         = "a list"
	stringListDescription        = "a list of strings"
	identListDescription         = "a list of names"
	nonEmptyStringExpectation    = "a non-empty string"
	stringValueDescription       = "a string"
	identValueDescription        = "an identifier"
	integerValueDescription      = "an integer"
	floatValueDescription        = "a float"
	booleanValueDescription      = "a boolean"
	unknownValueDescription      = "a value"
	accessExpectation            = "public or protected"
	urlExpectation               = "an absolute URL"
	uriSafeExpectation           = "a URI-safe string, without %q"
	urnNamespaceStyle            = "2 to 32 letters, digits and hyphens to form a URN, or set error_base_uri"
	emailExpectation             = "an email address"
	errorStatusExpectation       = "a status from 400 to 599"
	personalDefaultReason        = "it holds a personal document"
	defaultTypeReason            = "type %s cannot have one"
	failedValueProblem           = "%s %s does not satisfy it"
	nestedUsage                  = "%q is nested in the %s of endpoint %q"
	listUsage                    = "%q is a list element in the %s of endpoint %q"
	memberUsage                  = "%q is a union member in the %s of endpoint %q"
	responseUsage                = "%q is the response of endpoint %q"
	requestSide                  = "request"
	responseSide                 = "response"
	emptyRequestDescription      = "empty"
	unionRequestDescription      = "a union"
	listRequestDescription       = "a list"
	cycleSeparator               = " -> "
	validationsBlockName         = "validations"
	validationsBlockDescription  = "validations block"
	targetListProblem            = "expected a non-empty list of target words"
	unknownTargetProblem         = "%s is not a target, expected a scalar type (%s) or a group (integer, decimal, number)"
	argumentTypeProblem          = "expected %s, got %s"
	typedFieldDescription        = "field %q of type %s"
	nonEmptyArgumentProblem      = "expected a non-empty string"
	singleCharacterProblem       = "expected exactly one character"
	formatNameProblem            = "unknown format %s"
	trueArgumentProblem          = "expected true"
	notResponseCookieDescription = "field %q, which is not a response cookie"
	unstreamedMemberDescription  = "member %q of a union that is never a stream response"
	cookieFieldDescription       = "cookie field"
	cookiePathExpectation        = "a path that starts with / and has no control character or ;"
	cookieMaxAgeExpectation      = "a whole number of seconds, at least 1"
	sameSiteNoneSetting          = "same_site: none"
	cookieNameSetting            = "the cookie name %q"
	secureRequirement            = "secure: true"
	rootPathRequirement          = `path: "/"`
	collidingMemberDescription   = "%s as %q: the two would be indistinguishable in generated code for some languages"
)

// typeKindDescriptions names each shape of type that a union member cannot have.
var typeKindDescriptions = map[typeKind]string{
	SCALAR_KIND: "a scalar",
	ENUM_KIND:   "an enum",
	UNION_KIND:  "a union",
	LIST_KIND:   listDescription,
	MAP_KIND:    "a map",
}

// symbolKindDescriptions names each kind of symbol as it reads inside a message.
var symbolKindDescriptions = [...]string{
	SCALAR_SYMBOL:     "a built-in type",
	SERVICE_SYMBOL:    "a service",
	SECURITY_SYMBOL:   "a security block",
	RESOURCE_SYMBOL:   "a resource",
	MESSAGE_SYMBOL:    "a message",
	UNION_SYMBOL:      "a union",
	MIDDLEWARE_SYMBOL: "a middleware",
	ENUM_SYMBOL:       "an enum",
	ERROR_SYMBOL:      "an error",
}
