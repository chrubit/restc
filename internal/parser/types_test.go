package parser

import (
	"slices"
	"testing"

	"restc.org/restc/internal/ast"
	"restc.org/restc/internal/token"
)

func TestDecodeType(t *testing.T) {
	tests := []struct {
		// text is the TYPE token text.
		text string

		// name, required and suffixes are the expected decoding.
		name     string
		required bool
		suffixes []ast.Suffix

		// problem is what must be wrong with a malformed type, and empty for a
		// valid one.
		problem string
	}{
		{text: "string", name: "string"},
		{text: "string!", name: "string", required: true},
		{text: "_x1", name: "_x1"},
		{text: "string[]", name: "string", suffixes: []ast.Suffix{{}}},
		{text: "string[string]", name: "string", suffixes: []ast.Suffix{{Key: "string"}}},
		{text: "string[string]!", name: "string", suffixes: []ast.Suffix{{Key: "string", Required: true}}},

		// The suffixes apply left to right, so this is a required array of
		// required Loan, as the plan says.
		{text: "Loan![]!", name: "Loan", required: true, suffixes: []ast.Suffix{{Required: true}}},
		{text: "integer![][string]!", name: "integer", required: true, suffixes: []ast.Suffix{{}, {Key: "string", Required: true}}},

		// The text cannot be empty or start with a digit, so there is no name.
		{text: "", problem: "missing type name"},
		{text: "!", problem: "missing type name"},
		{text: "1x", problem: "missing type name"},
		{text: "![]", problem: "missing type name"},

		// A second "!" has nothing to mark.
		{text: "x!!", problem: `unexpected "!"`},

		// Text after the name must be a suffix.
		{text: "x]", problem: `unexpected "]"`},
		{text: "x[]]", problem: `unexpected "]"`},

		// A suffix must close, and its key is an identifier.
		{text: "x[", problem: `missing "]"`},
		{text: "x[a", problem: `missing "]"`},
		{text: "x[1]", problem: `unexpected "1"`},
		{text: "x[a!]", problem: `unexpected "!"`},
	}
	for _, tt := range tests {
		got, problem := decodeType(tt.text, 7)
		if problem != tt.problem {
			t.Errorf("decodeType(%q) problem = %q, want %q", tt.text, problem, tt.problem)
			continue
		}
		if tt.problem != "" {
			if got != nil {
				t.Errorf("decodeType(%q) = %+v, want nil for a malformed type", tt.text, got)
			}
			continue
		}
		if got.NamePos != token.Pos(7) || got.Name != tt.name || got.Required != tt.required || !slices.Equal(got.Suffixes, tt.suffixes) {
			t.Errorf("decodeType(%q) = %+v, want name %q required %v suffixes %v", tt.text, got, tt.name, tt.required, tt.suffixes)
		}
		if end := got.End(); end != token.Pos(7+len(tt.text)) {
			t.Errorf("decodeType(%q).End() = %d, want %d", tt.text, end, 7+len(tt.text))
		}
	}
}
