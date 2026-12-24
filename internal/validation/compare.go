// SPDX-License-Identifier: GPL-3.0-or-later

package validation

import (
	"cmp"
	"time"
)

// compare orders two values of one type. The second result is false when they have no order.
func compare(left, right any, target Target) (int, bool) {
	switch target {
	case DATE:
		return compareTimes(left, right, time.DateOnly)
	case TIMESTAMP:
		return compareTimes(left, right, time.RFC3339)
	}

	switch typed := left.(type) {
	case int64:
		other, matches := right.(int64)
		return cmp.Compare(typed, other), matches
	case uint64:
		other, matches := right.(uint64)
		return cmp.Compare(typed, other), matches
	case float64:
		other, matches := right.(float64)
		return cmp.Compare(typed, other), matches
	default:
		return 0, false
	}
}

// compareTimes compares instants rather than text, so time zone offsets are respected.
func compareTimes(left, right any, layout string) (int, bool) {
	leftText, _ := left.(string)
	rightText, _ := right.(string)
	leftTime, leftErr := time.Parse(layout, leftText)
	rightTime, rightErr := time.Parse(layout, rightText)
	if leftErr != nil || rightErr != nil {
		return 0, false
	}
	return leftTime.Compare(rightTime), true
}
