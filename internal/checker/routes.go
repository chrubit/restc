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

	// owner is set when a path of a resource ends here.
	owner routeOwner
}

// routeOwner is the resource a path belongs to, and where that path is written.
type routeOwner struct {
	resource *ast.Resource
	pos      token.Pos
}

// dynamicChild is a step through a placeholder. It is identified by the text around the
// placeholder, since the name cannot tell two requests apart.
// dynamicChild is keyed by its pattern, so the identifier is not part of the key.
type dynamicChild struct {
	element pathElement

	// pos is where the first path that used this step is written.
	pos  token.Pos
	node *routeNode
}

// newRouteNode returns a node with no paths under it.
func newRouteNode() *routeNode {
	return &routeNode{static: map[string]*routeNode{}}
}

// ownedPath is the base path of a resource, which covers everything under it.
type ownedPath struct {
	resource *ast.Resource
	path     []pathElement
}

// routedEndpoint is an endpoint that sits in the tree, with one step per placeholder.
type routedEndpoint struct {
	endpoint *ast.Endpoint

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

// endpointFullPath extends the path of the resource with the path of the endpoint. The result
// is false when either is missing or broken.
func (c *Checker) endpointFullPath(ref endpointRef) ([]pathElement, bool) {
	path, valid := c.fullPath(ref.resource)
	if !valid || findProperty(ref.endpoint.Properties, PATH_KEY) == nil {
		return path, valid
	}
	own, valid := c.program.values.endpointPaths[ref.endpoint]
	return append(path, own...), valid
}

// pathText writes path elements back as a path.
func pathText(elements []pathElement) string {
	texts := make([]string, len(elements))
	for index, element := range elements {
		texts[index] = element.text
	}
	return pathSeparator + strings.Join(texts, pathSeparator)
}

// buildRouteTree places every resource and endpoint and reports clashes. It returns only the
// endpoints that fit, so clashing ones are not judged further.
func (c *Checker) buildRouteTree() []routedEndpoint {
	root := newRouteNode()
	var routed []routedEndpoint
	var owners []ownedPath
	for _, resource := range c.program.resources {
		path, valid := c.fullPath(resource)
		if !valid {
			continue
		}
		claim := ownedPath{resource, path}
		c.checkPathOwnership(claim, owners)
		owners = append(owners, claim)
		if _, added := c.addRoute(root, routeOwner{resource, basePosition(resource)}, path); added {
			routed = append(routed, c.addEndpointRoutes(root, resource)...)
		}
	}
	return routed
}

// checkPathOwnership rejects a base that overlaps an earlier one, so that a URL identifies its
// resource.
func (c *Checker) checkPathOwnership(claim ownedPath, earlier []ownedPath) {
	for _, owner := range earlier {
		if pathsOverlap(owner.path, claim.path) {
			c.report(basePosition(claim.resource), ErrOverlappingResourcePaths,
				claim.resource.Name, pathText(claim.path), owner.resource.Name, pathText(owner.path),
				c.positionOf(basePosition(owner.resource)))
		}
	}
}

// pathsOverlap reports whether one path is equal to, inside or a parent of the other.
func pathsOverlap(left, right []pathElement) bool {
	for index := range min(len(left), len(right)) {
		if !elementsOverlap(left[index], right[index]) {
			return false
		}
	}
	return true
}

// elementsOverlap reports whether some segment of a URL could match both elements.
func elementsOverlap(left, right pathElement) bool {
	switch {
	case left.isDynamic() && right.isDynamic():
		return overlaps(left, right)
	case left.isDynamic():
		return matches(left, right.text)
	case right.isDynamic():
		return matches(right, left.text)
	default:
		return left.text == right.text
	}
}

// matches reports whether fixed text fits a pattern, leaving something for the placeholder.
func matches(pattern pathElement, text string) bool {
	return len(text) > len(pattern.prefix)+len(pattern.suffix) &&
		strings.HasPrefix(text, pattern.prefix) && strings.HasSuffix(text, pattern.suffix)
}

// addEndpointRoutes places every endpoint of a resource whose base is in the tree.
func (c *Checker) addEndpointRoutes(root *routeNode, resource *ast.Resource) []routedEndpoint {
	var routed []routedEndpoint
	for index := range resource.Endpoints {
		endpoint := &resource.Endpoints[index]
		path, valid := c.endpointFullPath(endpointRef{resource, endpoint})
		if !valid {
			continue
		}
		owner := routeOwner{resource, routePosition(resource, endpoint)}
		if params, added := c.addRoute(root, owner, path); added {
			routed = append(routed, routedEndpoint{endpoint, params})
		}
	}
	return routed
}

// addRoute walks or extends the tree along one path.
func (c *Checker) addRoute(root *routeNode, owner routeOwner, path []pathElement) ([]*dynamicChild, bool) {
	node := root
	var params []*dynamicChild
	for index, element := range path {
		if !element.isDynamic() {
			node = staticChild(node, element.text)
			continue
		}
		child, added := c.addDynamicChild(node, owner, path, index)
		if !added {
			return nil, false
		}
		params = append(params, child)
		node = child.node
	}
	return params, c.claimNode(node, owner)
}

// staticChild returns the node below a fixed element, creating it if needed.
func staticChild(node *routeNode, text string) *routeNode {
	if node.static[text] == nil {
		node.static[text] = newRouteNode()
	}
	return node.static[text]
}

// claimNode gives the end of a path to one resource, so two cannot share a path.
func (c *Checker) claimNode(node *routeNode, owner routeOwner) bool {
	if node.owner.resource == nil {
		node.owner = owner
	}
	if node.owner.resource == owner.resource {
		return true
	}
	c.report(owner.pos, ErrDuplicateRoute,
		owner.resource.Name, node.owner.resource.Name, c.positionOf(node.owner.pos))
	return false
}

// addDynamicChild returns the step for a placeholder, reusing one with the same fixed text.
func (c *Checker) addDynamicChild(
	node *routeNode, owner routeOwner, path []pathElement, index int,
) (*dynamicChild, bool) {
	element := path[index]
	if same := findPattern(node, element); same != nil {
		return same, c.checkSameIdentifier(same, owner, path, index)
	}
	if !c.checkPatternsNested(node, owner, element) {
		return nil, false
	}
	child := &dynamicChild{element: element, pos: owner.pos, node: newRouteNode()}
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
	existing *dynamicChild, owner routeOwner, path []pathElement, index int,
) bool {
	name := path[index].name
	if existing.element.name == name {
		return true
	}
	c.report(owner.pos, ErrConflictingDynamicElement,
		index+1, pathText(path), name, existing.element.name, c.positionOf(existing.pos))
	return false
}

// checkPatternsNested rejects a placeholder that competes with a sibling.
func (c *Checker) checkPatternsNested(node *routeNode, owner routeOwner, element pathElement) bool {
	for _, sibling := range node.dynamic {
		if isAmbiguous(sibling.element, element) {
			c.report(owner.pos, ErrAmbiguousDynamicElements, sibling.element.text, element.text)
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

// routePosition is where route problems of an endpoint are reported.
func routePosition(resource *ast.Resource, endpoint *ast.Endpoint) token.Pos {
	if path := findProperty(endpoint.Properties, PATH_KEY); path != nil {
		return path.Value.Pos
	}
	return basePosition(resource)
}

// basePosition is where route problems of a resource are reported. The base must exist.
func basePosition(resource *ast.Resource) token.Pos {
	return findProperty(resource.Properties, BASE_KEY).Value.Pos
}
