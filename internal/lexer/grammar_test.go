package lexer

import "testing"

func TestIsTypeChar(t *testing.T) {
	tests := []struct {
		// char is the byte to classify.
		char byte

		// want is whether it may appear in a TYPE.
		want bool
	}{
		{'a', true}, {'z', true}, {'A', true}, {'Z', true},
		{'0', true}, {'9', true}, {'_', true},
		{'!', true}, {'[', true}, {']', true},

		// Characters just outside each accepted range.
		{'`', false}, {'{', false}, {'@', false},
		{'/', false}, {':', false}, {'-', false}, {'.', false},
		{' ', false}, {'\n', false}, {0x80, false},
	}
	for _, tt := range tests {
		if got := isTypeChar(tt.char); got != tt.want {
			t.Errorf("isTypeChar(%q) = %v, want %v", tt.char, got, tt.want)
		}
	}
}

func TestIsWordChar(t *testing.T) {
	tests := []struct {
		// char is the byte to classify.
		char byte

		// want is whether it may appear in a WORD.
		want bool
	}{
		{'a', true}, {'0', true}, {'/', true}, {':', true}, {'-', true}, {'.', true},
		{'~', true}, {'\'', true},

		// Each reserved character ends a word.
		{'{', false}, {'}', false}, {'[', false}, {']', false}, {',', false},
		{'!', false}, {'"', false}, {'`', false},

		// Blanks, control characters, DEL and non-ASCII bytes are not
		// printable ASCII.
		{' ', false}, {'\t', false}, {'\n', false}, {0x00, false}, {0x7f, false}, {0x80, false},
	}
	for _, tt := range tests {
		if got := isWordChar(tt.char); got != tt.want {
			t.Errorf("isWordChar(%q) = %v, want %v", tt.char, got, tt.want)
		}
	}
}

func TestIsBlank(t *testing.T) {
	for _, char := range []byte{' ', '\t'} {
		if !isBlank(char) {
			t.Errorf("isBlank(%q) = false", char)
		}
	}

	// Line terminators are not blanks: they end a statement.
	for _, char := range []byte{'\n', '\r', 'a', 0} {
		if isBlank(char) {
			t.Errorf("isBlank(%q) = true", char)
		}
	}
}

func TestLineEndings(t *testing.T) {
	tests := []struct {
		// rest is the text that starts at the current position.
		rest string

		// newline is the expected result of atNewline.
		newline bool

		// loneCR is the expected result of atLoneCR.
		loneCR bool

		// length is the expected newlineLen, checked only for a newline.
		length int
	}{
		{"\nx", true, false, 1},
		{"\r\nx", true, false, 2},

		// A CR that does not start CRLF is not a newline, but is an error.
		{"\rx", false, true, 0},
		{"\r", false, true, 0},
		{"x\n", false, false, 0},
	}
	for _, tt := range tests {
		if got := atNewline(tt.rest); got != tt.newline {
			t.Errorf("atNewline(%q) = %v, want %v", tt.rest, got, tt.newline)
		}
		if got := atLoneCR(tt.rest); got != tt.loneCR {
			t.Errorf("atLoneCR(%q) = %v, want %v", tt.rest, got, tt.loneCR)
		}
		if tt.newline {
			if got := newlineLen(tt.rest); got != tt.length {
				t.Errorf("newlineLen(%q) = %d, want %d", tt.rest, got, tt.length)
			}
		}
	}
}

func TestAtLineComment(t *testing.T) {
	tests := []struct {
		// rest is the text that starts at the current position.
		rest string

		// want is whether it starts a comment.
		want bool
	}{
		{"// c", true},
		{"//", true},
		{"/", false},
		{"/ /", false},
		{"a//", false},
		{"", false},
	}
	for _, tt := range tests {
		if got := atLineComment(tt.rest); got != tt.want {
			t.Errorf("atLineComment(%q) = %v, want %v", tt.rest, got, tt.want)
		}
	}
}

func TestEndsDeclarationName(t *testing.T) {
	tests := []struct {
		// word is the scanned word, which may end in a colon.
		word string

		// rest is the text after the word.
		rest string

		// want is whether the word is a declaration name.
		want bool
	}{
		{"name:", " string", true},
		{"name:", "\tstring", true},
		{"name:", "\nstring", true},
		{"name:", "\r\n", true},
		{"name:", "", true},

		// The colon must be followed by a separator, or it belongs to the word.
		{"name:", "{", false},
		{"name:", "// c", false},
		{"name:", "string", false},

		// No colon at the end, or nothing before it.
		{"name", " string", false},
		{"loan:created", " x", false},
		{":", " x", false},
		{"", " x", false},
	}
	for _, tt := range tests {
		if got := endsDeclarationName(tt.word, tt.rest); got != tt.want {
			t.Errorf("endsDeclarationName(%q, %q) = %v, want %v", tt.word, tt.rest, got, tt.want)
		}
	}
}

func TestIsNumber(t *testing.T) {
	tests := []struct {
		// word is the text to classify.
		word string

		// want is whether it is a NUMBER.
		want bool
	}{
		{"0", true}, {"42", true}, {"-1", true}, {"1.5", true}, {"-0.25", true},
		{"1e3", true}, {"1E3", true}, {"1e+3", true}, {"1e-3", true}, {"1.5e10", true},
		{"", false}, {"-", false}, {".5", false}, {"1.", false}, {"1.e3", false},
		{"e3", false}, {"1e", false}, {"1e+", false}, {"1e+-3", false}, {"+1", false},
		{"--1", false}, {"1.2.3", false}, {"2MB", false}, {"4xx", false}, {"1_000", false},
	}
	for _, tt := range tests {
		if got := isNumber(tt.word); got != tt.want {
			t.Errorf("isNumber(%q) = %v, want %v", tt.word, got, tt.want)
		}
	}
}
