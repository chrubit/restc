// SPDX-License-Identifier: GPL-3.0-or-later

package parser

import (
	"strings"

	"github.com/chrubit/restc/internal/ast"
	"github.com/chrubit/restc/internal/token"
)

// docComments maps the position of an item's first token to the doc comment
// directly above it.
type docComments map[token.Pos]string

// collectDocs finds every run of comment lines that sits directly above a
// token. A run is consecutive own-line comments, so a blank line splits it,
// and only the part touching the token counts. A comment after code on the
// same line documents nothing, and neither does a run that is followed by a
// blank line.
func collectDocs(fileSet *token.FileSet, tokens []token.Token) docComments {
	lineOf := func(tok token.Token) int { return fileSet.Position(tok.Pos).Line }

	found := make(docComments)
	var run []token.Token // comment lines directly above, in order
	previousLine := 0     // line of the last non-comment token

	for _, tok := range tokens {
		if tok.Kind != token.COMMENT {
			if len(run) > 0 && lineOf(run[len(run)-1]) == lineOf(tok)-1 {
				found[tok.Pos] = joinDoc(run)
			}
			run, previousLine = nil, lineOf(tok)
			continue
		}

		switch {
		case lineOf(tok) == previousLine:
			// trailing comment after code: documents nothing
		case len(run) > 0 && lineOf(run[len(run)-1]) == lineOf(tok)-1:
			run = append(run, tok)
		default:
			run = []token.Token{tok}
		}
	}
	return found
}

// joinDoc turns comment lines into one text: one leading space is dropped
// from each line, as in Go doc comments, and an empty // line is kept as a
// paragraph break. Blank lines at either end are trimmed.
func joinDoc(run []token.Token) string {
	lines := make([]string, len(run))
	for index, comment := range run {
		lines[index] = strings.TrimPrefix(comment.Text, " ")
	}
	return strings.Trim(strings.Join(lines, "\n"), "\n")
}

// docAt returns the doc comment above the item whose first token is at pos.
func (p *parser) docAt(pos token.Pos) ast.Documented {
	return ast.Documented{Doc: p.docs[pos]}
}
