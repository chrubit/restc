package token

import "testing"

func TestErrorString(t *testing.T) {
	tests := []struct {
		// err is the error to format.
		err Error

		// want is the expected text.
		want string
	}{
		{Error{Position{Filename: "a.rsl", Line: 2, Column: 5}, "unknown type"}, "a.rsl:2:5: unknown type"},

		// Without a position, the message stands alone.
		{Error{Position{}, "unknown type"}, "unknown type"},
	}
	for _, tt := range tests {
		if got := tt.err.Error(); got != tt.want {
			t.Errorf("Error() = %q, want %q", got, tt.want)
		}
	}
}

func TestErrorListSort(t *testing.T) {
	var errs ErrorList
	errs.Add(Position{Filename: "b.rsl", Offset: 1, Line: 1, Column: 2}, "x")
	errs.Add(Position{Filename: "a.rsl", Offset: 9, Line: 2, Column: 1}, "x")
	errs.Add(Position{Filename: "a.rsl", Offset: 3, Line: 1, Column: 4}, "y")
	errs.Add(Position{Filename: "a.rsl", Offset: 3, Line: 1, Column: 4}, "x")
	errs.Sort()

	// File name comes first, then offset, then message.
	want := []string{
		"a.rsl:1:4: x",
		"a.rsl:1:4: y",
		"a.rsl:2:1: x",
		"b.rsl:1:2: x",
	}
	for i, e := range errs {
		if e.Error() != want[i] {
			t.Errorf("errs[%d] = %q, want %q", i, e.Error(), want[i])
		}
	}
}

func TestErrorList(t *testing.T) {
	var errs ErrorList
	if errs.Err() != nil {
		t.Error("Err() on an empty list is not nil")
	}
	if got := errs.Error(); got != "no errors" {
		t.Errorf("Error() = %q, want %q", got, "no errors")
	}

	errs.Add(Position{Filename: "a.rsl", Line: 1, Column: 1}, "first")
	if errs.Err() == nil {
		t.Error("Err() on a list with one error is nil")
	}
	if got := errs.Error(); got != "a.rsl:1:1: first" {
		t.Errorf("Error() = %q", got)
	}

	errs.Add(Position{Filename: "a.rsl", Line: 2, Column: 1}, "second")
	errs.Add(Position{Filename: "a.rsl", Line: 3, Column: 1}, "third")
	if got, want := errs.Error(), "a.rsl:1:1: first (and 2 more errors)"; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}
