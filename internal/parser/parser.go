// SPDX-License-Identifier: GPL-3.0-or-later

// Package parser builds an AST from the lexer's tokens.
//
// Grammar:
//
//	file         = { service | security | resource | message | enum | error
//	                 | validations }
//	service      = "service" IDENT block
//	security     = "security" IDENT properties
//	message      = ( "message" | "union" | "middleware" ) IDENT fields
//	enum         = "enum" IDENT "{" { IDENT } "}"
//	error        = "error" IDENT properties
//	validations  = "validations" fields
//
//	resource     = "resource" IDENT "{" { member | endpoint } "}"
//	endpoint     = METHOD [ "action" ] IDENT "(" [ typeRef ] ")" "returns"
//	               "(" [ [ "stream" ] typeRef ] ")" [ block ]
//
//	block        = "{" { member } "}"
//	member       = property | use | yields
//	use          = "use" IDENT [ properties ]
//	yields       = "yields" IDENT
//
//	fields       = "{" { field } "}"
//	field        = typeRef IDENT [ "!" ] [ properties ]
//	properties   = "{" { property } "}"
//	property     = IDENT ":" value
//	typeRef      = ( IDENT | map ) [ "[" "]" ]
//	map          = "map" "<" IDENT "," typeRef ">"
//	value        = STRING | INT | FLOAT | BOOL | IDENT | list
//	list         = "[" [ value { "," value } [ "," ] ] "]"
//
// A package has at most one validations block, which declares all its custom
// validations.
//
// Each member of a union is a message, and no union names the same message twice.
// A union that is a stream response marks the event that ends the stream with
// terminal: true, and needs at least one. is_error: true marks an event that
// reports an error.
//
// Empty parentheses mean "nothing": () takes no request and returns () has no
// response body. The action modifier is only allowed after get, post and query.
//
// Services, resources and endpoints share the same members, so use and yields
// can appear at any of the three levels, in any order. A word followed by ":"
// is always a property, even if it is spelled like a keyword. All other
// keywords are matched by text, only where the grammar expects them.
//
// A middleware used by a service applies to all its endpoints, and one used by a
// resource to the endpoints of that resource. It is declared once per level, and
// never again at a narrower level of the same path.
//
// Comments are not part of the grammar, with one exception: comment lines
// directly above an item, with no blank line between, become its doc comment
// (see docs.go). Any item that starts a line can have one. Comments after
// code and comments followed by a blank line are dropped.
package parser

import (
	"github.com/chrubit/restc/internal/ast"
	"github.com/chrubit/restc/internal/token"
)

type parser struct {
	fileSet *token.FileSet
	tokens  []token.Token
	docs    docComments
	index   int
}

// Parse builds the AST for one file. The tokens must come from lexer.Tokenize,
// so they end with EOF. Parsing stops at the first error.
func Parse(fileSet *token.FileSet, tokens []token.Token) (file *ast.File, err error) {
	p := &parser{
		fileSet: fileSet,
		tokens:  withoutComments(tokens),
		docs:    collectDocs(fileSet, tokens),
	}

	defer func() {
		if recovered := recover(); recovered != nil {
			syntaxError, isSyntaxError := recovered.(*Error)
			if !isSyntaxError {
				panic(recovered)
			}
			err = syntaxError
		}
	}()

	p.rejectIllegalTokens()
	return p.parseFile(), nil
}

func withoutComments(tokens []token.Token) []token.Token {
	kept := make([]token.Token, 0, len(tokens))
	for _, tok := range tokens {
		if tok.Kind != token.COMMENT {
			kept = append(kept, tok)
		}
	}
	return kept
}

// rejectIllegalTokens reports the lexer's first error, if there is one.
func (p *parser) rejectIllegalTokens() {
	for _, tok := range p.tokens {
		if tok.Kind == token.ILLEGAL {
			p.fail(tok.Pos, "%s", tok.Error)
		}
	}
}
