// SPDX-License-Identifier: GPL-3.0-or-later

package command

import (
	"fmt"
	"io"
	"text/tabwriter"
)

// helpUsage is the help text of the help command.
const helpUsage = `Usage: restc help [command]

Show the commands, or how to use one of them.
`

// rootUsageHeader opens the help text that lists the commands.
const rootUsageHeader = `restc checks .rsl schemas and generates code from them.

Usage: restc <command> [arguments]

Commands:
`

// rootUsageFooter closes the help text that lists the commands.
const rootUsageFooter = `
Run "restc help <command>" for the details of a command.
`

// helpCommand describes "restc help".
func helpCommand() command {
	return command{name: helpCommandName, summary: "show how to use restc", usage: helpUsage, run: runHelp}
}

// runHelp prints the usage of the command named by args, or the list of commands.
func runHelp(env environment, args []string) error {
	flags := newFlagSet(helpCommandName)
	if err := parseFlags(flags, args); err != nil {
		return flagFailure(err)
	}

	words := flags.Args()
	if len(words) == 0 {
		printRootUsage(env.stdout)
		return nil
	}

	found, _, rest, err := findCommand(rootCommands(), words)
	if err != nil {
		return usageFailure(err)
	}
	if len(rest) > 0 {
		return usageFailure(unknownCommand(words))
	}
	printUsage(env.stdout, found)
	return nil
}

// printUsage writes the help text of one command.
func printUsage(output io.Writer, described command) {
	fmt.Fprint(output, described.usage)
}

// printRootUsage writes the list of commands.
func printRootUsage(output io.Writer) {
	fmt.Fprint(output, rootUsageHeader)

	table := tabwriter.NewWriter(output, 0, 0, 2, ' ', 0)
	for _, listed := range rootCommands() {
		fmt.Fprintf(table, "  %s\t%s\n", listed.name, listed.summary)
	}
	table.Flush()

	fmt.Fprint(output, rootUsageFooter)
}
