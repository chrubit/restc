package parser

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"restc.org/restc/internal/ast"
)

// attachments lists "keyword|doc|trailing" for every statement in source
// order, descending into bodies. Newlines in comment text show as "/".
func attachments(stmts []*ast.Stmt) []string {
	var lines []string
	for _, stmt := range stmts {
		doc := strings.ReplaceAll(stmt.Doc.Text(), "\n", "/")
		trailing := strings.ReplaceAll(stmt.Comment.Text(), "\n", "/")
		lines = append(lines, fmt.Sprintf("%s|%s|%s", stmt.Keyword.Value, doc, trailing))
		if stmt.Body != nil {
			lines = append(lines, attachments(stmt.Body.Stmts)...)
		}
	}
	return lines
}

func TestCommentAttachment(t *testing.T) {
	tests := []struct {
		// name describes the situation.
		name string

		// src is the file to parse.
		src string

		// want is "keyword|doc|trailing" for each statement, in order.
		want []string

		// groups is how many comment groups the file must record, attached or not.
		groups int
	}{
		// A comment on the line above, with nothing between, documents the
		// statement.
		{"doc above", "// doc\na\n", []string{"a|doc|"}, 1},

		// Consecutive comment lines are one group, so one doc.
		{"doc of several lines", "// one\n// two\na\n", []string{"a|one/two|"}, 1},

		// A blank line ends the group's claim on the statement, but the group
		// is still recorded for a formatter.
		{"blank line detaches", "// detached\n\na\n", []string{"a||"}, 1},

		// A line with only blanks is blank too.
		{"blank line with spaces", "// detached\n \t\na\n", []string{"a||"}, 1},

		// A comment on the statement's own line, after it, is its trailing
		// comment.
		{"trailing", "a // note\n", []string{"a||note"}, 1},

		{"doc and trailing", "// d\na // t\n", []string{"a|d|t"}, 2},

		// The comment after a is on a's line, so it is not b's doc.
		{"trailing is not the next doc", "a // t\nb\n", []string{"a||t", "b||"}, 1},

		{"doc of the second statement", "a\n// doc b\nb\n", []string{"a||", "b|doc b|"}, 1},

		// A group that ends a file has no statement below it.
		{"comment at the end", "a\n// tail", []string{"a||"}, 1},

		// Statements in a body have docs and trailing comments like others.
		{"in a body", "o {\n\t// field doc\n\tid: x // field note\n}\n", []string{"o||", "id|field doc|field note"}, 2},

		// The comment after the closing brace is on the statement's last line.
		{"after the closing brace", "o {\n\ta\n} // closes\n", []string{"o||closes", "a||"}, 1},

		// The comment after "{" is on the opening line, but the statement does
		// not end there, so it belongs to nothing.
		{"after the opening brace", "o { // opens\n\ta\n}\n", []string{"o||", "a||"}, 1},

		// A comment before the closing brace has no statement below it.
		{"before the closing brace", "o {\n\ta\n\t// last\n}\n", []string{"o||", "a||"}, 1},

		// Newlines are hidden inside brackets, so each comment in a list is a
		// group of its own, and none belongs to a statement. The one after the
		// list is the statement's.
		{"in a list", "l [a, // one\n\t// two\n\tb] // end\n", []string{"l||end"}, 3},

		// A comment line inside a list must not become the doc of what follows.
		{"list comment is not a doc", "l [a, // c\n b]\nnext\n", []string{"l||", "next||"}, 1},

		{"header and doc", "// header\n\n// doc\na\n", []string{"a|doc|"}, 2},

		// A CRLF ends a line like LF, and the CR is not part of the comment.
		{"CRLF", "// d\r\na // t\r\n", []string{"a|d|t"}, 2},

		// Empty comment lines keep a group together.
		{"empty comment line", "// one\n//\n// two\na\n", []string{"a|one//two|"}, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, file, err := parse(tt.src)
			if err != nil {
				t.Fatalf("parse(%q): %v", tt.src, err)
			}
			if got := attachments(file.Stmts); !slices.Equal(got, tt.want) {
				t.Errorf("attachments of %q\n got %q\nwant %q", tt.src, got, tt.want)
			}
			if got := len(file.Comments); got != tt.groups {
				t.Errorf("recorded %d comment groups, want %d", got, tt.groups)
			}
		})
	}
}

// Every comment is recorded once, in source order.
func TestCommentsInSourceOrder(t *testing.T) {
	_, file, err := parse("// a\nx // b\n\n// c\ny [p, // d\n q]\n")
	if err != nil {
		t.Fatal(err)
	}
	var texts []string
	for _, group := range file.Comments {
		texts = append(texts, group.Text())
	}
	if want := []string{"a", "b", "c", "d"}; !slices.Equal(texts, want) {
		t.Errorf("comment groups = %q, want %q", texts, want)
	}
}
