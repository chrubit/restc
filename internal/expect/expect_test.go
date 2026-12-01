package expect

import (
	"fmt"
	"slices"
	"testing"

	"restc.org/restc/internal/ast"
	"restc.org/restc/internal/parser"
	"restc.org/restc/internal/token"
)

// reportedAt returns an error at the given line of t.rsl.
func reportedAt(lineNumber int, msg string) *token.Error {
	return &token.Error{Pos: token.Position{Filename: "t.rsl", Line: lineNumber, Column: 1, Offset: lineNumber}, Msg: msg}
}

func TestCompare(t *testing.T) {
	tests := []struct {
		// name describes the situation.
		name string

		// src is the schema, whose comments hold the expectations.
		src string

		// err is what the stage under test reported.
		err error

		// want is the expected problems, in order.
		want []string
	}{
		// The reported message matches the only pattern on its line.
		{
			name: "match",
			src:  "a // ERROR \"unknown\"\n",
			err:  token.ErrorList{reportedAt(1, "unknown type")},
		},

		// Both patterns on the line each match one of the two errors.
		{
			name: "two patterns on one line",
			src:  "a // ERROR \"first\" \"second\"\n",
			err:  token.ErrorList{reportedAt(1, "first problem"), reportedAt(1, "second problem")},
		},

		// A Go string literal can escape the quotes of the message, as the
		// plan's example does.
		{
			name: "escaped quotes",
			src:  "a // ERROR \"unknown type \\\"Strin\\\"\"\n",
			err:  token.ErrorList{reportedAt(1, `unknown type "Strin"`)},
		},

		// A raw string literal is also a pattern, which saves escaping a
		// regular expression.
		{
			name: "raw string pattern",
			src:  "a // ERROR `^x\\d$`\n",
			err:  token.ErrorList{reportedAt(1, "x1")},
		},

		// A wrapped ErrorList is found with errors.As.
		{
			name: "wrapped list",
			src:  "a // ERROR \"boom\"\n",
			err:  fmt.Errorf("parse: %w", token.ErrorList{reportedAt(1, "boom")}),
		},

		// Comments that are not ERROR comments are ignored, including one
		// that merely starts with the word.
		{
			name: "other comments",
			src:  "// note\n// ERRORS are listed below\na\n",
		},

		// The line has an expectation, and nothing was reported.
		{
			name: "missing error",
			src:  "a // ERROR \"boom\"\n",
			want: []string{`t.rsl:1:3: no error matches "boom"`},
		},

		// The error is on another line than the expectation, so the line
		// has a missing error and the other an unexpected one.
		{
			name: "wrong line",
			src:  "a // ERROR \"boom\"\nb\n",
			err:  token.ErrorList{reportedAt(2, "boom")},
			want: []string{`t.rsl:1:3: no error matches "boom"`, "unexpected error: t.rsl:2:1: boom"},
		},

		// Nothing expects the reported error.
		{
			name: "unexpected error",
			src:  "a\n",
			err:  token.ErrorList{reportedAt(1, "boom")},
			want: []string{"unexpected error: t.rsl:1:1: boom"},
		},

		// A pattern must be specific: two errors on the line match it.
		{
			name: "ambiguous pattern",
			src:  "a // ERROR \"problem\"\n",
			err:  token.ErrorList{reportedAt(1, "first problem"), reportedAt(1, "second problem")},
			want: []string{`t.rsl:1:3: "problem" matches 2 errors, want exactly one`, "unexpected error: t.rsl:1:1: first problem", "unexpected error: t.rsl:1:1: second problem"},
		},

		// One error cannot satisfy two patterns, or the second reported
		// error would go unnoticed.
		{
			name: "two patterns one error",
			src:  "a // ERROR \"boom\" \"bo+m\"\n",
			err:  token.ErrorList{reportedAt(1, "boom")},
			want: []string{`t.rsl:1:3: "bo+m" matches an error that another pattern already expects`},
		},

		// The comment has the marker and nothing else.
		{
			name: "no pattern",
			src:  "a // ERROR\n",
			want: []string{"t.rsl:1:3: ERROR comment has no pattern"},
		},

		// The pattern is not a quoted string.
		{
			name: "unquoted pattern",
			src:  "a // ERROR boom\n",
			want: []string{"t.rsl:1:3: ERROR pattern must be a Go string literal, found boom"},
		},

		// A pattern before the bad one still counts, so its error is matched.
		{
			name: "invalid regular expression",
			src:  "a // ERROR \"ok\" \"(\"\n",
			err:  token.ErrorList{reportedAt(1, "ok")},
			want: []string{"t.rsl:1:3: ERROR pattern \"(\": error parsing regexp: missing closing ): `(`"},
		},

		// Only a token.ErrorList is understood.
		{
			name: "foreign error",
			src:  "a\n",
			err:  fmt.Errorf("disk on fire"),
			want: []string{"error is not a token.ErrorList: disk on fire"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fset := token.NewFileSet()
			file, _ := parser.ParseFile(fset, "t.rsl", []byte(tt.src))
			got := compare(fset, []*ast.File{file}, tt.err)
			if !slices.Equal(got, tt.want) {
				t.Errorf("problems\n got %q\nwant %q", got, tt.want)
			}
		})
	}
}

// Check passes when the errors are exactly the expected ones, here with
// several files whose names tell the lines apart.
func TestCheck(t *testing.T) {
	fset := token.NewFileSet()
	first, _ := parser.ParseFile(fset, "a.rsl", []byte("x // ERROR \"one\"\n"))
	second, _ := parser.ParseFile(fset, "b.rsl", []byte("y // ERROR \"two\"\n"))
	errs := token.ErrorList{
		{Pos: token.Position{Filename: "a.rsl", Line: 1}, Msg: "one"},
		{Pos: token.Position{Filename: "b.rsl", Line: 1}, Msg: "two"},
	}
	Check(t, fset, []*ast.File{first, second}, errs)
}
