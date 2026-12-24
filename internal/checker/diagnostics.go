// SPDX-License-Identifier: GPL-3.0-or-later

package checker

import (
	"cmp"
	"errors"
	"slices"
	"strings"

	"github.com/chrubit/restc/internal/token"
)

// warningLabel sets warnings apart from errors in printed output.
const warningLabel = "warning: "

// Diagnostic is one reported problem. It is an error, and errors.Is matches it against its
// Rule.
type Diagnostic struct {
	Position token.Position
	Rule     *Rule

	// Detail names what is wrong in this case; empty when the rule says it all.
	Detail string
}

// Error returns the printed form: file:line:column: summary: detail.
func (d Diagnostic) Error() string {
	text := d.Position.String() + ": "
	if d.IsWarning() {
		text += warningLabel
	}
	text += d.Rule.summary
	if d.Detail != "" {
		text += ": " + d.Detail
	}
	return text
}

// Unwrap returns the Rule that was broken.
func (d Diagnostic) Unwrap() error { return d.Rule }

// IsWarning reports whether the problem leaves the program usable.
func (d Diagnostic) IsWarning() bool { return d.Rule.severity == WARNING }

// Diagnostics is a list of problems, as returned by Checker.Diagnostics.
type Diagnostics []Diagnostic

// Err joins the errors into one, or returns nil when there are only warnings or nothing.
func (diagnostics Diagnostics) Err() error {
	var failures []error
	for _, diagnostic := range diagnostics {
		if !diagnostic.IsWarning() {
			failures = append(failures, diagnostic)
		}
	}
	return errors.Join(failures...)
}

// HasErrors reports whether any item is an error.
func (diagnostics Diagnostics) HasErrors() bool {
	return diagnostics.Err() != nil
}

// sortedUnique returns a sorted copy without repeats, since two rules or two usages can
// report the same problem.
func sortedUnique(diagnostics Diagnostics) Diagnostics {
	sorted := slices.Clone(diagnostics)
	slices.SortStableFunc(sorted, compareDiagnostics)
	return slices.Compact(sorted)
}

// compareDiagnostics orders by place first and text second, so output is stable.
func compareDiagnostics(left, right Diagnostic) int {
	return cmp.Or(
		strings.Compare(left.Position.File, right.Position.File),
		cmp.Compare(left.Position.Line, right.Position.Line),
		cmp.Compare(left.Position.Column, right.Position.Column),
		strings.Compare(left.Rule.summary, right.Rule.summary),
		strings.Compare(left.Detail, right.Detail),
	)
}
