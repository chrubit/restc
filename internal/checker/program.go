// SPDX-License-Identifier: GPL-3.0-or-later

package checker

import (
	"slices"

	"github.com/chrubit/restc/internal/ast"
)

// program is every declaration of every file, grouped by kind, in source order.
type program struct {
	// declarations are the named ones, so the validations block is not among them.
	declarations []ast.Declaration

	services   []*ast.Service
	securities []*ast.Security
	resources  []*ast.Resource

	// messages, unions, middlewares and validations share one node and differ by keyword.
	messages    []*ast.Message
	unions      []*ast.Message
	middlewares []*ast.Message
	validations []*ast.Message
	enums       []*ast.Enum
	errors      []*ast.Error

	// links and values are filled by the checks as they go.
	links  links
	values values
}

// newProgram groups the declarations without judging them.
func newProgram(files []*ast.File) *program {
	built := &program{links: newLinks(), values: newValues()}
	for _, file := range files {
		for _, declaration := range file.Declarations {
			built.add(declaration)
		}
	}
	return built
}

// add files a declaration under its kind.
func (p *program) add(declaration ast.Declaration) {
	if !isValidationsBlock(declaration) {
		p.declarations = append(p.declarations, declaration)
	}

	switch node := declaration.(type) {
	case *ast.Service:
		p.services = append(p.services, node)
	case *ast.Security:
		p.securities = append(p.securities, node)
	case *ast.Resource:
		p.resources = append(p.resources, node)
	case *ast.Message:
		p.addMessage(node)
	case *ast.Enum:
		p.enums = append(p.enums, node)
	case *ast.Error:
		p.errors = append(p.errors, node)
	}
}

// isValidationsBlock reports the block of custom validations.
func isValidationsBlock(declaration ast.Declaration) bool {
	message, isMessage := declaration.(*ast.Message)
	return isMessage && message.Kind == ast.VALIDATION
}

// addMessage files a field list under the keyword that introduced it.
func (p *program) addMessage(message *ast.Message) {
	switch message.Kind {
	case ast.MESSAGE:
		p.messages = append(p.messages, message)
	case ast.UNION:
		p.unions = append(p.unions, message)
	case ast.MIDDLEWARE:
		p.middlewares = append(p.middlewares, message)
	case ast.VALIDATION:
		p.validations = append(p.validations, message)
	}
}

// service returns the first service, or nil when none is declared.
func (p *program) service() *ast.Service {
	if len(p.services) == 0 {
		return nil
	}
	return p.services[0]
}

// findProperty returns the first property with the key, or nil.
func findProperty(properties []ast.Property, key string) *ast.Property {
	for index := range properties {
		if properties[index].Key == key {
			return &properties[index]
		}
	}
	return nil
}

// propertyLists returns every braced list of properties, for rules that hold everywhere.
func (p *program) propertyLists() [][]ast.Property {
	var lists [][]ast.Property
	for _, block := range p.blocks() {
		lists = appendBlockLists(lists, block)
	}
	for _, security := range p.securities {
		lists = append(lists, security.Properties)
	}
	for _, declared := range p.errors {
		lists = append(lists, declared.Properties)
	}
	for _, message := range p.fieldDeclarations() {
		for _, field := range message.Fields {
			lists = append(lists, field.Properties)
		}
	}
	return lists
}

// appendBlockLists adds the lists of a block and of its use lines.
func appendBlockLists(lists [][]ast.Property, block *ast.Block) [][]ast.Property {
	lists = append(lists, block.Properties)
	for _, use := range block.Uses {
		lists = append(lists, use.Properties)
	}
	return lists
}

// fieldDeclarations returns everything whose body is a list of fields.
func (p *program) fieldDeclarations() []*ast.Message {
	return slices.Concat(p.messages, p.unions, p.middlewares, p.validations)
}

// endpoints returns every endpoint with its resource, in source order.
func (p *program) endpoints() []endpointRef {
	var endpoints []endpointRef
	for _, resource := range p.resources {
		for index := range resource.Endpoints {
			endpoints = append(endpoints, endpointRef{resource, &resource.Endpoints[index]})
		}
	}
	return endpoints
}

// blocks returns the block of every service, resource and endpoint.
func (p *program) blocks() []*ast.Block {
	var blocks []*ast.Block
	for _, service := range p.services {
		blocks = append(blocks, &service.Block)
	}
	for _, resource := range p.resources {
		blocks = append(blocks, &resource.Block)
	}
	for _, ref := range p.endpoints() {
		blocks = append(blocks, &ref.endpoint.Block)
	}
	return blocks
}
