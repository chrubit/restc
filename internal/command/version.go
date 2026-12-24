// SPDX-License-Identifier: GPL-3.0-or-later

package command

import (
	"fmt"

	"github.com/chrubit/restc/internal/checker"
	"github.com/chrubit/restc/internal/codegen"
	"github.com/chrubit/restc/model"
	"github.com/chrubit/restc/plugin"
)

// versionUsage is the help text of the version command.
const versionUsage = `Usage: restc version

Print the versions of the compiler, the language, the model and the plugin protocol.
`

// versionCommand describes "restc version".
func versionCommand() command {
	return command{name: versionCommandName, summary: "print the versions", usage: versionUsage, run: runVersion}
}

// runVersion prints one version per line.
func runVersion(env environment, args []string) error {
	flags := newFlagSet(versionCommandName)
	if err := parseFlags(flags, args); err != nil {
		return flagFailure(err)
	}
	if err := rejectArguments(flags); err != nil {
		return usageFailure(err)
	}

	_, err := fmt.Fprintf(env.stdout, "restc %s\nlanguage %d.%d\nmodel %d\nplugin protocol %d\n",
		codegen.CompilerVersion,
		checker.SUPPORTED_RESTC_MAJOR, checker.SUPPORTED_RESTC_MINOR,
		model.VERSION,
		plugin.ProtocolVersion)
	return err
}
