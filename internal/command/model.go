// SPDX-License-Identifier: GPL-3.0-or-later

package command

import "fmt"

// modelName is the name of the model command.
const modelName = "model"

// modelUsage is the help text of the model command.
const modelUsage = `Usage: restc model [--dir <path>] --format json

Check a schema and print the model that plugins receive.

  --dir <path>     directory of the .rsl files (default ".")
  --format json    output format; the model has no text form, so it is required
`

// modelCommand describes "restc model".
func modelCommand() command {
	return command{name: modelName, summary: "print the checked model", usage: modelUsage, run: runModel}
}

// runModel prints the model of an accepted schema.
func runModel(env environment, args []string) error {
	arguments, err := parseSchemaArguments(modelName, false, args)
	if err != nil {
		return err
	}
	if err := requireModelFormat(arguments); err != nil {
		return usageFailure(err)
	}

	schema, err := checkDirectory(env.ctx, arguments.directory)
	if err != nil {
		return schemaReadFailure(err)
	}
	schema.problems.print(env.stderr, false)
	if schema.problems.fail(false) {
		return schemaFailure(nil)
	}
	return writeJSON(env.stdout, schema.model)
}

// requireModelFormat fails unless JSON was asked for. The default is not accepted, so that a
// text form can be added later without changing what a command line means.
func requireModelFormat(arguments schemaArguments) error {
	if !arguments.formatGiven {
		return fmt.Errorf("%w, such as --format json", ErrMissingOutputFormat)
	}
	if arguments.format != jsonFormat {
		return fmt.Errorf("%w: restc model has only %q", ErrInvalidFormat, jsonFormat)
	}
	return nil
}
