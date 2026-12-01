package parser

import (
	"io"
	"os"
	"path/filepath"
	"testing"

	"restc.org/restc/internal/ast"
	"restc.org/restc/internal/token"
)

// FuzzParse checks that parsing any input terminates without panicking,
// that the tree and its dump are always usable, and that every error has a
// valid position.
func FuzzParse(f *testing.F) {
	paths, _ := filepath.Glob(filepath.Join(libraryDir, "*.rsl"))
	paths = append(paths, filepath.Join("testdata", "forms.rsl"))
	errorPaths, _ := filepath.Glob(filepath.Join("testdata", "errors", "*.rsl"))
	for _, path := range append(paths, errorPaths...) {
		src, err := os.ReadFile(path)
		if err != nil {
			f.Fatal(err)
		}
		f.Add(src)
	}

	// Each seed is a small input near a syntax edge, so mutation starts close
	// to the interesting code paths.
	seeds := []string{
		// A body that is never closed.
		"a {\n b\n",

		// A "}" that closes nothing.
		"}\n",

		// A list that is never closed, then a brace that ends it.
		"a [b\n}\nc\n",

		// Lists nested and left open at the end of the file.
		"a [[[b,",

		// A list statement with a body.
		"a [b] { c }\n",

		// A declaration with each kind of broken type.
		"a: x[\nb: x!!\nc: 1\nd:\n",

		// Comments in every position, ending the file without a newline.
		"// a\nb // c\n\n// d\ne [f, // g\n h] // i\n// j",

		// Statements that start with something other than a word.
		"\"s\"\n42\n,\n{ a }\n[a]\n",

		// A lexical error in the middle of a statement.
		"a \"\\q\" b\n",

		// Windows line endings, with a comment and a list.
		"a: b // c\r\nd [e,\r\n f]\r\n",
	}
	for _, seed := range seeds {
		f.Add([]byte(seed))
	}

	f.Fuzz(func(t *testing.T, src []byte) {
		fset := token.NewFileSet()
		file, err := ParseFile(fset, "f.rsl", src)
		if file == nil {
			t.Fatal("ParseFile returned no tree")
		}
		if err != nil {
			errs, ok := err.(token.ErrorList)
			if !ok {
				t.Fatalf("error is %T, want token.ErrorList", err)
			}
			for _, e := range errs {
				if !e.Pos.IsValid() || e.Pos.Offset > len(src) {
					t.Fatalf("error %q has position %+v, in a file of %d bytes", e.Msg, e.Pos, len(src))
				}
			}
		}
		checkOrder(t, file.Stmts, 0)
		if err := ast.Fprint(io.Discard, fset, file); err != nil {
			t.Fatal(err)
		}
	})
}

// checkOrder checks that the statements are in source order and do not
// overlap, and that each one has a non-empty span after position floor.
func checkOrder(t *testing.T, stmts []*ast.Stmt, floor token.Pos) {
	t.Helper()
	for _, stmt := range stmts {
		if stmt.Pos() < floor || stmt.End() <= stmt.Pos() {
			t.Fatalf("statement %q spans %d to %d, after %d", stmt.Keyword.Value, stmt.Pos(), stmt.End(), floor)
		}
		floor = stmt.End()
		if stmt.Body != nil {
			checkOrder(t, stmt.Body.Stmts, stmt.Body.Lbrace)
		}
	}
}
