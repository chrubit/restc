// SPDX-License-Identifier: GPL-3.0-or-later

package parser

import (
	"fmt"

	"github.com/chrubit/restc/internal/token"
)

// peek returns the current token without consuming it.
func (p *parser) peek() token.Token {
	return p.peekAt(0)
}

// peekAt looks offset tokens ahead without consuming anything. Looking past
// the end returns the final EOF token.
func (p *parser) peekAt(offset int) token.Token {
	index := p.index + offset
	if index >= len(p.tokens) {
		index = len(p.tokens) - 1
	}
	return p.tokens[index]
}

// next consumes and returns the current token. It never moves past EOF.
func (p *parser) next() token.Token {
	tok := p.tokens[p.index]
	if tok.Kind != token.EOF {
		p.index++
	}
	return tok
}

func (p *parser) at(kind token.Kind) bool {
	return p.peek().Kind == kind
}

// atWord reports whether the current token is an IDENT with exactly this text.
func (p *parser) atWord(word string) bool {
	tok := p.peek()
	return tok.Kind == token.IDENT && tok.Text == word
}

// atProperty reports whether a "key:" starts here.
func (p *parser) atProperty() bool {
	return p.at(token.IDENT) && p.peekAt(1).Kind == token.COLON
}

// accept consumes the current token if it has the given kind.
func (p *parser) accept(kind token.Kind) bool {
	if !p.at(kind) {
		return false
	}
	p.next()
	return true
}

// expect consumes a token of the given kind, or fails.
func (p *parser) expect(kind token.Kind) token.Token {
	tok := p.peek()
	if tok.Kind != kind {
		p.fail(tok.Pos, "expected %s, found %s", describeKind(kind), describeToken(tok))
	}
	return p.next()
}

// expectWord consumes an IDENT with exactly the given text, or fails.
func (p *parser) expectWord(word string) {
	if !p.atWord(word) {
		tok := p.peek()
		p.fail(tok.Pos, "expected %q, found %s", word, describeToken(tok))
	}
	p.next()
}

func describeKind(kind token.Kind) string {
	if kind.IsPunctuation() {
		return fmt.Sprintf("%q", kind.Symbol())
	}
	return kind.String()
}

func describeToken(tok token.Token) string {
	switch {
	case tok.Kind == token.EOF:
		return "end of file"
	case tok.Kind.IsPunctuation():
		return fmt.Sprintf("%q", tok.Kind.Symbol())
	default:
		return fmt.Sprintf("%s %q", tok.Kind, tok.Text)
	}
}
