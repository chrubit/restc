package lexer

import (
	"fmt"
	"slices"
	"testing"

	"restc.org/restc/internal/token"
)

// lexeme is the part of a token that tests compare: its kind and text.
// Positions are checked separately, for every token, by scan.
type lexeme struct {
	// kind is the token's kind.
	kind token.Kind

	// text is the token's text, exactly as in the source.
	text string
}

func word(s string) lexeme    { return lexeme{token.WORD, s} }
func number(s string) lexeme  { return lexeme{token.NUMBER, s} }
func str(s string) lexeme     { return lexeme{token.STRING, s} }
func typ(s string) lexeme     { return lexeme{token.TYPE, s} }
func comment(s string) lexeme { return lexeme{token.COMMENT, s} }
func illegal(s string) lexeme { return lexeme{token.ILLEGAL, s} }

var (
	colonTok  = lexeme{token.COLON, ":"}
	commaTok  = lexeme{token.COMMA, ","}
	lbraceTok = lexeme{token.LBRACE, "{"}
	rbraceTok = lexeme{token.RBRACE, "}"}
	lbrackTok = lexeme{token.LBRACK, "["}
	rbrackTok = lexeme{token.RBRACK, "]"}
	nlTok     = lexeme{token.NL, "\n"}
	crlfTok   = lexeme{token.NL, "\r\n"}
)

// scan returns the lexemes of src up to EOF, and the errors as
// "line:col: message". It also checks that every token's position leads
// back to its text, which holds only if offsets and line starts are right.
func scan(t *testing.T, src string) (lexemes []lexeme, errs []string) {
	t.Helper()
	fset := token.NewFileSet()
	file := fset.AddFile("t.rsl", len(src))
	l := New(file, []byte(src), func(pos token.Pos, msg string) {
		position := file.Position(pos)
		errs = append(errs, fmt.Sprintf("%d:%d: %s", position.Line, position.Column, msg))
	})

	// Every call advances at least one byte, so len(src)+2 calls reach EOF.
	for range len(src) + 2 {
		got := l.Next()
		offset := file.Offset(got.Pos)
		if src[offset:offset+len(got.Text)] != got.Text {
			t.Errorf("token %v at offset %d is not the source text", got, offset)
		}
		if got.Kind == token.EOF {
			return lexemes, errs
		}
		lexemes = append(lexemes, lexeme{got.Kind, got.Text})
	}
	t.Fatalf("no EOF after %d tokens in %q", len(src)+2, src)
	return nil, nil
}

func TestNext(t *testing.T) {
	tests := []struct {
		// name describes the input.
		name string

		// src is the input text.
		src string

		// want is the expected tokens, without the final EOF.
		want []lexeme
	}{
		{"empty", "", nil},
		{"blanks", " \t  ", nil},
		{"declaration", `name: string!`, []lexeme{word("name"), colonTok, typ("string!")}},
		{"array type", `tags: string[]!`, []lexeme{word("tags"), colonTok, typ("string[]!")}},
		{"map type", `meta: string[string]`, []lexeme{word("meta"), colonTok, typ("string[string]")}},
		{"required array of required", `ids: integer![]!`, []lexeme{word("ids"), colonTok, typ("integer![]!")}},
		{"type with digit and underscore", `a: Loan_v2`, []lexeme{word("a"), colonTok, typ("Loan_v2")}},
		{"declaration with body", `a: b {`, []lexeme{word("a"), colonTok, typ("b"), lbraceTok}},
		{"type then comment", `a: x // c`, []lexeme{word("a"), colonTok, typ("x"), comment("// c")}},
		{"blanks after colon", "a:\t x", []lexeme{word("a"), colonTok, typ("x")}},
		{"colon inside a word", `event loan:created`, []lexeme{word("event"), word("loan:created")}},
		{"colon starting a path segment", `path /loans/:id`, []lexeme{word("path"), word("/loans/:id")}},
		{"colon before brace is not a declaration", `a:{`, []lexeme{word("a:"), lbraceTok}},
		{"colon before comment is not a declaration", `a:// c`, []lexeme{word("a:"), comment("// c")}},
		{"lone colon", `:`, []lexeme{word(":")}},
		{"list across lines", "scopes [a,\n b]", []lexeme{word("scopes"), lbrackTok, word("a"), commaTok, word("b"), rbrackTok}},
		{"nested lists", "[[a], [b,\n c]]\nx", []lexeme{lbrackTok, lbrackTok, word("a"), rbrackTok, commaTok, lbrackTok, word("b"), commaTok, word("c"), rbrackTok, rbrackTok, nlTok, word("x")}},
		{"comment in list", "[a, // c\n b]", []lexeme{lbrackTok, word("a"), commaTok, comment("// c"), word("b"), rbrackTok}},
		{"stray bracket keeps newlines", "]\nx", []lexeme{rbrackTok, nlTok, word("x")}},
		{"closing brace ends an unclosed list", "[a\n}\nx", []lexeme{lbrackTok, word("a"), rbraceTok, nlTok, word("x")}},
		{"opening brace ends an unclosed list", "[a {\nx", []lexeme{lbrackTok, word("a"), lbraceTok, nlTok, word("x")}},
		{"comment ends word", `foo//c`, []lexeme{word("foo"), comment("//c")}},
		{"comment to line end", "a // c\nb", []lexeme{word("a"), comment("// c"), nlTok, word("b")}},
		{"comment before CRLF", "// c\r\nb", []lexeme{comment("// c"), crlfTok, word("b")}},
		{"comment with lone CR", "// a\rb", []lexeme{comment("// a\rb")}},
		{"comment with non-ASCII", "// é", []lexeme{comment("// é")}},
		{"newlines", "a\n\nb", []lexeme{word("a"), nlTok, nlTok, word("b")}},
		{"CRLF newline", "a\r\nb", []lexeme{word("a"), crlfTok, word("b")}},
		{"braces", "a {\n}", []lexeme{word("a"), lbraceTok, nlTok, rbraceTok}},
		{"size and class words", `2MB 4xx -1.5e3`, []lexeme{word("2MB"), word("4xx"), number("-1.5e3")}},
		{"numbers", `0 -7 1.5 1e3 1E+3 2.5e-2`, []lexeme{number("0"), number("-7"), number("1.5"), number("1e3"), number("1E+3"), number("2.5e-2")}},
		{"near numbers", `1. .5 1e 1e+ -- 1.2.3 e5 -`, []lexeme{word("1."), word(".5"), word("1e"), word("1e+"), word("--"), word("1.2.3"), word("e5"), word("-")}},
		{"all word characters", `a-b_c.d*+@#$%&()=<>?~|;'`, []lexeme{word(`a-b_c.d*+@#$%&()=<>?~|;'`)}},
		{"string", `"a\tb"`, []lexeme{str(`"a\tb"`)}},
		{"empty string", `""`, []lexeme{str(`""`)}},
		{"escaped quote", `"a\"b"`, []lexeme{str(`"a\"b"`)}},
		{"all escapes", `"\a\b\f\n\r\t\v\\\"\x41\101\u00e9\U0001F600"`, []lexeme{str(`"\a\b\f\n\r\t\v\\\"\x41\101\u00e9\U0001F600"`)}},
		{"string with non-ASCII", `"é" // é`, []lexeme{str(`"é"`), comment("// é")}},
		{"comment marker inside a string", `"a//b"`, []lexeme{str(`"a//b"`)}},
		{"control character inside a string", "\"a\x01b\"", []lexeme{str("\"a\x01b\"")}},
		{"raw string over two lines", "`a\nb`", []lexeme{str("`a\nb`")}},
		{"raw string with CR", "`a\r\nb`", []lexeme{str("`a\r\nb`")}},
		{"raw string with quote and backslash", "`\"\\q`", []lexeme{str("`\"\\q`")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, errs := scan(t, tt.src)
			if !slices.Equal(got, tt.want) {
				t.Errorf("tokens of %q\n got %v\nwant %v", tt.src, got, tt.want)
			}
			if len(errs) > 0 {
				t.Errorf("unexpected errors: %q", errs)
			}
		})
	}
}

// Each case below is a lexical error. The comment above it names the
// situation and why the expected tokens and error are the right outcome.
func TestNextErrors(t *testing.T) {
	const invalidLiteral = "invalid string literal: invalid syntax"
	tests := []struct {
		// name describes the situation.
		name string

		// src is the input text.
		src string

		// want is the expected tokens, without the final EOF.
		want []lexeme

		// errs is the expected errors, as "line:col: message", in order.
		errs []string
	}{
		// \q is not an escape, so Unquote rejects the string. The whole string
		// is one ILLEGAL token and the error points at the opening quote.
		{"unknown escape", `"\q"`, []lexeme{illegal(`"\q"`)}, []string{"1:1: " + invalidLiteral}},

		// \x needs two hex digits; the string is rejected like any bad escape.
		{"short hex escape", `"\x1"`, []lexeme{illegal(`"\x1"`)}, []string{"1:1: " + invalidLiteral}},

		// \400 is octal 256, which does not fit in a byte.
		{"octal escape over 255", `"\400"`, []lexeme{illegal(`"\400"`)}, []string{"1:1: " + invalidLiteral}},

		// U+D800 is a surrogate half, which is not a Unicode scalar value.
		{"surrogate escape", `"\ud800"`, []lexeme{illegal(`"\ud800"`)}, []string{"1:1: " + invalidLiteral}},

		// The error column is that of the string, not of the line start.
		{"bad string after a token", `a "\q"`, []lexeme{word("a"), illegal(`"\q"`)}, []string{"1:3: " + invalidLiteral}},

		// A string cannot span lines. The newline is not part of the ILLEGAL
		// token, so the next line is scanned normally.
		{"string cut by newline", "\"abc\nx", []lexeme{illegal(`"abc`), nlTok, word("x")}, []string{"1:1: string literal not terminated"}},

		// The input ends before the closing quote.
		{"string cut by EOF", `"abc`, []lexeme{illegal(`"abc`)}, []string{"1:1: string literal not terminated"}},

		// A backslash before the newline must not hide the newline: the string
		// still ends there.
		{"string cut by escaped newline", "\"abc\\\nx", []lexeme{illegal(`"abc\`), nlTok, word("x")}, []string{"1:1: string literal not terminated"}},

		// A backslash at the end of input has no byte to escape.
		{"string cut after backslash", `"abc\`, []lexeme{illegal(`"abc\`)}, []string{"1:1: string literal not terminated"}},

		// A raw string has no closing backquote, so it runs to EOF and takes
		// the later lines with it.
		{"unterminated raw string", "`abc\ndef", []lexeme{illegal("`abc\ndef")}, []string{"1:1: string literal not terminated"}},

		// CR is only valid in front of LF. The CR becomes ILLEGAL and the
		// words around it are still scanned.
		{"lone CR", "a\rb", []lexeme{word("a"), illegal("\r"), word("b")}, []string{"1:2: carriage return without a following newline"}},

		// A CR at the end of input has no LF after it.
		{"CR at EOF", "a\r", []lexeme{word("a"), illegal("\r")}, []string{"1:2: carriage return without a following newline"}},

		// Control characters are errors outside strings and comments; the
		// quoted form of the character in the message is unambiguous.
		{"control character", "a\x01b", []lexeme{word("a"), illegal("\x01"), word("b")}, []string{`1:2: illegal control character '\x01'`}},

		// DEL is 0x7f, just outside the printable range.
		{"DEL", "a\x7fb", []lexeme{word("a"), illegal("\x7f"), word("b")}, []string{`1:2: illegal control character '\x7f'`}},

		// Valid UTF-8 outside a string is still an error, and both bytes of
		// the character are consumed so there is a single error.
		{"non-ASCII outside a string", "é", []lexeme{illegal("é")}, []string{"1:1: illegal non-ASCII character 'é'"}},

		// 0xff never occurs in UTF-8.
		{"invalid UTF-8", "x\xffy", []lexeme{word("x"), illegal("\xff"), word("y")}, []string{"1:2: invalid UTF-8 encoding"}},

		// A cut-off sequence cannot be decoded, so it is one error per byte,
		// and the lexer still advances every time.
		{"truncated UTF-8", "\xe2\x82", []lexeme{illegal("\xe2"), illegal("\x82")}, []string{"1:1: invalid UTF-8 encoding", "1:2: invalid UTF-8 encoding"}},

		// Comments allow any character, but invalid UTF-8 is an error everywhere.
		{"invalid UTF-8 in comment", "// a\xff", []lexeme{illegal("// a\xff")}, []string{"1:1: invalid UTF-8 encoding in comment"}},
		{"invalid UTF-8 in string", "\"\xff\"", []lexeme{illegal("\"\xff\"")}, []string{"1:1: invalid UTF-8 encoding in string literal"}},
		{"invalid UTF-8 in raw string", "`\xff`", []lexeme{illegal("`\xff`")}, []string{"1:1: invalid UTF-8 encoding in string literal"}},

		// "!" only means something inside a TYPE, so a word stops before it
		// and the "!" is reported on its own.
		{"bang outside a type", "a!b", []lexeme{word("a"), illegal("!"), word("b")}, []string{`1:2: "!" outside a type`}},

		// The declaration colon is returned, then the missing type is
		// reported where the type should start, and the NL is still returned.
		{"missing type before newline", "x: \ny", []lexeme{word("x"), colonTok, nlTok, word("y")}, []string{`1:4: missing type after ":"`}},
		{"missing type at EOF", "x:", []lexeme{word("x"), colonTok}, []string{`1:3: missing type after ":"`}},

		// No token is returned for the missing type, so the "{" that follows is
		// scanned as an ordinary token for the parser to deal with.
		{"missing type before brace", "x: {", []lexeme{word("x"), colonTok, lbraceTok}, []string{`1:4: missing type after ":"`}},
		{"missing type before string", `x: "s"`, []lexeme{word("x"), colonTok, str(`"s"`)}, []string{`1:4: missing type after ":"`}},
		{"missing type before comment", "x: // c", []lexeme{word("x"), colonTok, comment("// c")}, []string{`1:4: missing type after ":"`}},

		// Errors come out in source order, with the line counted across the
		// newline between them.
		{"errors on two lines", "\"\\q\"\n\x01", []lexeme{illegal(`"\q"`), nlTok, illegal("\x01")}, []string{"1:1: " + invalidLiteral, `2:1: illegal control character '\x01'`}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, errs := scan(t, tt.src)
			if !slices.Equal(got, tt.want) {
				t.Errorf("tokens of %q\n got %v\nwant %v", tt.src, got, tt.want)
			}
			if !slices.Equal(errs, tt.errs) {
				t.Errorf("errors of %q\n got %q\nwant %q", tt.src, errs, tt.errs)
			}
		})
	}
}

// Errors must not need a handler: callers that only want the tokens pass nil.
func TestNextNilErrorHandler(t *testing.T) {
	src := "\x01 \"\\q\" x:"
	file := token.NewFileSet().AddFile("t.rsl", len(src))
	l := New(file, []byte(src), nil)
	for range len(src) + 2 {
		if l.Next().Kind == token.EOF {
			return
		}
	}
	t.Error("no EOF")
}

func TestNextEOFRepeats(t *testing.T) {
	src := "a"
	file := token.NewFileSet().AddFile("t.rsl", len(src))
	l := New(file, []byte(src), nil)
	l.Next()
	want := token.Token{Kind: token.EOF, Pos: file.Pos(len(src))}
	for range 3 {
		if got := l.Next(); got != want {
			t.Fatalf("Next() at end = %v, want %v", got, want)
		}
	}
}

// TestLines checks that every newline is recorded, including the ones that
// are not returned as tokens.
func TestLines(t *testing.T) {
	// Lines: 1 "a", 2 "[b", 3 "c]" (a newline inside brackets), 4 "`x" and
	// 5 "y`" (a raw string), 6 "// c", 7 "w" (after a CRLF), 8 "z".
	const src = "a\n[b\nc]\n`x\ny`\n// c\nw\r\nz"
	fset := token.NewFileSet()
	file := fset.AddFile("t.rsl", len(src))
	l := New(file, []byte(src), nil)
	wantPosition := map[string]string{"a": "1:1", "b": "2:2", "c": "3:1", "w": "7:1", "z": "8:1"}
	for {
		got := l.Next()
		if got.Kind == token.EOF {
			break
		}
		if want, ok := wantPosition[got.Text]; ok {
			position := fset.Position(got.Pos)
			if gotLineCol := fmt.Sprintf("%d:%d", position.Line, position.Column); gotLineCol != want {
				t.Errorf("%q is at %s, want %s", got.Text, gotLineCol, want)
			}
			delete(wantPosition, got.Text)
		}
	}
	if len(wantPosition) > 0 {
		t.Errorf("tokens not found: %v", wantPosition)
	}
}

// An unterminated raw string still consumes the rest of the file, so its
// newlines must be recorded for positions after it.
func TestLinesInUnterminatedRawString(t *testing.T) {
	const src = "`a\nb\nc"
	fset := token.NewFileSet()
	file := fset.AddFile("t.rsl", len(src))
	New(file, []byte(src), nil).Next()
	if got := fset.Position(file.Pos(len(src))); got.Line != 3 {
		t.Errorf("end of file is on line %d, want 3", got.Line)
	}
}
