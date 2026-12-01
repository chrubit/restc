// Package expect checks the errors of a stage against the expectations
// written in the test schema itself, as go/types does: a comment
//
//	// ERROR "pattern" ...
//
// on a line says which errors that line must produce. Each pattern is a Go
// string literal holding a regular expression. Each must match exactly one
// error reported on the line, and every reported error must be matched.
package expect

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"restc.org/restc/internal/ast"
	"restc.org/restc/internal/token"
)

// marker starts the comments that hold expectations.
const marker = "ERROR"

// Check compares the errors in err with the "// ERROR" comments in files.
// The comments come from ast.File.Comments, so Check works for the errors of
// any stage, including a file that failed to parse. err must be nil or hold
// a token.ErrorList. Every mismatch fails the test.
func Check(t *testing.T, fset *token.FileSet, files []*ast.File, err error) {
	t.Helper()
	for _, problem := range compare(fset, files, err) {
		t.Error(problem)
	}
}

// An expectation is one pattern of an ERROR comment.
type expectation struct {
	// pos is where the comment is, for messages.
	pos token.Position

	// pattern matches the message of the error it expects.
	pattern *regexp.Regexp
}

// line identifies a line of a file.
type line struct {
	// file is the file name.
	file string

	// number is the 1-based line number.
	number int
}

// compare returns a description of every difference between the errors in
// err and the expectations in files, in a stable order.
func compare(fset *token.FileSet, files []*ast.File, err error) []string {
	expectations, problems := collectExpectations(fset, files)

	var reported token.ErrorList
	if err != nil && !errors.As(err, &reported) {
		problems = append(problems, fmt.Sprintf("error is not a token.ErrorList: %v", err))
	}

	reportedByLine := make(map[line][]*token.Error)
	for _, reportedErr := range reported {
		key := line{reportedErr.Pos.Filename, reportedErr.Pos.Line}
		reportedByLine[key] = append(reportedByLine[key], reportedErr)
	}

	matched := make(map[*token.Error]bool)
	for _, want := range expectations {
		key := line{want.pos.Filename, want.pos.Line}
		var matches []*token.Error
		for _, candidate := range reportedByLine[key] {
			if want.pattern.MatchString(candidate.Msg) {
				matches = append(matches, candidate)
			}
		}

		switch {
		case len(matches) == 0:
			problems = append(problems, fmt.Sprintf("%s: no error matches %q", want.pos, want.pattern))
		case len(matches) > 1:
			problems = append(problems, fmt.Sprintf("%s: %q matches %d errors, want exactly one", want.pos, want.pattern, len(matches)))
		case matched[matches[0]]:
			problems = append(problems, fmt.Sprintf("%s: %q matches an error that another pattern already expects", want.pos, want.pattern))
		default:
			matched[matches[0]] = true
		}
	}
	for _, reportedErr := range reported {
		if !matched[reportedErr] {
			problems = append(problems, fmt.Sprintf("unexpected error: %v", reportedErr))
		}
	}
	return problems
}

// collectExpectations reads the patterns of every ERROR comment in files.
// It also returns a problem for each comment that is malformed.
func collectExpectations(fset *token.FileSet, files []*ast.File) (expectations []expectation, problems []string) {
	for _, file := range files {
		for _, group := range file.Comments {
			for _, comment := range group.List {
				patterns, isExpectation, err := parseComment(comment.Text)
				if !isExpectation {
					continue
				}
				pos := fset.Position(comment.Slash)
				if err != nil {
					problems = append(problems, fmt.Sprintf("%s: %v", pos, err))
				}
				for _, pattern := range patterns {
					expectations = append(expectations, expectation{pos, pattern})
				}
			}
		}
	}
	return expectations, problems
}

// parseComment returns the patterns of a comment such as
//
//	// ERROR "first" "second"
//
// and whether the comment is an ERROR comment at all. Patterns before a
// malformed one are still returned.
func parseComment(text string) (patterns []*regexp.Regexp, isExpectation bool, err error) {
	rest := strings.TrimSpace(strings.TrimPrefix(text, "//"))
	rest, found := strings.CutPrefix(rest, marker)
	if !found || (rest != "" && rest[0] != ' ' && rest[0] != '\t') {
		return nil, false, nil
	}

	rest = strings.TrimSpace(rest)
	if rest == "" {
		return nil, true, fmt.Errorf("%s comment has no pattern", marker)
	}

	for rest != "" {
		quoted, err := strconv.QuotedPrefix(rest)
		if err != nil {
			return patterns, true, fmt.Errorf("%s pattern must be a Go string literal, found %s", marker, rest)
		}
		source, _ := strconv.Unquote(quoted)
		pattern, err := regexp.Compile(source)
		if err != nil {
			return patterns, true, fmt.Errorf("%s pattern %s: %v", marker, quoted, err)
		}
		patterns = append(patterns, pattern)
		rest = strings.TrimSpace(rest[len(quoted):])
	}
	return patterns, true, nil
}
