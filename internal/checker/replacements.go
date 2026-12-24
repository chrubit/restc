// SPDX-License-Identifier: GPL-3.0-or-later

package checker

import (
	"slices"
	"strings"

	"github.com/chrubit/restc/internal/ast"
)

// replacementSeparator divides the resource from the endpoint in a replacement.
const (
	replacementSeparator = "."
)

// resolveReplacements looks up every replacement setting.
func (c *Checker) resolveReplacements() {
	for _, ref := range c.program.endpoints() {
		c.resolveReplacement(ref)
	}
}

// resolveReplacement links an endpoint to the one that replaces it.
func (c *Checker) resolveReplacement(ref endpointRef) {
	replacement := findProperty(ref.endpoint.Properties, REPLACEMENT_KEY)
	if replacement == nil || !isIdent(replacement.Value) {
		return
	}

	target, found := c.findReplacement(ref.resource, replacement.Value)
	if !found {
		return
	}
	if target.endpoint == ref.endpoint {
		c.report(replacement.Value.Pos, ErrReplacementSelf, ref.endpoint.Name)
		return
	}
	c.program.links.replacements[ref.endpoint] = target
}

// findReplacement reads Resource.Endpoint, or a bare endpoint name in the same resource.
func (c *Checker) findReplacement(declaring *ast.Resource, value ast.Value) (endpointRef, bool) {
	resource, endpointName := declaring, value.Text

	resourceName, rest, dotted := strings.Cut(value.Text, replacementSeparator)
	if dotted {
		found := c.findOfKind(value.Pos, resourceName, RESOURCE_SYMBOL)
		if found == nil {
			return endpointRef{}, false
		}
		resource, endpointName = found.declaration.(*ast.Resource), rest
	}

	for index := range resource.Endpoints {
		if resource.Endpoints[index].Name == endpointName {
			return endpointRef{resource, &resource.Endpoints[index]}, true
		}
	}
	c.report(value.Pos, ErrUnknownName, value.Text)
	return endpointRef{}, false
}

// checkReplacementCycles rejects chains that lead back to their start, which would leave
// callers with nothing to move to. Each loop is reported once.
func (c *Checker) checkReplacementCycles() {
	visited := map[*ast.Endpoint]bool{}
	for _, ref := range c.program.endpoints() {
		c.checkReplacementChain(ref, visited)
	}
}

// checkReplacementChain follows one chain until it ends or reaches a visited endpoint.
func (c *Checker) checkReplacementChain(start endpointRef, visited map[*ast.Endpoint]bool) {
	var chain []endpointRef
	current, linked := start, true
	for linked && !visited[current.endpoint] {
		visited[current.endpoint] = true
		chain = append(chain, current)
		current, linked = c.program.links.replacements[current.endpoint]
	}
	if !linked {
		return
	}

	loopStart := slices.IndexFunc(chain, func(ref endpointRef) bool { return ref.endpoint == current.endpoint })
	if loopStart >= 0 {
		c.reportReplacementCycle(chain[loopStart:])
	}
}

// reportReplacementCycle names every endpoint of the loop.
func (c *Checker) reportReplacementCycle(loop []endpointRef) {
	names := make([]string, 0, len(loop)+1)
	for _, ref := range loop {
		names = append(names, ref.String())
	}
	names = append(names, loop[0].String())

	replacement := findProperty(loop[0].endpoint.Properties, REPLACEMENT_KEY)
	c.report(replacement.Value.Pos, ErrReplacementCycle, strings.Join(names, cycleSeparator))
}
