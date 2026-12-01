package ast

import (
	"bytes"
	"fmt"
	"io"
	"strconv"
	"strings"

	"restc.org/restc/internal/token"
)

// Fprint writes a readable dump of f to w, for tests and debugging. Each
// node is a line, indented with one tab per level of nesting. A statement's
// Doc and Comment are labeled "Doc" and "Trailing".
func Fprint(w io.Writer, fset *token.FileSet, f *File) error {
	p := &printer{fset: fset}
	p.line("File %s", f.Name)
	p.nested(func() { p.stmts(f.Stmts) })
	_, err := w.Write(p.out.Bytes())
	return err
}

// A printer builds the dump of a tree.
type printer struct {
	// out accumulates the dump, so a single Write reports any error.
	out bytes.Buffer

	// fset resolves positions to lines and columns.
	fset *token.FileSet

	// depth is the number of tabs that start each line.
	depth int
}

// line writes one line at the current depth.
func (p *printer) line(format string, args ...any) {
	p.out.WriteString(strings.Repeat("\t", p.depth))
	fmt.Fprintf(&p.out, format, args...)
	p.out.WriteByte('\n')
}

// nested runs print with the depth one level deeper.
func (p *printer) nested(print func()) {
	p.depth++
	print()
	p.depth--
}

// pos formats a position as "line:column".
func (p *printer) pos(pos token.Pos) string {
	position := p.fset.Position(pos)
	return fmt.Sprintf("%d:%d", position.Line, position.Column)
}

func (p *printer) stmts(stmts []*Stmt) {
	for _, stmt := range stmts {
		p.stmt(stmt)
	}
}

func (p *printer) stmt(s *Stmt) {
	p.line("Stmt %s %s", p.pos(s.Pos()), s.Keyword.Value)
	p.nested(func() {
		p.commentGroup("Doc", s.Doc)
		if s.Colon.IsValid() {
			p.line("Colon %s", p.pos(s.Colon))
		}
		if s.Type != nil {
			p.typ(s.Type)
		}
		if s.Name != nil {
			p.lit("Name", s.Name)
		}
		if s.List != nil {
			p.list(s.List)
		}
		if s.Body != nil {
			p.line("Body")
			p.nested(func() { p.stmts(s.Body.Stmts) })
		}
		p.commentGroup("Trailing", s.Comment)
	})
}

func (p *printer) commentGroup(label string, g *CommentGroup) {
	if g == nil {
		return
	}
	p.line("%s", label)
	p.nested(func() {
		for _, comment := range g.List {
			p.line("Comment %s %s", p.pos(comment.Slash), strconv.Quote(comment.Text))
		}
	})
}

func (p *printer) lit(label string, l *Lit) {
	p.line("%s %s %s", label, l.Kind, strconv.Quote(l.Value))
}

func (p *printer) list(l *List) {
	p.line("List %s", p.pos(l.Lbrack))
	p.nested(func() {
		for _, item := range l.Items {
			switch item := item.(type) {
			case *Lit:
				p.lit("Item", item)
			case *List:
				p.list(item)
			}
		}
	})
}

func (p *printer) typ(t *Type) {
	p.line("Type %s %s%s", p.pos(t.NamePos), t.Name, requiredLabel(t.Required))
	p.nested(func() {
		for _, suffix := range t.Suffixes {
			p.line("Suffix [%s]%s", suffix.Key, requiredLabel(suffix.Required))
		}
	})
}

// requiredLabel returns the text that marks a required type in a dump.
func requiredLabel(required bool) string {
	if required {
		return " required"
	}
	return ""
}
