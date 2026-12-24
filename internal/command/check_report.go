// SPDX-License-Identifier: GPL-3.0-or-later

package command

import "io"

// The severities of the check report.
const (
	errorSeverity   = "error"
	warningSeverity = "warning"
)

// checkReport is the JSON form of the check command.
type checkReport struct {
	// OK is true exactly when the command succeeds.
	OK          bool               `json:"ok"`
	Errors      int                `json:"errors"`
	Warnings    int                `json:"warnings"`
	Diagnostics []reportDiagnostic `json:"diagnostics"`
}

// reportDiagnostic is one problem in the report.
type reportDiagnostic struct {
	Severity string       `json:"severity"`
	Summary  string       `json:"summary"`
	Detail   string       `json:"detail,omitempty"`
	Pos      positionView `json:"pos"`
}

// writeCheckReport writes the whole report, for success and failure alike.
func writeCheckReport(output io.Writer, found problems, strict bool) error {
	if err := writeJSON(output, newCheckReport(found, strict)); err != nil {
		return err
	}
	if found.fail(strict) {
		return schemaFailure(nil)
	}
	return nil
}

// newCheckReport describes the problems.
func newCheckReport(found problems, strict bool) checkReport {
	errorCount, warningCount := found.count()
	report := checkReport{
		OK:          !found.fail(strict),
		Errors:      errorCount,
		Warnings:    warningCount,
		Diagnostics: []reportDiagnostic{},
	}
	for _, item := range found {
		report.Diagnostics = append(report.Diagnostics, reportDiagnostic{
			Severity: severityOf(item),
			Summary:  item.summary,
			Detail:   item.detail,
			Pos:      newPositionView(item.position),
		})
	}
	return report
}

// severityOf names how serious a problem is.
func severityOf(item problem) string {
	if item.warning {
		return warningSeverity
	}
	return errorSeverity
}
