// SPDX-License-Identifier: GPL-3.0-or-later

package checker

import (
	"slices"

	"github.com/chrubit/restc/internal/ast"
)

// checkUnusedDeclarations rejects declarations nothing refers to. It does nothing when
// there are other errors, because broken references would make used items look unused.
func (c *Checker) checkUnusedDeclarations() {
	if c.HasErrors() {
		return
	}
	used := c.referencedDeclarations()
	for _, declaration := range c.program.declarations {
		c.checkDeclarationUsed(declaration, used)
	}
	c.checkValidationsUsed()
}

// checkDeclarationUsed rejects one unused declaration.
func (c *Checker) checkDeclarationUsed(declaration ast.Declaration, used map[ast.Declaration]bool) {
	if !canBeReferenced(declaration) || used[declaration] {
		return
	}
	name, kind, pos := describeDeclaration(declaration)
	c.report(pos, ErrUnusedDeclaration, describe(unusedKindName(kind), name))
}

// canBeReferenced excludes services, resources and overrides of built-in errors, which matter
// without being referred to.
func canBeReferenced(declaration ast.Declaration) bool {
	switch node := declaration.(type) {
	case *ast.Service, *ast.Resource:
		return false
	case *ast.Error:
		_, builtin := findBuiltinError(node.Name)
		return !builtin
	default:
		return true
	}
}

// unusedKindName is the keyword shown in the diagnostic.
func unusedKindName(kind symbolKind) string {
	switch kind {
	case SECURITY_SYMBOL:
		return "security"
	case MESSAGE_SYMBOL:
		return "message"
	case UNION_SYMBOL:
		return "union"
	case MIDDLEWARE_SYMBOL:
		return "middleware"
	case ENUM_SYMBOL:
		return "enum"
	default:
		return "error"
	}
}

// referencedDeclarations returns every declaration something refers to.
func (c *Checker) referencedDeclarations() map[ast.Declaration]bool {
	used := map[ast.Declaration]bool{}
	c.markReferencedTypes(used)
	c.markReferencedBlockNames(used)
	return used
}

// markReferencedTypes marks the types of fields, requests and responses.
func (c *Checker) markReferencedTypes(used map[ast.Declaration]bool) {
	links := c.program.links
	for _, fieldType := range links.fieldTypes {
		markType(leafType(fieldType), used)
	}
	for _, request := range links.requestTypes {
		markType(leafType(request), used)
	}
	for _, response := range links.responseTypes {
		markType(leafType(response), used)
	}
}

// markType marks the declaration behind a type, if it has one.
func markType(resolved *resolvedType, used map[ast.Declaration]bool) {
	if resolved.declaration != nil {
		used[resolved.declaration] = true
	}
	if resolved.enum != nil {
		used[resolved.enum] = true
	}
}

// markReferencedBlockNames marks schemes, middleware and errors named in blocks.
func (c *Checker) markReferencedBlockNames(used map[ast.Declaration]bool) {
	for _, security := range c.program.links.schemes {
		used[security] = true
	}
	for _, middleware := range c.program.links.uses {
		used[middleware] = true
	}
	for _, yielded := range c.program.links.yields {
		if yielded.declaration != nil {
			used[yielded.declaration] = true
		}
	}
}

// checkValidationsUsed rejects a validations block when no field uses any of the custom validations.
func (c *Checker) checkValidationsUsed() {
	usedKeys := c.usedValidationNames()
	for _, block := range c.program.validations {
		isUsed := slices.ContainsFunc(block.Fields, func(field ast.Field) bool { return usedKeys[field.Name] })
		if !isUsed {
			c.report(block.Pos, ErrUnusedDeclaration, validationsBlockDescription)
		}
	}
}

// usedValidationNames returns the name of every validation some field uses.
func (c *Checker) usedValidationNames() map[string]bool {
	used := map[string]bool{}
	for _, rules := range c.program.values.validations {
		for _, rule := range rules {
			used[rule.Name] = true
		}
	}
	return used
}
