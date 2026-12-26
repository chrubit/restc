// SPDX-License-Identifier: GPL-3.0-or-later

package checker

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/chrubit/restc/internal/ast"
	"github.com/chrubit/restc/internal/token"
	"github.com/chrubit/restc/internal/validation"
)

// CheckReferences follows every name and stores what it points to. Run it before the checks
// that depend on types, middleware, errors or replacements.
func (c *Checker) CheckReferences(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	c.resolveFieldTypes()
	c.resolveEndpointTypes()
	c.resolveSchemas()
	c.resolveUses()
	c.resolveYields()
	c.resolveReplacements()
	c.checkReplacementCycles()
	c.checkValidationFields()
	c.checkMiddlewareFields()
	return nil
}

// resolveFieldTypes looks up the type of every field.
func (c *Checker) resolveFieldTypes() {
	for _, declaration := range c.program.fieldDeclarations() {
		for index := range declaration.Fields {
			field := &declaration.Fields[index]
			if resolved := c.resolveType(field.Type); resolved != nil {
				c.program.links.fieldTypes[field] = resolved
			}
		}
	}
}

// resolveType returns the full shape of a type, or nil after reporting why it cannot be used.
func (c *Checker) resolveType(reference ast.TypeRef) *resolvedType {
	if !reference.IsList {
		return c.resolveItemType(reference)
	}
	if reference.Map != nil {
		c.report(reference.Pos, ErrInvalidNesting, listNestingLabel, mapNestingLabel)
		return nil
	}

	item := c.resolveItemType(reference)
	if item == nil {
		return nil
	}
	return &resolvedType{kind: LIST_KIND, elem: item}
}

// resolveItemType handles a type without its trailing [].
func (c *Checker) resolveItemType(reference ast.TypeRef) *resolvedType {
	if reference.Map != nil {
		return c.resolveMapType(reference)
	}
	return c.resolveNamedType(reference)
}

// resolveMapType checks key and value separately, so both can be reported at once.
func (c *Checker) resolveMapType(reference ast.TypeRef) *resolvedType {
	validKey := c.checkMapKey(reference)
	value := c.resolveMapValue(reference)
	if !validKey || value == nil {
		return nil
	}
	return &resolvedType{kind: MAP_KIND, key: reference.Map.Key, elem: value}
}

// checkMapKey allows only strings and integers as keys.
func (c *Checker) checkMapKey(reference ast.TypeRef) bool {
	key := reference.Map.Key
	if c.symbols.find(key) == nil {
		c.report(reference.Pos, ErrUnknownName, key)
		return false
	}
	if !slices.Contains(mapKeyTypes, key) {
		c.report(reference.Pos, ErrInvalidMapKey, key)
		return false
	}
	return true
}

// resolveMapValue rejects a map directly inside a map.
func (c *Checker) resolveMapValue(reference ast.TypeRef) *resolvedType {
	value := reference.Map.Value
	if value.Map != nil && !value.IsList {
		c.report(value.Pos, ErrInvalidNesting, mapNestingLabel, mapNestingLabel)
		return nil
	}
	return c.resolveType(value)
}

// resolveNamedType accepts scalars, enums, messages and unions.
func (c *Checker) resolveNamedType(reference ast.TypeRef) *resolvedType {
	found := c.symbols.find(reference.Name)
	if found == nil {
		c.report(reference.Pos, ErrUnknownName, reference.Name)
		return nil
	}

	switch found.kind {
	case SCALAR_SYMBOL:
		return &resolvedType{kind: SCALAR_KIND, name: found.name}
	case ENUM_SYMBOL:
		return &resolvedType{kind: ENUM_KIND, name: found.name, enum: found.declaration.(*ast.Enum)}
	case MESSAGE_SYMBOL:
		return &resolvedType{kind: MESSAGE_KIND, name: found.name, declaration: found.declaration.(*ast.Message)}
	case UNION_SYMBOL:
		return &resolvedType{kind: UNION_KIND, name: found.name, declaration: found.declaration.(*ast.Message)}
	default:
		c.report(reference.Pos, ErrWrongKind, reference.Name, found.kind, typeDescription)
		return nil
	}
}

// resolveEndpointTypes looks up every request and response.
func (c *Checker) resolveEndpointTypes() {
	for _, ref := range c.program.endpoints() {
		c.resolveRequestType(ref.endpoint)
		c.resolveResponseType(ref.endpoint)
	}
}

// resolveRequestType stores the request type when it can be a request.
func (c *Checker) resolveRequestType(endpoint *ast.Endpoint) {
	if endpoint.Request == nil {
		return
	}
	resolved := c.resolveType(*endpoint.Request)
	if resolved == nil {
		return
	}
	if !isPayload(resolved) {
		c.report(endpoint.Request.Pos, ErrInvalidRequestType, endpoint.Name, endpoint.Request.String())
		return
	}
	c.program.links.requestTypes[endpoint] = resolved
}

// resolveResponseType stores the response type when it can be a response. Only a union can
// be streamed.
func (c *Checker) resolveResponseType(endpoint *ast.Endpoint) {
	if endpoint.Response == nil {
		return
	}
	resolved := c.resolveType(*endpoint.Response)
	if resolved == nil {
		return
	}
	if !isPayload(resolved) {
		c.report(endpoint.Response.Pos, ErrInvalidResponseType, endpoint.Name, endpoint.Response.String())
		return
	}
	if endpoint.Stream && resolved.kind != UNION_KIND {
		c.report(endpoint.Response.Pos, ErrStreamNotUnion,
			endpoint.Name, endpoint.Response.String(), describeStreamedKind(resolved))
		return
	}
	c.program.links.responseTypes[endpoint] = resolved
	if resolved.kind == MESSAGE_KIND {
		c.program.links.responseMessages[resolved.declaration] = true
	}
	if endpoint.Stream {
		c.addStreamedUnion(resolved.declaration, endpoint)
	}
}

// addStreamedUnion records a union that is streamed, and judges it the first time only.
func (c *Checker) addStreamedUnion(union *ast.Message, endpoint *ast.Endpoint) {
	if c.program.links.streamedUnions[union] {
		return
	}
	c.program.links.streamedUnions[union] = true
	// An empty union is already reported.
	if len(union.Fields) > 0 && !slices.ContainsFunc(union.Fields, mayBeTerminal) {
		c.report(union.Pos, ErrStreamWithoutTerminal, union.Name, endpoint.Name)
	}
}

// mayBeTerminal also accepts a terminal that is not a boolean, which is reported on its own.
func mayBeTerminal(member ast.Field) bool {
	terminal := findProperty(member.Properties, TERMINAL_KEY)
	return terminal != nil && (terminal.Value.Kind != token.BOOL || isTrue(*terminal))
}

// isPayload reports whether a type can be a whole request or response.
func isPayload(resolved *resolvedType) bool {
	if resolved.kind == LIST_KIND {
		resolved = resolved.elem
	}
	return resolved.kind == MESSAGE_KIND || resolved.kind == UNION_KIND
}

// describeStreamedKind names what was written where a union was needed.
func describeStreamedKind(resolved *resolvedType) string {
	if resolved.kind == LIST_KIND {
		return listDescription
	}
	return MESSAGE_SYMBOL.String()
}

// resolveSchemas looks up the security schemes named at every level.
func (c *Checker) resolveSchemas() {
	for _, block := range c.program.blocks() {
		c.resolveSchema(block)
	}
}

// resolveSchema looks up the schema list of one block.
func (c *Checker) resolveSchema(block *ast.Block) {
	schema := findProperty(block.Properties, SCHEMA_KEY)
	if schema == nil {
		return
	}
	for _, item := range schema.Value.Items {
		c.resolveScheme(item)
	}
}

// resolveScheme skips items that are not names, which the property rules report.
func (c *Checker) resolveScheme(item ast.Value) {
	if !isIdent(item) {
		return
	}
	found := c.findOfKind(item.Pos, item.Text, SECURITY_SYMBOL)
	if found != nil {
		c.program.links.schemes[item.Pos] = found.declaration.(*ast.Security)
	}
}

// findOfKind returns the declaration behind a name, or nil after reporting that it is unknown
// or of another kind.
func (c *Checker) findOfKind(pos token.Pos, name string, expected symbolKind) *symbol {
	found := c.symbols.find(name)
	if found == nil {
		c.report(pos, ErrUnknownName, name)
		return nil
	}
	if found.kind != expected {
		c.report(pos, ErrWrongKind, name, found.kind, expected)
		return nil
	}
	return found
}

// declaredUse is where a middleware is already applied to a block.
type declaredUse struct {
	level string
	pos   token.Pos
}

// resolveUses looks up the middleware of every use line, from the outermost level inwards so
// that each block knows what already applies to it.
func (c *Checker) resolveUses() {
	var fromService map[string]declaredUse
	for _, service := range c.program.services {
		applied := c.resolveBlockUses(&service.Block, describe("service", service.Name), nil)
		if service == c.program.service() {
			fromService = applied
		}
	}
	for _, resource := range c.program.resources {
		level := describe("resource", resource.Name)
		fromResource := c.resolveBlockUses(&resource.Block, level, fromService)
		for index := range resource.Endpoints {
			endpoint := &resource.Endpoints[index]
			c.resolveBlockUses(&endpoint.Block, describe("endpoint", endpoint.Name), fromResource)
		}
	}
}

// resolveBlockUses resolves the use lines of one block and returns what applies inside it.
func (c *Checker) resolveBlockUses(
	block *ast.Block, level string, broader map[string]declaredUse,
) map[string]declaredUse {
	applied := maps.Clone(broader)
	if applied == nil {
		applied = map[string]declaredUse{}
	}
	for _, use := range block.Uses {
		c.resolveUse(use)
		if c.program.links.uses[use.Pos] == nil {
			continue
		}
		if first, taken := applied[use.Name]; taken {
			c.report(use.Pos, ErrRepeatedMiddleware, use.Name, first.level, c.positionOf(first.pos))
			continue
		}
		applied[use.Name] = declaredUse{level, use.Pos}
	}
	return applied
}

// resolveUse links one use line.
func (c *Checker) resolveUse(use ast.Use) {
	found := c.findOfKind(use.Pos, use.Name, MIDDLEWARE_SYMBOL)
	if found != nil {
		c.program.links.uses[use.Pos] = found.declaration.(*ast.Message)
	}
}

// resolveYields looks up the error of every yields line.
func (c *Checker) resolveYields() {
	for _, block := range c.program.blocks() {
		for _, yield := range block.Yields {
			c.resolveYield(yield)
		}
	}
}

// resolveYield links one yields line.
func (c *Checker) resolveYield(yield ast.Yield) {
	if found := c.findOfKind(yield.Pos, yield.Name, ERROR_SYMBOL); found != nil {
		c.program.links.yields[yield.Pos] = found
	}
}

// checkValidationFields checks the shape of every custom validation declaration.
func (c *Checker) checkValidationFields() {
	for _, block := range c.program.validations {
		for index := range block.Fields {
			field := &block.Fields[index]
			c.checkValidationFieldType(field)
			c.checkValidationFieldNotRequired(field)
			c.checkAppliesTo(field)
		}
	}
}

// checkValidationFieldType also drops a rejected type, so no later rule builds on it.
func (c *Checker) checkValidationFieldType(field *ast.Field) {
	resolved := c.program.links.fieldTypes[field]
	if resolved == nil || isScalarOrScalarList(resolved) {
		return
	}
	c.report(field.Type.Pos, ErrValidationFieldType, field.Name, field.Type.String())
	delete(c.program.links.fieldTypes, field)
}

// isScalarOrScalarList reports whether a type is a scalar or a list of them.
func isScalarOrScalarList(resolved *resolvedType) bool {
	if resolved.kind == LIST_KIND {
		resolved = resolved.elem
	}
	return resolved.kind == SCALAR_KIND
}

// checkValidationFieldNotRequired rejects "!", which means nothing on a declaration.
func (c *Checker) checkValidationFieldNotRequired(field *ast.Field) {
	if field.Required {
		c.report(field.Pos, ErrValidationFieldRequired, field.Name)
	}
}

// checkAppliesTo checks the applies_to list when there is one.
func (c *Checker) checkAppliesTo(field *ast.Field) {
	appliesTo := findProperty(field.Properties, APPLIES_TO_KEY)
	if appliesTo == nil {
		return
	}
	if problem := appliesToProblem(appliesTo.Value); problem != "" {
		c.report(appliesTo.Value.Pos, ErrInvalidApplyTo, problem)
	}
}

// appliesToProblem says what is wrong with an applies_to value, or returns "".
func appliesToProblem(value ast.Value) string {
	if !value.IsList || len(value.Items) == 0 {
		return targetListProblem
	}
	for _, item := range value.Items {
		if _, known := validation.ParseTargets(item.Text); !isIdent(item) || !known {
			return fmt.Sprintf(unknownTargetProblem, item.String(), strings.Join(scalarNames, ", "))
		}
	}
	return ""
}

// checkMiddlewareFields checks the type of every middleware parameter.
func (c *Checker) checkMiddlewareFields() {
	for _, middleware := range c.program.middlewares {
		for index := range middleware.Fields {
			c.checkMiddlewareFieldType(&middleware.Fields[index])
		}
	}
}

// checkMiddlewareFieldType also drops a rejected type, so no later rule builds on it.
func (c *Checker) checkMiddlewareFieldType(field *ast.Field) {
	resolved := c.program.links.fieldTypes[field]
	if resolved == nil || isMiddlewareType(resolved) {
		return
	}
	c.report(field.Type.Pos, ErrMiddlewareFieldType, field.Name, field.Type.String())
	delete(c.program.links.fieldTypes, field)
}

// isMiddlewareType reports whether a value of the type can be written in a use line.
func isMiddlewareType(resolved *resolvedType) bool {
	return resolved.kind == ENUM_KIND || isScalarOrScalarList(resolved)
}
