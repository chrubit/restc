// SPDX-License-Identifier: GPL-3.0-or-later

package checker

import (
	"github.com/chrubit/restc/internal/ast"
	"github.com/chrubit/restc/internal/token"
	"github.com/chrubit/restc/internal/validation"
)

// values holds what CheckProperties worked out, so the model does not do it again.
type values struct {
	// via has no entry when the written via is broken.
	via         map[*ast.Field]string
	validations map[*ast.Field][]validation.Validation
	defaults    map[*ast.Field]any

	// conflicting marks fields whose validations contradict each other.
	conflicting map[*ast.Field]bool
	examples    map[*ast.Field]any

	// useParams holds the written parameters, keyed by the position of the use line.
	useParams map[token.Pos]map[string]any

	serviceBase []pathElement

	// brokenService means the service base is unusable, so no full path can be built.
	brokenService bool

	// resourceBases has no entry when the base is missing or broken.
	resourceBases map[*ast.Resource][]pathElement

	// endpointPaths has no entry when the path is missing or broken.
	endpointPaths map[*ast.Endpoint][]pathElement
}

// newValues returns values with every map ready to be filled.
func newValues() values {
	return values{
		via:           map[*ast.Field]string{},
		validations:   map[*ast.Field][]validation.Validation{},
		defaults:      map[*ast.Field]any{},
		conflicting:   map[*ast.Field]bool{},
		examples:      map[*ast.Field]any{},
		useParams:     map[token.Pos]map[string]any{},
		resourceBases: map[*ast.Resource][]pathElement{},
		endpointPaths: map[*ast.Endpoint][]pathElement{},
	}
}

// addUseParam records a parameter value written in a use line.
func (v values) addUseParam(use token.Pos, name string, value any) {
	if v.useParams[use] == nil {
		v.useParams[use] = map[string]any{}
	}
	v.useParams[use][name] = value
}
