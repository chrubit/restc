// SPDX-License-Identifier: GPL-3.0-or-later

package checker

import (
	"fmt"
	"slices"

	"github.com/chrubit/restc/internal/ast"
)

// responseVias are the locations a response message can use.
var responseVias = []string{BODY_VIA, HEADER_VIA, COOKIE_VIA}

// bodyVias are the three forms a request body can take.
var bodyVias = []string{BODY_VIA, FORM_VIA, MULTIPART_VIA}

// viaWalk remembers what was judged, because messages are shared and may refer to themselves.
type viaWalk struct {
	// visited stops a declaration from being walked twice.
	visited map[*ast.Message]bool

	// reported keeps a field to one complaint.
	reported map[*ast.Field]bool
}

// checkViaPerUsage checks via against where each message is used. A message is fine as a
// request and may be wrong nested inside another.
func (c *Checker) checkViaPerUsage() {
	walk := viaWalk{visited: map[*ast.Message]bool{}, reported: map[*ast.Field]bool{}}
	for _, ref := range c.program.endpoints() {
		c.checkRequestVia(ref.endpoint, walk)
		c.checkResponseVia(ref.endpoint, walk)
	}
}

// checkRequestVia skips a top-level request message, which may use every location.
func (c *Checker) checkRequestVia(endpoint *ast.Endpoint, walk viaWalk) {
	request := c.program.links.requestTypes[endpoint]
	if request == nil {
		return
	}
	switch request.kind {
	case MESSAGE_KIND:
		c.checkNestedVia(request.declaration, requestSide, endpoint.Name, walk)
	case UNION_KIND:
		c.checkNestedVia(request.declaration, requestSide, endpoint.Name, walk)
	case LIST_KIND:
		usage := fmt.Sprintf(listUsage, request.elem.name, requestSide, endpoint.Name)
		c.checkAllBody(request.elem.declaration, usage, requestSide, endpoint.Name, walk)
	}
}

// checkResponseVia checks a response and everything inside it.
func (c *Checker) checkResponseVia(endpoint *ast.Endpoint, walk viaWalk) {
	response := c.program.links.responseTypes[endpoint]
	if response == nil {
		return
	}
	switch response.kind {
	case MESSAGE_KIND:
		c.checkTopResponseVia(response.declaration, endpoint.Name, walk)
		c.checkNestedVia(response.declaration, responseSide, endpoint.Name, walk)
	case UNION_KIND:
		c.checkNestedVia(response.declaration, responseSide, endpoint.Name, walk)
	case LIST_KIND:
		usage := fmt.Sprintf(listUsage, response.elem.name, responseSide, endpoint.Name)
		c.checkAllBody(response.elem.declaration, usage, responseSide, endpoint.Name, walk)
	}
}

// checkTopResponseVia limits a response message to body, header and cookie.
func (c *Checker) checkTopResponseVia(message *ast.Message, endpoint string, walk viaWalk) {
	usage := fmt.Sprintf(responseUsage, message.Name, endpoint)
	for index := range message.Fields {
		c.checkViaAmong(&message.Fields[index], responseVias, usage, walk)
	}
}

// checkViaAmong reports a field whose location is not allowed, once per field.
func (c *Checker) checkViaAmong(field *ast.Field, allowed []string, usage string, walk viaWalk) {
	via := c.program.values.via[field]
	if via == "" || slices.Contains(allowed, via) || walk.reported[field] {
		return
	}
	walk.reported[field] = true
	c.report(findProperty(field.Properties, VIA_KEY).Value.Pos, ErrViaNotAllowedHere, field.Name, via, usage)
}

// checkNestedVia judges every declaration reached through the fields, not the declaration itself.
func (c *Checker) checkNestedVia(declaration *ast.Message, side, endpoint string, walk viaWalk) {
	usageTemplate := nestedUsage
	if declaration.Kind == ast.UNION {
		usageTemplate = memberUsage
	}

	for index := range declaration.Fields {
		fieldType := c.program.links.fieldTypes[&declaration.Fields[index]]
		if fieldType == nil {
			continue
		}
		leaf := leafType(fieldType)
		if leaf.declaration == nil {
			continue
		}
		template := usageTemplate
		if fieldType.kind == LIST_KIND {
			template = listUsage
		}
		usage := fmt.Sprintf(template, leaf.name, side, endpoint)
		c.checkAllBody(leaf.declaration, usage, side, endpoint, walk)
	}
}

// checkAllBody requires everything in a nested declaration to be body, since only a top-level
// message can be split across a request or response.
func (c *Checker) checkAllBody(declaration *ast.Message, usage, side, endpoint string, walk viaWalk) {
	if walk.visited[declaration] {
		return
	}
	walk.visited[declaration] = true

	for index := range declaration.Fields {
		c.checkViaAmong(&declaration.Fields[index], []string{BODY_VIA}, usage, walk)
	}
	c.checkNestedVia(declaration, side, endpoint, walk)
}

// checkOneBodyKind checks the request of every endpoint.
func (c *Checker) checkOneBodyKind() {
	for _, ref := range c.program.endpoints() {
		c.checkRequestBodyKind(ref.endpoint)
	}
}

// checkRequestBodyKind rejects a mix of body, form and multipart, as a request has one body.
func (c *Checker) checkRequestBodyKind(endpoint *ast.Endpoint) {
	request := c.program.links.requestTypes[endpoint]
	if request == nil || request.kind != MESSAGE_KIND {
		return
	}
	if used := c.usedBodyVias(request.declaration); len(used) > 1 {
		c.report(endpoint.Pos, ErrMixedBodyKinds, endpoint.Name, used[0], used[1])
	}
}

// usedBodyVias returns the body forms a message uses.
func (c *Checker) usedBodyVias(message *ast.Message) []string {
	var used []string
	for _, via := range bodyVias {
		for index := range message.Fields {
			if c.program.values.via[&message.Fields[index]] == via {
				used = append(used, via)
				break
			}
		}
	}
	return used
}
