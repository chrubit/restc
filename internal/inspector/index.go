// SPDX-License-Identifier: GPL-3.0-or-later

package inspector

import (
	"cmp"
	"slices"

	"github.com/chrubit/restc/model"
)

// endpointSeparator joins a resource and an endpoint in the name of an endpoint.
const endpointSeparator = "."

// verbSeparator precedes the verb of an action in its route.
const verbSeparator = ":"

// Index is a model with the lookups the subjects share.
type Index struct {
	model *model.Model

	// endpoints are sorted by route, method and name.
	endpoints []endpoint
	messages  map[string]*model.Message
	unions    map[string]*model.Union

	// reached holds, by endpoint, what its request and response lead to.
	reached map[string]nameSet
}

// endpoint is an endpoint together with the resource that holds it.
type endpoint struct {
	*model.Endpoint
	resource *model.Resource
}

// id is Resource.Endpoint.
func (e endpoint) id() string { return e.resource.Name + endpointSeparator + e.Name }

// route is the path with the verb of an action.
func (e endpoint) route() string {
	if !e.Action {
		return e.Path
	}
	return e.Path + verbSeparator + e.Verb
}

// New indexes a checked model.
func New(checked *model.Model) *Index {
	index := &Index{
		model:    checked,
		messages: map[string]*model.Message{},
		unions:   map[string]*model.Union{},
		reached:  map[string]nameSet{},
	}
	for position := range checked.Messages {
		index.messages[checked.Messages[position].Name] = &checked.Messages[position]
	}
	for position := range checked.Unions {
		index.unions[checked.Unions[position].Name] = &checked.Unions[position]
	}
	index.addEndpoints()
	for _, found := range index.endpoints {
		index.reached[found.id()] = index.reachable(found)
	}
	return index
}

// addEndpoints collects the endpoints of every resource.
func (x *Index) addEndpoints() {
	for position := range x.model.Resources {
		resource := &x.model.Resources[position]
		for number := range resource.Endpoints {
			x.endpoints = append(x.endpoints, endpoint{&resource.Endpoints[number], resource})
		}
	}
	slices.SortFunc(x.endpoints, func(left, right endpoint) int {
		return cmp.Or(
			cmp.Compare(left.route(), right.route()),
			cmp.Compare(left.Method, right.Method),
			cmp.Compare(left.id(), right.id()),
		)
	})
}

// endpointNames returns the name of every endpoint.
func (x *Index) endpointNames() []string {
	names := make([]string, len(x.endpoints))
	for position, found := range x.endpoints {
		names[position] = found.id()
	}
	return names
}

// endpointsWhere returns the names of the endpoints that match, sorted by route.
func (x *Index) endpointsWhere(matches func(endpoint) bool) []string {
	names := []string{}
	for _, candidate := range x.endpoints {
		if matches(candidate) {
			names = append(names, candidate.id())
		}
	}
	return names
}

// endpointsBlock lists the endpoints that have something to do with an item.
func endpointsBlock(title string, endpoints []string) Block {
	table := &Table{Header: []string{"ENDPOINT"}}
	for _, name := range endpoints {
		table.Rows = append(table.Rows, []string{name})
	}
	return Block{Title: title, Table: table}
}

// resourcePosition finds a resource that is known to exist.
func (x *Index) resourcePosition(name string) int {
	return slices.IndexFunc(x.model.Resources, func(resource model.Resource) bool { return resource.Name == name })
}
