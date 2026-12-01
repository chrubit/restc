package lexer

import "strings"

// Characters with a fixed meaning in the lexical grammar.
const (
	// lf is the line feed, which ends a line.
	lf = '\n'

	// cr is the carriage return. It is valid only as the first half of CRLF.
	cr = '\r'

	// lbrace opens the body of a statement.
	lbrace = '{'

	// rbrace closes the body of a statement.
	rbrace = '}'

	// lbrack opens a list.
	lbrack = '['

	// rbrack closes a list.
	rbrack = ']'

	// comma separates the items of a list.
	comma = ','

	// colon ends the name in a declaration, as in "id: integer".
	colon = ':'

	// bang marks a type as required, so it is valid only inside a TYPE.
	bang = '!'

	// doubleQuote delimits an interpreted string, which may contain escapes.
	doubleQuote = '"'

	// backquote delimits a raw string, which has no escapes and may span lines.
	backquote = '`'

	// backslash starts an escape sequence inside an interpreted string.
	backslash = '\\'
)

// Multi-character symbols and character sets of the lexical grammar.
const (
	// crlf is the Windows line terminator.
	crlf = "\r\n"

	// lineComment starts a comment that runs to the end of the line.
	lineComment = "//"

	// blanks separate tokens on a line.
	blanks = " \t"

	// whitespace is every character that may follow a word without being
	// part of it: blanks and the start of a line terminator.
	whitespace = blanks + "\r\n"
)

// isBlank reports whether char separates tokens without ending a line.
func isBlank(char byte) bool {
	return strings.IndexByte(blanks, char) >= 0
}

// atNewline reports whether rest starts with a line terminator.
func atNewline(rest string) bool {
	return rest[0] == lf || strings.HasPrefix(rest, crlf)
}

// newlineLen returns the length of the line terminator that rest starts with.
func newlineLen(rest string) int {
	if strings.HasPrefix(rest, crlf) {
		return len(crlf)
	}
	return 1
}

// atLoneCR reports whether rest starts with a CR that is not part of CRLF.
// Such a CR is an old Mac line ending, which RSL does not accept.
func atLoneCR(rest string) bool {
	return rest[0] == cr && !strings.HasPrefix(rest, crlf)
}

// atLineComment reports whether rest starts a comment.
func atLineComment(rest string) bool {
	return strings.HasPrefix(rest, lineComment)
}

// isPrintableASCII reports whether char is visible ASCII: neither a control
// character, a blank, nor DEL.
func isPrintableASCII(char byte) bool {
	return ' ' < char && char < 0x7f
}

// isReservedChar reports whether char has its own meaning in the grammar and
// so can never be part of a word.
func isReservedChar(char byte) bool {
	switch char {
	case lbrace, rbrace, lbrack, rbrack, comma, bang, doubleQuote, backquote:
		return true
	}
	return false
}

// isWordChar reports whether char may appear in a WORD.
func isWordChar(char byte) bool {
	return isPrintableASCII(char) && !isReservedChar(char)
}

// isTypeChar reports whether char may appear in a TYPE token.
func isTypeChar(char byte) bool {
	switch {
	case 'a' <= char && char <= 'z', 'A' <= char && char <= 'Z':
		return true
	case '0' <= char && char <= '9':
		return true
	}
	return char == '_' || char == bang || char == lbrack || char == rbrack
}

// endsDeclarationName reports whether word, followed by rest, is the name
// part of a declaration such as "name: string". A declaration's colon ends a
// word and is followed by a blank, a line end or the end of input; a colon
// inside a word, as in "loan:created" or "/loans/:id", is not one.
func endsDeclarationName(word, rest string) bool {
	if len(word) < 2 || word[len(word)-1] != colon {
		return false
	}
	return rest == "" || strings.IndexByte(whitespace, rest[0]) >= 0
}

// isNumber reports whether word matches
//
//	["-"] digits ["." digits] [("e"|"E") ["+"|"-"] digits]
//
// A word that does not, such as "2MB" or "4xx", stays a WORD.
func isNumber(word string) bool {
	rest := strings.TrimPrefix(word, "-")
	rest, hasDigits := cutDigits(rest)
	if !hasDigits {
		return false
	}
	if fraction, hasPoint := strings.CutPrefix(rest, "."); hasPoint {
		if rest, hasDigits = cutDigits(fraction); !hasDigits {
			return false
		}
	}
	if len(rest) > 0 && (rest[0] == 'e' || rest[0] == 'E') {
		exponent := rest[1:]
		if len(exponent) > 0 && (exponent[0] == '+' || exponent[0] == '-') {
			exponent = exponent[1:]
		}
		if rest, hasDigits = cutDigits(exponent); !hasDigits {
			return false
		}
	}
	return rest == ""
}

// cutDigits returns s without its leading digits, and whether it had any.
func cutDigits(s string) (rest string, hadDigits bool) {
	rest = strings.TrimLeft(s, "0123456789")
	return rest, len(rest) < len(s)
}
