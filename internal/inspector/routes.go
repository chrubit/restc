// SPDX-License-Identifier: GPL-3.0-or-later

package inspector

import (
	"slices"
	"strings"
)

func routeSubject() Subject {
	return Subject{Name: "routes", Filters: []string{TREE_FILTER}, List: listRoutes, Tree: routeTree}
}

type routeRow struct {
	Path     string `json:"path"`
	Resource string `json:"resource"`
	Method   string `json:"method"`
	Endpoint string `json:"endpoint"`
}

func (row routeRow) ID() string { return row.Endpoint }

func (row routeRow) Columns() []Column {
	return []Column{
		column("PATH", row.Path),
		column("RESOURCE", row.Resource),
		column("METHOD", strings.ToUpper(row.Method)),
		column("ENDPOINT", row.Endpoint),
	}
}

func newRouteRow(found endpoint) routeRow {
	return routeRow{Path: found.route(), Resource: found.resource.Name, Method: found.Method, Endpoint: found.id()}
}

func listRoutes(index *Index, _ Filter) List {
	var rows []routeRow
	for _, found := range index.endpoints {
		rows = append(rows, newRouteRow(found))
	}
	return newList(rows)
}

// Node is one segment of the URL namespace.
type Node struct {
	Segment string

	// Resource names the resource whose base ends here.
	Resource  string
	Endpoints []Leaf
	Children  []*Node
}

// Leaf is an endpoint at the node of its path.
type Leaf struct {
	Method string
	Name   string
}

// routeTree places every resource and endpoint under the root path.
func routeTree(index *Index) *Node {
	root := &Node{Segment: "/"}
	for _, resource := range index.model.Resources {
		root.walk(resource.Path).Resource = resource.Name
	}
	for _, found := range index.endpoints {
		node := root.walk(found.Path)
		node.Endpoints = append(node.Endpoints, Leaf{Method: strings.ToUpper(found.Method), Name: found.Name})
	}
	root.sortChildren()
	return root
}

// walk returns the node of a path, adding the segments that are missing.
func (node *Node) walk(path string) *Node {
	for _, segment := range strings.Split(path, "/") {
		if segment != "" {
			node = node.child(segment)
		}
	}
	return node
}

func (node *Node) child(segment string) *Node {
	for _, existing := range node.Children {
		if existing.Segment == segment {
			return existing
		}
	}
	added := &Node{Segment: segment}
	node.Children = append(node.Children, added)
	return added
}

func (node *Node) sortChildren() {
	slices.SortFunc(node.Children, func(left, right *Node) int { return strings.Compare(left.Segment, right.Segment) })
	for _, child := range node.Children {
		child.sortChildren()
	}
}
