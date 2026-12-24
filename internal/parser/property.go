// SPDX-License-Identifier: GPL-3.0-or-later

package parser

import (
	"github.com/chrubit/restc/internal/ast"
	"github.com/chrubit/restc/internal/token"
)

// parseProperties parses a { key: value ... } block.
func (p *parser) parseProperties() []ast.Property {
	p.expect(token.LBRACE)
	var properties []ast.Property
	for !p.at(token.RBRACE) {
		properties = append(properties, p.parseProperty())
	}
	p.expect(token.RBRACE)
	return properties
}

func (p *parser) parseProperty() ast.Property {
	key := p.expect(token.IDENT)
	p.expect(token.COLON)
	value := p.parseValue()
	return ast.Property{
		Pos:        key.Pos,
		Documented: p.docAt(key.Pos),
		Key:        key.Text,
		Value:      value,
	}
}

func (p *parser) parseValue() ast.Value {
	if p.at(token.LBRACK) {
		return p.parseListValue()
	}

	tok := p.peek()
	if !tok.Kind.IsLiteral() && tok.Kind != token.IDENT {
		p.fail(tok.Pos, "expected a value, found %s", describeToken(tok))
	}
	p.next()
	return ast.Value{Pos: tok.Pos, Kind: tok.Kind, Text: tok.Text}
}

// parseListValue parses [ value, value, ... ]. A trailing comma is allowed.
func (p *parser) parseListValue() ast.Value {
	open := p.expect(token.LBRACK)
	list := ast.Value{Pos: open.Pos, IsList: true}

	for !p.at(token.RBRACK) {
		list.Items = append(list.Items, p.parseValue())
		if !p.accept(token.COMMA) {
			break
		}
	}
	p.expect(token.RBRACK)
	return list
}
