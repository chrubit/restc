// SPDX-License-Identifier: GPL-3.0-or-later

package ast

import (
	"fmt"
	"strings"

	"github.com/chrubit/restc/internal/token"
)

// String renders a type as it is written in the source: Book, Book[] or
// map<string, Book>.
func (typeRef TypeRef) String() string {
	text := typeRef.Name
	if typeRef.Map != nil {
		text = fmt.Sprintf("map<%s, %s>", typeRef.Map.Key, typeRef.Map.Value)
	}
	if typeRef.IsList {
		text += "[]"
	}
	return text
}

// String renders a value as written: strings keep their quotes and raw
// escapes, lists show their items.
func (value Value) String() string {
	switch {
	case value.IsList:
		items := make([]string, len(value.Items))
		for index, item := range value.Items {
			items[index] = item.String()
		}
		return "[" + strings.Join(items, ", ") + "]"
	case value.Kind == token.STRING:
		return `"` + value.Text + `"`
	default:
		return value.Text
	}
}

func (property Property) String() string {
	return property.Key + ": " + property.Value.String()
}
