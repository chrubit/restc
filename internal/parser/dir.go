package parser

import (
	"os"
	"path/filepath"
	"strings"

	"restc.org/restc/internal/ast"
	"restc.org/restc/internal/token"
)

// sourceExt is the extension of RSL source files.
const sourceExt = ".rsl"

// ParseDir parses every .rsl file in dir, in file-name order. A file that
// has errors is still returned, with the partial tree the parser could
// build, and the errors of all files are returned together, sorted. The
// error is not a token.ErrorList if a file or the directory cannot be read.
func ParseDir(fset *token.FileSet, dir string) ([]*ast.File, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var files []*ast.File
	var errs token.ErrorList
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), sourceExt) {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		src, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		file, fileErrs := parseFile(fset, path, src)
		files = append(files, file)
		errs = append(errs, fileErrs...)
	}
	errs.Sort()
	return files, errs.Err()
}
