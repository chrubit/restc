// SPDX-License-Identifier: GPL-3.0-or-later

package checker

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/chrubit/restc/internal/ast"
	"github.com/chrubit/restc/internal/token"
)

// namedPosition is a name and where it is written, for rules about repeats.
type namedPosition struct {
	name string
	pos  token.Pos
}

// CheckDeclarations checks what can be judged before following any reference: names,
// repeats and empty declarations. Call it through Check, which sets up the state it needs.
func (c *Checker) CheckDeclarations(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	c.checkTopLevelNames()
	c.checkServiceCount()
	c.checkValidationsBlockCount()
	c.checkFieldNamesUnique()
	c.checkEnumMembersUnique()
	c.checkPropertyKeysUnique()
	c.checkNameStyles()
	c.checkEnumsNotEmpty()
	c.checkUnionsNotEmpty()
	c.checkEndpoints()
	c.checkErrorTypesUnique()
	c.checkValidationNames()
	return nil
}

// checkTopLevelNames checks every declaration against the shared namespace.
func (c *Checker) checkTopLevelNames() {
	for _, declaration := range c.program.declarations {
		c.checkTopLevelName(declaration)
	}
}

// checkTopLevelName reports a reserved or repeated name, never both.
func (c *Checker) checkTopLevelName(declaration ast.Declaration) {
	name, kind, pos := describeDeclaration(declaration)
	if reservedAs := c.reservedAs(declaration); reservedAs != "" {
		c.report(pos, ErrReservedName, name, reservedAs)
		return
	}

	first := c.symbols.findColliding(name)
	if first.declaration == declaration {
		return
	}
	// A second service is already reported by checkServiceCount.
	if kind == SERVICE_SYMBOL && first.kind == SERVICE_SYMBOL {
		return
	}
	c.report(pos, ErrDuplicateName, name, c.positionOf(first.pos))
}

// reservedAs says which built-in owns the name of the declaration, or "" when none does.
// Overriding a built-in error under its exact name is allowed.
func (c *Checker) reservedAs(declaration ast.Declaration) string {
	name, kind, pos := describeDeclaration(declaration)
	if isScalarSpelling(name) {
		return builtinTypeDescription
	}

	owner := c.symbols.findColliding(name)
	if !owner.builtin || owner.declaration == declaration {
		return ""
	}
	// An override that comes later cannot be the first declaration of this one.
	precedesOverride := kind != ERROR_SYMBOL && pos < owner.pos
	if owner.isUntouchedBuiltin() || owner.name != name || precedesOverride {
		return builtinErrorDescription
	}
	return ""
}

// isScalarSpelling catches any capitalisation of a scalar name, such as String or Uint_32.
func isScalarSpelling(name string) bool {
	squashed := strings.ToLower(strings.ReplaceAll(name, "_", ""))
	return slices.Contains(scalarNames, squashed)
}

// checkServiceCount requires exactly one service.
func (c *Checker) checkServiceCount() {
	if len(c.program.services) == 0 {
		c.report(c.startOfProgram(), ErrMissingService)
		return
	}

	first := c.program.services[0]
	for _, extra := range c.program.services[1:] {
		c.report(extra.Pos, ErrMultipleServices, extra.Name, c.positionOf(first.Pos))
	}
}

// checkValidationsBlockCount allows one validations block.
func (c *Checker) checkValidationsBlockCount() {
	if len(c.program.validations) == 0 {
		return
	}

	first := c.program.validations[0]
	for _, extra := range c.program.validations[1:] {
		c.report(extra.Pos, ErrDuplicateName, validationsBlockName, c.positionOf(first.Pos))
	}
}

// startOfProgram is where problems that belong to no declaration are reported.
func (c *Checker) startOfProgram() token.Pos {
	const startOfFirstFile token.Pos = 1
	return startOfFirstFile
}

// checkFieldNamesUnique rejects repeated fields within one declaration, and for a union also
// repeated messages.
func (c *Checker) checkFieldNamesUnique() {
	declarations := slices.Concat(c.program.messages, c.program.unions, c.program.middlewares)
	for _, declaration := range declarations {
		c.checkNamesUnique(fieldNames(declaration.Fields))
		if declaration.Kind == ast.UNION {
			c.checkMemberMessagesUnique(declaration)
		}
	}
	c.checkNamesUnique(c.validationKeys())
}

// checkMemberMessagesUnique rejects a message that is a member of one union twice.
func (c *Checker) checkMemberMessagesUnique(union *ast.Message) {
	firstByMessage := map[string]token.Pos{}
	for _, member := range union.Fields {
		if !c.namesMessage(member.Type) {
			continue
		}
		first, taken := firstByMessage[member.Type.Name]
		if !taken {
			firstByMessage[member.Type.Name] = member.Pos
			continue
		}
		c.report(member.Pos, ErrRepeatedUnionMember, member.Type.Name, c.positionOf(first))
	}
}

// namesMessage reports a type that is one message, not a list or map of them.
func (c *Checker) namesMessage(reference ast.TypeRef) bool {
	if reference.IsList || reference.Map != nil {
		return false
	}
	found := c.symbols.find(reference.Name)
	return found != nil && found.kind == MESSAGE_SYMBOL
}

// validationKeys lists the name of every custom validation.
func (c *Checker) validationKeys() []namedPosition {
	var keys []namedPosition
	for _, block := range c.program.validations {
		keys = append(keys, fieldNames(block.Fields)...)
	}
	return keys
}

// fieldNames pairs each field name with its position.
func fieldNames(fields []ast.Field) []namedPosition {
	names := make([]namedPosition, len(fields))
	for index, field := range fields {
		names[index] = namedPosition{field.Name, field.Pos}
	}
	return names
}

// checkEnumMembersUnique rejects values of one enum that differ only in underscores or
// capitals: V_2 and V2 are one identifier in some generated languages.
func (c *Checker) checkEnumMembersUnique() {
	for _, enum := range c.program.enums {
		c.checkNamesDistinct(memberNames(enum), enumMemberKey, c.describeCollidingMember)
	}
}

// enumMemberKey ignores where the words split, which not every naming convention keeps.
func enumMemberKey(name string) string {
	return strings.ToLower(strings.ReplaceAll(name, "_", ""))
}

// describeCollidingMember says where the earlier member is and why the two collide.
func (c *Checker) describeCollidingMember(first namedPosition) any {
	return fmt.Sprintf(collidingMemberDescription, c.positionOf(first.pos), first.name)
}

// memberNames pairs each enum value with its position.
func memberNames(enum *ast.Enum) []namedPosition {
	names := make([]namedPosition, len(enum.Members))
	for index, member := range enum.Members {
		names[index] = namedPosition{member.Name, member.Pos}
	}
	return names
}

// checkNamesUnique reports names that repeat in one scope and returns where the repeats are,
// so later rules can skip them.
func (c *Checker) checkNamesUnique(names []namedPosition) map[token.Pos]bool {
	return c.checkNamesDistinct(names, collisionKey, c.describeFirstName)
}

// describeFirstName says where the earlier name is.
func (c *Checker) describeFirstName(first namedPosition) any {
	return c.positionOf(first.pos)
}

// checkNamesDistinct is checkNamesUnique for a scope with its own idea of which names are
// the same.
func (c *Checker) checkNamesDistinct(
	names []namedPosition, keyOf func(string) string, describeFirst func(namedPosition) any,
) map[token.Pos]bool {
	firstByKey := map[string]namedPosition{}
	duplicates := map[token.Pos]bool{}
	for _, named := range names {
		first, taken := firstByKey[keyOf(named.name)]
		if !taken {
			firstByKey[keyOf(named.name)] = named
			continue
		}
		c.report(named.pos, ErrDuplicateName, named.name, describeFirst(first))
		duplicates[named.pos] = true
	}
	return duplicates
}

// checkPropertyKeysUnique rejects a key set twice in any braced list.
func (c *Checker) checkPropertyKeysUnique() {
	for _, properties := range c.program.propertyLists() {
		c.checkKeysUnique(properties)
	}
}

// checkKeysUnique checks one braced list.
func (c *Checker) checkKeysUnique(properties []ast.Property) {
	firstByKey := map[string]token.Pos{}
	for _, property := range properties {
		first, taken := firstByKey[collisionKey(property.Key)]
		if !taken {
			firstByKey[collisionKey(property.Key)] = property.Pos
			continue
		}
		c.report(property.Pos, ErrDuplicateProperty, property.Key, c.positionOf(first))
	}
}

// checkEnumsNotEmpty applies checkEnumNotEmpty to every enum.
func (c *Checker) checkEnumsNotEmpty() {
	for _, enum := range c.program.enums {
		c.checkEnumNotEmpty(enum)
	}
}

// checkEnumNotEmpty rejects an enum with no values, which nothing could be.
func (c *Checker) checkEnumNotEmpty(enum *ast.Enum) {
	if len(enum.Members) == 0 {
		c.report(enum.Pos, ErrEmptyEnum, enum.Name)
	}
}

// checkUnionsNotEmpty applies checkUnionNotEmpty to every union.
func (c *Checker) checkUnionsNotEmpty() {
	for _, union := range c.program.unions {
		c.checkUnionNotEmpty(union)
	}
}

// checkUnionNotEmpty rejects a union with no members, which nothing could be.
func (c *Checker) checkUnionNotEmpty(union *ast.Message) {
	if len(union.Fields) == 0 {
		c.report(union.Pos, ErrEmptyUnion, union.Name)
	}
}

// checkEndpoints checks the endpoints of each resource against each other.
func (c *Checker) checkEndpoints() {
	for _, resource := range c.program.resources {
		duplicates := c.checkNamesUnique(endpointNames(resource))
		c.checkOnePlainEndpointPerRoute(resource, duplicates)
	}
}

// endpointNames pairs each endpoint name with its position.
func endpointNames(resource *ast.Resource) []namedPosition {
	names := make([]namedPosition, len(resource.Endpoints))
	for index, endpoint := range resource.Endpoints {
		names[index] = namedPosition{endpoint.Name, endpoint.Pos}
	}
	return names
}

// checkOnePlainEndpointPerRoute allows one non-action endpoint per path and method, since two
// would share a route.
func (c *Checker) checkOnePlainEndpointPerRoute(resource *ast.Resource, duplicateNames map[token.Pos]bool) {
	firstByRoute := map[plainRoute]ast.Endpoint{}
	for _, endpoint := range resource.Endpoints {
		if endpoint.Action || duplicateNames[endpoint.Pos] {
			continue
		}
		route := plainRoute{writtenPath(&endpoint), endpoint.Method}
		first, taken := firstByRoute[route]
		if !taken {
			firstByRoute[route] = endpoint
			continue
		}
		c.report(endpoint.Pos, ErrDuplicateMethod,
			endpoint.Method, endpoint.Name, first.Name, c.positionOf(first.Pos))
	}
}

// plainRoute tells apart the non-action endpoints of one resource.
type plainRoute struct {
	path   string
	method string
}

// writtenPath is the path of an endpoint below its resource. "/" adds nothing, like no path.
func writtenPath(endpoint *ast.Endpoint) string {
	path := findProperty(endpoint.Properties, PATH_KEY)
	if path == nil || path.Value.Text == pathSeparator {
		return ""
	}
	return path.Value.Text
}
