// SPDX-License-Identifier: GPL-3.0-or-later

// Package command implements the restc commands.
package command

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/spf13/pflag"
)

// environment is what every command runs with.
type environment struct {
	ctx    context.Context
	stdout io.Writer
	stderr io.Writer
}

// Run executes the command line in args, which excludes the program name, and returns the exit
// status. It never ends the process, so the caller decides when to exit. Cancelling ctx stops
// plugin processes.
func Run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	env := environment{ctx: ctx, stdout: stdout, stderr: stderr}
	if len(args) == 0 {
		printRootUsage(stderr)
		return usageExitCode
	}
	return report(env, dispatch(env, resolveAliases(args)))
}

// resolveAliases turns the leading --help and --version flags into their commands.
func resolveAliases(args []string) []string {
	switch args[0] {
	case "--help", "-h":
		return append([]string{helpCommandName}, args[1:]...)
	case "--version":
		return append([]string{versionCommandName}, args[1:]...)
	default:
		return args
	}
}

// dispatch finds the command named by args and runs it with the remaining arguments.
func dispatch(env environment, args []string) error {
	found, path, rest, err := findCommand(rootCommands(), args)
	if err != nil {
		return usageFailure(err)
	}
	if found.run == nil {
		return runGroup(env, found, path, rest)
	}

	err = found.run(env, rest)
	if errors.Is(err, pflag.ErrHelp) {
		printUsage(env.stdout, found)
		return nil
	}
	return err
}

// report prints what went wrong, unless it is already printed, and returns the exit status.
func report(env environment, err error) int {
	if err == nil {
		return successExitCode
	}
	if message := err.Error(); message != "" {
		fmt.Fprintln(env.stderr, message)
	}
	return exitCode(err)
}
