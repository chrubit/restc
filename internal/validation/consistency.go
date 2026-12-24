// SPDX-License-Identifier: GPL-3.0-or-later

package validation

import "slices"

// Conflict is a pair of indexes into the checked list, the earlier one first.
type Conflict struct {
	First, Second int
}

// exclusivePairs cannot be used together on one field: one repeats or defeats the other.
var exclusivePairs = [][2]string{
	{GT, MIN},
	{LT, MAX},
	{LEN, MIN},
	{LEN, MAX},
	{LIST_ELEMENTS, MIN_LIST_ELEMENTS},
	{LIST_ELEMENTS, MAX_LIST_ELEMENTS},
	{MAP_ENTRIES, MIN_MAP_ENTRIES},
	{MAP_ENTRIES, MAX_MAP_ENTRIES},
	{EQ, NEQ},
	{EQ, MIN},
	{EQ, MAX},
	{EQ, GT},
	{EQ, LT},
	{EQ, ONEOF},
	{EQ, EQ_IGNORE_CASE},
	{EQ, NEQ_IGNORE_CASE},
	{FORMAT, PATTERN},
}

// orderedPairs lists a lower bound and then its upper bound, which must not cross.
var orderedPairs = [][2]string{
	{MIN, MAX},
	{MIN_LIST_ELEMENTS, MAX_LIST_ELEMENTS},
	{MIN_MAP_ENTRIES, MAX_MAP_ENTRIES},
}

// Consistent returns every pair of validations on one field that contradict each other.
func Consistent(rules []Validation, target Target) []Conflict {
	var conflicts []Conflict
	for second := range rules {
		for first := range second {
			if contradicts(rules[first], rules[second], target) {
				conflicts = append(conflicts, Conflict{first, second})
			}
		}
	}
	return conflicts
}

// contradicts reports whether no sensible field could carry both validations.
func contradicts(first, second Validation, target Target) bool {
	return first.Name == second.Name ||
		isPair(exclusivePairs, first.Name, second.Name) ||
		boundsCross(first, second, target) ||
		rejectsChoice(first, second, target) ||
		rejectsChoice(second, first, target)
}

// isPair reports whether the two names are listed together, in either order.
func isPair(pairs [][2]string, first, second string) bool {
	return slices.Contains(pairs, [2]string{first, second}) || slices.Contains(pairs, [2]string{second, first})
}

// boundsCross reports a lower bound that is above its upper bound.
func boundsCross(first, second Validation, target Target) bool {
	if !isPair(orderedPairs, first.Name, second.Name) {
		return false
	}
	lower, upper := first, second
	if slices.Contains(orderedPairs, [2]string{second.Name, first.Name}) {
		lower, upper = second, first
	}

	// Text bounds and collection sizes are lengths, not values of the field's type.
	if target&TEXT != 0 || lower.Level != ELEMENT_LEVEL {
		target = UINT32
	}
	order, comparable := compare(lower.Value, upper.Value, target)
	return comparable && order > 0
}

// rejectsChoice reports a oneof value that another validation would always refuse.
func rejectsChoice(oneof, other Validation, target Target) bool {
	if oneof.Name != ONEOF || oneof.Level != other.Level {
		return false
	}
	choices, _ := oneof.Value.([]any)
	return slices.ContainsFunc(choices, func(choice any) bool { return !Evaluate(other, target, choice) })
}
