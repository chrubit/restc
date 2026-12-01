package parser

import (
	"restc.org/restc/internal/ast"
	"restc.org/restc/internal/token"
)

// next advances to the next token that is not a comment. Comments passed on
// the way are grouped and recorded: a comment alone on its line joins the
// open group, and a comment after code on its line is a group of its own.
func (p *parser) next() {
	p.lead, p.trailing = nil, nil
	for {
		tok := p.lexer.Next()
		switch {
		case tok.Kind == token.COMMENT:
			p.readComment(tok)
		case tok.Kind == token.NL:
			if p.atLineStart() {
				// A blank line separates the open group from what follows.
				p.closeGroup()
			}
			p.accept(tok)
			return
		default:
			p.lead = p.closeGroup()
			p.accept(tok)
			return
		}
	}
}

// accept makes tok the current token.
func (p *parser) accept(tok token.Token) {
	p.tok = tok
	p.prevKind = tok.Kind
}

// atLineStart reports whether the token just read began its line, which is
// when the one before it was a line terminator.
func (p *parser) atLineStart() bool {
	return p.prevKind == token.NL
}

// readComment adds a comment to the open group, or records it on its own
// when it follows code on the same line.
func (p *parser) readComment(tok token.Token) {
	comment := &ast.Comment{Slash: tok.Pos, Text: tok.Text}
	if p.atLineStart() {
		p.openGroup = append(p.openGroup, comment)
	} else {
		p.trailing = p.record([]*ast.Comment{comment})
	}
	p.prevKind = token.COMMENT
}

// closeGroup completes the open group, records it, and returns it. It
// returns nil if no group is open.
func (p *parser) closeGroup() *ast.CommentGroup {
	if len(p.openGroup) == 0 {
		return nil
	}
	group := p.record(p.openGroup)
	p.openGroup = nil
	return group
}

// record adds a group made of comments to the file's comments.
func (p *parser) record(comments []*ast.Comment) *ast.CommentGroup {
	group := &ast.CommentGroup{List: comments}
	p.file.Comments = append(p.file.Comments, group)
	return group
}
