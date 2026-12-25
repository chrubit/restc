// SPDX-License-Identifier: GPL-3.0-or-later

package parser

import (
	"github.com/chrubit/restc/internal/ast"
	"github.com/chrubit/restc/internal/token"
)

const (
	serviceKeyword  = "service"
	securityKeyword = "security"
	resourceKeyword = "resource"
	enumKeyword     = "enum"
	errorKeyword    = "error"

	validationsKeyword = "validations"
	validationKeyword  = "validation"
)

var messageKinds = map[string]ast.MessageKind{
	"message":    ast.MESSAGE,
	"union":      ast.UNION,
	"middleware": ast.MIDDLEWARE,
}

func (p *parser) parseFile() *ast.File {
	file := &ast.File{}
	for !p.at(token.EOF) {
		file.Declarations = append(file.Declarations, p.parseDeclaration())
	}
	return file
}

func (p *parser) parseDeclaration() ast.Declaration {
	keyword := p.expect(token.IDENT)

	if kind, isMessage := messageKinds[keyword.Text]; isMessage {
		return p.parseMessage(keyword, kind)
	}

	switch keyword.Text {
	case serviceKeyword:
		return p.parseService(keyword)
	case securityKeyword:
		return p.parseSecurity(keyword)
	case resourceKeyword:
		return p.parseResource(keyword)
	case enumKeyword:
		return p.parseEnum(keyword)
	case errorKeyword:
		return p.parseError(keyword)
	case validationsKeyword:
		return p.parseValidations(keyword)
	case validationKeyword:
		p.failNamedValidations(keyword.Pos)
		return nil // unreachable: fail panics
	default:
		p.fail(keyword.Pos, "unknown declaration %q", keyword.Text)
		return nil // unreachable: fail panics
	}
}

func (p *parser) parseService(keyword token.Token) *ast.Service {
	name := p.expect(token.IDENT)
	service := &ast.Service{
		Pos:        keyword.Pos,
		Documented: p.docAt(keyword.Pos),
		Name:       name.Text,
	}
	p.parseBlock(&service.Block, nil)
	return service
}

func (p *parser) parseSecurity(keyword token.Token) *ast.Security {
	name := p.expect(token.IDENT)
	properties := p.parseProperties()
	return &ast.Security{
		Pos:        keyword.Pos,
		Documented: p.docAt(keyword.Pos),
		Name:       name.Text,
		Properties: properties,
	}
}

func (p *parser) parseMessage(keyword token.Token, kind ast.MessageKind) *ast.Message {
	name := p.expect(token.IDENT)
	fields := p.parseFields()
	return &ast.Message{
		Pos:        keyword.Pos,
		Documented: p.docAt(keyword.Pos),
		Kind:       kind,
		Name:       name.Text,
		Fields:     fields,
	}
}

// parseValidations parses validations { ... }, which has no name.
func (p *parser) parseValidations(keyword token.Token) *ast.Message {
	if p.at(token.IDENT) {
		p.failNamedValidations(p.peek().Pos)
	}
	return &ast.Message{
		Pos:        keyword.Pos,
		Documented: p.docAt(keyword.Pos),
		Kind:       ast.VALIDATION,
		Fields:     p.parseFields(),
	}
}

func (p *parser) failNamedValidations(pos token.Pos) {
	p.fail(pos, "the %s block has no name: declare all validations together in one %s { ... }",
		validationsKeyword, validationsKeyword)
}

func (p *parser) parseEnum(keyword token.Token) *ast.Enum {
	name := p.expect(token.IDENT)

	p.expect(token.LBRACE)
	var members []ast.EnumMember
	for !p.at(token.RBRACE) {
		member := p.expect(token.IDENT)
		members = append(members, ast.EnumMember{
			Pos:        member.Pos,
			Documented: p.docAt(member.Pos),
			Name:       member.Text,
		})
	}
	p.expect(token.RBRACE)

	return &ast.Enum{
		Pos:        keyword.Pos,
		Documented: p.docAt(keyword.Pos),
		Name:       name.Text,
		Members:    members,
	}
}

// parseError parses error ErrName { type: "..." ... }. An error is always
// named, so a number where the name belongs gets a message that says so.
func (p *parser) parseError(keyword token.Token) *ast.Error {
	if p.at(token.INT) {
		p.fail(p.peek().Pos, "%s needs a name, such as %s ErrUserNotFound { ... }",
			errorKeyword, errorKeyword)
	}
	name := p.expect(token.IDENT)
	properties := p.parseProperties()
	return &ast.Error{
		Pos:        keyword.Pos,
		Documented: p.docAt(keyword.Pos),
		Name:       name.Text,
		Properties: properties,
	}
}
