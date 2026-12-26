// SPDX-License-Identifier: GPL-3.0-or-later

package inspector

// The values of the filters that do not depend on the schema.
var (
	accessChoices = []string{"public", "protected"}
	methodChoices = []string{"get", "post", "put", "patch", "delete", "query"}
	viaChoices    = []string{"header", "cookie", "query", "path", "body", "form", "multipart"}
)

// Choices returns the values a filter accepts. It reports false for a filter that accepts any.
func (x *Index) Choices(filter string) ([]string, bool) {
	switch filter {
	case ACCESS_FILTER:
		return accessChoices, true
	case METHOD_FILTER:
		return methodChoices, true
	case RESOURCE_FILTER:
		return x.resourceNames(), true
	case USING_FILTER:
		return x.middlewareNames(), true
	case SCHEME_FILTER:
		return x.schemeNames(), true
	case TAG_FILTER:
		return x.tags(), true
	case REQUIRES_FILTER:
		return x.scopes(), true
	case VIA_FILTER:
		return viaChoices, true
	case USED_BY_FILTER:
		return x.endpointNames(), true
	case YIELDS_FILTER:
		return x.errorNames(), true
	default:
		return nil, false
	}
}

func (x *Index) middlewareNames() []string {
	var names []string
	for _, middleware := range x.model.Middlewares {
		names = append(names, middleware.Name)
	}
	return sortedSet(names)
}

func (x *Index) schemeNames() []string {
	var names []string
	for _, scheme := range x.model.Security {
		names = append(names, scheme.Name)
	}
	return sortedSet(names)
}

func (x *Index) errorNames() []string {
	var names []string
	for _, declared := range x.model.Errors {
		names = append(names, declared.Name)
	}
	return sortedSet(names)
}

func (x *Index) tags() []string {
	var tags []string
	for _, found := range x.endpoints {
		tags = append(tags, found.Tags...)
	}
	return sortedSet(tags)
}

// scopes are those that a scheme declares or an endpoint requires.
func (x *Index) scopes() []string {
	var scopes []string
	for _, scheme := range x.model.Security {
		scopes = append(scopes, scheme.Scopes...)
	}
	for _, found := range x.endpoints {
		scopes = append(scopes, found.Security.Require...)
	}
	return sortedSet(scopes)
}
