package parser

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"restc.org/restc/internal/ast"
	"restc.org/restc/internal/expect"
	"restc.org/restc/internal/token"
)

var update = flag.Bool("update", false, "update golden files")

// libraryDir holds the reference schemas shared by every stage.
const libraryDir = "../../testdata/v1"

// parse parses src as a file named t.rsl.
func parse(src string) (*token.FileSet, *ast.File, error) {
	fset := token.NewFileSet()
	file, err := ParseFile(fset, "t.rsl", []byte(src))
	return fset, file, err
}

// dump returns the text that ast.Fprint writes for file.
func dump(t *testing.T, fset *token.FileSet, file *ast.File) string {
	t.Helper()
	var out bytes.Buffer
	if err := ast.Fprint(&out, fset, file); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

// TestGolden compares the tree of each library schema and of the forms file
// with its golden dump. All of them must parse without errors.
func TestGolden(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join(libraryDir, "*.rsl"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("no library files in %s: %v", libraryDir, err)
	}
	paths = append(paths, filepath.Join("testdata", "forms.rsl"))
	for _, path := range paths {
		name := filepath.Base(path)
		t.Run(name, func(t *testing.T) {
			src, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			fset := token.NewFileSet()
			file, err := ParseFile(fset, name, src)
			if err != nil {
				t.Fatalf("ParseFile: %v", err)
			}
			got := dump(t, fset, file)

			golden := filepath.Join("testdata", strings.TrimSuffix(name, ".rsl")+".ast")
			if *update {
				if err := os.WriteFile(golden, []byte(got), 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := os.ReadFile(golden)
			if err != nil {
				t.Fatal(err)
			}
			if got != string(want) {
				t.Errorf("tree of %s differs from %s; run the test with -update", name, golden)
			}
		})
	}
}

// TestErrors parses each schema in testdata/errors and checks its errors
// against the "// ERROR" comments in the schema.
func TestErrors(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join("testdata", "errors", "*.rsl"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("no error schemas: %v", err)
	}
	for _, path := range paths {
		t.Run(filepath.Base(path), func(t *testing.T) {
			src, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			fset := token.NewFileSet()
			file, err := ParseFile(fset, filepath.Base(path), src)
			expect.Check(t, fset, []*ast.File{file}, err)
		})
	}
}

// A broken file must report every error, not only the first, so that one run
// shows everything to fix. recovery.rsl has several, in different bodies.
func TestRecoveryReportsSeveralErrors(t *testing.T) {
	src, err := os.ReadFile(filepath.Join("testdata", "errors", "recovery.rsl"))
	if err != nil {
		t.Fatal(err)
	}
	_, err = ParseFile(token.NewFileSet(), "recovery.rsl", src)
	var errs token.ErrorList
	if !asErrorList(err, &errs) || len(errs) < 5 {
		t.Errorf("got %d errors, want at least 5: %v", len(errs), err)
	}
}

// asErrorList reports whether err is a token.ErrorList, and sets list.
func asErrorList(err error, list *token.ErrorList) bool {
	found, ok := err.(token.ErrorList)
	*list = found
	return ok
}

// The parser always returns a tree, so tools can work on a broken file. The
// statements around the error are still there.
func TestPartialTree(t *testing.T) {
	fset, file, err := parse("before\nobject A extra words\nafter\n")
	if err == nil {
		t.Fatal("no error")
	}
	var keywords []string
	for _, stmt := range file.Stmts {
		keywords = append(keywords, stmt.Keyword.Value)
	}
	if want := []string{"before", "object", "after"}; !slices.Equal(keywords, want) {
		t.Errorf("statements = %v, want %v\n%s", keywords, want, dump(t, fset, file))
	}
}

func TestEmptyAndBlankFiles(t *testing.T) {
	for _, src := range []string{"", "\n\n", "  \t\n", "// only a comment"} {
		_, file, err := parse(src)
		if err != nil || len(file.Stmts) != 0 {
			t.Errorf("parse(%q) = %d statements, %v; want none", src, len(file.Stmts), err)
		}
	}
}

// The position of the end of the file is where the last token ends, whether
// or not the file ends with a newline.
func TestEOFPosition(t *testing.T) {
	for _, src := range []string{"a", "a\n"} {
		fset, file, _ := parse(src)
		if got, want := fset.Position(file.EOF).Offset, len(src); got != want {
			t.Errorf("EOF offset of %q = %d, want %d", src, got, want)
		}
	}
}

func TestNestingLimit(t *testing.T) {
	tests := []struct {
		// name describes the nesting.
		name string

		// src is a file nested well past the limit.
		src string
	}{
		{"bodies", strings.Repeat("a {\n", 3*maxNesting)},
		{"lists", "a " + strings.Repeat("[", 3*maxNesting)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, err := parse(tt.src)

			// One error, and not one per unclosed level.
			if err == nil || !strings.Contains(err.Error(), "nesting is deeper than 1000 levels") || strings.Contains(err.Error(), "more errors") {
				t.Errorf("error = %v, want only the nesting error", err)
			}
		})
	}
}

// Nesting up to the limit is accepted.
func TestNestingAtTheLimit(t *testing.T) {
	src := strings.Repeat("a {\n", maxNesting) + strings.Repeat("}\n", maxNesting)
	if _, _, err := parse(src); err != nil {
		t.Errorf("parse of %d nested bodies: %v", maxNesting, err)
	}
}

func TestDescribe(t *testing.T) {
	tests := []struct {
		// tok is the token to describe.
		tok token.Token

		// want is how a message shows it.
		want string
	}{
		{token.Token{Kind: token.EOF}, "end of file"},
		{token.Token{Kind: token.NL, Text: "\n"}, "newline"},
		{token.Token{Kind: token.WORD, Text: "name"}, `"name"`},
		{token.Token{Kind: token.NUMBER, Text: "42"}, `"42"`},
		{token.Token{Kind: token.LBRACE, Text: "{"}, `"{"`},

		// A string's text already has its quotes, so they are not doubled.
		{token.Token{Kind: token.STRING, Text: `"s"`}, `"s"`},
	}
	for _, tt := range tests {
		if got := describe(tt.tok); got != tt.want {
			t.Errorf("describe(%v) = %s, want %s", tt.tok, got, tt.want)
		}
	}
}

// Skipping a bad statement at the end of the file, with or without a
// newline, ends at the end of the file without reading past it.
func TestSkipToEndOfFile(t *testing.T) {
	for _, src := range []string{`"s"`, "\"s\" a b", "{ a"} {
		_, file, err := parse(src)
		if err == nil || len(file.Stmts) != 0 {
			t.Errorf("parse(%q) = %d statements, %v; want an error and none", src, len(file.Stmts), err)
		}
	}
}
