// SPDX-License-Identifier: GPL-3.0-or-later

package checker

import (
	"fmt"
	"slices"

	"github.com/chrubit/restc/internal/ast"
	"github.com/chrubit/restc/internal/validation"
)

// writtenValidation keeps the key as the author wrote it, which may be an alias.
type writtenValidation struct {
	property ast.Property
	rule     validation.Validation
}

// checkFieldValidations checks every validation of a field, then them against each other.
func (c *Checker) checkFieldValidations(field *ast.Field) {
	var written []writtenValidation
	for _, property := range firstProperties(field.Properties) {
		if slices.Contains(checkerFieldKeys, property.Key) {
			continue
		}
		if rule, valid := c.checkFieldValidation(field, property); valid {
			written = append(written, writtenValidation{property, rule})
		}
	}
	c.checkValidationsConsistent(field, written)
}

// checkFieldValidation returns the validation one property asks for. The result is false when
// it cannot be used.
func (c *Checker) checkFieldValidation(field *ast.Field, property ast.Property) (validation.Validation, bool) {
	if !c.validations.Has(property.Key) {
		c.report(property.Pos, ErrUnknownValidation, property.Key, field.Type.String())
		return validation.Validation{}, false
	}

	fieldType := c.program.links.fieldTypes[field]
	if fieldType == nil || c.isBrokenValidation(property.Key) {
		return validation.Validation{}, false
	}

	definition, level, found := c.findValidation(property.Key, fieldType)
	if !found {
		c.report(property.Pos, ErrUnknownValidation, property.Key, field.Type.String())
		return validation.Validation{}, false
	}

	argument, valid := c.checkArgument(definition, leafType(fieldType), property)
	rule := validation.Validation{Name: definition.Name, Level: level, Value: argument, Custom: definition.Custom}
	return rule, valid
}

// isBrokenValidation reports a custom validation whose declaration has errors.
func (c *Checker) isBrokenValidation(name string) bool {
	definition, found := c.validations.Find(name, validation.ALL_TARGET)
	return found && definition.Param == validation.ANY_PARAM
}

// findValidation prefers the list or map meaning of a name over the item one, so min_list_elements
// and similar apply to the collection.
func (c *Checker) findValidation(name string, fieldType *resolvedType) (validation.Definition, validation.Level, bool) {
	if fieldType.kind == LIST_KIND {
		if definition, found := c.validations.Find(name, validation.LIST); found {
			return definition, validation.LIST_LEVEL, true
		}
	}
	if fieldType.kind == MAP_KIND {
		if definition, found := c.validations.Find(name, validation.MAP); found {
			return definition, validation.MAP_LEVEL, true
		}
	}
	definition, found := c.validations.Find(name, elementTarget(fieldType))
	return definition, validation.ELEMENT_LEVEL, found
}

// leafType strips lists and maps, giving the type that element validations apply to.
func leafType(fieldType *resolvedType) *resolvedType {
	for fieldType.kind == LIST_KIND || fieldType.kind == MAP_KIND {
		fieldType = fieldType.elem
	}
	return fieldType
}

// elementTarget returns the validation target of the leaf type, or zero for messages and
// unions, which take none.
func elementTarget(fieldType *resolvedType) validation.Target {
	switch leaf := leafType(fieldType); leaf.kind {
	case SCALAR_KIND:
		return validation.ScalarTarget(leaf.name)
	case ENUM_KIND:
		return validation.ENUM
	default:
		return 0
	}
}

// checkArgument converts and checks the argument of a validation.
func (c *Checker) checkArgument(
	definition validation.Definition, leaf *resolvedType, property ast.Property,
) (any, bool) {
	if !c.checkListNotEmpty(property.Key, property.Value) {
		return nil, false
	}

	expected := argumentType(definition, leaf)
	argument, matches := convertLiteral(property.Value, expected)
	if !matches {
		problem := fmt.Sprintf(argumentTypeProblem, typeText(expected), property.Value.String())
		c.report(property.Value.Pos, ErrInvalidValidationValue, property.Key, problem)
		return nil, false
	}
	return argument, c.checkArgumentLimits(definition, property, argument)
}

// argumentType builds the type the argument must have. An enum field compares with enum values.
func argumentType(definition validation.Definition, leaf *resolvedType) *resolvedType {
	scalar, isList := definition.ArgumentType(leaf.name)
	item := &resolvedType{kind: SCALAR_KIND, name: scalar}
	if leaf.kind == ENUM_KIND && scalar == leaf.name {
		item = leaf
	}
	if isList {
		return &resolvedType{kind: LIST_KIND, elem: item}
	}
	return item
}

// checkArgumentLimits rejects arguments of the right type that make no sense.
func (c *Checker) checkArgumentLimits(
	definition validation.Definition, property ast.Property, argument any,
) bool {
	if definition.Param == validation.PATTERN_PARAM {
		return c.checkPattern(property, argument.(string))
	}
	if !definition.AcceptsArgument(argument) {
		problem := argumentProblem(definition.Param, argument)
		c.report(property.Value.Pos, ErrInvalidValidationValue, property.Key, problem)
		return false
	}
	return true
}

// argumentProblem says what an argument of this kind should have been.
func argumentProblem(param validation.ParamKind, argument any) string {
	switch param {
	case validation.CHARACTERS_PARAM:
		return nonEmptyArgumentProblem
	case validation.CHARACTER_PARAM:
		return singleCharacterProblem
	case validation.FORMAT_PARAM:
		return fmt.Sprintf(formatNameProblem, argument)
	default:
		return trueArgumentProblem
	}
}

// checkPattern rejects a regular expression that does not compile.
func (c *Checker) checkPattern(property ast.Property, source string) bool {
	if err := validation.CheckPattern(source); err != nil {
		c.report(property.Value.Pos, ErrInvalidPattern, source, err.Error())
		return false
	}
	return true
}

// checkValidationsConsistent records the validations of a field and reports the ones that
// contradict each other.
func (c *Checker) checkValidationsConsistent(field *ast.Field, written []writtenValidation) {
	rules := make([]validation.Validation, len(written))
	for index, entry := range written {
		rules[index] = entry.rule
	}
	if len(rules) == 0 {
		return
	}
	c.program.values.validations[field] = rules

	target := elementTarget(c.program.links.fieldTypes[field])
	for _, conflict := range validation.Consistent(rules, target) {
		first, second := written[conflict.First].property, written[conflict.Second].property
		c.report(second.Pos, ErrValidationConflict, second.Key, first.Key)
		c.program.values.conflicting[field] = true
	}
}
