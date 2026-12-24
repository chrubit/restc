// SPDX-License-Identifier: GPL-3.0-or-later

package command

import (
	"errors"
	"fmt"
	"io"

	"github.com/spf13/pflag"
)

// Names of the flags that several commands share.
const (
	directoryFlag = "dir"
	formatFlag    = "format"
	strictFlag    = "strict"
)

// newFlagSet returns an empty flag set that leaves all printing to the caller.
func newFlagSet(name string) *pflag.FlagSet {
	flags := pflag.NewFlagSet(name, pflag.ContinueOnError)
	flags.SetOutput(io.Discard)
	return flags
}

// parseFlags parses args and names what is wrong with them. A request for help is returned as
// pflag.ErrHelp, which dispatch answers with the usage text.
func parseFlags(flags *pflag.FlagSet, args []string) error {
	err := flags.Parse(args)

	var valueRequired *pflag.ValueRequiredError
	switch {
	case err == nil, errors.Is(err, pflag.ErrHelp):
		return err
	case errors.As(err, &valueRequired):
		return fmt.Errorf("%w: %w", ErrMissingFlag, err)
	default:
		return fmt.Errorf("%w: %w", ErrUnknownFlag, err)
	}
}

// flagFailure turns an error of parseFlags into a command's error, keeping a request for help
// recognisable.
func flagFailure(err error) error {
	if errors.Is(err, pflag.ErrHelp) {
		return err
	}
	return usageFailure(err)
}

// addDirectoryFlag declares --dir for the commands that read the schema of one directory.
func addDirectoryFlag(flags *pflag.FlagSet) *string {
	return flags.String(directoryFlag, currentDirectory, "directory of the schema files")
}

// schemaArguments is what the commands that read a schema take.
type schemaArguments struct {
	directory string
	format    outputFormat

	// formatGiven tells a written --format from the default.
	formatGiven bool
	strict      bool
}

// parseSchemaArguments reads --dir and --format, and --strict when the command takes it.
func parseSchemaArguments(name string, takesStrict bool, args []string) (schemaArguments, error) {
	var parsed schemaArguments

	flags := newFlagSet(name)
	directory := addDirectoryFlag(flags)
	format := addFormatFlag(flags)
	if takesStrict {
		flags.BoolVar(&parsed.strict, strictFlag, false, "fail on warnings")
	}

	if err := parseFlags(flags, args); err != nil {
		return parsed, flagFailure(err)
	}
	if err := rejectArguments(flags); err != nil {
		return parsed, usageFailure(err)
	}

	chosen, err := parseFormat(*format)
	if err != nil {
		return parsed, usageFailure(err)
	}

	parsed.directory, parsed.format = *directory, chosen
	parsed.formatGiven = flags.Changed(formatFlag)
	return parsed, nil
}

// rejectArguments fails when a command that takes none was given arguments.
func rejectArguments(flags *pflag.FlagSet) error {
	if flags.NArg() == 0 {
		return nil
	}
	return fmt.Errorf("%w: unexpected argument %q", ErrUnknownFlag, flags.Arg(0))
}
