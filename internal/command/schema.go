// SPDX-License-Identifier: GPL-3.0-or-later

package command

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/chrubit/restc/internal/ast"
	"github.com/chrubit/restc/internal/checker"
	"github.com/chrubit/restc/internal/lexer"
	"github.com/chrubit/restc/internal/parser"
	"github.com/chrubit/restc/internal/token"
	"github.com/chrubit/restc/model"
)

// sourceExtension ends the name of every schema file.
const sourceExtension = ".rsl"

// sourceFile is one schema file as far as it has been read.
type sourceFile struct {
	// name is the project path of the file, which every position in it carries.
	name   string
	tokens []token.Token

	// tree stays nil until the file is parsed, and when parsing fails.
	tree *ast.File
}

// program is the schema files of one directory.
type program struct {
	fileSet *token.FileSet
	files   []*sourceFile
}

// checkedSchema is a program with everything that is wrong with it.
type checkedSchema struct {
	problems problems

	// model is nil when there are errors.
	model *model.Model
}

// listSources returns the paths of the schema files directly inside the directory, sorted by
// name. They are one program.
func listSources(directory string) ([]string, error) {
	entries, err := os.ReadDir(directory)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidDirectory, err)
	}

	var paths []string
	for _, entry := range entries {
		if !entry.IsDir() && filepath.Ext(entry.Name()) == sourceExtension {
			paths = append(paths, filepath.Join(directory, entry.Name()))
		}
	}
	if len(paths) == 0 {
		return nil, fmt.Errorf("%w: no %s files in %q", ErrNoSchemaFiles, sourceExtension, directory)
	}
	return paths, nil
}

// lexDirectory reads and tokenizes every schema file of the directory.
func lexDirectory(directory string) (*program, error) {
	paths, err := listSources(directory)
	if err != nil {
		return nil, err
	}

	lexed := &program{fileSet: token.NewFileSet()}
	for _, path := range paths {
		file, err := lexFile(lexed.fileSet, path)
		if err != nil {
			return nil, err
		}
		lexed.files = append(lexed.files, file)
	}
	return lexed, nil
}

// lexFile tokenizes one file under its project path.
func lexFile(fileSet *token.FileSet, path string) (*sourceFile, error) {
	source, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidDirectory, err)
	}
	name, _, err := projectPath(path)
	if err != nil {
		return nil, err
	}
	return &sourceFile{name: name, tokens: lexer.Tokenize(fileSet, name, string(source))}, nil
}

// lexicalProblems returns the first illegal token of every file that has one.
func (lexed *program) lexicalProblems() problems {
	var found problems
	for _, file := range lexed.files {
		for _, tok := range file.tokens {
			if tok.Kind == token.ILLEGAL {
				failure := &parser.Error{Position: lexed.fileSet.Position(tok.Pos), Message: tok.Error}
				found = append(found, syntaxProblem(failure))
				break
			}
		}
	}
	return found
}

// parse builds the tree of every file. It goes through all of them, so one broken file does
// not hide the errors of another, and returns one syntax error per broken file.
func (lexed *program) parse() (problems, error) {
	var found problems
	for _, file := range lexed.files {
		tree, err := parser.Parse(lexed.fileSet, file.tokens)

		var syntaxError *parser.Error
		switch {
		case errors.As(err, &syntaxError):
			found = append(found, syntaxProblem(syntaxError))
		case err != nil:
			return nil, err
		default:
			file.tree = tree
		}
	}
	return found, nil
}

// trees returns the parsed files.
func (lexed *program) trees() []*ast.File {
	trees := make([]*ast.File, len(lexed.files))
	for index, file := range lexed.files {
		trees[index] = file.tree
	}
	return trees
}

// checkDirectory reads the schema of the directory and checks it. The checker is skipped when
// a file has a syntax error, since what it would report then is not to be trusted.
func checkDirectory(ctx context.Context, directory string) (checkedSchema, error) {
	lexed, err := lexDirectory(directory)
	if err != nil {
		return checkedSchema{}, err
	}
	syntaxProblems, err := lexed.parse()
	if err != nil {
		return checkedSchema{}, err
	}
	if len(syntaxProblems) > 0 {
		return checkedSchema{problems: syntaxProblems}, nil
	}

	semantic := checker.New()
	if err := semantic.Check(ctx, lexed.fileSet, lexed.trees()); err != nil {
		return checkedSchema{}, err
	}
	return checkedSchema{problems: semanticProblems(semantic.Diagnostics()), model: semantic.Model()}, nil
}

// currentDirectory is the directory restc runs in, as written in paths.
const currentDirectory = "."

// parentDirectory is the path element that leaves a directory.
const parentDirectory = ".."

// projectPath returns the cleaned path relative to the current directory, with forward
// slashes, and true. A path outside the current directory is returned as its cleaned absolute
// form and false. Every file name restc shows goes through this, so output is the same on
// every machine.
func projectPath(path string) (string, bool, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", false, err
	}
	working, err := os.Getwd()
	if err != nil {
		return "", false, err
	}

	relative, err := filepath.Rel(working, absolute)
	if err != nil || leavesDirectory(relative) {
		return filepath.ToSlash(absolute), false, nil
	}
	return filepath.ToSlash(relative), true, nil
}

// leavesDirectory reports whether a relative path points outside its base.
func leavesDirectory(relative string) bool {
	return relative == parentDirectory || strings.HasPrefix(relative, parentDirectory+string(filepath.Separator))
}
