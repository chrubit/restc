// SPDX-License-Identifier: GPL-3.0-or-later

package checker

import (
	"slices"

	"github.com/chrubit/restc/internal/ast"
)

// effectiveSecurity is what applies to one endpoint once all levels are combined.
type effectiveSecurity struct {
	access  string
	schemes []*ast.Security
	require []ast.Value
}

// levels returns the blocks that apply to an endpoint, outermost first.
func (c *Checker) levels(ref endpointRef) []*ast.Block {
	var levels []*ast.Block
	if service := c.program.service(); service != nil {
		levels = append(levels, &service.Block)
	}
	return append(levels, &ref.resource.Block, &ref.endpoint.Block)
}

// effectiveProperty returns the narrowest setting of a key, which replaces outer ones whole
// so that an inner level can also narrow a list.
func effectiveProperty(levels []*ast.Block, key string) *ast.Property {
	for _, block := range slices.Backward(levels) {
		if property := findProperty(block.Properties, key); property != nil {
			return property
		}
	}
	return nil
}

// effectiveSecurity combines access, schema and require. Without any security block the
// result is protected even if public is written, so that access is never granted by default.
func (c *Checker) effectiveSecurity(ref endpointRef) effectiveSecurity {
	// Without security blocks everything is deny-all.
	if len(c.program.securities) == 0 {
		return effectiveSecurity{access: PROTECTED_ACCESS}
	}

	levels := c.levels(ref)
	return effectiveSecurity{
		access:  effectiveAccessValue(levels),
		schemes: c.effectiveSchemes(levels),
		require: effectiveRequire(levels),
	}
}

// effectiveAccessValue returns protected unless a level says otherwise.
func effectiveAccessValue(levels []*ast.Block) string {
	access := effectiveProperty(levels, ACCESS_KEY)
	if access == nil {
		return PROTECTED_ACCESS
	}
	return access.Value.Text
}

// effectiveSchemes returns the schemes of the narrowest schema list, without repeats.
func (c *Checker) effectiveSchemes(levels []*ast.Block) []*ast.Security {
	schema := effectiveProperty(levels, SCHEMA_KEY)
	if schema == nil {
		return nil
	}
	var schemes []*ast.Security
	for _, item := range schema.Value.Items {
		scheme := c.program.links.schemes[item.Pos]
		if scheme != nil && !slices.Contains(schemes, scheme) {
			schemes = append(schemes, scheme)
		}
	}
	return schemes
}

// effectiveRequire returns the scopes of the narrowest require list.
func effectiveRequire(levels []*ast.Block) []ast.Value {
	require := effectiveProperty(levels, REQUIRE_KEY)
	if require == nil {
		return nil
	}
	return require.Value.Items
}

// effectiveYields collects the errors of all levels. For the same error the narrower line
// replaces the outer one.
func (c *Checker) effectiveYields(ref endpointRef) []ast.Yield {
	var merged []ast.Yield
	for _, block := range c.levels(ref) {
		for _, yield := range block.Yields {
			if c.program.links.yields[yield.Pos] == nil {
				continue
			}
			index := slices.IndexFunc(merged, func(outer ast.Yield) bool { return outer.Name == yield.Name })
			if index < 0 {
				merged = append(merged, yield)
				continue
			}
			merged[index] = yield
		}
	}
	return merged
}

// effectiveUses collects the middleware of all levels. A narrower use of the same middleware
// replaces the outer one but keeps its place, so overriding values does not reorder the chain.
func (c *Checker) effectiveUses(ref endpointRef) []ast.Use {
	var merged []ast.Use
	for _, block := range c.levels(ref) {
		for _, use := range block.Uses {
			if c.program.links.uses[use.Pos] == nil {
				continue
			}
			index := slices.IndexFunc(merged, func(outer ast.Use) bool { return outer.Name == use.Name })
			if index < 0 {
				merged = append(merged, use)
				continue
			}
			merged[index] = use
		}
	}
	return merged
}
