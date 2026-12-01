package ast

import (
	"strings"

	"restc.org/restc/internal/token"
)

// A Comment is a single "//" comment.
type Comment struct {
	// Slash is the position of the first "/".
	Slash token.Pos

	// Text is the comment as written, including the leading "//".
	Text string
}

// A CommentGroup is a run of comments on consecutive lines, with no blank
// line or statement between them.
type CommentGroup struct {
	// List holds the comments in source order. It is never empty.
	List []*Comment
}

// Text returns the text of the group without the "//" markers, one line per
// comment. Each line loses the single space that follows the marker and any
// trailing blanks, and empty lines at the start and end are dropped. A nil
// group has no text.
func (g *CommentGroup) Text() string {
	if g == nil {
		return ""
	}
	lines := make([]string, len(g.List))
	for i, comment := range g.List {
		line := strings.TrimPrefix(comment.Text, "//")
		line = strings.TrimPrefix(line, " ")
		lines[i] = strings.TrimRight(line, " \t\r")
	}
	for len(lines) > 0 && lines[0] == "" {
		lines = lines[1:]
	}
	for len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return strings.Join(lines, "\n")
}
