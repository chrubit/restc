// SPDX-License-Identifier: GPL-3.0-or-later

package codegen

import (
	"fmt"
	"io"
	"path"

	"github.com/chrubit/restc/plugin"
)

// printDiagnostics writes what a plugin has to say.
func printDiagnostics(output io.Writer, pluginID string, diagnostics []plugin.Diagnostic) {
	for _, diagnostic := range diagnostics {
		location := ""
		if position := diagnostic.Pos; position != nil {
			location = fmt.Sprintf("%s:%d:%d: ", position.File, position.Line, position.Column)
		}
		fmt.Fprintf(output, "%s%s: [%s] %s\n", location, diagnostic.Severity, pluginID, diagnostic.Message)
	}
}

// printSummary writes what applying a plan did.
func printSummary(output io.Writer, planned changePlan) {
	changes := "unchanged"
	if planned.hasDrift() {
		changes = fmt.Sprintf("%d written, %d removed, %d unchanged",
			planned.writeCount(), len(planned.extra), len(planned.files)-planned.writeCount())
	}
	fmt.Fprintf(output, "%s: %s (%s) -> %s\n",
		label(planned.target), fileCount(len(planned.files)), changes, planned.target.output.name)
}

// reportDrift writes how every output differs from the disk, and returns ErrOutputDrift when
// any of them does.
func reportDrift(plans []changePlan, stdout, stderr io.Writer) error {
	drifted := 0
	for _, planned := range plans {
		if !planned.hasDrift() {
			fmt.Fprintf(stdout, "%s: up to date (%s)\n", label(planned.target), fileCount(len(planned.files)))
			continue
		}
		drifted++
		printDrift(stderr, planned)
	}
	if drifted > 0 {
		return ErrOutputDrift
	}
	return nil
}

// printDrift writes the differing paths of one output and counts them.
func printDrift(output io.Writer, planned changePlan) {
	directory := planned.target.output.name
	printPaths(output, "changed", directory, planned.changed)
	printPaths(output, "missing", directory, planned.missing)
	printPaths(output, "extra", directory, planned.extra)
	fmt.Fprintf(output, "%s: %d changed, %d missing, %d extra\n",
		directory, len(planned.changed), len(planned.missing), len(planned.extra))
}

// printPaths writes one line for each path of a kind of difference.
func printPaths(output io.Writer, kind, directory string, names []string) {
	for _, name := range names {
		fmt.Fprintf(output, "%s: %s\n", kind, path.Join(directory, name))
	}
}

// label names one plugin of one build in a summary.
func label(described target) string {
	return fmt.Sprintf("%s %s", described.job.Role, described.plugin.ID)
}

// fileCount writes a number of files.
func fileCount(count int) string {
	if count == 1 {
		return "1 file"
	}
	return fmt.Sprintf("%d files", count)
}
