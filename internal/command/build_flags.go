// SPDX-License-Identifier: GPL-3.0-or-later

package command

import (
	"slices"
	"strings"

	"github.com/spf13/pflag"
)

// Names of the build flags. The first four are build parameters.
const (
	outFlag          = "out"
	pluginFlag       = "plugin"
	pluginOptionFlag = "plugin-opt"
	checkFlag        = "check"
)

// The role words, which select the command-line form of build.
const (
	clientRoleWord = "client"
	serverRoleWord = "server"
)

// buildParameterFlags are the flags that describe a build, which restc.yaml also does.
var buildParameterFlags = []string{directoryFlag, outFlag, pluginFlag, pluginOptionFlag}

// The parts of a flag on the command line.
const (
	flagPrefix         = "--"
	flagValueSeparator = "="
)

// buildFlags is the command line of build.
type buildFlags struct {
	// role is the role word, or "" when the command line has none.
	role string

	// names are the other arguments: the builds selected from restc.yaml.
	names []string

	directory string
	out       string
	plugins   []string
	options   []string
	check     bool
	strict    bool

	// parameters lists the build parameters that were given, as written and in that order.
	parameters []string
}

// isRoleWord reports whether word is a role.
func isRoleWord(word string) bool {
	return word == clientRoleWord || word == serverRoleWord
}

// parseBuildFlags reads the command line of build. Lists are string arrays, so that a comma
// stays part of an option's value.
func parseBuildFlags(args []string) (buildFlags, error) {
	var parsed buildFlags

	flags := newFlagSet(buildName)
	flags.StringVar(&parsed.directory, directoryFlag, "", "directory of the schema files")
	flags.StringVar(&parsed.out, outFlag, "", "output root")
	flags.StringArrayVar(&parsed.plugins, pluginFlag, nil, "plugin to run")
	flags.StringArrayVar(&parsed.options, pluginOptionFlag, nil, "plugin option")
	flags.BoolVar(&parsed.check, checkFlag, false, "report differences and write nothing")
	flags.BoolVar(&parsed.strict, strictFlag, false, "fail on warnings")

	if err := parseFlags(flags, args); err != nil {
		return parsed, err
	}

	parsed.names = flags.Args()
	if len(parsed.names) > 0 && isRoleWord(parsed.names[0]) {
		parsed.role, parsed.names = parsed.names[0], parsed.names[1:]
	}
	parsed.parameters = givenParameters(flags, args)
	return parsed, nil
}

// givenParameters lists the build parameters of an accepted command line in the order they
// were typed, which the flag set does not keep.
func givenParameters(flags *pflag.FlagSet, args []string) []string {
	var parameters []string
	add := func(parameter string) {
		if !slices.Contains(parameters, parameter) {
			parameters = append(parameters, parameter)
		}
	}

	seenArgument, flagsEnded := false, false
	for index := 0; index < len(args); index++ {
		argument := args[index]

		switch {
		case !flagsEnded && argument == flagPrefix:
			flagsEnded = true
		case !flagsEnded && strings.HasPrefix(argument, flagPrefix):
			name, _, hasValue := strings.Cut(strings.TrimPrefix(argument, flagPrefix), flagValueSeparator)
			if slices.Contains(buildParameterFlags, name) {
				add(flagPrefix + name)
			}
			if !hasValue && takesValue(flags, name) {
				index++
			}
		default:
			if !seenArgument && isRoleWord(argument) {
				add(argument)
			}
			seenArgument = true
		}
	}
	return parameters
}

// takesValue reports whether the flag is followed by its value.
func takesValue(flags *pflag.FlagSet, name string) bool {
	flag := flags.Lookup(name)
	return flag != nil && flag.NoOptDefVal == ""
}
