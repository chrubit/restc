// SPDX-License-Identifier: GPL-3.0-or-later

package command

// tokenizeName is the name of the tokenize command.
const tokenizeName = "tokenize"

// tokenizeUsage is the help text of the tokenize command.
const tokenizeUsage = `Usage: restc tokenize [--dir <path>] [--format text|json]

Print the tokens of the schema files.

  --dir <path>          directory of the .rsl files (default ".")
  --format text|json    output format (default "text")
`

// tokenizeCommand describes "restc tokenize".
func tokenizeCommand() command {
	return command{name: tokenizeName, summary: "print the tokens of a schema", usage: tokenizeUsage, run: runTokenize}
}

// runTokenize lexes a directory and prints the tokens, unless a file has an illegal one.
func runTokenize(env environment, args []string) error {
	arguments, err := parseSchemaArguments(tokenizeName, false, args)
	if err != nil {
		return err
	}
	lexed, err := lexDirectory(arguments.directory)
	if err != nil {
		return schemaReadFailure(err)
	}

	if found := lexed.lexicalProblems(); len(found) > 0 {
		found.print(env.stderr, false)
		return schemaFailure(nil)
	}

	if arguments.format == jsonFormat {
		return writeJSON(env.stdout, newTokenDump(lexed))
	}
	return printTokenDump(env.stdout, lexed)
}
