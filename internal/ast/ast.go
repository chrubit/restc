// SPDX-License-Identifier: GPL-3.0-or-later

// Package ast defines the tree the parser produces.
package ast

import "github.com/chrubit/restc/internal/token"

// File holds the parsed contents of one source file.
type File struct {
	Declarations []Declaration
}

// Declaration is a top-level item:
// *Service, *Security, *Resource, *Message, *Enum or *Error.
type Declaration interface {
	declaration()
}

// Documented is embedded by every node that can carry a doc comment: the
// comment lines directly above the item, with no blank line in between.
type Documented struct {
	Doc string // empty when the item has no doc comment
}

// Block holds the members shared by services, resources and endpoints, so
// middleware and error responses can be declared at any of the three levels.
type Block struct {
	Properties []Property
	Uses       []Use   // middleware applied at this level
	Yields     []Yield // error responses declared at this level
}

type Service struct {
	Pos  token.Pos
	Name string
	Documented
	Block
}

type Security struct {
	Pos        token.Pos
	Name       string
	Properties []Property
	Documented
}

type Resource struct {
	Pos  token.Pos
	Name string
	Block
	Endpoints []Endpoint
	Documented
}

// Message covers every declaration whose body is a list of fields. The
// validations block has no Name.
type Message struct {
	Pos    token.Pos
	Kind   MessageKind
	Name   string
	Fields []Field
	Documented
}

type Enum struct {
	Pos     token.Pos
	Name    string
	Members []EnumMember
	Documented
}

// Error is a named, reusable failure that blocks can yield:
//
//	error ErrUserNotFound {
//		status: 404
//		type: "user-not-found"
//		title: "User not found"
//	}
type Error struct {
	Pos        token.Pos
	Name       string
	Properties []Property
	Documented
}

func (*Service) declaration()  {}
func (*Security) declaration() {}
func (*Resource) declaration() {}
func (*Message) declaration()  {}
func (*Enum) declaration()     {}
func (*Error) declaration()    {}

// MessageKind tells which keyword introduced a Message.
type MessageKind int

const (
	MESSAGE MessageKind = iota
	UNION
	MIDDLEWARE
	VALIDATION
)

var messageKindNames = [...]string{
	MESSAGE:    "MESSAGE",
	UNION:      "UNION",
	MIDDLEWARE: "MIDDLEWARE",
	VALIDATION: "VALIDATIONS",
}

func (kind MessageKind) String() string {
	if int(kind) < len(messageKindNames) {
		return messageKindNames[kind]
	}
	return "MessageKind(?)"
}

// MarshalText makes encoding/json print the name instead of a number.
func (kind MessageKind) MarshalText() ([]byte, error) {
	return []byte(kind.String()), nil
}

type EnumMember struct {
	Pos  token.Pos
	Name string
	Documented
}

// Use attaches a middleware: use RateLimit { rpm: 200 }.
type Use struct {
	Pos        token.Pos
	Name       string
	Properties []Property
	Documented
}

// Yield declares an error a block can return:
//
//	yields ErrNotFound
type Yield struct {
	Pos  token.Pos
	Name string
	Documented
}

// Endpoint is one HTTP operation inside a resource.
type Endpoint struct {
	Pos      token.Pos
	Method   string // get, post, put, query, patch or delete
	Action   bool   // declared with the action modifier: a custom verb such as :archive
	Name     string
	Request  *TypeRef // nil when written as ()
	Response *TypeRef // nil when written as returns ()
	Stream   bool     // response was declared with the stream modifier
	Documented
	Block
}

type Field struct {
	Pos        token.Pos
	Type       TypeRef
	Name       string
	Required   bool // declared with a trailing !
	Properties []Property
	Documented
}

// TypeRef names a type: Book, Book[], map<string, Book> or map<string, Book[]>[].
type TypeRef struct {
	Pos    token.Pos
	Name   string   // the named type; empty when Map is set
	Map    *MapType // non-nil for map types
	IsList bool     // a trailing []
}

type MapType struct {
	Key   string
	Value TypeRef
}

// Property is a key: value pair inside a block.
type Property struct {
	Pos   token.Pos
	Key   string
	Value Value
	Documented
}

// Value is the right-hand side of a property. A scalar keeps the lexer's
// kind and raw text (strings keep their escapes). A list sets IsList and
// fills Items, and leaves Kind and Text empty.
type Value struct {
	Pos    token.Pos
	Kind   token.Kind // STRING, INT, FLOAT, BOOL or IDENT for scalars
	Text   string
	IsList bool
	Items  []Value
}
