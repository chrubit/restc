// SPDX-License-Identifier: GPL-3.0-or-later

package command

import (
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/pflag"
)

// pluginUsage is the help text of the plugin group.
const pluginUsage = `Usage: restc plugin <command>

Commands:
  list  list the plugins on PATH

Run "restc help plugin <command>" for the details of a command.
`

// pluginCommand describes "restc plugin" and its subcommands.
func pluginCommand() command {
	return command{
		name:        pluginCommandName,
		summary:     "work with plugins",
		usage:       pluginUsage,
		subcommands: []command{pluginListCommand()},
	}
}

// runGroup handles a command line that stops at a group. The group alone is a usage error,
// since it does nothing by itself.
func runGroup(env environment, group command, path, args []string) error {
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		return usageFailure(unknownCommand(append(path, args[0])))
	}

	flags := newFlagSet(group.name)
	err := parseFlags(flags, args)
	if errors.Is(err, pflag.ErrHelp) {
		printUsage(env.stdout, group)
		return nil
	}
	if err != nil {
		return usageFailure(err)
	}

	fmt.Fprint(env.stderr, group.usage)
	return usageFailure(nil)
}
