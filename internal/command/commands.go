// SPDX-License-Identifier: GPL-3.0-or-later

package command

import (
	"fmt"
	"strings"
)

// Names of the commands that flags and messages refer to.
const (
	helpCommandName    = "help"
	versionCommandName = "version"
	pluginCommandName  = "plugin"
)

// command is one entry of the command table. A group has subcommands and no run function.
type command struct {
	name    string
	summary string
	usage   string
	run     func(env environment, args []string) error

	subcommands []command
}

// rootCommands lists the commands in the order help shows them.
func rootCommands() []command {
	return []command{
		helpCommand(),
		versionCommand(),
		checkCommand(),
		modelCommand(),
		inspectCommand(),
		astCommand(),
		tokenizeCommand(),
		pluginCommand(),
		buildCommand(),
	}
}

// findCommand follows args through the command table. It returns the command, the words that
// name it, and the arguments left for it.
func findCommand(table []command, args []string) (command, []string, []string, error) {
	var found command
	var path []string

	for len(args) > 0 {
		next, exists := lookUpCommand(table, args[0])
		if !exists {
			break
		}
		found, path, args = next, append(path, args[0]), args[1:]
		table = next.subcommands
		if found.run != nil {
			return found, path, args, nil
		}
	}

	if len(path) == 0 {
		return command{}, nil, nil, unknownCommand(args)
	}
	return found, path, args, nil
}

// lookUpCommand returns the command of the table with the name.
func lookUpCommand(table []command, name string) (command, bool) {
	for _, candidate := range table {
		if candidate.name == name {
			return candidate, true
		}
	}
	return command{}, false
}

// unknownCommand describes a command line that names no command.
func unknownCommand(words []string) error {
	return fmt.Errorf("%w: %q; run %q for the commands", ErrUnknownCommand, strings.Join(words, " "), "restc help")
}
