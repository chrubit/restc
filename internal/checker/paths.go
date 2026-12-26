// SPDX-License-Identifier: GPL-3.0-or-later

package checker

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/chrubit/restc/internal/ast"
	"github.com/chrubit/restc/internal/token"
)

// The punctuation of a path.
const (
	pathSeparator    = "/"
	openPlaceholder  = "{"
	closePlaceholder = "}"
)

// pathCharacterPattern matches one character allowed in the fixed text of a path.
var pathCharacterPattern = regexp.MustCompile(`^[a-z0-9._-]$`)

// pathElement is one level of a path, such as users or {id}.json.
type pathElement struct {
	text string

	// prefix and suffix surround the placeholder. A fixed element is all prefix.
	prefix string

	// name is the placeholder name, empty for a fixed element.
	name   string
	suffix string
}

// isDynamic reports whether the element has a placeholder.
func (e pathElement) isDynamic() bool { return e.name != "" }

// checkServiceBase records the path that prefixes every resource.
func (c *Checker) checkServiceBase(accepted map[string]ast.Property) {
	base, found := accepted[BASE_KEY]
	if !found {
		return
	}
	elements, valid := c.parseBase(base.Value)
	if valid {
		valid = c.checkStaticBase(base.Value, elements)
	}
	c.program.values.serviceBase = elements
	c.program.values.brokenService = !valid
}

// checkStaticBase rejects placeholders in the service base.
func (c *Checker) checkStaticBase(base ast.Value, elements []pathElement) bool {
	for _, element := range elements {
		if element.isDynamic() {
			c.report(base.Pos, ErrPathServiceDynamic, base.Text)
			return false
		}
	}
	return true
}

// checkResourceBase records the path of a resource when it is well formed.
func (c *Checker) checkResourceBase(resource *ast.Resource, accepted map[string]ast.Property) {
	base, found := accepted[BASE_KEY]
	if !found {
		return
	}
	if elements, valid := c.parseBase(base.Value); valid {
		c.program.values.resourceBases[resource] = elements
	}
}

// checkEndpointPath records the path of an endpoint below its resource when it is well formed.
func (c *Checker) checkEndpointPath(ref endpointRef, accepted map[string]ast.Property) {
	path, found := accepted[PATH_KEY]
	if !found {
		return
	}
	elements, valid := c.parseBase(path.Value)
	if valid && c.checkParamsNewToResource(ref.resource, path.Value.Pos, elements) {
		c.program.values.endpointPaths[ref.endpoint] = elements
	}
}

// checkParamsNewToResource rejects a placeholder that the resource base already has.
func (c *Checker) checkParamsNewToResource(resource *ast.Resource, pos token.Pos, elements []pathElement) bool {
	base, valid := c.fullPath(resource)
	if !valid {
		return true
	}
	names := map[string]bool{}
	for _, element := range base {
		names[element.name] = element.isDynamic()
	}
	full := pathText(append(base, elements...))
	for _, element := range elements {
		if element.isDynamic() && !c.checkParamOnce(full, pos, element.name, names) {
			valid = false
		}
	}
	return valid
}

// parseBase splits a base or an endpoint path into elements, reporting what is wrong. "/" has
// no elements.
func (c *Checker) parseBase(base ast.Value) ([]pathElement, bool) {
	path, pos := base.Text, base.Pos
	if !strings.HasPrefix(path, pathSeparator) {
		c.report(pos, ErrPathMissingSlash, path)
		return nil, false
	}
	if path == pathSeparator {
		return nil, true
	}
	if strings.HasSuffix(path, pathSeparator) {
		c.report(pos, ErrPathTrailingSlash, path)
		return nil, false
	}
	return c.parseElements(path, pos)
}

// parseElements reads every element, so one bad element does not hide the others.
func (c *Checker) parseElements(path string, pos token.Pos) ([]pathElement, bool) {
	var elements []pathElement
	valid := true
	names := map[string]bool{}
	for index, text := range strings.Split(path[1:], pathSeparator) {
		element, elementValid := c.parseElement(path, pos, index+1, text)
		if elementValid && element.isDynamic() {
			elementValid = c.checkParamOnce(path, pos, element.name, names)
		}
		valid = valid && elementValid
		elements = append(elements, element)
	}
	return elements, valid
}

// checkParamOnce rejects a placeholder name used twice in one path.
func (c *Checker) checkParamOnce(path string, pos token.Pos, name string, seen map[string]bool) bool {
	if seen[name] {
		c.report(pos, ErrPathDuplicateParam, name, path)
		return false
	}
	seen[name] = true
	return true
}

// parseElement reads one level of a path. Levels are counted from 1 within the written path.
func (c *Checker) parseElement(path string, pos token.Pos, level int, text string) (pathElement, bool) {
	if text == "" {
		c.report(pos, ErrPathEmptyElement, level, path)
		return pathElement{}, false
	}
	if strings.Trim(text, ".") == "" {
		c.report(pos, ErrPathDotSegment, text, level)
		return pathElement{}, false
	}
	if !strings.ContainsAny(text, openPlaceholder+closePlaceholder) {
		return pathElement{text: text, prefix: text}, c.checkFixedText(pos, level, text, text)
	}
	return c.parseDynamicElement(pos, level, text)
}

// parseDynamicElement reads an element with one {name} and optional fixed text around it.
func (c *Checker) parseDynamicElement(pos token.Pos, level int, text string) (pathElement, bool) {
	opened := strings.Count(text, openPlaceholder)
	if opened != strings.Count(text, closePlaceholder) {
		c.report(pos, ErrPathBadPlaceholder, text, level)
		return pathElement{}, false
	}
	if opened > 1 {
		c.report(pos, ErrPathManyPlaceholders, text, level)
		return pathElement{}, false
	}

	prefix, rest, _ := strings.Cut(text, openPlaceholder)
	name, suffix, closed := strings.Cut(rest, closePlaceholder)
	if !closed || name == "" {
		c.report(pos, ErrPathBadPlaceholder, text, level)
		return pathElement{}, false
	}

	element := pathElement{text: text, prefix: prefix, name: name, suffix: suffix}
	valid := c.checkFixedText(pos, level, text, prefix+suffix) && c.checkParamName(pos, level, text, name)
	return element, valid
}

// checkFixedText requires lower-case, URL-safe characters.
func (c *Checker) checkFixedText(pos token.Pos, level int, element, fixed string) bool {
	for _, character := range fixed {
		if unicode.IsUpper(character) {
			c.report(pos, ErrPathUppercase, element, level)
			return false
		}
		if !pathCharacterPattern.MatchString(string(character)) {
			c.report(pos, ErrPathInvalidCharacter, string(character), element, level)
			return false
		}
	}
	return true
}

// checkParamName requires snake_case, so the name can match a field.
func (c *Checker) checkParamName(pos token.Pos, level int, element, name string) bool {
	if strings.ContainsFunc(name, unicode.IsUpper) {
		c.report(pos, ErrPathUppercase, element, level)
		return false
	}
	if !snakeCasePattern.MatchString(name) {
		c.report(pos, ErrInvalidNameStyle, name, snakeCaseStyle)
		return false
	}
	return true
}
