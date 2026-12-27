// SPDX-License-Identifier: GPL-3.0-or-later

package checker

import (
	"slices"
	"strings"

	"github.com/chrubit/restc/internal/ast"
	"github.com/chrubit/restc/internal/validation"
)

// elementRequiringValidations force a list or map to hold something when above zero.
var elementRequiringValidations = []string{
	validation.MIN_LIST_ELEMENTS, validation.LIST_ELEMENTS,
	validation.MIN_MAP_ENTRIES, validation.MAP_ENTRIES,
}

// fieldSeparator divides a message or union from its field in a cycle.
const fieldSeparator = "."

// cycleStep is a message or union, and the field that leads from it to the next one.
type cycleStep struct {
	declaration *ast.Message
	field       *ast.Field
}

// checkConstructibleMessages rejects messages that no finite value can satisfy. Only the
// cycles are reported, since every other such message fails because of one.
func (c *Checker) checkConstructibleMessages() {
	constructible := c.constructibleMessages()
	visited := map[*ast.Message]bool{}
	for _, message := range c.program.messages {
		if !constructible[message] {
			c.checkRequiredChain(message, constructible, visited)
		}
	}
}

// constructibleMessages grows the set until a round adds nothing, so that a message counts
// only when it has a finite value.
func (c *Checker) constructibleMessages() map[*ast.Message]bool {
	constructible := map[*ast.Message]bool{}
	for grown := true; grown; {
		grown = false
		for _, message := range c.program.messages {
			if constructible[message] {
				continue
			}
			if field, _ := c.blockingField(message, constructible); field == nil {
				constructible[message] = true
				grown = true
			}
		}
	}
	return constructible
}

// blockingField returns the first required field that cannot be given a value yet, with the
// message or union it needs, or nil when there is none.
func (c *Checker) blockingField(
	message *ast.Message, constructible map[*ast.Message]bool,
) (*ast.Field, *ast.Message) {
	for index := range message.Fields {
		field := &message.Fields[index]
		if !field.Required {
			continue
		}
		needed := c.neededDeclaration(field)
		if needed != nil && !c.isSatisfiable(needed, constructible) {
			return field, needed
		}
	}
	return nil, nil
}

// neededDeclaration returns the message or union that a value of the field has to hold, or
// nil. A list or map needs none when it can be empty.
func (c *Checker) neededDeclaration(field *ast.Field) *ast.Message {
	fieldType := c.program.links.fieldTypes[field]
	if fieldType == nil {
		return nil
	}
	if fieldType.kind == LIST_KIND || fieldType.kind == MAP_KIND {
		if !c.requiresElements(field) {
			return nil
		}
		fieldType = fieldType.elem
	}
	return fieldType.declaration
}

// requiresElements reports a list or map that cannot be empty.
func (c *Checker) requiresElements(field *ast.Field) bool {
	return slices.ContainsFunc(c.program.values.validations[field], func(rule validation.Validation) bool {
		count, _ := rule.Value.(uint64)
		return count > 0 && slices.Contains(elementRequiringValidations, rule.Name)
	})
}

// isSatisfiable reports whether a message, or some member of a union, is constructible. A
// union without usable members is already reported.
func (c *Checker) isSatisfiable(needed *ast.Message, constructible map[*ast.Message]bool) bool {
	if needed.Kind != ast.UNION {
		return constructible[needed]
	}
	members := c.memberFields(needed)
	return len(members) == 0 || slices.ContainsFunc(members, func(member *ast.Field) bool {
		return constructible[c.program.links.fieldTypes[member].declaration]
	})
}

// memberFields returns the members of a union that name a message.
func (c *Checker) memberFields(union *ast.Message) []*ast.Field {
	var members []*ast.Field
	for index := range union.Fields {
		if c.program.links.fieldTypes[&union.Fields[index]] != nil {
			members = append(members, &union.Fields[index])
		}
	}
	return members
}

// checkRequiredChain follows what a message cannot be given until it reaches a visited
// declaration, and reports the cycle when the chain closed one.
func (c *Checker) checkRequiredChain(
	start *ast.Message, constructible, visited map[*ast.Message]bool,
) {
	var chain []cycleStep
	current := start
	for !visited[current] {
		visited[current] = true
		field, next := c.blockingStep(current, constructible)
		chain = append(chain, cycleStep{current, field})
		current = next
	}

	loopStart := slices.IndexFunc(chain, func(step cycleStep) bool { return step.declaration == current })
	if loopStart >= 0 {
		c.reportRequiredCycle(chain[loopStart:])
	}
}

// blockingStep returns the next step of a chain. The declaration must be unsatisfiable, so
// for a union any member leads on.
func (c *Checker) blockingStep(
	declaration *ast.Message, constructible map[*ast.Message]bool,
) (*ast.Field, *ast.Message) {
	if declaration.Kind != ast.UNION {
		return c.blockingField(declaration, constructible)
	}
	member := c.memberFields(declaration)[0]
	return member, c.program.links.fieldTypes[member].declaration
}

// reportRequiredCycle reports a cycle at the message of it that is declared first, naming
// every step.
func (c *Checker) reportRequiredCycle(loop []cycleStep) {
	for _, message := range c.program.messages {
		index := slices.IndexFunc(loop, func(step cycleStep) bool { return step.declaration == message })
		if index >= 0 {
			loop = slices.Concat(loop[index:], loop[:index])
			break
		}
	}

	names := make([]string, 0, len(loop)+1)
	for _, step := range loop {
		names = append(names, step.declaration.Name+fieldSeparator+step.field.Name)
	}
	first := loop[0].declaration
	names = append(names, first.Name)

	c.report(first.Pos, ErrUnconstructibleMessage,
		first.Name, loop[0].field.Name, first.Name, strings.Join(names, cycleSeparator))
}
