// SPDX-License-Identifier: GPL-3.0-or-later

package checker

import (
	"strings"

	"github.com/chrubit/restc/internal/ast"
	"github.com/chrubit/restc/internal/token"
)

// routeNode is one point in the tree of all paths. Each path element leads one node down.
type routeNode struct {
	static  map[string]*routeNode
	dynamic []*dynamicChild

	// resource is set when the path of a resource ends here.
	resource *ast.Resource
}

// dynamicChild is a step through a placeholder. It is identified by the text around the
// placeholder, since the name cannot tell two requests apart.
// dynamicChild is keyed by its pattern, so the identifier is not part of the key.
type dynamicChild struct {
	element pathElement

	// resource is the first one that used this step.
	resource *ast.Resource
	node     *routeNode
}

// newRouteNode returns a node with no paths under it.
func newRouteNode() *routeNode {
	return &routeNode{static: map[string]*routeNode{}}
}

// routedResource is a resource that sits in the tree, with one step per placeholder.
type routedResource struct {
	resource *ast.Resource

	// params follows the order of the placeholders in the path.
	params []*dynamicChild
}

// fullPath joins the service and resource bases. The result is false when either is missing
// or broken.
func (c *Checker) fullPath(resource *ast.Resource) ([]pathElement, bool) {
	own, valid := c.program.values.resourceBases[resource]
	if !valid || c.program.values.brokenService {
		return nil, false
	}
	return append(append([]pathElement{}, c.program.values.serviceBase...), own...), true
}

// pathText writes path elements back as a path.
func pathText(elements []pathElement) string {
	texts := make([]string, len(elements))
	for index, element := range elements {
		texts[index] = element.text
	}
	return pathSeparator + strings.Join(texts, pathSeparator)
}

// buildRouteTree places every resource and reports clashes. It returns only the resources that
// fit, so clashing ones are not judged further.
func (c *Checker) buildRouteTree() []routedResource {
	root := newRouteNode()
	var routed []routedResource
	for _, resource := range c.program.resources {
		path, valid := c.fullPath(resource)
		if !valid {
			continue
		}
		if params, added := c.addRoute(root, resource, path); added {
			routed = append(routed, routedResource{resource, params})
		}
	}
	return routed
}

// addRoute walks or extends the tree along one path.
func (c *Checker) addRoute(root *routeNode, resource *ast.Resource, path []pathElement) ([]*dynamicChild, bool) {
	node := root
	var params []*dynamicChild
	for index, element := range path {
		if !element.isDynamic() {
			node = staticChild(node, element.text)
			continue
		}
		child, added := c.addDynamicChild(node, resource, path, index)
		if !added {
			return nil, false
		}
		params = append(params, child)
		node = child.node
	}
	return params, c.claimNode(node, resource, path)
}

// staticChild returns the node below a fixed element, creating it if needed.
func staticChild(node *routeNode, text string) *routeNode {
	if node.static[text] == nil {
		node.static[text] = newRouteNode()
	}
	return node.static[text]
}

// claimNode gives the end of a path to one resource, so two cannot share a path.
func (c *Checker) claimNode(node *routeNode, resource *ast.Resource, path []pathElement) bool {
	if node.resource == nil {
		node.resource = resource
		return true
	}
	c.report(basePosition(resource), ErrDuplicateRoute,
		resource.Name, node.resource.Name, c.positionOf(basePosition(node.resource)))
	return false
}

// addDynamicChild returns the step for a placeholder, reusing one with the same fixed text.
func (c *Checker) addDynamicChild(
	node *routeNode, resource *ast.Resource, path []pathElement, index int,
) (*dynamicChild, bool) {
	element := path[index]
	if same := findPattern(node, element); same != nil {
		return same, c.checkSameIdentifier(same, resource, path, index)
	}
	if !c.checkPatternsNested(node, resource, element) {
		return nil, false
	}
	child := &dynamicChild{element: element, resource: resource, node: newRouteNode()}
	node.dynamic = append(node.dynamic, child)
	return child, true
}

// findPattern returns the step with the same prefix and suffix, or nil.
func findPattern(node *routeNode, element pathElement) *dynamicChild {
	for _, child := range node.dynamic {
		if child.element.prefix == element.prefix && child.element.suffix == element.suffix {
			return child
		}
	}
	return nil
}

// checkSameIdentifier requires one name for one placeholder position.
func (c *Checker) checkSameIdentifier(
	existing *dynamicChild, resource *ast.Resource, path []pathElement, index int,
) bool {
	name := path[index].name
	if existing.element.name == name {
		return true
	}
	c.report(basePosition(resource), ErrConflictingDynamicElement,
		index+1, pathText(path), name, existing.element.name, c.positionOf(basePosition(existing.resource)))
	return false
}

// checkPatternsNested rejects a placeholder that competes with a sibling.
func (c *Checker) checkPatternsNested(node *routeNode, resource *ast.Resource, element pathElement) bool {
	for _, sibling := range node.dynamic {
		if isAmbiguous(sibling.element, element) {
			c.report(basePosition(resource), ErrAmbiguousDynamicElements, sibling.element.text, element.text)
			return false
		}
	}
	return true
}

// isAmbiguous reports two patterns that overlap while neither is more specific, so a router
// could not choose.
func isAmbiguous(left, right pathElement) bool {
	return overlaps(left, right) && !extends(left, right) && !extends(right, left)
}

// overlaps reports whether some text could match both patterns.
func overlaps(left, right pathElement) bool {
	prefixesComparable := strings.HasPrefix(left.prefix, right.prefix) || strings.HasPrefix(right.prefix, left.prefix)
	suffixesComparable := strings.HasSuffix(left.suffix, right.suffix) || strings.HasSuffix(right.suffix, left.suffix)
	return prefixesComparable && suffixesComparable
}

// extends reports whether longer has all the fixed text of shorter, and so is at least as
// specific.
func extends(longer, shorter pathElement) bool {
	return strings.HasPrefix(longer.prefix, shorter.prefix) && strings.HasSuffix(longer.suffix, shorter.suffix)
}

// basePosition is where route problems of a resource are reported. The base must exist.
func basePosition(resource *ast.Resource) token.Pos {
	return findProperty(resource.Properties, BASE_KEY).Value.Pos
}
