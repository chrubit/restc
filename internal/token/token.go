// Package token defines the lexical tokens of RSL and the types that locate
// them in source files.
package token

import "strconv"

// Kind is the lexical class of a token.
type Kind uint8

// The token kinds. The lexer is the only stage that distinguishes them;
// whether a WORD is a keyword, a name or a path is decided later.
const (
	// ILLEGAL is the zero Kind, so a Token that was never filled in is not
	// mistaken for valid input. The lexer also returns it for text that is
	// not a valid token.
	ILLEGAL Kind = iota

	// EOF marks the end of the input. It is returned again on every call
	// after the input is exhausted.
	EOF

	// NL is a line terminator, "\n" or "\r\n". A statement ends at NL, except
	// inside a list.
	NL

	// COMMENT is a "//" comment, up to but not including the line terminator.
	COMMENT

	// WORD is a keyword, a name, a path or any other run of word characters.
	WORD

	// NUMBER is a WORD that is a decimal number such as "-1.5e3".
	NUMBER

	// STRING is a quoted or raw string literal. Its text keeps the delimiters.
	STRING

	// TYPE is a whole type expression such as "Loan![]!". The lexer scans it
	// as one token because its brackets and "!" mean something else elsewhere.
	TYPE

	// COLON is the ":" that ends the name in a declaration such as "id: integer".
	COLON

	// COMMA separates the items of a list.
	COMMA

	// LBRACE opens the body of a statement.
	LBRACE

	// RBRACE closes the body of a statement.
	RBRACE

	// LBRACK opens a list.
	LBRACK

	// RBRACK closes a list.
	RBRACK
)

var kindNames = [...]string{
	ILLEGAL: "ILLEGAL",
	EOF:     "EOF",
	NL:      "NL",
	COMMENT: "COMMENT",
	WORD:    "WORD",
	NUMBER:  "NUMBER",
	STRING:  "STRING",
	TYPE:    "TYPE",
	COLON:   "COLON",
	COMMA:   "COMMA",
	LBRACE:  "LBRACE",
	RBRACE:  "RBRACE",
	LBRACK:  "LBRACK",
	RBRACK:  "RBRACK",
}

// String returns the name of k, such as "WORD".
func (k Kind) String() string {
	if int(k) < len(kindNames) {
		return kindNames[k]
	}
	return "Kind(" + strconv.Itoa(int(k)) + ")"
}

// A Token is a lexical token. Text is a substring of the source, so a token
// costs no allocation and the source text can be recovered from it exactly.
type Token struct {
	// Kind is the lexical class of the token.
	Kind Kind

	// Pos is where the token starts in its file set.
	Pos Pos

	// Text is the token's characters exactly as written in the source,
	// including the quotes of a string.
	Text string
}
