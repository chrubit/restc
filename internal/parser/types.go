package parser

import (
	"fmt"
	"strings"

	"restc.org/restc/internal/ast"
	"restc.org/restc/internal/token"
)

// Characters of the type syntax.
const (
	// requiredMark follows a type or a suffix that is required.
	requiredMark = "!"

	// suffixOpen starts an array or map suffix.
	suffixOpen = "["

	// suffixClose ends an array or map suffix.
	suffixClose = "]"
)

// parseType consumes the current TYPE token and decodes it. It returns nil
// after reporting an error if the type is malformed.
func (p *parser) parseType() *ast.Type {
	typ, problem := decodeType(p.tok.Text, p.tok.Pos)
	if problem != "" {
		p.errorAt(p.tok.Pos, fmt.Sprintf("malformed type %q: %s", p.tok.Text, problem))
	}
	p.next()
	return typ
}

// decodeType decodes the text of a TYPE token, which starts at pos:
//
//	ident [ "!" ] { "[" [ ident ] "]" [ "!" ] }
//
// If the text is malformed it returns a nil type and what is wrong.
func decodeType(text string, pos token.Pos) (typ *ast.Type, problem string) {
	name, rest := cutIdent(text)
	if name == "" {
		return nil, "missing type name"
	}
	typ = &ast.Type{NamePos: pos, Name: name}
	rest, typ.Required = strings.CutPrefix(rest, requiredMark)
	for rest != "" {
		var suffix ast.Suffix
		suffix, rest, problem = decodeSuffix(rest)
		if problem != "" {
			return nil, problem
		}
		typ.Suffixes = append(typ.Suffixes, suffix)
	}
	return typ, ""
}

// decodeSuffix decodes the array or map suffix that text starts with, and
// returns the text after it. If the text does not start with a well-formed
// suffix it returns what is wrong.
func decodeSuffix(text string) (suffix ast.Suffix, rest, problem string) {
	rest, found := strings.CutPrefix(text, suffixOpen)
	if !found {
		return suffix, "", unexpectedChar(text)
	}
	suffix.Key, rest = cutIdent(rest)
	rest, found = strings.CutPrefix(rest, suffixClose)
	if !found {
		if rest == "" {
			return suffix, "", fmt.Sprintf("missing %q", suffixClose)
		}
		return suffix, "", unexpectedChar(rest)
	}
	rest, suffix.Required = strings.CutPrefix(rest, requiredMark)
	return suffix, rest, ""
}

// unexpectedChar describes the first character of text as out of place.
func unexpectedChar(text string) string {
	return fmt.Sprintf("unexpected %q", text[:1])
}

// cutIdent splits text into its leading identifier, which is a letter or
// underscore followed by letters, digits and underscores, and the rest. The
// identifier is empty if text does not start with one.
func cutIdent(text string) (ident, rest string) {
	end := 0
	for end < len(text) && isIdentChar(text[end], end == 0) {
		end++
	}
	return text[:end], text[end:]
}

// isIdentChar reports whether char may appear in an identifier, where only
// the first character may not be a digit.
func isIdentChar(char byte, first bool) bool {
	switch {
	case 'a' <= char && char <= 'z', 'A' <= char && char <= 'Z', char == '_':
		return true
	}
	return !first && '0' <= char && char <= '9'
}
