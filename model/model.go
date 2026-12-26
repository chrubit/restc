// SPDX-License-Identifier: GPL-3.0-or-later

// Package model is the checked program that codegen plugins read as JSON.
//
// A model exists only for a program without errors. Cross-references are by name, lists keep
// source order, and keys marked omitempty are absent when there is nothing to say. Doc is the
// comment written above the item, unchanged.
//
// When several paths match a request, a fixed element wins over a placeholder, and a
// placeholder with more fixed text around it wins over one with less.
package model

// VERSION is written to Model.ModelVersion. It goes up only when the JSON shape breaks
// existing plugins, so added keys leave it as it is.
const VERSION = 1

// Position is where an item is written. Line and Column start at 1, and Column counts bytes.
type Position struct {
	File   string `json:"file,omitempty"`
	Line   int    `json:"line,omitempty"`
	Column int    `json:"column,omitempty"`
}

// Model is the whole program, the root of the JSON.
type Model struct {
	// ModelVersion is always VERSION.
	ModelVersion int `json:"model_version"`

	// Restc is the language version the service declares.
	Restc    string           `json:"restc,omitempty"`
	Service  Service          `json:"service"`
	Security []SecurityScheme `json:"security,omitempty"`

	// Errors holds the built-in errors that are yielded and not overridden, then every
	// declared error. An unused built-in is left out.
	Errors      []Error         `json:"errors,omitempty"`
	Enums       []Enum          `json:"enums,omitempty"`
	Messages    []Message       `json:"messages,omitempty"`
	Unions      []Union         `json:"unions,omitempty"`
	Middlewares []Middleware    `json:"middlewares,omitempty"`
	Validations []ValidationDef `json:"validations,omitempty"`
	Resources   []Resource      `json:"resources,omitempty"`
}

// Contact is who to reach about the API.
type Contact struct {
	Email string `json:"email,omitempty"`
}

// License is the license the API is offered under.
type License struct {
	Name string `json:"name,omitempty"`

	// URL is only present when written.
	URL string `json:"url,omitempty"`
}

// ExternalDocs links to documentation outside the schema. Both fields are always set.
type ExternalDocs struct {
	Title string `json:"title,omitempty"`
	URL   string `json:"url,omitempty"`
}

// Service is the API itself.
type Service struct {
	Name string `json:"name"`

	// Title and Version are always set.
	Title   string `json:"title,omitempty"`
	Version string `json:"version,omitempty"`

	// Host is a hostname with an optional port; absent when not written.
	Host string `json:"host,omitempty"`

	// Base prefixes every resource path. It is always set, "/" by default.
	Base string `json:"base,omitempty"`

	// ErrorBaseURI is always set, urn:<service in kebab-case>:error: by default. The full type
	// of an error is this followed by its Type, with nothing in between.
	ErrorBaseURI string `json:"error_base_uri"`

	// Terms is the URL of the terms of service.
	Terms string `json:"terms,omitempty"`

	// Contact, License and ExternalDocs are only present when written.
	Contact      *Contact      `json:"contact,omitempty"`
	License      *License      `json:"license,omitempty"`
	ExternalDocs *ExternalDocs `json:"external_docs,omitempty"`
	Doc          string        `json:"doc,omitempty"`
	Pos          Position      `json:"pos"`
}

// SecurityScheme is one way a client can authenticate.
type SecurityScheme struct {
	Name string `json:"name"`

	// Type is cookie, apikey, bearer or basic.
	Type string `json:"type"`

	// WireName is the cookie or key name. Always set for cookie and apikey, never otherwise.
	WireName string `json:"wire_name,omitempty"`

	// In is header, query or cookie. Always set for apikey, never otherwise.
	In string `json:"in,omitempty"`

	// Format is jwt or opaque; bearer only, when written.
	Format string `json:"format,omitempty"`

	// Scopes are the scopes a bearer scheme declares, when written.
	Scopes []string `json:"scopes,omitempty"`

	// Realm is basic only, when written.
	Realm string   `json:"realm,omitempty"`
	Doc   string   `json:"doc,omitempty"`
	Pos   Position `json:"pos"`
}

// Error is a failure response an endpoint can return.
type Error struct {
	Name string `json:"name"`

	// Status, Type and Title are always set. Type is the token that follows
	// Service.ErrorBaseURI in the full type.
	Status int    `json:"status"`
	Type   string `json:"type"`
	Title  string `json:"title"`

	// Builtin marks a predefined error, whether or not the program overrides it.
	Builtin bool `json:"builtin,omitempty"`

	// Doc and Pos come from the declaration. A built-in that is not overridden has neither.
	Doc string    `json:"doc,omitempty"`
	Pos *Position `json:"pos,omitempty"`
}

// EnumMember is one value of an enum.
type EnumMember struct {
	Name string   `json:"name"`
	Doc  string   `json:"doc,omitempty"`
	Pos  Position `json:"pos"`
}

// Enum is a closed set of named values.
type Enum struct {
	Name    string       `json:"name"`
	Members []EnumMember `json:"members,omitempty"`
	Doc     string       `json:"doc,omitempty"`
	Pos     Position     `json:"pos"`
}

// TypeRef is the type of a field, parameter, request or response.
type TypeRef struct {
	// Kind is scalar, enum, message, union, list or map. It decides which fields are set.
	Kind string `json:"kind"`

	// Name is the scalar or declaration name; absent for list and map.
	Name string `json:"name,omitempty"`

	// Key is the scalar type of the keys; map only.
	Key string `json:"key,omitempty"`

	// Elem is the item type of a list or the value type of a map.
	Elem *TypeRef `json:"elem,omitempty"`
}

// Validation is one rule that values of a field must pass.
type Validation struct {
	// Name is the canonical name, never an alias.
	Name string `json:"name"`

	// Level is element (the value, or each item), list or map (the collection as a whole).
	Level string `json:"level"`

	// Value is the argument: a string, number, boolean or an array of those.
	Value any `json:"value,omitempty"`

	// Custom means the rule is declared in Model.Validations and the plugin implements it.
	Custom bool   `json:"custom,omitempty"`
	Doc    string `json:"doc,omitempty"`

	// Message is the failure message to report, always set: the declared one of a custom
	// rule, and Name for a built-in one.
	Message string `json:"message"`
}

// Field is a field of a message or a member of a union.
type Field struct {
	Name string  `json:"name"`
	Type TypeRef `json:"type"`

	// Required is set by a trailing "!". Union members are never required.
	Required bool `json:"required,omitempty"`

	// Via is where the value travels: path, query, header, body, cookie, form or multipart.
	// Always set, body by default.
	Via string `json:"via"`

	// WireName is the header or cookie name; absent when not written.
	WireName string `json:"wire_name,omitempty"`

	// Separator splits the items of a query list. Always set for one, never otherwise.
	Separator string `json:"separator,omitempty"`

	// Cookie holds the attributes of a cookie the response sets. Always set for a cookie
	// field of a message that is a response, never otherwise. A request ignores it.
	Cookie *CookieAttributes `json:"cookie,omitempty"`

	// Terminal marks the event that ends a stream, and IsError one that reports an error.
	// Only members of a streamed union set them.
	Terminal bool `json:"terminal,omitempty"`
	IsError  bool `json:"is_error,omitempty"`

	// Default and Example are absent when not written. Written false and 0 are kept.
	Default any `json:"default,omitempty"`
	Example any `json:"example,omitempty"`

	// Validations are in the order written.
	Validations []Validation `json:"validations,omitempty"`
	Doc         string       `json:"doc,omitempty"`
	Pos         Position     `json:"pos"`
}

// CookieAttributes describe a cookie that a response sets. The cookie has no domain, so only
// the host that set it receives it.
type CookieAttributes struct {
	HTTPOnly bool `json:"http_only"`
	Secure   bool `json:"secure"`

	// SameSite is strict, lax or none.
	SameSite string `json:"same_site"`
	Path     string `json:"path"`

	// MaxAge is in seconds; absent when the cookie lasts for the browser session.
	MaxAge int64 `json:"max_age,omitempty"`
}

// Message is a named set of fields.
type Message struct {
	Name   string   `json:"name"`
	Fields []Field  `json:"fields,omitempty"`
	Doc    string   `json:"doc,omitempty"`
	Pos    Position `json:"pos"`
}

// Union is a value that is exactly one of its members. Each member is a different message.
// A union that is streamed has at least one terminal member.
type Union struct {
	Name    string   `json:"name"`
	Members []Field  `json:"members,omitempty"`
	Doc     string   `json:"doc,omitempty"`
	Pos     Position `json:"pos"`
}

// Param is one setting a middleware takes.
type Param struct {
	Name string  `json:"name"`
	Type TypeRef `json:"type"`

	// Default is absent when there is none, and then every use of the middleware gives a value.
	Default any      `json:"default,omitempty"`
	Doc     string   `json:"doc,omitempty"`
	Pos     Position `json:"pos"`
}

// Middleware is a named step that runs around endpoints. The plugin implements it.
type Middleware struct {
	Name   string   `json:"name"`
	Params []Param  `json:"params,omitempty"`
	Doc    string   `json:"doc,omitempty"`
	Pos    Position `json:"pos"`
}

// ValidationDef declares a custom validation. The plugin implements the check.
type ValidationDef struct {
	Name string `json:"name"`

	// Type is the type of the argument: a scalar or a list of scalars.
	Type TypeRef `json:"type"`

	// AppliesTo lists the target words as written: scalar names, integer, decimal or number.
	AppliesTo []string `json:"applies_to,omitempty"`

	// Message is the failure message, always set.
	Message string   `json:"message,omitempty"`
	Doc     string   `json:"doc,omitempty"`
	Pos     Position `json:"pos"`
}

// Resource is a group of endpoints under one path, which no other resource overlaps.
type Resource struct {
	Name string `json:"name"`

	// Path is the base path of the resource, including the service base. An endpoint may
	// extend it.
	Path      string     `json:"path"`
	Endpoints []Endpoint `json:"endpoints,omitempty"`
	Doc       string     `json:"doc,omitempty"`
	Pos       Position   `json:"pos"`
}

// Parts groups the field names of a message by where they travel, each list in source order.
type Parts struct {
	Path      []string `json:"path,omitempty"`
	Query     []string `json:"query,omitempty"`
	Header    []string `json:"header,omitempty"`
	Cookie    []string `json:"cookie,omitempty"`
	Form      []string `json:"form,omitempty"`
	Multipart []string `json:"multipart,omitempty"`
	Body      []string `json:"body,omitempty"`
}

// PathParam is one placeholder in an endpoint path.
type PathParam struct {
	Name string  `json:"name"`
	Type TypeRef `json:"type"`

	// Level is the position of the path element that holds it, counting from 1.
	Level int `json:"level"`

	// Prefix and Suffix are the fixed text around the placeholder in that element.
	Prefix string `json:"prefix,omitempty"`
	Suffix string `json:"suffix,omitempty"`
}

// Response is what an endpoint returns on success.
type Response struct {
	Type TypeRef `json:"type"`

	// Stream means a sequence of values is sent, and Type is then a union.
	Stream bool `json:"stream,omitempty"`

	// Parts is only present when Type is a message. It uses header, cookie and body.
	Parts *Parts `json:"parts,omitempty"`
}

// EffectiveAccess is the security that applies to an endpoint after all levels are combined.
type EffectiveAccess struct {
	// Access is public or protected, always set. It is protected when no scheme is declared.
	Access string `json:"access"`

	// Schemes names the security schemes that apply.
	Schemes []string `json:"schemes,omitempty"`

	// Require lists the scopes asked of the caller. For a scheme that declares no scopes they
	// are informative only.
	Require []string `json:"require,omitempty"`
}

// ErrorUse is an error as one endpoint returns it.
type ErrorUse struct {
	Error  string `json:"error"`
	Status int    `json:"status"`
	Type   string `json:"type"`
	Title  string `json:"title"`

	// Doc is the comment above the yields line that applies.
	Doc string `json:"doc,omitempty"`
}

// ParamValue is the value one middleware parameter has on one endpoint.
type ParamValue struct {
	Name string `json:"name"`

	// Value is the one written in the use line, or else the parameter's default.
	Value any `json:"value"`

	// Doc is the comment above the value in the use line; absent for a default.
	Doc string `json:"doc,omitempty"`
}

// MiddlewareUse is a middleware applied to an endpoint.
type MiddlewareUse struct {
	Name string `json:"name"`

	// Params has every parameter of the middleware, in declaration order.
	Params []ParamValue `json:"params,omitempty"`

	// Doc is the comment above the use line that applies.
	Doc string `json:"doc,omitempty"`
}

// EndpointRef points to an endpoint by resource and endpoint name.
type EndpointRef struct {
	Resource string `json:"resource"`
	Endpoint string `json:"endpoint"`
}

// Endpoint is one operation, with everything inherited from the service and resource applied.
type Endpoint struct {
	Name string `json:"name"`

	// Method is get, post, put, patch, delete or query.
	Method string `json:"method"`

	// Action marks a custom operation, which is told apart by Verb.
	Action bool `json:"action,omitempty"`

	// Path is the full path: the service base, the resource base and the path of the endpoint,
	// without the verb.
	Path string `json:"path"`

	// Verb is the action name in snake_case, without the ":" that precedes it in a URL.
	// Only present for actions.
	Verb string `json:"verb,omitempty"`

	// Route is the URL pattern the endpoint is served at, without the method: Path, followed
	// for an action by ":" and Verb.
	Route string `json:"route"`

	// Params are the placeholders of Path, in path order.
	Params []PathParam `json:"params,omitempty"`

	// Request is absent when the endpoint takes nothing.
	Request *TypeRef `json:"request,omitempty"`

	// RequestParts is only present when Request is a message. Otherwise it is all body.
	RequestParts *Parts `json:"request_parts,omitempty"`

	// Response is absent when the endpoint returns nothing.
	Response *Response       `json:"response,omitempty"`
	Security EffectiveAccess `json:"security"`

	// Errors are the ones yielded at any level, outer levels first.
	Errors []ErrorUse `json:"errors,omitempty"`

	// Middlewares are in the order they run, outermost first.
	Middlewares []MiddlewareUse `json:"middlewares,omitempty"`
	Tags        []string        `json:"tags,omitempty"`

	// Deprecated and Sunset are dates as YYYY-MM-DD, when written.
	Deprecated string `json:"deprecated,omitempty"`
	Sunset     string `json:"sunset,omitempty"`

	// Replacement is the endpoint to use instead of a deprecated one, when written.
	Replacement *EndpointRef `json:"replacement,omitempty"`
	Doc         string       `json:"doc,omitempty"`
	Pos         Position     `json:"pos"`
}
