// Package ast defines the tree the parser produces.
package ast

import "chrubit.com/restc/internal/token"

// File holds the parsed contents of one source file.
type File struct {
	Declarations []Declaration
}

// Declaration is a top-level item:
// *Service, *Security, *Resource, *Message or *Enum.
type Declaration interface {
	declaration()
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
	Block
}

type Security struct {
	Pos        token.Pos
	Name       string
	Properties []Property
}

type Resource struct {
	Pos  token.Pos
	Name string
	Block
	Endpoints []Endpoint
}

// Message covers every declaration whose body is a list of fields.
type Message struct {
	Pos    token.Pos
	Kind   MessageKind
	Name   string
	Fields []Field
}

type Enum struct {
	Pos     token.Pos
	Name    string
	Members []EnumMember
}

func (*Service) declaration()  {}
func (*Security) declaration() {}
func (*Resource) declaration() {}
func (*Message) declaration()  {}
func (*Enum) declaration()     {}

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
	VALIDATION: "VALIDATION",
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
}

// Use attaches a middleware: use RateLimit { rpm: 200 }.
type Use struct {
	Pos        token.Pos
	Name       string
	Properties []Property
}

// Yield declares an error response: yields 404 { message: "..." }.
type Yield struct {
	Pos        token.Pos
	Status     string // raw status text, e.g. "404"
	Properties []Property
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
	Block
}

type Field struct {
	Pos        token.Pos
	Type       TypeRef
	Name       string
	Required   bool // declared with a trailing !
	Properties []Property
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
