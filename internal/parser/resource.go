// SPDX-License-Identifier: GPL-3.0-or-later

package parser

import (
	"slices"
	"strings"

	"github.com/chrubit/restc/internal/ast"
	"github.com/chrubit/restc/internal/token"
)

const (
	returnsKeyword = "returns"
	streamKeyword  = "stream"
	actionKeyword  = "action"
)

var httpMethods = []string{"get", "post", "put", "patch", "delete", "query"}

// actionMethods are the methods that may be followed by the action modifier.
var actionMethods = []string{"get", "post", "query"}

func (p *parser) parseResource(keyword token.Token) *ast.Resource {
	name := p.expect(token.IDENT)
	resource := &ast.Resource{
		Pos:        keyword.Pos,
		Documented: p.docAt(keyword.Pos),
		Name:       name.Text,
	}

	p.parseBlock(&resource.Block, func() {
		resource.Endpoints = append(resource.Endpoints, p.parseEndpoint())
	})
	return resource
}

func (p *parser) parseEndpoint() ast.Endpoint {
	method := p.expect(token.IDENT)
	if !slices.Contains(httpMethods, method.Text) {
		p.fail(method.Pos, "unknown HTTP method %q", method.Text)
	}

	actionModifier, isAction := p.acceptActionModifier()
	if isAction && !slices.Contains(actionMethods, method.Text) {
		p.fail(actionModifier.Pos, "%s is not allowed with %s (allowed: %s)",
			actionKeyword, method.Text, strings.Join(actionMethods, ", "))
	}

	name := p.expect(token.IDENT)

	p.expect(token.LPAREN)
	request := p.parseOptionalTypeRef()
	p.expect(token.RPAREN)

	p.expectWord(returnsKeyword)

	p.expect(token.LPAREN)
	isStream := p.acceptStreamModifier()
	response := p.parseOptionalTypeRef()
	p.expect(token.RPAREN)

	endpoint := ast.Endpoint{
		Pos:        method.Pos,
		Documented: p.docAt(method.Pos),
		Method:     method.Text,
		Action:     isAction,
		Name:       name.Text,
		Request:    request,
		Response:   response,
		Stream:     isStream,
	}

	if p.at(token.LBRACE) {
		p.parseBlock(&endpoint.Block, nil)
	}
	return endpoint
}

// parseOptionalTypeRef parses a type, or returns nil when the parentheses
// are empty. Empty parentheses mean "nothing", so no keyword is needed.
func (p *parser) parseOptionalTypeRef() *ast.TypeRef {
	if p.at(token.RPAREN) {
		return nil
	}
	typeRef := p.parseTypeRef()
	return &typeRef
}

// acceptActionModifier consumes "action" when a name follows it, so an
// endpoint that is itself called action still parses as a name.
func (p *parser) acceptActionModifier() (token.Token, bool) {
	if p.atWord(actionKeyword) && p.peekAt(1).Kind == token.IDENT {
		return p.next(), true
	}
	return token.Token{}, false
}

// acceptStreamModifier consumes "stream" when a type name follows it, so a
// type that is itself called stream still parses as a type.
func (p *parser) acceptStreamModifier() bool {
	if p.atWord(streamKeyword) && p.peekAt(1).Kind == token.IDENT {
		p.next()
		return true
	}
	return false
}
