package lexer

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"restc.org/restc/internal/token"
)

var update = flag.Bool("update", false, "update golden files")

// libraryDir holds the reference schemas shared by every stage, and goldenDir
// the expected token dumps of this package.
const (
	libraryDir = "../../testdata/v1"
	goldenDir  = "testdata"
)

// TestLibraryGolden compares the tokens of each library file with a golden
// dump, one token per line: position, kind and quoted text.
func TestLibraryGolden(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join(libraryDir, "*.rsl"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("no library files in %s: %v", libraryDir, err)
	}
	for _, path := range paths {
		name := filepath.Base(path)
		t.Run(name, func(t *testing.T) {
			gotDump := dump(t, path)
			golden := filepath.Join(goldenDir, strings.TrimSuffix(name, ".rsl")+".tokens")
			if *update {
				if err := os.WriteFile(golden, gotDump, 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			wantDump, err := os.ReadFile(golden)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(gotDump, wantDump) {
				t.Errorf("tokens of %s differ from %s; run the test with -update", name, golden)
			}
		})
	}
}

// dump returns the token dump of the file at path. Library files are valid,
// so any lexical error fails the test.
func dump(t *testing.T, path string) []byte {
	t.Helper()
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	file := fset.AddFile(filepath.Base(path), len(src))
	l := New(file, src, func(pos token.Pos, msg string) {
		t.Errorf("%s: %s", fset.Position(pos), msg)
	})
	var dumped bytes.Buffer
	for {
		got := l.Next()
		fmt.Fprintf(&dumped, "%s\t%s\t%s\n", fset.Position(got.Pos), got.Kind, strconv.Quote(got.Text))
		if got.Kind == token.EOF {
			return dumped.Bytes()
		}
	}
}
