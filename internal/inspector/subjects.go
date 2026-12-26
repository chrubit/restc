// SPDX-License-Identifier: GPL-3.0-or-later

package inspector

// The names of the filters, as written on the command line.
const (
	ACCESS_FILTER     = "access"
	ACTION_FILTER     = "action"
	BUILTIN_FILTER    = "builtin"
	CUSTOM_FILTER     = "custom"
	DEPRECATED_FILTER = "deprecated"
	METHOD_FILTER     = "method"
	OVERRIDDEN_FILTER = "overridden"
	PATH_FILTER       = "path"
	REQUESTS_FILTER   = "requests"
	REQUIRES_FILTER   = "requires"
	RESOURCE_FILTER   = "resource"
	RESPONSES_FILTER  = "responses"
	SCHEME_FILTER     = "scheme"
	SITES_FILTER      = "sites"
	STREAM_FILTER     = "stream"
	STREAMABLE_FILTER = "streamable"
	TAG_FILTER        = "tag"
	TREE_FILTER       = "tree"
	UNUSED_FILTER     = "unused"
	USED_BY_FILTER    = "used-by"
	USING_FILTER      = "using"
	VIA_FILTER        = "via"
	YIELDS_FILTER     = "yields"
)

// Filter narrows a list. Fields left at their zero value accept everything, and the others
// combine with AND.
type Filter struct {
	Access   string
	Method   string
	Path     string
	Resource string
	Using    string
	Scheme   string
	Tag      string
	Requires string
	Yields   string
	UsedBy   string
	Via      string

	Action     bool
	Deprecated bool
	Stream     bool

	Builtin    bool
	Custom     bool
	Overridden bool
	Requests   bool
	Responses  bool
	Streamable bool
	Unused     bool

	// Sites lists where each middleware is applied.
	Sites bool

	// Tree selects the tree view of routes.
	Tree bool
}

// Subject is one thing that can be inspected.
type Subject struct {
	Name string

	// Filters names the filters the subject takes.
	Filters []string

	// List is nil for a subject that is a single record, which Record returns.
	List   func(index *Index, filter Filter) List
	Record func(index *Index) Detail

	// Names and Find are nil for a subject without a detail view. Find takes one of Names.
	Names func(index *Index) []string
	Find  func(index *Index, name string) Detail

	// Tree is nil for a subject that is not drawn as one.
	Tree func(index *Index) *Node
}

// Subjects lists every subject in the order help shows them.
func Subjects() []Subject {
	return []Subject{
		serviceSubject(),
		resourceSubject(),
		endpointSubject(),
		routeSubject(),
		securitySubject(),
		scopeSubject(),
		middlewareSubject(),
		errorSubject(),
		messageSubject(),
		unionSubject(),
		enumSubject(),
		validatorSubject(),
	}
}
