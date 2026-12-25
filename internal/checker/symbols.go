// SPDX-License-Identifier: GPL-3.0-or-later

package checker

import (
	"slices"
	"strings"
	"unicode"

	"github.com/chrubit/restc/internal/ast"
	"github.com/chrubit/restc/internal/token"
)

// symbolKind says what a name was declared as.
type symbolKind int

// One kind for built-in scalars, and one for each keyword that declares a name.
const (
	SCALAR_SYMBOL symbolKind = iota
	SERVICE_SYMBOL
	SECURITY_SYMBOL
	RESOURCE_SYMBOL
	MESSAGE_SYMBOL
	UNION_SYMBOL
	MIDDLEWARE_SYMBOL
	VALIDATION_SYMBOL
	ENUM_SYMBOL
	ERROR_SYMBOL
)

// String describes the kind for a message.
func (kind symbolKind) String() string {
	return symbolKindDescriptions[kind]
}

// messageSymbolKinds maps each field list keyword to its kind.
var messageSymbolKinds = map[ast.MessageKind]symbolKind{
	ast.MESSAGE:    MESSAGE_SYMBOL,
	ast.UNION:      UNION_SYMBOL,
	ast.MIDDLEWARE: MIDDLEWARE_SYMBOL,
	ast.VALIDATION: VALIDATION_SYMBOL,
}

// symbol is what a name stands for.
type symbol struct {
	name string
	kind symbolKind
	pos  token.Pos

	// declaration is nil for a built-in that is not overridden.
	declaration ast.Declaration

	// builtin stays true when a built-in error is overridden.
	builtin bool
}

// isUntouchedBuiltin reports a built-in that the program does not override.
func (s *symbol) isUntouchedBuiltin() bool {
	return s.builtin && s.declaration == nil
}

// symbolTable is the single namespace shared by all files. The first declaration of a name
// wins, so later duplicates do not change what references mean.
type symbolTable struct {
	// byName answers references, which must match exactly.
	byName map[string]*symbol

	// byWords finds names that differ only in capitals or underscores, which generated code
	// could not tell apart.
	byWords map[string]*symbol
}

// newSymbolTable indexes the built-ins first, then the declarations.
func newSymbolTable(declarations []ast.Declaration) *symbolTable {
	table := &symbolTable{byName: map[string]*symbol{}, byWords: map[string]*symbol{}}
	table.addBuiltins()
	for _, declaration := range declarations {
		table.addDeclaration(declaration)
	}
	return table
}

// addBuiltins registers the scalars and the predefined errors.
func (t *symbolTable) addBuiltins() {
	for _, name := range scalarNames {
		t.add(&symbol{name: name, kind: SCALAR_SYMBOL, builtin: true})
	}
	for _, builtin := range builtinErrors {
		t.add(&symbol{name: builtin.name, kind: ERROR_SYMBOL, builtin: true})
	}
}

// addDeclaration registers a declaration. An error named like a built-in one overrides it.
func (t *symbolTable) addDeclaration(declaration ast.Declaration) {
	name, kind, pos := describeDeclaration(declaration)
	existing := t.byName[name]
	if existing != nil && overridesBuiltin(declaration, existing) {
		existing.declaration, existing.pos = declaration, pos
		return
	}
	t.add(&symbol{name: name, kind: kind, pos: pos, declaration: declaration})
}

// add indexes a symbol under each key that is still free.
func (t *symbolTable) add(added *symbol) {
	if _, taken := t.byName[added.name]; !taken {
		t.byName[added.name] = added
	}
	if _, taken := t.byWords[collisionKey(added.name)]; !taken {
		t.byWords[collisionKey(added.name)] = added
	}
}

// find returns the symbol with exactly this name, or nil.
func (t *symbolTable) find(name string) *symbol {
	return t.byName[name]
}

// findColliding returns the first symbol whose name has the same words, or nil.
func (t *symbolTable) findColliding(name string) *symbol {
	return t.byWords[collisionKey(name)]
}

// overridesBuiltin allows one override for each built-in error.
func overridesBuiltin(declaration ast.Declaration, existing *symbol) bool {
	_, isError := declaration.(*ast.Error)
	return isError && existing.kind == ERROR_SYMBOL && existing.isUntouchedBuiltin()
}

// describeDeclaration returns the name, kind and position of any declaration.
func describeDeclaration(declaration ast.Declaration) (string, symbolKind, token.Pos) {
	switch node := declaration.(type) {
	case *ast.Service:
		return node.Name, SERVICE_SYMBOL, node.Pos
	case *ast.Security:
		return node.Name, SECURITY_SYMBOL, node.Pos
	case *ast.Resource:
		return node.Name, RESOURCE_SYMBOL, node.Pos
	case *ast.Message:
		return node.Name, messageSymbolKinds[node.Kind], node.Pos
	case *ast.Enum:
		return node.Name, ENUM_SYMBOL, node.Pos
	case *ast.Error:
		return node.Name, ERROR_SYMBOL, node.Pos
	default:
		panic("unknown declaration type")
	}
}

// collisionKey is equal for two names that split into the same words.
func collisionKey(name string) string {
	return strings.Join(splitWords(name), "_")
}

// kebabCase joins the words of a name with hyphens: UserAdmin gives user-admin.
func kebabCase(name string) string {
	return strings.Join(splitWords(name), "-")
}

// splitWords splits a name at underscores and capitals into lower-case words.
func splitWords(name string) []string {
	var words []string
	for _, part := range strings.Split(name, "_") {
		words = append(words, splitCamelCase(part)...)
	}
	return slices.DeleteFunc(words, func(word string) bool { return word == "" })
}

// splitCamelCase splits text at the capitals that start a word.
func splitCamelCase(text string) []string {
	runes := []rune(text)
	var words []string
	start := 0
	for index := 1; index < len(runes); index++ {
		if startsWord(runes, index) {
			words = append(words, strings.ToLower(string(runes[start:index])))
			start = index
		}
	}
	return append(words, strings.ToLower(string(runes[start:])))
}

// startsWord treats a run of capitals as one word, so "HTTPServer" is http and server.
func startsWord(runes []rune, index int) bool {
	if !unicode.IsUpper(runes[index]) {
		return false
	}
	if !unicode.IsUpper(runes[index-1]) {
		return true
	}
	return index+1 < len(runes) && unicode.IsLower(runes[index+1])
}
