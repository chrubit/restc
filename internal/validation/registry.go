// SPDX-License-Identifier: GPL-3.0-or-later

package validation

import "slices"

// aliases maps other accepted spellings to the name the model uses.
var aliases = map[string]string{"gte": MIN, "lte": MAX}

// Registry holds the built-in validations plus the custom ones of one program.
type Registry struct {
	// definitions lists several entries for a name that means different things per type.
	definitions map[string][]Definition
}

// NewRegistry returns a registry with only the built-in validations.
func NewRegistry() *Registry {
	registry := &Registry{definitions: map[string][]Definition{}}
	builtins := slices.Concat(stringDefinitions, numberDefinitions, timeDefinitions, collectionDefinitions)
	for _, definition := range builtins {
		registry.definitions[definition.Name] = append(registry.definitions[definition.Name], definition)
	}
	return registry
}

// Register adds a custom validation. A name that is already taken is ignored, so built-ins
// cannot be replaced and the first declaration wins.
func (r *Registry) Register(definition Definition) {
	if r.Has(definition.Name) {
		return
	}
	definition.Custom = true
	r.definitions[definition.Name] = []Definition{definition}
}

// Has reports whether the name or alias exists for any type. Use it to tell an unknown name
// apart from one used on the wrong type.
func (r *Registry) Has(name string) bool {
	return len(r.definitions[Canonical(name)]) > 0
}

// Find returns what name means for a field of the given type.
func (r *Registry) Find(name string, target Target) (Definition, bool) {
	for _, definition := range r.definitions[Canonical(name)] {
		if definition.Targets&target != 0 {
			return definition, true
		}
	}
	return Definition{}, false
}

// Canonical turns an alias into the name used in the model, and returns other names as is.
func Canonical(name string) string {
	if canonical, aliased := aliases[name]; aliased {
		return canonical
	}
	return name
}

// IsBuiltinName reports whether a custom validation would collide with a built-in one.
func IsBuiltinName(name string) bool {
	return NewRegistry().Has(name)
}
