// SPDX-License-Identifier: GPL-3.0-or-later

package checker

// Severity says whether a diagnostic fails the run.
type Severity int

// ERROR rejects the program. WARNING is printed and nothing else.
const (
	ERROR Severity = iota
	WARNING
)

// Rule is one thing the checker can report. Each is a single shared value, so errors.Is
// tells them apart.
type Rule struct {
	summary string

	// detail is a format string for the specifics; empty when there are none.
	detail   string
	severity Severity
}

// Error returns the short summary shared by every report of the rule.
func (r *Rule) Error() string { return r.summary }

// Severity tells whether breaking the rule rejects the program.
func (r *Rule) Severity() Severity { return r.severity }

// newError declares a rule that rejects the program.
func newError(summary, detail string) *Rule {
	return &Rule{summary: summary, detail: detail, severity: ERROR}
}

// newWarning declares a rule that only informs.
func newWarning(summary, detail string) *Rule {
	return &Rule{summary: summary, detail: detail, severity: WARNING}
}
