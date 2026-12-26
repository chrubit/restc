// SPDX-License-Identifier: GPL-3.0-or-later

package command

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/chrubit/restc/internal/inspector"
)

const (
	// listedChoices is the most choices an error lists in full.
	listedChoices = 12

	// suggestedChoices is how many of the closest ones it lists beyond that.
	suggestedChoices = 5
)

// checkFilterValues requires every filter value to be one the schema knows.
func checkFilterValues(index *inspector.Index, filters map[string]string) error {
	for _, name := range slices.Sorted(maps.Keys(filters)) {
		if name == inspector.PATH_FILTER {
			if !strings.HasPrefix(filters[name], "/") {
				return fmt.Errorf("%w: --%s %q must start with a slash", ErrInvalidFilterValue, name, filters[name])
			}
			continue
		}
		choices, restricted := index.Choices(name)
		if !restricted {
			continue
		}
		if err := checkChoice(ErrInvalidFilterValue, name, filters[name], choices); err != nil {
			return err
		}
	}
	return nil
}

// checkChoice lists the choices, or the closest ones when there are many.
func checkChoice(sentinel error, flag, value string, choices []string) error {
	switch {
	case slices.Contains(choices, value):
		return nil
	case len(choices) == 0:
		return fmt.Errorf("%w: --%s %q, and the schema has nothing it could name", sentinel, flag, value)
	case len(choices) <= listedChoices:
		return fmt.Errorf("%w: --%s %q, expected one of %s", sentinel, flag, value, strings.Join(choices, ", "))
	default:
		closest := closestTo(value, choices)[:suggestedChoices]
		return fmt.Errorf("%w: --%s %q, the closest are %s", sentinel, flag, value, strings.Join(closest, ", "))
	}
}

// closestTo orders the choices by how few edits they are from the value.
func closestTo(value string, choices []string) []string {
	lowered := strings.ToLower(value)
	return slices.SortedStableFunc(slices.Values(choices), func(left, right string) int {
		return cmp.Compare(editDistance(lowered, strings.ToLower(left)), editDistance(lowered, strings.ToLower(right)))
	})
}

// editDistance is the number of insertions, deletions and substitutions between two texts.
func editDistance(left, right string) int {
	previous := make([]int, len(right)+1)
	for column := range previous {
		previous[column] = column
	}
	for row := 1; row <= len(left); row++ {
		current := make([]int, len(right)+1)
		current[0] = row
		for column := 1; column <= len(right); column++ {
			substitution := previous[column-1]
			if left[row-1] != right[column-1] {
				substitution++
			}
			current[column] = min(substitution, previous[column]+1, current[column-1]+1)
		}
		previous = current
	}
	return previous[len(right)]
}
