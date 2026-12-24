// SPDX-License-Identifier: GPL-3.0-or-later

package command

import (
	"bufio"
	"fmt"
	"io"
	"strings"

	"github.com/chrubit/restc/internal/ast"
	"github.com/chrubit/restc/internal/token"
)

// The kinds that name the node types in the JSON tree. A Message takes its keyword instead.
const (
	fileNodeKind       = "file"
	serviceNodeKind    = "service"
	securityNodeKind   = "security"
	resourceNodeKind   = "resource"
	enumNodeKind       = "enum"
	errorNodeKind      = "error"
	enumMemberNodeKind = "enum_member"
	useNodeKind        = "use"
	yieldNodeKind      = "yield"
	endpointNodeKind   = "endpoint"
	fieldNodeKind      = "field"
	typeNodeKind       = "type"
	propertyNodeKind   = "property"
	valueNodeKind      = "value"
)

// listValueType is the type of a value that holds items.
const listValueType = "LIST"

// astDump is the JSON form of the ast command.
type astDump struct {
	Files []fileView `json:"files"`
}

// nodeView is what every declaration, member and field view starts with.
type nodeView struct {
	Kind string       `json:"kind"`
	Pos  positionView `json:"pos"`
	Name string       `json:"name"`
	Doc  string       `json:"doc,omitempty"`
}

// blockView is the members of a service, resource or endpoint.
type blockView struct {
	Properties []propertyView `json:"properties,omitempty"`
	Uses       []settingsView `json:"uses,omitempty"`
	Yields     []settingsView `json:"yields,omitempty"`
}

// fileView is one parsed file.
type fileView struct {
	Kind         string `json:"kind"`
	File         string `json:"file"`
	Declarations []any  `json:"declarations"`
}

// serviceView is an ast.Service.
type serviceView struct {
	nodeView
	blockView
}

// settingsView is a node that only names something and sets properties: a security scheme, an
// error, a use line or a yields line.
type settingsView struct {
	nodeView
	Properties []propertyView `json:"properties,omitempty"`
}

// resourceView is an ast.Resource.
type resourceView struct {
	nodeView
	blockView
	Endpoints []endpointView `json:"endpoints,omitempty"`
}

// messageView is an ast.Message.
type messageView struct {
	nodeView
	Fields []fieldView `json:"fields,omitempty"`
}

// enumView is an ast.Enum.
type enumView struct {
	nodeView
	Members []nodeView `json:"members,omitempty"`
}

// endpointView is an ast.Endpoint.
type endpointView struct {
	nodeView
	Method   string    `json:"method"`
	Action   bool      `json:"action,omitempty"`
	Request  *typeView `json:"request,omitempty"`
	Response *typeView `json:"response,omitempty"`
	Stream   bool      `json:"stream,omitempty"`
	blockView
}

// fieldView is an ast.Field.
type fieldView struct {
	nodeView
	Type       typeView       `json:"type"`
	Required   bool           `json:"required,omitempty"`
	Properties []propertyView `json:"properties,omitempty"`
}

// typeView is an ast.TypeRef.
type typeView struct {
	Kind string       `json:"kind"`
	Pos  positionView `json:"pos"`
	Name string       `json:"name,omitempty"`
	Map  *mapView     `json:"map,omitempty"`
	List bool         `json:"list,omitempty"`
}

// mapView is the key and value types of a map.
type mapView struct {
	Key   string   `json:"key"`
	Value typeView `json:"value"`
}

// propertyView is an ast.Property.
type propertyView struct {
	Kind  string       `json:"kind"`
	Pos   positionView `json:"pos"`
	Key   string       `json:"key"`
	Value valueView    `json:"value"`
	Doc   string       `json:"doc,omitempty"`
}

// valueView is an ast.Value. Type is the token kind of a scalar, or LIST.
type valueView struct {
	Kind  string       `json:"kind"`
	Pos   positionView `json:"pos"`
	Type  string       `json:"type"`
	Text  string       `json:"text,omitempty"`
	Items []valueView  `json:"items,omitempty"`
}

// astViewer converts tree nodes, resolving their positions.
type astViewer struct {
	fileSet *token.FileSet
}

// newASTDump converts the tree of every file.
func newASTDump(parsed *program) astDump {
	viewer := astViewer{fileSet: parsed.fileSet}
	dump := astDump{Files: []fileView{}}
	for _, file := range parsed.files {
		view := fileView{Kind: fileNodeKind, File: file.name, Declarations: []any{}}
		for _, declaration := range file.tree.Declarations {
			view.Declarations = append(view.Declarations, viewer.declaration(declaration))
		}
		dump.Files = append(dump.Files, view)
	}
	return dump
}

// printASTDump writes the tree of every file under its name.
func printASTDump(output io.Writer, parsed *program) error {
	buffered := bufio.NewWriter(output)
	for _, file := range parsed.files {
		fmt.Fprintf(buffered, "# %s\n\n", file.name)
		ast.Print(buffered, parsed.fileSet, file.tree)
		fmt.Fprintln(buffered)
	}
	return buffered.Flush()
}

// position resolves a source position.
func (viewer astViewer) position(pos token.Pos) positionView {
	return newPositionView(viewer.fileSet.Position(pos))
}

// node builds the common start of a view.
func (viewer astViewer) node(kind string, pos token.Pos, name, doc string) nodeView {
	return nodeView{Kind: kind, Pos: viewer.position(pos), Name: name, Doc: doc}
}

// declaration converts a top-level item.
func (viewer astViewer) declaration(declaration ast.Declaration) any {
	switch node := declaration.(type) {
	case *ast.Service:
		return serviceView{viewer.node(serviceNodeKind, node.Pos, node.Name, node.Doc), viewer.block(node.Block)}
	case *ast.Security:
		return viewer.settings(securityNodeKind, node.Pos, node.Name, node.Doc, node.Properties)
	case *ast.Resource:
		return viewer.resource(node)
	case *ast.Message:
		return viewer.message(node)
	case *ast.Enum:
		return viewer.enum(node)
	case *ast.Error:
		return viewer.settings(errorNodeKind, node.Pos, node.Name, node.Doc, node.Properties)
	default:
		return nil
	}
}

// settings converts a node that names something and sets properties.
func (viewer astViewer) settings(kind string, pos token.Pos, name, doc string, properties []ast.Property) settingsView {
	return settingsView{viewer.node(kind, pos, name, doc), viewer.properties(properties)}
}

// block converts the members shared by services, resources and endpoints.
func (viewer astViewer) block(block ast.Block) blockView {
	view := blockView{Properties: viewer.properties(block.Properties)}
	for _, use := range block.Uses {
		view.Uses = append(view.Uses, viewer.settings(useNodeKind, use.Pos, use.Name, use.Doc, use.Properties))
	}
	for _, yield := range block.Yields {
		view.Yields = append(view.Yields, viewer.settings(yieldNodeKind, yield.Pos, yield.Name, yield.Doc, yield.Properties))
	}
	return view
}

// resource converts a resource with its endpoints.
func (viewer astViewer) resource(resource *ast.Resource) resourceView {
	view := resourceView{
		nodeView:  viewer.node(resourceNodeKind, resource.Pos, resource.Name, resource.Doc),
		blockView: viewer.block(resource.Block),
	}
	for _, endpoint := range resource.Endpoints {
		view.Endpoints = append(view.Endpoints, viewer.endpoint(endpoint))
	}
	return view
}

// endpoint converts one operation.
func (viewer astViewer) endpoint(endpoint ast.Endpoint) endpointView {
	return endpointView{
		nodeView:  viewer.node(endpointNodeKind, endpoint.Pos, endpoint.Name, endpoint.Doc),
		Method:    endpoint.Method,
		Action:    endpoint.Action,
		Request:   viewer.optionalType(endpoint.Request),
		Response:  viewer.optionalType(endpoint.Response),
		Stream:    endpoint.Stream,
		blockView: viewer.block(endpoint.Block),
	}
}

// message converts a declaration with fields. Its kind is the keyword that introduced it.
func (viewer astViewer) message(message *ast.Message) messageView {
	kind := strings.ToLower(message.Kind.String())
	view := messageView{nodeView: viewer.node(kind, message.Pos, message.Name, message.Doc)}
	for _, field := range message.Fields {
		view.Fields = append(view.Fields, fieldView{
			nodeView:   viewer.node(fieldNodeKind, field.Pos, field.Name, field.Doc),
			Type:       viewer.typeRef(field.Type),
			Required:   field.Required,
			Properties: viewer.properties(field.Properties),
		})
	}
	return view
}

// enum converts an enum with its members.
func (viewer astViewer) enum(enum *ast.Enum) enumView {
	view := enumView{nodeView: viewer.node(enumNodeKind, enum.Pos, enum.Name, enum.Doc)}
	for _, member := range enum.Members {
		view.Members = append(view.Members, viewer.node(enumMemberNodeKind, member.Pos, member.Name, member.Doc))
	}
	return view
}

// optionalType converts a type that may not be written.
func (viewer astViewer) optionalType(typeRef *ast.TypeRef) *typeView {
	if typeRef == nil {
		return nil
	}
	view := viewer.typeRef(*typeRef)
	return &view
}

// typeRef converts a type.
func (viewer astViewer) typeRef(typeRef ast.TypeRef) typeView {
	view := typeView{Kind: typeNodeKind, Pos: viewer.position(typeRef.Pos), Name: typeRef.Name, List: typeRef.IsList}
	if typeRef.Map != nil {
		view.Map = &mapView{Key: typeRef.Map.Key, Value: viewer.typeRef(typeRef.Map.Value)}
	}
	return view
}

// properties converts a list of properties.
func (viewer astViewer) properties(properties []ast.Property) []propertyView {
	var views []propertyView
	for _, property := range properties {
		views = append(views, propertyView{
			Kind:  propertyNodeKind,
			Pos:   viewer.position(property.Pos),
			Key:   property.Key,
			Value: viewer.value(property.Value),
			Doc:   property.Doc,
		})
	}
	return views
}

// value converts the right-hand side of a property.
func (viewer astViewer) value(value ast.Value) valueView {
	view := valueView{Kind: valueNodeKind, Pos: viewer.position(value.Pos), Type: listValueType}
	if !value.IsList {
		view.Type, view.Text = value.Kind.String(), value.Text
		return view
	}
	for _, item := range value.Items {
		view.Items = append(view.Items, viewer.value(item))
	}
	return view
}
