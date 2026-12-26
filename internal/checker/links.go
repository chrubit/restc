// SPDX-License-Identifier: GPL-3.0-or-later

package checker

import (
	"github.com/chrubit/restc/internal/ast"
	"github.com/chrubit/restc/internal/token"
)

// typeKind is the shape of a type. The values are written to the model as they are.
type typeKind string

// One kind for each shape a type can have.
const (
	SCALAR_KIND  typeKind = "scalar"
	ENUM_KIND    typeKind = "enum"
	MESSAGE_KIND typeKind = "message"
	UNION_KIND   typeKind = "union"
	LIST_KIND    typeKind = "list"
	MAP_KIND     typeKind = "map"
)

// resolvedType is a type whose every name was found.
type resolvedType struct {
	kind typeKind

	// name is the scalar or declaration name.
	name string

	// key is the scalar type of map keys.
	key string

	// elem is the list item or map value.
	elem *resolvedType

	// enum is set for enums only.
	enum *ast.Enum

	// declaration is set for messages and unions only.
	declaration *ast.Message
}

// endpointRef is an endpoint together with the resource that declares it.
type endpointRef struct {
	resource *ast.Resource
	endpoint *ast.Endpoint
}

// String returns the Resource.Endpoint form used in messages.
func (r endpointRef) String() string {
	return r.resource.Name + "." + r.endpoint.Name
}

// links holds what each reference points to. A missing entry means the reference is broken
// and already reported, so later rules skip it.
type links struct {
	fieldTypes    map[*ast.Field]*resolvedType
	requestTypes  map[*ast.Endpoint]*resolvedType
	responseTypes map[*ast.Endpoint]*resolvedType

	// responseMessages are the messages that are a whole response.
	responseMessages map[*ast.Message]bool

	// streamedUnions are the unions that are a stream response.
	streamedUnions map[*ast.Message]bool

	// schemes is keyed by the position of the name in a schema list.
	schemes map[token.Pos]*ast.Security

	// uses is keyed by the position of the use line.
	uses map[token.Pos]*ast.Message

	// yields is keyed by the position of the yields line.
	yields       map[token.Pos]*symbol
	replacements map[*ast.Endpoint]endpointRef
}

// newLinks returns links with every map ready to be filled.
func newLinks() links {
	return links{
		fieldTypes:    map[*ast.Field]*resolvedType{},
		requestTypes:  map[*ast.Endpoint]*resolvedType{},
		responseTypes: map[*ast.Endpoint]*resolvedType{},
		schemes:       map[token.Pos]*ast.Security{},
		uses:          map[token.Pos]*ast.Message{},
		yields:        map[token.Pos]*symbol{},
		replacements:  map[*ast.Endpoint]endpointRef{},

		responseMessages: map[*ast.Message]bool{},
		streamedUnions:   map[*ast.Message]bool{},
	}
}
