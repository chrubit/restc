// SPDX-License-Identifier: GPL-3.0-or-later

package checker

import "strings"

// errorNamePrefix starts the name of every error.
const errorNamePrefix = "Err"

// builtinError is an error every program can yield without declaring it.
type builtinError struct {
	name   string
	status int

	// message is the RFC 9110 reason phrase for the status.
	message string
}

// builtinErrors has one entry for each standard 4xx and 5xx status.
var builtinErrors = []builtinError{
	{"ErrBadRequest", 400, "Bad Request"},
	{"ErrUnauthorized", 401, "Unauthorized"},
	{"ErrPaymentRequired", 402, "Payment Required"},
	{"ErrForbidden", 403, "Forbidden"},
	{"ErrNotFound", 404, "Not Found"},
	{"ErrMethodNotAllowed", 405, "Method Not Allowed"},
	{"ErrNotAcceptable", 406, "Not Acceptable"},
	{"ErrProxyAuthRequired", 407, "Proxy Authentication Required"},
	{"ErrRequestTimeout", 408, "Request Timeout"},
	{"ErrConflict", 409, "Conflict"},
	{"ErrGone", 410, "Gone"},
	{"ErrLengthRequired", 411, "Length Required"},
	{"ErrPreconditionFailed", 412, "Precondition Failed"},
	{"ErrContentTooLarge", 413, "Content Too Large"},
	{"ErrUriTooLong", 414, "URI Too Long"},
	{"ErrUnsupportedMediaType", 415, "Unsupported Media Type"},
	{"ErrRangeNotSatisfiable", 416, "Range Not Satisfiable"},
	{"ErrExpectationFailed", 417, "Expectation Failed"},
	{"ErrTeapot", 418, "I'm a teapot"},
	{"ErrMisdirectedRequest", 421, "Misdirected Request"},
	{"ErrUnprocessableContent", 422, "Unprocessable Content"},
	{"ErrLocked", 423, "Locked"},
	{"ErrFailedDependency", 424, "Failed Dependency"},
	{"ErrTooEarly", 425, "Too Early"},
	{"ErrUpgradeRequired", 426, "Upgrade Required"},
	{"ErrPreconditionRequired", 428, "Precondition Required"},
	{"ErrTooManyRequests", 429, "Too Many Requests"},
	{"ErrRequestHeaderFieldsTooLarge", 431, "Request Header Fields Too Large"},
	{"ErrUnavailableForLegalReasons", 451, "Unavailable For Legal Reasons"},

	{"ErrInternalServerError", 500, "Internal Server Error"},
	{"ErrNotImplemented", 501, "Not Implemented"},
	{"ErrBadGateway", 502, "Bad Gateway"},
	{"ErrServiceUnavailable", 503, "Service Unavailable"},
	{"ErrGatewayTimeout", 504, "Gateway Timeout"},
	{"ErrHttpVersionNotSupported", 505, "HTTP Version Not Supported"},
	{"ErrVariantAlsoNegotiates", 506, "Variant Also Negotiates"},
	{"ErrInsufficientStorage", 507, "Insufficient Storage"},
	{"ErrLoopDetected", 508, "Loop Detected"},
	{"ErrNotExtended", 510, "Not Extended"},
	{"ErrNetworkAuthenticationRequired", 511, "Network Authentication Required"},
}

// code derives the error code from the name: ErrNotFound gives NOT_FOUND.
func (e builtinError) code() string {
	words := splitWords(strings.TrimPrefix(e.name, errorNamePrefix))
	return strings.ToUpper(strings.Join(words, "_"))
}

// findBuiltinError returns the predefined error with this name, if any.
func findBuiltinError(name string) (builtinError, bool) {
	for _, candidate := range builtinErrors {
		if candidate.name == name {
			return candidate, true
		}
	}
	return builtinError{}, false
}
