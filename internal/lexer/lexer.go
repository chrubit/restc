// Package lexer converts RSL source text into tokens.
//
// The lexer is the first stage of the compiler. It groups bytes into tokens
// and reports lexical errors, and knows nothing about statements or keywords.
package lexer

import (
	"strconv"
	"unicode/utf8"

	"restc.org/restc/internal/token"
)

// An ErrorHandler is called for each lexical error.
type ErrorHandler func(pos token.Pos, msg string)

// mode is the lexer's start condition: it selects what Next scans first.
type mode uint8

const (
	// modeNormal scans any token.
	modeNormal mode = iota

	// modeColon is entered when scanWord splits a declaration name from its
	// colon. The colon is left unread, to be scanned next.
	modeColon

	// modeType follows that colon. A type such as "Loan![]!" uses characters
	// that mean something else elsewhere, so it is scanned as one TYPE token.
	modeType
)

// A Lexer splits source text into tokens, one at a time.
type Lexer struct {
	// file is told where each line starts, so positions can be resolved to
	// a line and column.
	file *token.File

	// src is the text being scanned. Tokens are substrings of it.
	src string

	// onError receives each lexical error. It may be nil.
	onError ErrorHandler

	// offset is the position of the next unread byte.
	offset int

	// bracketDepth counts the open "[". A list may span lines, so NL is not
	// a terminator while it is positive.
	bracketDepth int

	// mode selects what the next call to Next scans.
	mode mode
}

// New returns a Lexer that scans src, which must be the content of file.
// onError may be nil. The Lexer keeps a copy of src, so tokens can be
// substrings of it without the caller having to keep src unchanged.
func New(file *token.File, src []byte, onError ErrorHandler) *Lexer {
	return &Lexer{file: file, src: string(src), onError: onError}
}

// Next returns the next token. After the end of input it returns EOF
// indefinitely. Newlines inside brackets are not returned. A WORD ending
// in ":" that is followed by a blank, newline or EOF is returned as WORD
// and COLON, and the token after COLON is scanned as TYPE.
//
// After a lexical error Next returns an ILLEGAL token that covers the
// offending text, and always advances at least one byte, so a caller that
// loops until EOF terminates on any input.
func (l *Lexer) Next() token.Token {
	switch l.mode {
	case modeColon:
		return l.scanColon()
	case modeType:
		if typeToken, found := l.scanType(); found {
			return typeToken
		}
	}
	return l.scanNormal()
}

// scanNormal returns the next token outside type mode.
func (l *Lexer) scanNormal() token.Token {
	for {
		l.skipBlanks()
		start := l.offset
		if start >= len(l.src) {
			return token.Token{Kind: token.EOF, Pos: l.file.Pos(start)}
		}
		rest := l.src[start:]
		char := rest[0]
		switch {
		case atNewline(rest):
			l.offset = start + newlineLen(rest)

			// The file needs every line start, including those of newlines
			// that are not returned as tokens.
			l.file.AddLine(l.offset)
			if l.bracketDepth > 0 {
				continue
			}
			return l.emit(token.NL, start)
		case atLoneCR(rest):
			l.offset = start + 1
			return l.illegal(start, "carriage return without a following newline")
		case atLineComment(rest):
			return l.scanComment(start)
		case char == doubleQuote:
			return l.scanString(start)
		case char == backquote:
			return l.scanRawString(start)
		case char == lbrace:
			return l.scanBrace(token.LBRACE, start)
		case char == rbrace:
			return l.scanBrace(token.RBRACE, start)
		case char == lbrack:
			l.bracketDepth++
			return l.scanDelimiter(token.LBRACK, start)
		case char == rbrack:
			if l.bracketDepth > 0 {
				// Never go negative: a stray "]" must not hide later newlines.
				l.bracketDepth--
			}
			return l.scanDelimiter(token.RBRACK, start)
		case char == comma:
			return l.scanDelimiter(token.COMMA, start)
		case isWordChar(char):
			return l.scanWord(start)
		}
		return l.scanIllegalChar(start)
	}
}

// skipBlanks advances past spaces and tabs.
func (l *Lexer) skipBlanks() {
	for l.offset < len(l.src) && isBlank(l.src[l.offset]) {
		l.offset++
	}
}

// emit returns a token of the given kind that spans from start to the
// current offset.
func (l *Lexer) emit(kind token.Kind, start int) token.Token {
	return token.Token{Kind: kind, Pos: l.file.Pos(start), Text: l.src[start:l.offset]}
}

// scanBrace returns the brace at start. A list cannot contain a brace, so
// one inside a list means its "]" is missing. Forgetting the open brackets
// keeps the newlines after the brace visible, so the parser can recover at
// the next line instead of losing the rest of the file.
func (l *Lexer) scanBrace(kind token.Kind, start int) token.Token {
	l.bracketDepth = 0
	return l.scanDelimiter(kind, start)
}

// scanDelimiter returns the one-byte token at start.
func (l *Lexer) scanDelimiter(kind token.Kind, start int) token.Token {
	l.offset = start + 1
	return l.emit(kind, start)
}

// reportError passes an error at the given offset to the error handler.
func (l *Lexer) reportError(offset int, msg string) {
	if l.onError != nil {
		l.onError(l.file.Pos(offset), msg)
	}
}

// illegal reports msg at start and returns the ILLEGAL token that ends at
// the current offset. Returning a token, rather than skipping the text,
// keeps the parser's view of the input aligned with the source.
func (l *Lexer) illegal(start int, msg string) token.Token {
	l.reportError(start, msg)
	return l.emit(token.ILLEGAL, start)
}

// scanIllegalChar returns an ILLEGAL token for the byte or character at
// start, which no token can begin with.
func (l *Lexer) scanIllegalChar(start int) token.Token {
	char := l.src[start]
	if char >= utf8.RuneSelf {
		// Consume the whole UTF-8 sequence, so one stray character is one
		// error and not one per byte.
		r, size := utf8.DecodeRuneInString(l.src[start:])
		l.offset = start + size
		if r == utf8.RuneError && size == 1 {
			return l.illegal(start, "invalid UTF-8 encoding")
		}
		return l.illegal(start, "illegal non-ASCII character "+strconv.QuoteRune(r))
	}
	l.offset = start + 1
	if char == bang {
		return l.illegal(start, `"!" outside a type`)
	}
	return l.illegal(start, "illegal control character "+strconv.QuoteRune(rune(char)))
}
