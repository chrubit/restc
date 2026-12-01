package lexer

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"restc.org/restc/internal/token"
)

// scanWord scans a WORD or NUMBER at start. A declaration name such as
// "name:" is returned as a WORD without its colon, which is left for the
// next call.
func (l *Lexer) scanWord(start int) token.Token {
	end := start
	for end < len(l.src) && isWordChar(l.src[end]) && !atLineComment(l.src[end:]) {
		end++
	}
	l.offset = end

	word := l.src[start:end]
	if endsDeclarationName(word, l.src[end:]) {
		l.offset = end - 1
		l.mode = modeColon
		return l.emit(token.WORD, start)
	}
	if isNumber(word) {
		return l.emit(token.NUMBER, start)
	}
	return l.emit(token.WORD, start)
}

// scanColon returns the COLON left behind by scanWord.
func (l *Lexer) scanColon() token.Token {
	l.mode = modeType
	return l.scanDelimiter(token.COLON, l.offset)
}

// scanType returns the TYPE after a COLON. If there is none it reports an
// error and returns false, leaving the input at the next token: the
// parser still sees the declaration and can report what else is wrong.
func (l *Lexer) scanType() (typeToken token.Token, found bool) {
	l.skipBlanks()
	start := l.offset
	for l.offset < len(l.src) && isTypeChar(l.src[l.offset]) {
		l.offset++
	}
	l.mode = modeNormal
	if l.offset == start {
		l.reportError(start, `missing type after ":"`)
		return token.Token{}, false
	}
	return l.emit(token.TYPE, start), true
}

// scanComment scans a comment that starts at start and runs to the end of
// the line.
func (l *Lexer) scanComment(start int) token.Token {
	end := len(l.src)
	if newline := strings.IndexByte(l.src[start:], lf); newline >= 0 {
		end = start + newline
		if l.src[end-1] == cr {
			// The CR belongs to the CRLF terminator, not to the comment.
			end--
		}
	}
	l.offset = end

	if !utf8.ValidString(l.src[start:end]) {
		return l.illegal(start, "invalid UTF-8 encoding in comment")
	}
	return l.emit(token.COMMENT, start)
}

// scanString scans an interpreted string that starts at start. It finds
// where the string ends and leaves checking its escapes to stringLiteral.
func (l *Lexer) scanString(start int) token.Token {
	end := start + 1
	for end < len(l.src) {
		switch l.src[end] {
		case doubleQuote:
			l.offset = end + 1
			return l.stringLiteral(start)
		case lf:
			return l.unterminated(start, end)
		case backslash:
			// Skip the escaped byte so that \" does not end the string. A
			// string is a single line, so an escaped newline still does.
			end++
			if end < len(l.src) && l.src[end] == lf {
				return l.unterminated(start, end)
			}
		}
		end++
	}
	return l.unterminated(start, len(l.src))
}

// scanRawString scans a raw string that starts at start. It may span lines.
func (l *Lexer) scanRawString(start int) token.Token {
	closing := strings.IndexByte(l.src[start+1:], backquote)
	if closing < 0 {
		l.recordLines(start, len(l.src))
		return l.unterminated(start, len(l.src))
	}
	l.offset = start + 1 + closing + 1
	l.recordLines(start, l.offset)
	return l.stringLiteral(start)
}

// unterminated reports a string that starts at start and was cut off at end.
func (l *Lexer) unterminated(start, end int) token.Token {
	l.offset = end
	return l.illegal(start, "string literal not terminated")
}

// stringLiteral returns the string between start and the current offset as
// a STRING, or as ILLEGAL if its text or escapes are invalid.
//
// strconv.Unquote is the decoder the later stages use, so a literal that
// passes here is guaranteed to decode there. Escape errors are reported at
// the opening quote because Unquote does not say which escape is wrong.
func (l *Lexer) stringLiteral(start int) token.Token {
	text := l.src[start:l.offset]

	if !utf8.ValidString(text) {
		return l.illegal(start, "invalid UTF-8 encoding in string literal")
	}
	if _, err := strconv.Unquote(text); err != nil {
		return l.illegal(start, "invalid string literal: "+err.Error())
	}
	return l.emit(token.STRING, start)
}

// recordLines tells the file about the lines that start inside src[from:to].
// A raw string is consumed in one step, so its newlines would otherwise be
// missing from the file and later positions would have the wrong line.
func (l *Lexer) recordLines(from, to int) {
	for offset := from; offset < to; offset++ {
		if l.src[offset] == lf {
			l.file.AddLine(offset + 1)
		}
	}
}
