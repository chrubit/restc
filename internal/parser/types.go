// SPDX-License-Identifier: GPL-3.0-or-later

package parser

import (
	"github.com/chrubit/restc/internal/ast"
	"github.com/chrubit/restc/internal/token"
)

const mapKeyword = "map"

func (p *parser) parseFields() []ast.Field {
	p.expect(token.LBRACE)
	var fields []ast.Field
	for !p.at(token.RBRACE) {
		fields = append(fields, p.parseField())
	}
	p.expect(token.RBRACE)
	return fields
}

func (p *parser) parseField() ast.Field {
	fieldType := p.parseTypeRef()
	name := p.expect(token.IDENT)
	required := p.accept(token.BANG)

	var properties []ast.Property
	if p.at(token.LBRACE) {
		properties = p.parseProperties()
	}

	return ast.Field{
		Pos:        fieldType.Pos,
		Documented: p.docAt(fieldType.Pos),
		Type:       fieldType,
		Name:       name.Text,
		Required:   required,
		Properties: properties,
	}
}

func (p *parser) parseTypeRef() ast.TypeRef {
	typeRef := p.parseBaseType()
	if p.accept(token.LBRACK) {
		p.expect(token.RBRACK)
		typeRef.IsList = true
	}
	return typeRef
}

func (p *parser) parseBaseType() ast.TypeRef {
	if p.atMapType() {
		return p.parseMapType()
	}
	name := p.expect(token.IDENT)
	return ast.TypeRef{Pos: name.Pos, Name: name.Text}
}

func (p *parser) atMapType() bool {
	return p.atWord(mapKeyword) && p.peekAt(1).Kind == token.LANGLE
}

func (p *parser) parseMapType() ast.TypeRef {
	keyword := p.next()

	p.expect(token.LANGLE)
	key := p.expect(token.IDENT)
	p.expect(token.COMMA)
	value := p.parseTypeRef()
	p.expect(token.RANGLE)

	return ast.TypeRef{
		Pos: keyword.Pos,
		Map: &ast.MapType{Key: key.Text, Value: value},
	}
}
