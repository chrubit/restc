// SPDX-License-Identifier: GPL-3.0-or-later

package checker

import (
	"fmt"
	"slices"
	"strings"

	"github.com/chrubit/restc/internal/ast"
)

// streamFlagKeys are the settings of a member that describe the event it is in a stream.
var streamFlagKeys = []string{TERMINAL_KEY, IS_ERROR_KEY}

// The places a field can travel in, written as via. Body is the default.
const (
	PATH_VIA      = "path"
	QUERY_VIA     = "query"
	HEADER_VIA    = "header"
	BODY_VIA      = "body"
	COOKIE_VIA    = "cookie"
	FORM_VIA      = "form"
	MULTIPART_VIA = "multipart"
)

// viaValues lists every accepted via.
var viaValues = []string{PATH_VIA, QUERY_VIA, HEADER_VIA, BODY_VIA, COOKIE_VIA, FORM_VIA, MULTIPART_VIA}

// keysForbiddenInUnion are meaningless on a union member, which is always in the body.
var keysForbiddenInUnion = slices.Concat(
	[]string{VIA_KEY, NAME_KEY, SEPARATOR_KEY, DEFAULT_KEY}, cookieKeys)

// checkMessageFields checks the settings of every message field and union member.
func (c *Checker) checkMessageFields() {
	for _, message := range c.program.messages {
		isResponse := c.program.links.responseMessages[message]
		for index := range message.Fields {
			c.checkMessageField(&message.Fields[index], isResponse)
		}
	}
	for _, union := range c.program.unions {
		streamed := c.program.links.streamedUnions[union]
		for index := range union.Fields {
			c.checkUnionMember(&union.Fields[index], streamed)
		}
	}
}

// checkMessageField runs the field rules. Their order matters: via and validations are read
// by the rules after them.
func (c *Checker) checkMessageField(field *ast.Field, inResponse bool) {
	c.resolveVia(field)
	c.checkTypeForVia(field)
	c.checkPathRequired(field)
	c.checkSeparator(field)
	c.checkWireName(field)
	c.checkCookieAttributes(field, inResponse)
	c.rejectStreamFlags(field, describe("field", field.Name))
	c.checkFieldValidations(field)
	c.checkDefault(field)
	c.checkExample(field)
}

// checkUnionMember applies the smaller set of rules for union members.
func (c *Checker) checkUnionMember(member *ast.Field, isStreamed bool) {
	c.program.values.via[member] = BODY_VIA
	c.checkMemberIsMessage(member)
	c.checkMemberNotRequired(member)
	c.checkKeysForbiddenInUnion(member)
	c.checkStreamFlags(member, isStreamed)
	c.checkFieldValidations(member)
	c.checkExample(member)
}

// checkStreamFlags allows the stream flags only on members of a streamed union.
func (c *Checker) checkStreamFlags(member *ast.Field, streamed bool) {
	if !streamed {
		c.rejectStreamFlags(member, fmt.Sprintf(unstreamedMemberDescription, member.Name))
		return
	}
	flags := propertiesNamed(member, streamFlagKeys)
	c.checkTable(member.Pos, describe("union member", member.Name), flags, streamMemberTable)
}

// rejectStreamFlags reports stream flags where they mean nothing.
func (c *Checker) rejectStreamFlags(field *ast.Field, block string) {
	c.checkTable(field.Pos, block, propertiesNamed(field, streamFlagKeys), nil)
}

// checkMemberIsMessage also drops a rejected type, so no later rule builds on it.
func (c *Checker) checkMemberIsMessage(member *ast.Field) {
	resolved := c.program.links.fieldTypes[member]
	if resolved == nil || resolved.kind == MESSAGE_KIND {
		return
	}
	c.report(member.Type.Pos, ErrUnionMemberType, member.Name, typeKindDescriptions[resolved.kind])
	delete(c.program.links.fieldTypes, member)
}

// checkMemberNotRequired rejects "!", since only one member is present at a time.
func (c *Checker) checkMemberNotRequired(member *ast.Field) {
	if member.Required {
		c.report(member.Pos, ErrUnionMemberRequired, member.Name)
	}
}

// checkKeysForbiddenInUnion rejects settings about location and defaults.
func (c *Checker) checkKeysForbiddenInUnion(member *ast.Field) {
	for _, property := range firstProperties(member.Properties) {
		if slices.Contains(keysForbiddenInUnion, property.Key) {
			c.report(property.Pos, ErrUnknownProperty, property.Key, describe("union member", member.Name))
		}
	}
}

// resolveVia records where the field travels. It records nothing when via is broken.
func (c *Checker) resolveVia(field *ast.Field) {
	via := findProperty(field.Properties, VIA_KEY)
	if via == nil {
		c.program.values.via[field] = BODY_VIA
		return
	}
	if !c.checkValueKind(*via, IDENT_VALUE) {
		return
	}
	if !slices.Contains(viaValues, via.Value.Text) {
		c.report(via.Value.Pos, ErrInvalidVia, via.Value.Text, strings.Join(viaValues, ", "))
		return
	}
	c.program.values.via[field] = via.Value.Text
}

// checkTypeForVia rejects types that the location cannot carry.
func (c *Checker) checkTypeForVia(field *ast.Field) {
	via := c.program.values.via[field]
	fieldType := c.program.links.fieldTypes[field]
	if via == "" || fieldType == nil || isTypeAllowedForVia(fieldType, via) {
		return
	}
	c.report(field.Type.Pos, ErrTypeNotAllowedForVia, field.Name, field.Type.String(), via)
}

// isTypeAllowedForVia says what each location can carry: anything in the body, lists also in
// the query, raw bytes also in multipart, and single plain values elsewhere.
func isTypeAllowedForVia(fieldType *resolvedType, via string) bool {
	switch via {
	case BODY_VIA:
		return true
	case QUERY_VIA:
		if fieldType.kind == LIST_KIND {
			return isPlainValue(fieldType.elem)
		}
		return isPlainValue(fieldType)
	case MULTIPART_VIA:
		return isPlainValue(fieldType) || isBytes(fieldType)
	default:
		return isPlainValue(fieldType)
	}
}

// isPlainValue reports an enum or a scalar that can be written as text, which bytes cannot.
func isPlainValue(fieldType *resolvedType) bool {
	return fieldType.kind == ENUM_KIND || (fieldType.kind == SCALAR_KIND && !isBytes(fieldType))
}

// isBytes reports a single bytes value.
func isBytes(fieldType *resolvedType) bool {
	return fieldType.kind == SCALAR_KIND && fieldType.name == BYTES_TYPE
}

// checkPathRequired requires "!" on path fields, as a path cannot leave a part out.
func (c *Checker) checkPathRequired(field *ast.Field) {
	if c.program.values.via[field] == PATH_VIA && !field.Required {
		c.report(field.Pos, ErrPathFieldNotRequired, field.Name)
	}
}

// checkSeparator requires a separator on query lists and rejects it elsewhere.
func (c *Checker) checkSeparator(field *ast.Field) {
	via := c.program.values.via[field]
	fieldType := c.program.links.fieldTypes[field]
	if via == "" || fieldType == nil {
		return
	}

	separator := findProperty(field.Properties, SEPARATOR_KEY)
	if via == QUERY_VIA && fieldType.kind == LIST_KIND {
		c.checkQueryListSeparator(field, separator)
		return
	}
	if separator != nil {
		c.report(separator.Pos, ErrUnexpectedSeparator, field.Name)
	}
}

// checkQueryListSeparator checks the separator of a query list.
func (c *Checker) checkQueryListSeparator(field *ast.Field, separator *ast.Property) {
	if separator == nil {
		c.report(field.Pos, ErrMissingSeparator, field.Name)
		return
	}
	c.checkValueKind(*separator, TEXT_VALUE)
}

// checkWireName allows name only where the wire name can differ: headers and cookies.
func (c *Checker) checkWireName(field *ast.Field) {
	name := findProperty(field.Properties, NAME_KEY)
	via := c.program.values.via[field]
	if name == nil {
		c.checkDefaultHeaderName(field)
		return
	}
	if via == "" {
		return
	}
	if via != HEADER_VIA && via != COOKIE_VIA {
		c.report(name.Pos, ErrNameNotAllowed, field.Name, via)
		return
	}
	c.checkValueKind(*name, TEXT_VALUE)
}

// checkDefaultHeaderName warns when a field name that becomes a header name has an
// underscore, since many proxies and servers drop such headers.
func (c *Checker) checkDefaultHeaderName(field *ast.Field) {
	if c.program.values.via[field] == HEADER_VIA && strings.Contains(field.Name, "_") {
		c.report(field.Pos, WarnUnderscoreHeaderName, field.Name, suggestedHeaderName(field.Name))
	}
}

// suggestedHeaderName writes a field name as headers are usually written: retry_after gives
// Retry-After.
func suggestedHeaderName(fieldName string) string {
	words := splitWords(fieldName)
	for index, word := range words {
		words[index] = strings.ToUpper(word[:1]) + word[1:]
	}
	return strings.Join(words, "-")
}
