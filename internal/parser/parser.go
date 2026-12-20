// Package parser builds an AST from the lexer's tokens.
//
// Grammar:
//
//	file         = { service | security | resource | message | enum }
//	service      = "service" IDENT block
//	security     = "security" IDENT properties
//	message      = ( "message" | "union" | "middleware" | "validation" ) IDENT fields
//	enum         = "enum" IDENT "{" { IDENT } "}"
//
//	resource     = "resource" IDENT "{" { member | endpoint } "}"
//	endpoint     = METHOD [ "action" ] IDENT "(" [ typeRef ] ")" "returns"
//	               "(" [ [ "stream" ] typeRef ] ")" [ block ]
//
//	block        = "{" { member } "}"
//	member       = property | use | yields
//	use          = "use" IDENT [ properties ]
//	yields       = "yields" INT properties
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
// Empty parentheses mean "nothing": () takes no request and returns () has no
// response body. The action modifier is only allowed after get, post and query.
//
// Services, resources and endpoints share the same members, so use and yields
// can appear at any of the three levels, in any order. A word followed by ":"
// is always a property, even if it is spelled like a keyword. All other
// keywords are matched by text, only where the grammar expects them.
package parser

import (
	"chrubit.com/restc/internal/ast"
	"chrubit.com/restc/internal/token"
)

type parser struct {
	fileSet *token.FileSet
	tokens  []token.Token
	index   int
}

// Parse builds the AST for one file. The tokens must come from lexer.Tokenize,
// so they end with EOF. Parsing stops at the first error.
func Parse(fileSet *token.FileSet, tokens []token.Token) (file *ast.File, err error) {
	p := &parser{fileSet: fileSet, tokens: withoutComments(tokens)}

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
