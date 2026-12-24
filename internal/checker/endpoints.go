// SPDX-License-Identifier: GPL-3.0-or-later

package checker

import (
	"context"
	"slices"

	"github.com/chrubit/restc/internal/ast"
	"github.com/chrubit/restc/internal/token"
)

// The methods whose requests carry no body.
const (
	getMethod    = "get"
	deleteMethod = "delete"
)

// CheckEndpoints checks methods against bodies, and paths against each other and against
// request fields. It needs the results of CheckReferences and CheckProperties.
func (c *Checker) CheckEndpoints(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	c.checkBodylessMethods()
	routed := c.buildRouteTree()
	c.checkPathParamBinding()
	c.checkPathParamTypes(routed)
	return nil
}

// checkBodylessMethods checks every get and delete.
func (c *Checker) checkBodylessMethods() {
	for _, ref := range c.program.endpoints() {
		c.checkBodylessMethod(ref.endpoint)
	}
}

// checkBodylessMethod rejects a request body on get and delete.
func (c *Checker) checkBodylessMethod(endpoint *ast.Endpoint) {
	if endpoint.Method != getMethod && endpoint.Method != deleteMethod {
		return
	}
	request := c.program.links.requestTypes[endpoint]
	if request == nil {
		return
	}
	if body, found := c.firstBodyPart(endpoint, request); found {
		c.report(endpoint.Pos, ErrBodyOnBodylessMethod, endpoint.Method, endpoint.Name, body)
	}
}

// firstBodyPart names a body field, or the whole type when everything in it is body.
func (c *Checker) firstBodyPart(endpoint *ast.Endpoint, request *resolvedType) (string, bool) {
	if request.kind != MESSAGE_KIND {
		return endpoint.Request.String(), true
	}
	for index := range request.declaration.Fields {
		field := &request.declaration.Fields[index]
		if slices.Contains(bodyVias, c.program.values.via[field]) {
			return field.Name, true
		}
	}
	return "", false
}

// checkPathParamBinding matches placeholders with path fields on every endpoint.
func (c *Checker) checkPathParamBinding() {
	for _, ref := range c.program.endpoints() {
		if path, valid := c.fullPath(ref.resource); valid {
			c.checkEndpointParams(ref.endpoint, path)
		}
	}
}

// checkEndpointParams checks both directions: each placeholder has a field, and each path
// field a placeholder.
func (c *Checker) checkEndpointParams(endpoint *ast.Endpoint, path []pathElement) {
	request := c.program.links.requestTypes[endpoint]
	unresolved := endpoint.Request != nil && request == nil
	if unresolved {
		return
	}
	if request == nil || request.kind != MESSAGE_KIND {
		c.checkNoParamsWithoutMessage(endpoint, request, path)
		return
	}
	c.checkEveryParamHasField(endpoint, request.declaration, path)
	c.checkEveryPathFieldHasParam(request.declaration, path)
}

// checkNoParamsWithoutMessage rejects placeholders when there are no fields to hold them.
func (c *Checker) checkNoParamsWithoutMessage(endpoint *ast.Endpoint, request *resolvedType, path []pathElement) {
	if slices.ContainsFunc(path, pathElement.isDynamic) {
		c.report(endpoint.Pos, ErrPathParamsNeedMessage, pathText(path), describeRequest(request))
	}
}

// describeRequest names a request that is not a message.
func describeRequest(request *resolvedType) string {
	switch {
	case request == nil:
		return emptyRequestDescription
	case request.kind == UNION_KIND:
		return unionRequestDescription
	default:
		return listRequestDescription
	}
}

// checkEveryParamHasField reports placeholders that no path field fills.
func (c *Checker) checkEveryParamHasField(endpoint *ast.Endpoint, message *ast.Message, path []pathElement) {
	for _, element := range path {
		if element.isDynamic() && !c.mayBindParam(message, element.name) {
			c.report(endpoint.Pos, ErrPathParamWithoutField, element.name, pathText(path), message.Name)
		}
	}
}

// mayBindParam also accepts a field with a broken via, which is already reported.
func (c *Checker) mayBindParam(message *ast.Message, name string) bool {
	field := findField(message, name)
	if field == nil {
		return false
	}
	via := c.program.values.via[field]
	return via == PATH_VIA || via == ""
}

// checkEveryPathFieldHasParam reports path fields that the path has no place for.
func (c *Checker) checkEveryPathFieldHasParam(message *ast.Message, path []pathElement) {
	for index := range message.Fields {
		field := &message.Fields[index]
		if c.program.values.via[field] == PATH_VIA && !hasParam(path, field.Name) {
			c.report(field.Pos, ErrPathFieldWithoutParam, field.Name, pathText(path))
		}
	}
}

// hasParam reports whether the path has a placeholder with the name.
func hasParam(path []pathElement, name string) bool {
	return slices.ContainsFunc(path, func(element pathElement) bool { return element.name == name })
}

// paramType is the type a placeholder was first given, and where.
type paramType struct {
	name string
	pos  token.Pos
}

// checkPathParamTypes requires one type for a placeholder shared by several endpoints, since a
// router reads it once. The first endpoint in source order sets it.
func (c *Checker) checkPathParamTypes(routed []routedResource) {
	fixed := map[*dynamicChild]paramType{}
	for _, route := range routed {
		for index := range route.resource.Endpoints {
			c.checkEndpointParamTypes(&route.resource.Endpoints[index], route.params, fixed)
		}
	}
}

// checkEndpointParamTypes compares the path fields of one endpoint with the types set so far.
func (c *Checker) checkEndpointParamTypes(
	endpoint *ast.Endpoint, params []*dynamicChild, fixed map[*dynamicChild]paramType,
) {
	request := c.program.links.requestTypes[endpoint]
	if request == nil || request.kind != MESSAGE_KIND {
		return
	}
	for _, param := range params {
		c.checkParamType(request.declaration, param, fixed)
	}
}

// checkParamType skips fields that are missing or unusable, which are reported elsewhere.
func (c *Checker) checkParamType(message *ast.Message, param *dynamicChild, fixed map[*dynamicChild]paramType) {
	field := findField(message, param.element.name)
	if field == nil || c.program.values.via[field] != PATH_VIA {
		return
	}
	fieldType := c.program.links.fieldTypes[field]
	if fieldType == nil || !isPlainValue(fieldType) {
		return
	}

	first, seen := fixed[param]
	if !seen {
		fixed[param] = paramType{typeText(fieldType), field.Type.Pos}
		return
	}
	if first.name != typeText(fieldType) {
		c.report(field.Type.Pos, ErrPathParamTypeMismatch,
			param.element.name, typeText(fieldType), first.name, c.positionOf(first.pos))
	}
}
