// SPDX-License-Identifier: GPL-3.0-or-later

package ast

import (
	"fmt"
	"io"
	"reflect"
	"strconv"
	"strings"

	"github.com/chrubit/restc/internal/token"
)

const indentation = "  "

var (
	positionType = reflect.TypeOf(token.Pos(0))
	stringerType = reflect.TypeOf((*fmt.Stringer)(nil)).Elem()
)

// Print writes an indented, human-readable dump of node and everything below it.
//
// Positions print as line:column. Zero values are left out to keep the tree
// short, except for named kinds such as MESSAGE, whose zero value is a real
// choice. Types with a String method print on a single line, except map
// types, which expand so their key and value are visible. Embedded structs
// print as if their fields were declared directly. A doc comment on a
// one-line value, such as a property, prints on its own line below it.
func Print(output io.Writer, fileSet *token.FileSet, node any) {
	printer := &printer{output: output, fileSet: fileSet}
	printer.printEntry("", reflect.ValueOf(node), 0)
}

type printer struct {
	output  io.Writer
	fileSet *token.FileSet
}

// printEntry prints one value, led by prefix ("Name:" for a field, "[0]" for
// a slice element). Inline values share the prefix's line. Structs and
// slices get a heading line, then their contents indented below it.
func (p *printer) printEntry(prefix string, value reflect.Value, depth int) {
	value = dereference(value)
	if !value.IsValid() {
		return
	}

	if text, isInline := p.inlineText(value); isInline {
		p.writeLine(depth, joinWords(prefix, text))
		p.printInlineDoc(value, depth+1)
		return
	}

	switch value.Kind() {
	case reflect.Slice:
		p.writeLine(depth, prefix)
		for index := range value.Len() {
			p.printEntry(fmt.Sprintf("[%d]", index), value.Index(index), depth+1)
		}
	case reflect.Struct:
		p.writeLine(depth, joinWords(prefix, value.Type().Name()))
		p.printFields(value, depth+1)
	}
}

func (p *printer) printFields(structValue reflect.Value, depth int) {
	structType := structValue.Type()
	for index := range structValue.NumField() {
		field := structValue.Field(index)
		if isOmitted(field) {
			continue
		}

		fieldType := structType.Field(index)
		if fieldType.Anonymous {
			p.printFields(field, depth)
			continue
		}
		p.printEntry(fieldType.Name+":", field, depth)
	}
}

// printInlineDoc prints the doc comment of a value that was squeezed into one
// line, such as a property, which would otherwise lose it. Structs that print
// as a block show their Doc through their embedded Documented instead.
func (p *printer) printInlineDoc(value reflect.Value, depth int) {
	if value.Kind() != reflect.Struct {
		return
	}

	documented := value.FieldByName("Documented")
	if !documented.IsValid() || documented.IsZero() {
		return
	}
	p.printEntry("Doc:", documented.FieldByName("Doc"), depth)
}

// isOmitted reports whether a field is a zero value that would only add noise.
// Named kinds (types with a String method) are always shown.
func isOmitted(field reflect.Value) bool {
	return field.IsZero() && !field.Type().Implements(stringerType)
}

// inlineText returns the one-line form of simple values, or false for
// structs and slices that need their own block.
func (p *printer) inlineText(value reflect.Value) (string, bool) {
	if isMapType(value) {
		return "", false
	}

	switch {
	case value.Type() == positionType:
		return p.formatPosition(token.Pos(value.Int())), true
	case value.Type().Implements(stringerType):
		return value.Interface().(fmt.Stringer).String(), true
	}

	switch value.Kind() {
	case reflect.String:
		return strconv.Quote(value.String()), true
	case reflect.Bool:
		return strconv.FormatBool(value.Bool()), true
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(value.Int(), 10), true
	}
	return "", false
}

// isMapType reports whether value is a type reference to a map. Those print
// as a block, so the key and the value type are labeled instead of squeezed
// into a single line.
func isMapType(value reflect.Value) bool {
	typeRef, isTypeRef := value.Interface().(TypeRef)
	return isTypeRef && typeRef.Map != nil
}

func (p *printer) formatPosition(pos token.Pos) string {
	position := p.fileSet.Position(pos)
	if !position.IsValid() {
		return "-"
	}
	return fmt.Sprintf("%d:%d", position.Line, position.Column)
}

func (p *printer) writeLine(depth int, text string) {
	fmt.Fprintf(p.output, "%s%s\n", strings.Repeat(indentation, depth), text)
}

// dereference unwraps pointers and interfaces. It returns an invalid Value for nil.
func dereference(value reflect.Value) reflect.Value {
	for value.Kind() == reflect.Pointer || value.Kind() == reflect.Interface {
		if value.IsNil() {
			return reflect.Value{}
		}
		value = value.Elem()
	}
	return value
}

func joinWords(prefix, text string) string {
	if prefix == "" {
		return text
	}
	return prefix + " " + text
}
