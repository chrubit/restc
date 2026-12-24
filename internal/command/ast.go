// SPDX-License-Identifier: GPL-3.0-or-later

package command

// astName is the name of the ast command.
const astName = "ast"

// astUsage is the help text of the ast command.
const astUsage = `Usage: restc ast [--dir <path>] [--format text|json]

Print the syntax tree of the schema files. The schema is parsed, not checked.

  --dir <path>          directory of the .rsl files (default ".")
  --format text|json    output format (default "text")
`

// astCommand describes "restc ast".
func astCommand() command {
	return command{name: astName, summary: "print the syntax tree of a schema", usage: astUsage, run: runAST}
}

// runAST parses a directory and prints the trees, unless a file has a syntax error.
func runAST(env environment, args []string) error {
	arguments, err := parseSchemaArguments(astName, false, args)
	if err != nil {
		return err
	}

	parsed, err := lexDirectory(arguments.directory)
	if err != nil {
		return schemaReadFailure(err)
	}

	found, err := parsed.parse()
	if err != nil {
		return err
	}

	if len(found) > 0 {
		found.print(env.stderr, false)
		return schemaFailure(nil)
	}

	if arguments.format == jsonFormat {
		return writeJSON(env.stdout, newASTDump(parsed))
	}
	return printASTDump(env.stdout, parsed)
}
