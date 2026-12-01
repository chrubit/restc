// Package ast declares the syntax tree of an RSL file.
//
// The tree records the generic statement structure of layer 2 of the grammar
// and knows nothing about keywords: whether a statement is an object, a
// method or a field is decided later by the analyzer.
package ast

import "restc.org/restc/internal/token"

// A File is a parsed RSL source file.
type File struct {
	// Name is the file name given to the parser, as shown in messages.
	Name string

	// Stmts are the top-level statements in source order.
	Stmts []*Stmt

	// Comments holds every comment group of the file in source order,
	// including those that belong to no statement, so that a formatter can
	// reproduce all of them.
	Comments []*CommentGroup

	// EOF is the position of the end of the file.
	EOF token.Pos
}

// A Stmt is a statement of one of three forms:
//
//	declaration  Keyword ":" Type [Body]
//	block        Keyword [Name] [Body]
//	list         Keyword List
//
// Type is set for declarations, Name for named blocks and List for lists.
// All three are nil for bare blocks and flags.
type Stmt struct {
	// Doc is the comment group directly above the statement, with no blank
	// line between them.
	Doc *CommentGroup

	// Keyword is the first word of the statement, such as "object" or the
	// name of a field.
	Keyword Lit

	// Colon is the position of the ":" of a declaration, and NoPos for the
	// other forms.
	Colon token.Pos

	// Type is the type of a declaration. It is nil if the type is missing
	// or malformed, which the parser reports.
	Type *Type

	// Name is the operand of a block, such as "Loan" in "object Loan".
	Name *Lit

	// List is the operand of a list statement, such as the scopes in
	// "scopes [a, b]".
	List *List

	// Body is the braces and the statements in them. It is nil when the
	// statement has no braces.
	Body *Block

	// Comment is the comment on the same line after the statement.
	Comment *CommentGroup
}

// Pos returns the position of the statement's keyword.
func (s *Stmt) Pos() token.Pos { return s.Keyword.ValuePos }

// End returns the position just after the statement's last token. A
// trailing comment is not part of the statement.
func (s *Stmt) End() token.Pos {
	switch {
	case s.Body != nil:
		return s.Body.end()
	case s.List != nil:
		return s.List.End()
	case s.Name != nil:
		return s.Name.End()
	case s.Type != nil:
		return s.Type.End()
	case s.Colon.IsValid():
		return s.Colon + 1
	}
	return s.Keyword.End()
}

// A Block is the body of a statement: statements between braces.
type Block struct {
	// Lbrace is the position of the "{".
	Lbrace token.Pos

	// Stmts are the statements of the body in source order.
	Stmts []*Stmt

	// Rbrace is the position of the "}", or NoPos if the body is never
	// closed.
	Rbrace token.Pos
}

// end returns the position just after the block's last token, whether or
// not the block was closed.
func (b *Block) end() token.Pos {
	switch {
	case b.Rbrace.IsValid():
		return b.Rbrace + 1
	case len(b.Stmts) > 0:
		return b.Stmts[len(b.Stmts)-1].End()
	}
	return b.Lbrace + 1
}

// A Lit is a WORD, NUMBER or STRING.
type Lit struct {
	// ValuePos is the position of the first character of the literal.
	ValuePos token.Pos

	// Kind is token.WORD, token.NUMBER or token.STRING.
	Kind token.Kind

	// Value is the raw source text, including the quotes of a string.
	Value string
}

// Pos returns the position of the literal.
func (l *Lit) Pos() token.Pos { return l.ValuePos }

// End returns the position just after the literal.
func (l *Lit) End() token.Pos { return l.ValuePos + token.Pos(len(l.Value)) }

// A List is a bracketed list of items, which may be nested lists.
type List struct {
	// Lbrack is the position of the "[".
	Lbrack token.Pos

	// Items are the elements in source order.
	Items []Expr

	// Rbrack is the position of the "]", or NoPos if the list is never
	// closed.
	Rbrack token.Pos
}

// Pos returns the position of the opening bracket.
func (l *List) Pos() token.Pos { return l.Lbrack }

// End returns the position just after the list's last token, whether or
// not the list was closed.
func (l *List) End() token.Pos {
	switch {
	case l.Rbrack.IsValid():
		return l.Rbrack + 1
	case len(l.Items) > 0:
		return l.Items[len(l.Items)-1].End()
	}
	return l.Lbrack + 1
}

// Expr is an item of a list: a *Lit or a nested *List.
type Expr interface {
	// Pos returns the position of the first character of the item.
	Pos() token.Pos

	// End returns the position just after the item.
	End() token.Pos
}

// A Type is a parsed TYPE token such as Loan![]! or string[string].
// Suffixes apply left to right; the last one is the outermost type.
type Type struct {
	// NamePos is the position of the first character of the type.
	NamePos token.Pos

	// Name is the base type: a scalar or the name of a declared type.
	Name string

	// Required reports whether the base type is followed by "!".
	Required bool

	// Suffixes are the array and map suffixes in source order.
	Suffixes []Suffix
}

// Pos returns the position of the type.
func (t *Type) Pos() token.Pos { return t.NamePos }

// End returns the position just after the type. A type has no blanks, so its
// length follows from its parts.
func (t *Type) End() token.Pos {
	length := len(t.Name)
	if t.Required {
		length++
	}
	for _, suffix := range t.Suffixes {
		length += len("[]") + len(suffix.Key)
		if suffix.Required {
			length++
		}
	}
	return t.NamePos + token.Pos(length)
}

// A Suffix is an array suffix "[]" or a map suffix "[Key]".
type Suffix struct {
	// Key is the key type of a map, and empty for an array.
	Key string

	// Required reports whether the suffix is followed by "!".
	Required bool
}
