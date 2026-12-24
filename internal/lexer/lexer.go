// SPDX-License-Identifier: GPL-3.0-or-later

// Package lexer turns IDL source text into a flat stream of tokens.
package lexer

import (
	"strings"
	"unicode/utf8"

	"github.com/chrubit/restc/internal/token"
)

const (
	quote         = '"'
	backslash     = '\\'
	newline       = '\n'
	endOfInput    = 0 // returned by currentByte() past the end
	commentMarker = "//"
	dotMarker     = "."
	trueWord      = "true"
	falseWord     = "false"
	asciiLimit    = 0x80
)

const (
	unterminatedStringMessage  = "string literal not terminated"
	newlineInStringMessage     = "newline in string literal"
	invalidUTF8Message         = "string literal is not valid UTF-8"
	nonASCIIMessage            = "non-ASCII character outside of a string literal"
	escapeOutsideStringMessage = "escape character outside of a string literal"
	misplacedDotMessage        = "a dot must have a name character on both sides"
)

// Lexer scans one source file. Create a new one per file.
type Lexer struct {
	file   *token.File
	source string
	offset int
}

// New registers the file in fileSet and returns a lexer for its source.
func New(fileSet *token.FileSet, name, source string) *Lexer {
	return &Lexer{file: fileSet.AddFile(name, len(source)), source: source}
}

// Tokenize scans the whole file and returns every token, ending with EOF.
func Tokenize(fileSet *token.FileSet, name, source string) []token.Token {
	lexer := New(fileSet, name, source)
	var tokens []token.Token
	for {
		next := lexer.Next()
		tokens = append(tokens, next)
		if next.Kind == token.EOF {
			return tokens
		}
	}
}

// Next returns the next token. After the input is exhausted it keeps returning EOF.
func (l *Lexer) Next() token.Token {
	l.skipWhitespace()
	start := l.currentPos()

	switch {
	case l.atEnd():
		return token.Token{Kind: token.EOF, Pos: start}
	case l.atCommentStart():
		return l.scanComment(start)
	case l.currentByte() == quote:
		return l.scanQuotedString(start)
	case isPunctuation(l.currentByte()):
		return l.scanPunctuation(start)
	default:
		return l.scanWord(start)
	}
}

// scanComment reads one // line. Text is everything after the marker, up to
// the end of the line, with no trimming. Grouping consecutive comment lines
// into a block is left to the parser, which can compare line numbers.
// Comments may contain any bytes.
func (l *Lexer) scanComment(start token.Pos) token.Token {
	l.advanceBy(len(commentMarker))
	textStart := l.offset
	l.skipToEndOfLine()
	text := strings.TrimSuffix(l.textSince(textStart), "\r")
	return token.Token{Kind: token.COMMENT, Text: text, Pos: start}
}

func (l *Lexer) scanPunctuation(start token.Pos) token.Token {
	kind, _ := token.PunctuationKind(l.currentByte())
	l.advance()
	return token.Token{Kind: kind, Text: kind.Symbol(), Pos: start}
}

// scanQuotedString reads a double-quoted string. Text holds the raw contents
// between the quotes. A backslash makes the next byte part of the string
// (so \" does not end it), but escape sequences are left for a later stage to
// decode. The contents must be valid UTF-8, and the string must close on the
// line where it opens: a newline, escaped or not, makes it ILLEGAL.
func (l *Lexer) scanQuotedString(start token.Pos) token.Token {
	l.advance() // opening quote
	contentStart := l.offset

	for !l.atEnd() && l.currentByte() != newline {
		switch l.currentByte() {
		case quote:
			content := l.textSince(contentStart)
			l.advance() // closing quote
			if !utf8.ValidString(content) {
				return illegalToken(start, content, invalidUTF8Message)
			}
			return token.Token{Kind: token.STRING, Text: content, Pos: start}
		case backslash:
			l.advance() // the backslash
			if l.currentByte() == newline {
				continue // a newline cannot be escaped; the loop condition ends the string
			}
		}
		l.advance()
	}

	return illegalToken(start, l.textSince(contentStart), l.unclosedStringMessage())
}

func (l *Lexer) unclosedStringMessage() string {
	if l.atEnd() {
		return unterminatedStringMessage
	}
	return newlineInStringMessage
}

// scanWord reads everything up to the next delimiter, then decides which
// kind of word it is.
func (l *Lexer) scanWord(start token.Pos) token.Token {
	wordStart := l.offset
	for !l.atWordEnd() {
		l.advance()
	}
	word := l.textSince(wordStart)

	if message := invalidWordMessage(word); message != "" {
		return illegalToken(start, word, message)
	}

	kind := classifyWord(word)
	if kind == token.IDENT && hasMisplacedDot(word) {
		return illegalToken(start, word, misplacedDotMessage)
	}
	return token.Token{Kind: kind, Text: word, Pos: start}
}

// invalidWordMessage explains why a bare word is not allowed, or returns ""
// when the word is fine. Words must be ASCII, and escapes only exist in strings.
func invalidWordMessage(word string) string {
	switch {
	case hasNonASCII(word):
		return nonASCIIMessage
	case strings.ContainsRune(word, backslash):
		return escapeOutsideStringMessage
	default:
		return ""
	}
}

func illegalToken(start token.Pos, text, message string) token.Token {
	return token.Token{Kind: token.ILLEGAL, Text: text, Pos: start, Error: message}
}

func classifyWord(word string) token.Kind {
	switch {
	case isInt(word):
		return token.INT
	case isFloat(word):
		return token.FLOAT
	case isBool(word):
		return token.BOOL
	default:
		return token.IDENT
	}
}

// isInt matches 20, 0 and -1.
func isInt(word string) bool {
	return allDigits(withoutSign(word))
}

// isFloat matches 1.5 and -0.25: digits, one dot in the middle, digits.
func isFloat(word string) bool {
	wholePart, fractionPart, hasDot := strings.Cut(withoutSign(word), ".")
	return hasDot && allDigits(wholePart) && allDigits(fractionPart)
}

// isBool matches the reserved words true and false (case-sensitive).
func isBool(word string) bool {
	return word == trueWord || word == falseWord
}

// hasMisplacedDot reports a dot that does not sit between two characters of a
// name. A dot joins two names, as in Users.Archive, so it needs one on each side.
func hasMisplacedDot(word string) bool {
	return strings.HasPrefix(word, dotMarker) ||
		strings.HasSuffix(word, dotMarker) ||
		strings.Contains(word, dotMarker+dotMarker)
}

func withoutSign(number string) string {
	return strings.TrimPrefix(number, "-")
}

// allDigits reports whether text is non-empty and made only of 0-9.
func allDigits(text string) bool {
	if text == "" {
		return false
	}
	for index := 0; index < len(text); index++ {
		if !isDigit(text[index]) {
			return false
		}
	}
	return true
}

func hasNonASCII(text string) bool {
	for index := 0; index < len(text); index++ {
		if text[index] >= asciiLimit {
			return true
		}
	}
	return false
}

func (l *Lexer) skipWhitespace() {
	for isWhitespace(l.currentByte()) {
		l.advance()
	}
}

func (l *Lexer) skipToEndOfLine() {
	for !l.atEnd() && l.currentByte() != newline {
		l.advance()
	}
}

func (l *Lexer) atWordEnd() bool {
	if l.atEnd() || l.atCommentStart() {
		return true
	}
	current := l.currentByte()
	return isWhitespace(current) || isPunctuation(current) || current == quote
}

func (l *Lexer) atCommentStart() bool {
	return strings.HasPrefix(l.source[l.offset:], commentMarker)
}

func (l *Lexer) atEnd() bool {
	return l.offset >= len(l.source)
}

func (l *Lexer) currentPos() token.Pos {
	return l.file.Pos(l.offset)
}

// textSince returns the source text from startOffset up to the current offset.
func (l *Lexer) textSince(startOffset int) string {
	return l.source[startOffset:l.offset]
}

// currentByte returns the byte at the current offset, or endOfInput past the end.
func (l *Lexer) currentByte() byte {
	if l.atEnd() {
		return endOfInput
	}
	return l.source[l.offset]
}

// advance moves one byte forward and tells the file where each new line starts.
// It does nothing at the end of input.
func (l *Lexer) advance() {
	if l.atEnd() {
		return
	}
	if l.source[l.offset] == newline {
		l.file.AddLine(l.offset + 1)
	}
	l.offset++
}

func (l *Lexer) advanceBy(byteCount int) {
	for range byteCount {
		l.advance()
	}
}

func isPunctuation(char byte) bool {
	_, found := token.PunctuationKind(char)
	return found
}

func isWhitespace(char byte) bool {
	return char == ' ' || char == '\t' || char == '\r' || char == newline
}

func isDigit(char byte) bool {
	return char >= '0' && char <= '9'
}
