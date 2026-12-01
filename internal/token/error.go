package token

import (
	"cmp"
	"fmt"
	"slices"
)

// An Error is a diagnostic: a problem found at a position in a source file.
type Error struct {
	// Pos is where the problem was found.
	Pos Position

	// Msg describes the problem, without the position.
	Msg string
}

// Error returns the message prefixed with its position, as "file:line:col: msg".
// An error without a position, such as one about a missing file, is just
// its message.
func (e *Error) Error() string {
	if !e.Pos.IsValid() {
		return e.Msg
	}
	return e.Pos.String() + ": " + e.Msg
}

// ErrorList is a list of errors, sortable by position, as in go/scanner.
// Each stage collects its errors in a list instead of stopping at the first,
// so one run reports every problem it can.
type ErrorList []*Error

// Add appends an error with the given position and message.
func (l *ErrorList) Add(pos Position, msg string) {
	*l = append(*l, &Error{Pos: pos, Msg: msg})
}

// Sort orders the list by file name, offset and message. Stages find errors
// in their own order; sorting gives the reading order and a deterministic
// output.
func (l ErrorList) Sort() {
	slices.SortStableFunc(l, func(a, b *Error) int {
		return cmp.Or(
			cmp.Compare(a.Pos.Filename, b.Pos.Filename),
			cmp.Compare(a.Pos.Offset, b.Pos.Offset),
			cmp.Compare(a.Msg, b.Msg),
		)
	})
}

// Err returns l as an error, or nil if the list is empty. Returning l.Err()
// instead of l avoids a non-nil error holding an empty list.
func (l ErrorList) Err() error {
	if len(l) == 0 {
		return nil
	}
	return l
}

// Error describes the first error and counts the others, which keeps the
// message to one line.
func (l ErrorList) Error() string {
	switch len(l) {
	case 0:
		return "no errors"
	case 1:
		return l[0].Error()
	}
	return fmt.Sprintf("%s (and %d more errors)", l[0], len(l)-1)
}
