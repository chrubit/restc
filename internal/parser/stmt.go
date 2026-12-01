package parser

import (
	"restc.org/restc/internal/ast"
	"restc.org/restc/internal/token"
)

// parseFile parses the statements of the whole file.
//
//	file = body
func (p *parser) parseFile() {
	for {
		p.file.Stmts = append(p.file.Stmts, p.parseStmts()...)
		if p.tok.Kind == token.EOF {
			break
		}

		// parseStmts stops only at the end of the file or at a "}", which at
		// the top level closes nothing.
		p.errorAt(p.tok.Pos, msgStrayBrace)
		p.next()
	}
	p.file.EOF = p.tok.Pos
}

// parseStmts parses statements up to the end of the body: a "}" or the end
// of the file.
//
//	body = { NL | statement ( NL | &RBRACE | &EOF ) }
func (p *parser) parseStmts() []*ast.Stmt {
	var stmts []*ast.Stmt
	for !p.atBodyEnd() {
		if p.tok.Kind == token.NL {
			p.next()
			continue
		}
		stmt := p.parseStmt()
		if stmt == nil {
			// The error is reported and the line skipped.
			continue
		}
		stmts = append(stmts, stmt)
		if !p.atStmtEnd() {
			p.unexpected(`a newline or "}" after the statement`)
			p.skipToLineEnd()
		}
	}
	return stmts
}

// atBodyEnd reports whether the current token ends a body.
func (p *parser) atBodyEnd() bool {
	return p.tok.Kind == token.EOF || p.tok.Kind == token.RBRACE
}

// atStmtEnd reports whether the current token may follow a statement.
func (p *parser) atStmtEnd() bool {
	return p.tok.Kind == token.NL || p.atBodyEnd()
}

// atName reports whether the current token can be the operand of a block.
func (p *parser) atName() bool {
	switch p.tok.Kind {
	case token.WORD, token.NUMBER, token.STRING:
		return true
	}
	return false
}

// parseStmt parses one statement. It returns nil, after reporting an error
// and skipping the line, if the current token cannot start a statement.
//
//	statement = WORD COLON TYPE [ "{" body "}" ]
//	          | WORD [ name ] [ "{" body "}" ]
//	          | WORD list
func (p *parser) parseStmt() *ast.Stmt {
	if p.tok.Kind != token.WORD {
		p.unexpected("a word to start a statement")
		p.skipToLineEnd()
		return nil
	}

	// The comment above belongs to the current token, which the next call
	// to parseLit consumes.
	doc := p.lead
	stmt := &ast.Stmt{Doc: doc, Keyword: p.parseLit()}
	switch {
	case p.tok.Kind == token.COLON:
		stmt.Colon = p.tok.Pos
		p.next()

		// A missing type was already reported by the lexer.
		if p.tok.Kind == token.TYPE {
			stmt.Type = p.parseType()
		}
	case p.tok.Kind == token.LBRACK:
		stmt.List = p.parseList()
	case p.atName():
		name := p.parseLit()
		stmt.Name = &name
	}
	if p.tok.Kind == token.LBRACE {
		if stmt.List != nil {
			p.errorAt(p.tok.Pos, msgListWithBody)
		}
		stmt.Body = p.parseBlock()
	}

	// The comment after the last token was read together with the token
	// that follows the statement.
	stmt.Comment = p.trailing
	return stmt
}

// parseLit consumes the current token as a literal.
func (p *parser) parseLit() ast.Lit {
	lit := ast.Lit{ValuePos: p.tok.Pos, Kind: p.tok.Kind, Value: p.tok.Text}
	p.next()
	return lit
}

// parseBlock parses a body, from "{" to the matching "}".
func (p *parser) parseBlock() *ast.Block {
	block := &ast.Block{Lbrace: p.tok.Pos}
	if !p.enter() {
		return block
	}
	defer p.leave()

	p.next()
	block.Stmts = p.parseStmts()
	if p.tok.Kind == token.RBRACE {
		block.Rbrace = p.tok.Pos
		p.next()
	} else {
		p.errorAt(block.Lbrace, msgUnclosedBrace)
	}
	return block
}

// parseList parses a list, from "[" to the matching "]".
//
//	list = "[" [ item { "," item } [ "," ] ] "]"
func (p *parser) parseList() *ast.List {
	list := &ast.List{Lbrack: p.tok.Pos}
	if !p.enter() {
		return list
	}
	defer p.leave()

	p.next()
	for !p.atListEnd() {
		item := p.parseItem()
		if item == nil {
			// The error is reported and the bad token consumed.
			continue
		}
		list.Items = append(list.Items, item)
		if p.tok.Kind == token.COMMA {
			p.next()
		} else if !p.atListEnd() {
			p.unexpected(`"," or "]"`)
		}
	}
	if p.tok.Kind == token.RBRACK {
		list.Rbrack = p.tok.Pos
		p.next()
	} else {
		p.errorAt(list.Lbrack, msgUnclosedBrack)
	}
	return list
}

// atListEnd reports whether the current token ends a list. Besides the
// closing bracket, a brace or the end of the file means the list was never
// closed, because a list cannot contain them.
func (p *parser) atListEnd() bool {
	return p.tok.Kind == token.RBRACK || p.tok.Kind == token.LBRACE || p.atBodyEnd()
}

// parseItem parses one item of a list. It returns nil, after reporting an
// error and consuming the token, if the token cannot be an item.
//
//	item = name | list
func (p *parser) parseItem() ast.Expr {
	switch {
	case p.atName():
		lit := p.parseLit()
		return &lit
	case p.tok.Kind == token.LBRACK:
		return p.parseList()
	}
	p.unexpected("a word, number, string or list")
	p.next()
	return nil
}

// skipToLineEnd discards tokens up to the next newline or "}" that is not
// inside a body opened by the discarded tokens, so that parsing resumes at
// the next statement.
func (p *parser) skipToLineEnd() {
	depth := 0
	for {
		switch p.tok.Kind {
		case token.EOF:
			return
		case token.NL:
			if depth == 0 {
				return
			}
		case token.LBRACE:
			depth++
		case token.RBRACE:
			if depth == 0 {
				return
			}
			depth--
		}
		p.next()
	}
}
