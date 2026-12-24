// SPDX-License-Identifier: GPL-3.0-or-later

// Package token defines the vocabulary shared by the lexer and everything after it.
package token

import (
	"fmt"
	"strings"
)

// Kind identifies the category of a Token.
type Kind int

const (
	ILLEGAL Kind = iota // malformed input, see Token.Error
	EOF

	COMMENT // everything after //

	IDENT  // uint32, per_page, null, query
	STRING // "Greeter API" (excludes quotes, escapes stay raw)
	INT    // 20, 0, -1
	FLOAT  // 1.5, -0.25
	BOOL   // true, false

	// Punctuation kinds must stay contiguous: IsPunctuation relies on it.
	LBRACE // {
	RBRACE // }
	LPAREN // (
	RPAREN // )
	LBRACK // [
	RBRACK // ]
	COLON  // :
	COMMA  // ,
	BANG   // !
	LANGLE // <
	RANGLE // >
)

const (
	firstPunctuation = LBRACE
	lastPunctuation  = RANGLE
)

var kindNames = [...]string{
	ILLEGAL: "ILLEGAL",
	EOF:     "EOF",
	COMMENT: "COMMENT",
	IDENT:   "IDENT",
	STRING:  "STRING",
	INT:     "INT",
	FLOAT:   "FLOAT",
	BOOL:    "BOOL",
	LBRACE:  "LBRACE",
	RBRACE:  "RBRACE",
	LPAREN:  "LPAREN",
	RPAREN:  "RPAREN",
	LBRACK:  "LBRACKET",
	RBRACK:  "RBRACKET",
	COLON:   "COLON",
	COMMA:   "COMMA",
	BANG:    "BANG",
	LANGLE:  "LANGLE",
	RANGLE:  "RANGLE",
}

var punctuationSymbols = [...]string{
	LBRACE: "{",
	RBRACE: "}",
	LPAREN: "(",
	RPAREN: ")",
	LBRACK: "[",
	RBRACK: "]",
	COLON:  ":",
	COMMA:  ",",
	BANG:   "!",
	LANGLE: "<",
	RANGLE: ">",
}

var punctuationKindsBySymbol = indexPunctuationKinds()

func indexPunctuationKinds() map[byte]Kind {
	kinds := make(map[byte]Kind)
	for kind := firstPunctuation; kind <= lastPunctuation; kind++ {
		kinds[punctuationSymbols[kind][0]] = kind
	}
	return kinds
}

// PunctuationKind returns the kind for a punctuation character such as '{'.
func PunctuationKind(char byte) (Kind, bool) {
	kind, found := punctuationKindsBySymbol[char]
	return kind, found
}

func (kind Kind) String() string {
	if int(kind) < len(kindNames) {
		return kindNames[kind]
	}
	return fmt.Sprintf("Kind(%d)", int(kind))
}

// Symbol returns the printable text of a punctuation kind ("{" for LBRACE),
// or the kind's name for everything else. Useful in parser error messages.
func (kind Kind) Symbol() string {
	if kind.IsPunctuation() {
		return punctuationSymbols[kind]
	}
	return kind.String()
}

func (kind Kind) IsPunctuation() bool {
	return kind >= firstPunctuation && kind <= lastPunctuation
}

func (kind Kind) IsNumber() bool {
	return kind == INT || kind == FLOAT
}

// IsLiteral reports whether the kind is a value written directly in the source.
func (kind Kind) IsLiteral() bool {
	return kind.IsNumber() || kind == BOOL || kind == STRING
}

// Token is a single lexeme. Resolve Pos to a line and column with FileSet.Position.
type Token struct {
	Kind  Kind
	Text  string
	Pos   Pos
	Error string // set only when Kind is ILLEGAL
}

func (token Token) IsNegativeInt() bool {
	return token.Kind == INT && strings.HasPrefix(token.Text, "-")
}

func (token Token) IsNegativeFloat() bool {
	return token.Kind == FLOAT && strings.HasPrefix(token.Text, "-")
}

func (token Token) String() string {
	if token.Error != "" {
		return fmt.Sprintf("%s %q (%s)", token.Kind, token.Text, token.Error)
	}
	return fmt.Sprintf("%s %q", token.Kind, token.Text)
}
