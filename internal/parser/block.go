package parser

import (
	"chrubit.com/restc/internal/ast"
	"chrubit.com/restc/internal/token"
)

const (
	useKeyword    = "use"
	yieldsKeyword = "yields"
)

// parseBlock parses { ... } where each member is a property, a use or a
// yields, in any order. Members that are none of those go to parseOther
// when it is given (resources pass one to read their endpoints), and are a
// syntax error otherwise.
func (p *parser) parseBlock(block *ast.Block, parseOther func()) {
	p.expect(token.LBRACE)
	for !p.at(token.RBRACE) {
		p.parseBlockMember(block, parseOther)
	}
	p.expect(token.RBRACE)
}

func (p *parser) parseBlockMember(block *ast.Block, parseOther func()) {
	switch {
	case p.atProperty():
		block.Properties = append(block.Properties, p.parseProperty())
	case p.atWord(useKeyword):
		block.Uses = append(block.Uses, p.parseUse())
	case p.atWord(yieldsKeyword):
		block.Yields = append(block.Yields, p.parseYield())
	case parseOther != nil:
		parseOther()
	default:
		tok := p.peek()
		p.fail(tok.Pos, "expected a property, use or yields, found %s", describeToken(tok))
	}
}

func (p *parser) parseUse() ast.Use {
	keyword := p.next()
	name := p.expect(token.IDENT)

	var properties []ast.Property
	if p.at(token.LBRACE) {
		properties = p.parseProperties()
	}
	return ast.Use{
		Pos:        keyword.Pos,
		Documented: p.docAt(keyword.Pos),
		Name:       name.Text,
		Properties: properties,
	}
}

func (p *parser) parseYield() ast.Yield {
	keyword := p.next()
	status := p.expect(token.INT)
	properties := p.parseProperties()
	return ast.Yield{
		Pos:        keyword.Pos,
		Documented: p.docAt(keyword.Pos),
		Status:     status.Text,
		Properties: properties,
	}
}
