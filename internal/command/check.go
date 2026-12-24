// SPDX-License-Identifier: GPL-3.0-or-later

package command

import (
	"fmt"
	"io"

	"github.com/chrubit/restc/internal/checker"
	"github.com/chrubit/restc/internal/parser"
	"github.com/chrubit/restc/internal/token"
)

// checkName is the name of the check command.
const checkName = "check"

// checkUsage is the help text of the check command.
const checkUsage = `Usage: restc check [--dir <path>] [--format text|json] [--strict]

Check the schema files of a directory as one program.

  --dir <path>          directory of the .rsl files (default ".")
  --format text|json    output format (default "text")
  --strict              fail on warnings
`

// checkCommand describes "restc check".
func checkCommand() command {
	return command{name: checkName, summary: "check a schema", usage: checkUsage, run: runCheck}
}

// runCheck checks one directory and reports in the chosen format.
func runCheck(env environment, args []string) error {
	arguments, err := parseSchemaArguments(checkName, true, args)
	if err != nil {
		return err
	}
	schema, err := checkDirectory(env.ctx, arguments.directory)
	if err != nil {
		return schemaReadFailure(err)
	}

	if arguments.format == jsonFormat {
		return writeCheckReport(env.stdout, schema.problems, arguments.strict)
	}
	return printCheckResult(env, schema.problems, arguments.strict)
}

// printCheckResult prints the problems, and OK for an accepted schema.
func printCheckResult(env environment, found problems, strict bool) error {
	found.print(env.stderr, strict)
	if found.fail(strict) {
		return schemaFailure(nil)
	}
	_, err := fmt.Fprintln(env.stdout, successMessage)
	return err
}

// successMessage is what check prints for an accepted schema.
const successMessage = "OK"

// strictMark ends the summary line when --strict is what failed the run.
const strictMark = " (strict)"

// problem is one syntax error or checker diagnostic.
type problem struct {
	warning  bool
	summary  string
	detail   string
	position token.Position

	// line is the printed form.
	line string
}

// problems are in the order they are shown.
type problems []problem

// syntaxProblem describes an error of the lexer or the parser.
func syntaxProblem(failure *parser.Error) problem {
	return problem{summary: failure.Message, position: failure.Position, line: failure.Error()}
}

// semanticProblems describes the diagnostics of the checker.
func semanticProblems(diagnostics checker.Diagnostics) problems {
	var found problems
	for _, diagnostic := range diagnostics {
		found = append(found, problem{
			warning:  diagnostic.IsWarning(),
			summary:  diagnostic.Rule.Error(),
			detail:   diagnostic.Detail,
			position: diagnostic.Position,
			line:     diagnostic.Error(),
		})
	}
	return found
}

// count returns how many of the problems are errors and how many are warnings.
func (found problems) count() (errorCount, warningCount int) {
	for _, item := range found {
		if item.warning {
			warningCount++
			continue
		}
		errorCount++
	}
	return errorCount, warningCount
}

// fail reports whether the problems reject the schema. With strict, a warning does too.
func (found problems) fail(strict bool) bool {
	errorCount, warningCount := found.count()
	return errorCount > 0 || (strict && warningCount > 0)
}

// print writes every problem and then the summary line. It writes nothing when there are none.
func (found problems) print(output io.Writer, strict bool) {
	if len(found) == 0 {
		return
	}
	for _, item := range found {
		fmt.Fprintln(output, item.line)
	}

	errorCount, warningCount := found.count()
	summary := countOf(errorCount, "error") + ", " + countOf(warningCount, "warning")
	if errorCount == 0 && found.fail(strict) {
		summary += strictMark
	}
	fmt.Fprintln(output, summary)
}

// countOf writes a count with its noun, in the plural when needed.
func countOf(count int, noun string) string {
	if count == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", count, noun)
}
