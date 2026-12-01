// Package parser builds the syntax tree of RSL files.
//
// The parser implements layer 2 of the grammar: it accepts any statement
// shape and knows nothing about keywords, which the analyzer checks. It
// recovers from errors, so a broken file still yields a tree and every
// error that can be found.
package parser

import (
	"fmt"
	"strconv"

	"restc.org/restc/internal/ast"
	"restc.org/restc/internal/lexer"
	"restc.org/restc/internal/token"
)

// maxNesting is the deepest nesting of bodies and lists the parser accepts.
// Parsing is recursive, so without a limit a hostile file could exhaust the
// stack, which Go cannot recover from.
const maxNesting = 1000

// The messages of syntax errors that do not depend on the input.
const (
	// msgUnclosedBrace is reported at a "{" whose "}" is missing.
	msgUnclosedBrace = `"{" is never closed`

	// msgUnclosedBrack is reported at a "[" whose "]" is missing.
	msgUnclosedBrack = `"[" is never closed`

	// msgStrayBrace is reported at a "}" that closes nothing.
	msgStrayBrace = `"}" has no matching "{"`

	// msgListWithBody is reported at the "{" of a statement that already
	// has a list as its operand.
	msgListWithBody = "a statement with a list cannot have a body"
)

// A parser reads the tokens of one file and builds its tree.
type parser struct {
	// fset resolves positions for error messages.
	fset *token.FileSet

	// lexer supplies the tokens.
	lexer *lexer.Lexer

	// errors collects the lexical and syntax errors of the file.
	errors token.ErrorList

	// file is the tree being built. The parser adds each comment group to
	// its Comments as soon as the group is complete.
	file *ast.File

	// tok is the current token: the next one the parser will consume. It is
	// never a COMMENT, because comments are collected as they are read.
	tok token.Token

	// prevKind is the kind of the token read before tok, comments included.
	// It tells whether a comment starts a line or follows code.
	prevKind token.Kind

	// openGroup holds the comments of the group still being read, which is
	// complete once a token other than a comment or a single newline
	// follows.
	openGroup []*ast.Comment

	// lead is the comment group directly above tok, with no blank line
	// between them. It becomes the Doc of a statement that starts at tok.
	lead *ast.CommentGroup

	// trailing is the comment that followed the previous token on its line.
	// It becomes the Comment of a statement that ends at that token.
	trailing *ast.CommentGroup

	// depth is the current nesting of bodies and lists.
	depth int

	// abandoned is set when the nesting limit is exceeded. The rest of the
	// input is discarded and nothing more is reported, because every
	// enclosing body and list would otherwise report that it is not closed.
	abandoned bool
}

// ParseFile parses one RSL file. It returns the AST, possibly partial, and
// a token.ErrorList if there were errors.
func ParseFile(fset *token.FileSet, filename string, src []byte) (*ast.File, error) {
	file, errs := parseFile(fset, filename, src)
	return file, errs.Err()
}

// parseFile is ParseFile that returns the errors as a list, so that
// ParseDir can combine the errors of several files.
func parseFile(fset *token.FileSet, filename string, src []byte) (*ast.File, token.ErrorList) {
	p := &parser{
		fset: fset,
		file: &ast.File{Name: filename},

		// The start of the file counts as the start of a line.
		prevKind: token.NL,
	}
	p.lexer = lexer.New(fset.AddFile(filename, len(src)), src, p.errorAt)
	p.next()
	p.parseFile()
	p.errors.Sort()
	return p.file, p.errors
}

// errorAt records an error at pos. The lexer reports its errors through it
// as well.
func (p *parser) errorAt(pos token.Pos, msg string) {
	if p.abandoned {
		return
	}
	p.errors.Add(p.fset.Position(pos), msg)
}

// unexpected reports that the current token is not what the grammar allows
// here. An ILLEGAL token is not reported again, because the lexer already
// did.
func (p *parser) unexpected(expected string) {
	if p.tok.Kind == token.ILLEGAL {
		return
	}
	p.errorAt(p.tok.Pos, fmt.Sprintf("unexpected %s, expected %s", describe(p.tok), expected))
}

// describe returns tok as it is shown in a message.
func describe(tok token.Token) string {
	switch tok.Kind {
	case token.EOF:
		return "end of file"
	case token.NL:
		return "newline"
	case token.STRING:
		// The text already has its quotes.
		return tok.Text
	}
	return strconv.Quote(tok.Text)
}

// enter descends one level of nesting. Past maxNesting it reports an error
// and discards the rest of the input, so that parsing ends at once, and
// returns false.
func (p *parser) enter() bool {
	if p.depth == maxNesting {
		p.errorAt(p.tok.Pos, fmt.Sprintf("nesting is deeper than %d levels", maxNesting))
		p.abandoned = true
		for p.tok.Kind != token.EOF {
			p.next()
		}
		return false
	}
	p.depth++
	return true
}

// leave ascends one level of nesting.
func (p *parser) leave() {
	p.depth--
}
