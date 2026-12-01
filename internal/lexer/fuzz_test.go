package lexer

import (
	"os"
	"path/filepath"
	"testing"

	"restc.org/restc/internal/token"
)

// FuzzNext checks that scanning any input terminates without panicking, that
// every token is a substring of the input at its position, and that
// positions never decrease.
func FuzzNext(f *testing.F) {
	paths, _ := filepath.Glob(filepath.Join(libraryDir, "*.rsl"))
	for _, path := range paths {
		src, err := os.ReadFile(path)
		if err != nil {
			f.Fatal(err)
		}
		f.Add(src)
	}

	// Each seed is a small input near a lexical edge, so mutation starts
	// close to the interesting code paths.
	seeds := []string{
		// A declaration with a required type.
		"a: b!\n",

		// A declaration name at the end of input, so its type is missing.
		"x:",

		// A list that never closes, which hides every later newline.
		"[a,\n",

		// A raw string that never closes.
		"`a",

		// An interpreted string that ends on a backslash.
		"\"\\",

		// A byte that cannot start a UTF-8 sequence.
		"\xff",

		// A comment that ends inside a multi-byte character.
		"// \xe2\x82",

		// A "!" outside a type.
		"a!b",

		// A lone carriage return.
		"\r",

		// An exponent without digits.
		"1e+",

		// Windows line endings, inside and outside a list.
		"a: b\r\n[c,\r\nd]\r\n",

		// A type with digits and underscores, followed by a body.
		"a: Loan_v2 {\n}\n",
	}
	for _, seed := range seeds {
		f.Add([]byte(seed))
	}

	f.Fuzz(func(t *testing.T, src []byte) {
		file := token.NewFileSet().AddFile("f.rsl", len(src))
		checkError := func(pos token.Pos, msg string) {
			if offset := file.Offset(pos); offset > len(src) || msg == "" {
				t.Errorf("bad error at offset %d: %q", offset, msg)
			}
		}
		l := New(file, src, checkError)
		previous := token.NoPos

		// Every call before EOF advances at least one byte, so an input of
		// n bytes reaches EOF within n+1 calls.
		for range len(src) + 2 {
			got := l.Next()
			if got.Pos < previous {
				t.Fatalf("position %d after %d", got.Pos, previous)
			}
			previous = got.Pos
			offset := file.Offset(got.Pos)
			if string(src[offset:offset+len(got.Text)]) != got.Text {
				t.Fatalf("token %v is not the source text at offset %d", got, offset)
			}
			if got.Kind == token.EOF {
				return
			}
		}
		t.Fatal("no EOF")
	})
}
