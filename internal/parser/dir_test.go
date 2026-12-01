package parser

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"restc.org/restc/internal/token"
)

// writeFiles creates the named files, with the given contents, in a new
// directory and returns its path.
func writeFiles(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// Only .rsl files are read, and they come in file-name order whatever the
// order of creation, so that every later stage is deterministic.
func TestParseDirOrderAndFilter(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"b.rsl":     "b\n",
		"a.rsl":     "a\n",
		"c.rsl":     "c\n",
		"notes.txt": "not a schema {\n",
		"rsl":       "no extension\n",
	})
	if err := os.Mkdir(filepath.Join(dir, "sub.rsl"), 0o755); err != nil {
		t.Fatal(err)
	}

	files, err := ParseDir(token.NewFileSet(), dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, file := range files {
		names = append(names, filepath.Base(file.Name))
	}
	if want := []string{"a.rsl", "b.rsl", "c.rsl"}; !slices.Equal(names, want) {
		t.Errorf("files = %v, want %v", names, want)
	}
	if want := filepath.Join(dir, "a.rsl"); files[0].Name != want {
		t.Errorf("file name = %q, want the path %q", files[0].Name, want)
	}
}

// The errors of all files come back together, sorted by file name, and every
// file is still returned with its partial tree.
func TestParseDirErrors(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"a.rsl": "ok\nx extra words\n",
		"b.rsl": "ok\n",
		"c.rsl": "{\n",
	})

	files, err := ParseDir(token.NewFileSet(), dir)
	if len(files) != 3 {
		t.Errorf("got %d files, want 3", len(files))
	}
	var errs token.ErrorList
	if !asErrorList(err, &errs) || len(errs) != 2 {
		t.Fatalf("error = %v, want a list of 2 errors", err)
	}
	if !strings.HasSuffix(errs[0].Pos.Filename, "a.rsl") || !strings.HasSuffix(errs[1].Pos.Filename, "c.rsl") {
		t.Errorf("errors are not in file order: %v", errs)
	}
}

func TestParseDirWithoutSchemas(t *testing.T) {
	files, err := ParseDir(token.NewFileSet(), t.TempDir())
	if err != nil || len(files) != 0 {
		t.Errorf("ParseDir of an empty directory = %d files, %v; want none", len(files), err)
	}
}

func TestParseDirMissing(t *testing.T) {
	if _, err := ParseDir(token.NewFileSet(), filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Error("ParseDir of a missing directory returned no error")
	}
}

// A file that cannot be read is an error of its own, not a syntax error. A
// directory named like a schema is skipped, so a dangling link stands in for
// an unreadable file.
func TestParseDirUnreadableFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.Symlink(filepath.Join(dir, "missing"), filepath.Join(dir, "a.rsl")); err != nil {
		t.Skipf("cannot create a symlink: %v", err)
	}
	if _, err := ParseDir(token.NewFileSet(), dir); err == nil {
		t.Error("ParseDir with an unreadable file returned no error")
	}
}
