package ast

import (
	"bytes"
	"errors"
	"testing"

	"restc.org/restc/internal/token"
)

func TestCommentGroupText(t *testing.T) {
	group := func(texts ...string) *CommentGroup {
		g := &CommentGroup{}
		for _, text := range texts {
			g.List = append(g.List, &Comment{Text: text})
		}
		return g
	}
	tests := []struct {
		// name describes the group.
		name string

		// group is the group whose text is requested.
		group *CommentGroup

		// want is the expected text.
		want string
	}{
		{"nil group", nil, ""},
		{"one line", group("// A title."), "A title."},

		// Only the first space after the marker is removed, so indentation
		// inside a comment survives.
		{"keeps indentation", group("//   indented"), "  indented"},
		{"no space after marker", group("//tight"), "tight"},
		{"several lines", group("// Book", "//", "// A title held."), "Book\n\nA title held."},

		// Blank comment lines at the ends carry no text.
		{"drops empty lines at the ends", group("//", "// text", "//"), "text"},
		{"only empty comments", group("//", "//"), ""},
		{"trims trailing blanks", group("// text \t"), "text"},
	}
	for _, tt := range tests {
		if got := tt.group.Text(); got != tt.want {
			t.Errorf("%s: Text() = %q, want %q", tt.name, got, tt.want)
		}
	}
}

// lit returns a WORD literal that starts at pos.
func lit(pos token.Pos, value string) Lit {
	return Lit{ValuePos: pos, Kind: token.WORD, Value: value}
}

func TestPosAndEnd(t *testing.T) {
	name := lit(20, "x")
	list := &List{Lbrack: 30, Items: []Expr{&Lit{ValuePos: 31, Value: "ab"}}, Rbrack: 34}
	tests := []struct {
		// name describes the node.
		name string

		// node is the node whose span is checked.
		node interface {
			Pos() token.Pos
			End() token.Pos
		}

		// wantPos and wantEnd are its expected span.
		wantPos, wantEnd token.Pos
	}{
		{"literal", &Lit{ValuePos: 5, Value: "abc"}, 5, 8},
		{"closed list", list, 30, 35},
		{"unclosed list with items", &List{Lbrack: 30, Items: list.Items}, 30, 33},
		{"unclosed empty list", &List{Lbrack: 30}, 30, 31},

		// "Loan![]!" is 4 + 1 + 2 + 1 characters.
		{"type with suffix", &Type{NamePos: 16, Name: "Loan", Required: true, Suffixes: []Suffix{{Required: true}}}, 16, 24},
		{"map type", &Type{NamePos: 0, Name: "string", Suffixes: []Suffix{{Key: "string", Required: true}}}, 0, 15},
		{"plain type", &Type{NamePos: 3, Name: "x"}, 3, 4},

		{"flag", &Stmt{Keyword: lit(10, "flag")}, 10, 14},
		{"colon without type", &Stmt{Keyword: lit(10, "x"), Colon: 11}, 10, 12},
		{"declaration", &Stmt{Keyword: lit(10, "x"), Colon: 11, Type: &Type{NamePos: 13, Name: "int"}}, 10, 16},
		{"named block", &Stmt{Keyword: lit(10, "object"), Name: &name}, 10, 21},
		{"list statement", &Stmt{Keyword: lit(10, "scopes"), List: list}, 10, 35},
		{"closed body", &Stmt{Keyword: lit(10, "a"), Body: &Block{Lbrace: 12, Rbrace: 30}}, 10, 31},

		// An unclosed body ends where its last statement does.
		{"unclosed body", &Stmt{Keyword: lit(10, "a"), Body: &Block{Lbrace: 12, Stmts: []*Stmt{{Keyword: lit(14, "bc")}}}}, 10, 16},
		{"unclosed empty body", &Stmt{Keyword: lit(10, "a"), Body: &Block{Lbrace: 12}}, 10, 13},
	}
	for _, tt := range tests {
		if got := tt.node.Pos(); got != tt.wantPos {
			t.Errorf("%s: Pos() = %d, want %d", tt.name, got, tt.wantPos)
		}
		if got := tt.node.End(); got != tt.wantEnd {
			t.Errorf("%s: End() = %d, want %d", tt.name, got, tt.wantEnd)
		}
	}
}

// failingWriter fails every write.
type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("disk full") }

// A tree with every kind of node, on one line so that a position's column is
// its offset plus one.
func dumpTestFile() (*token.FileSet, *File) {
	fset := token.NewFileSet()
	fset.AddFile("t.rsl", 100)
	pos := func(offset int) token.Pos { return token.Pos(1 + offset) }
	field := &Stmt{
		Keyword: Lit{ValuePos: pos(26), Kind: token.WORD, Value: "id"},
		Colon:   pos(28),
		Type: &Type{
			NamePos:  pos(30),
			Name:     "integer",
			Required: true,
			Suffixes: []Suffix{{Required: true}, {Key: "string"}},
		},
		Comment: &CommentGroup{List: []*Comment{{Slash: pos(50), Text: "// n"}}},
	}
	object := &Stmt{
		Doc:     &CommentGroup{List: []*Comment{{Slash: pos(0), Text: "// Doc line"}}},
		Keyword: Lit{ValuePos: pos(12), Kind: token.WORD, Value: "object"},
		Name:    &Lit{ValuePos: pos(19), Kind: token.WORD, Value: "Loan"},
		Body:    &Block{Lbrace: pos(24), Stmts: []*Stmt{field}, Rbrace: pos(60)},
	}
	scopes := &Stmt{
		Keyword: Lit{ValuePos: pos(70), Kind: token.WORD, Value: "scopes"},
		List: &List{Lbrack: pos(77), Rbrack: pos(86), Items: []Expr{
			&Lit{ValuePos: pos(78), Kind: token.STRING, Value: `"a"`},
			&List{Lbrack: pos(83), Rbrack: pos(85), Items: []Expr{
				&Lit{ValuePos: pos(84), Kind: token.NUMBER, Value: "1"},
			}},
		}},
	}
	flag := &Stmt{Keyword: Lit{ValuePos: pos(90), Kind: token.WORD, Value: "flag"}}
	return fset, &File{Name: "t.rsl", Stmts: []*Stmt{object, scopes, flag}}
}

func TestFprint(t *testing.T) {
	fset, file := dumpTestFile()
	want := `File t.rsl
	Stmt 1:13 object
		Doc
			Comment 1:1 "// Doc line"
		Name WORD "Loan"
		Body
			Stmt 1:27 id
				Colon 1:29
				Type 1:31 integer required
					Suffix [] required
					Suffix [string]
				Trailing
					Comment 1:51 "// n"
	Stmt 1:71 scopes
		List 1:78
			Item STRING "\"a\""
			List 1:84
				Item NUMBER "1"
	Stmt 1:91 flag
`

	var out bytes.Buffer
	if err := Fprint(&out, fset, file); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); got != want {
		t.Errorf("Fprint() =\n%s\nwant\n%s", got, want)
	}
}

func TestFprintReturnsWriteError(t *testing.T) {
	fset, file := dumpTestFile()
	if err := Fprint(failingWriter{}, fset, file); err == nil {
		t.Error("Fprint() = nil, want the write error")
	}
}
