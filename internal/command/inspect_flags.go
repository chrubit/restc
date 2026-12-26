// SPDX-License-Identifier: GPL-3.0-or-later

package command

import (
	"fmt"
	"slices"
	"strings"

	"github.com/chrubit/restc/internal/inspector"
	"github.com/chrubit/restc/internal/render"
	"github.com/spf13/pflag"
)

// Names of the flags of inspect that are not filters.
const (
	nameFlag    = "name"
	docsFlag    = "docs"
	wideFlag    = "wide"
	noTruncFlag = "no-trunc"
	quietFlag   = "quiet"
)

// inspectArguments is what inspect takes.
type inspectArguments struct {
	subject   inspector.Subject
	directory string

	// directoryGiven tells a written --dir from the default.
	directoryGiven bool
	format         outputFormat
	name           string
	quiet          bool
	render         render.Options

	// filters holds the value of every filter that was written.
	filters map[string]string
}

// parseInspectArguments reads the subject, the flags and the filters the subject takes.
func parseInspectArguments(args []string) (inspectArguments, error) {
	var parsed inspectArguments

	flags := newFlagSet(inspectName)
	directory := addDirectoryFlag(flags)
	format := addFormatFlag(flags)
	flags.StringVar(&parsed.name, nameFlag, "", "show one item")
	flags.BoolVar(&parsed.render.Docs, docsFlag, false, "include doc comments")
	flags.BoolVar(&parsed.render.Wide, wideFlag, false, "show more columns")
	flags.BoolVar(&parsed.render.NoTrunc, noTruncFlag, false, "do not truncate cells")
	flags.BoolVarP(&parsed.quiet, quietFlag, "q", false, "print names only")
	filterFlags := addFilterFlags(flags)

	if err := parseFlags(flags, args); err != nil {
		return parsed, flagFailure(err)
	}

	subject, err := chooseSubject(flags.Args())
	if err != nil {
		return parsed, usageFailure(err)
	}
	chosen, err := parseFormat(*format)
	if err != nil {
		return parsed, usageFailure(err)
	}

	parsed.subject, parsed.format = subject, chosen
	parsed.directory, parsed.directoryGiven = *directory, flags.Changed(directoryFlag)
	parsed.filters = writtenFilters(flags, filterFlags)
	if err := checkCombination(parsed, flags.Changed(nameFlag)); err != nil {
		return parsed, usageFailure(err)
	}
	return parsed, nil
}

// addFilterFlags declares every filter of every subject and returns their names. Which ones a
// subject takes is checked once it is known.
func addFilterFlags(flags *pflag.FlagSet) []string {
	values := []string{
		inspector.ACCESS_FILTER, inspector.METHOD_FILTER, inspector.PATH_FILTER, inspector.RESOURCE_FILTER,
		inspector.USING_FILTER, inspector.SCHEME_FILTER, inspector.TAG_FILTER, inspector.REQUIRES_FILTER,
		inspector.YIELDS_FILTER, inspector.USED_BY_FILTER, inspector.VIA_FILTER,
	}
	switches := []string{
		inspector.ACTION_FILTER, inspector.DEPRECATED_FILTER, inspector.STREAM_FILTER, inspector.TREE_FILTER,
		inspector.BUILTIN_FILTER, inspector.CUSTOM_FILTER, inspector.OVERRIDDEN_FILTER, inspector.REQUESTS_FILTER,
		inspector.RESPONSES_FILTER, inspector.STREAMABLE_FILTER, inspector.UNUSED_FILTER, inspector.SITES_FILTER,
	}

	for _, name := range values {
		flags.String(name, "", "filter")
	}
	for _, name := range switches {
		flags.Bool(name, false, "filter")
	}
	return slices.Concat(values, switches)
}

// writtenFilters returns the filters on the command line. A switch turned off is left out.
func writtenFilters(flags *pflag.FlagSet, names []string) map[string]string {
	written := map[string]string{}
	for _, name := range names {
		flag := flags.Lookup(name)
		isOffSwitch := flag.Value.Type() == "bool" && flag.Value.String() == "false"
		if flag.Changed && !isOffSwitch {
			written[name] = flag.Value.String()
		}
	}
	return written
}

// filter converts the written filters.
func (arguments inspectArguments) filter() inspector.Filter {
	written := arguments.filters
	isSet := func(name string) bool {
		_, found := written[name]
		return found
	}
	return inspector.Filter{
		Access:     written[inspector.ACCESS_FILTER],
		Method:     written[inspector.METHOD_FILTER],
		Path:       written[inspector.PATH_FILTER],
		Resource:   written[inspector.RESOURCE_FILTER],
		Using:      written[inspector.USING_FILTER],
		Scheme:     written[inspector.SCHEME_FILTER],
		Tag:        written[inspector.TAG_FILTER],
		Requires:   written[inspector.REQUIRES_FILTER],
		Yields:     written[inspector.YIELDS_FILTER],
		UsedBy:     written[inspector.USED_BY_FILTER],
		Via:        written[inspector.VIA_FILTER],
		Action:     isSet(inspector.ACTION_FILTER),
		Deprecated: isSet(inspector.DEPRECATED_FILTER),
		Stream:     isSet(inspector.STREAM_FILTER),
		Builtin:    isSet(inspector.BUILTIN_FILTER),
		Custom:     isSet(inspector.CUSTOM_FILTER),
		Overridden: isSet(inspector.OVERRIDDEN_FILTER),
		Requests:   isSet(inspector.REQUESTS_FILTER),
		Responses:  isSet(inspector.RESPONSES_FILTER),
		Streamable: isSet(inspector.STREAMABLE_FILTER),
		Unused:     isSet(inspector.UNUSED_FILTER),
		Sites:      isSet(inspector.SITES_FILTER),
		Tree:       isSet(inspector.TREE_FILTER),
	}
}

// chooseSubject requires exactly one known subject.
func chooseSubject(words []string) (inspector.Subject, error) {
	subjects := inspector.Subjects()
	names := make([]string, len(subjects))
	for position, subject := range subjects {
		names[position] = subject.Name
	}
	choices := strings.Join(names, ", ")

	if len(words) == 0 {
		return inspector.Subject{}, fmt.Errorf("%w: inspect needs one of %s", ErrUnknownSubject, choices)
	}
	if len(words) > 1 {
		return inspector.Subject{}, fmt.Errorf("%w: unexpected argument %q", ErrUnknownFlag, words[1])
	}
	position := slices.Index(names, words[0])
	if position < 0 {
		return inspector.Subject{}, fmt.Errorf("%w: %q, expected one of %s", ErrUnknownSubject, words[0], choices)
	}
	return subjects[position], nil
}

// checkCombination rejects flags the subject does not take.
func checkCombination(arguments inspectArguments, named bool) error {
	subject := arguments.subject
	for name := range arguments.filters {
		if !slices.Contains(subject.Filters, name) {
			return fmt.Errorf("%w: %s does not take --%s", ErrUnknownFlag, subject.Name, name)
		}
	}
	switch {
	case subject.Tree != nil && !arguments.filter().Tree:
		return fmt.Errorf("%w: %s needs --%s", ErrMissingFlag, subject.Name, inspector.TREE_FILTER)
	case named && subject.Find == nil:
		return fmt.Errorf("%w: %s does not take --%s", ErrUnknownFlag, subject.Name, nameFlag)
	case named && arguments.name == "":
		return fmt.Errorf("%w: --%s is empty", ErrUnknownItem, nameFlag)
	case named && len(arguments.filters) > 0:
		return fmt.Errorf("%w: --%s shows one item and takes no filters", ErrConflictingFlags, nameFlag)
	default:
		return nil
	}
}
