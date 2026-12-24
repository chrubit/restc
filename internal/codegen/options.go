// SPDX-License-Identifier: GPL-3.0-or-later

package codegen

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/chrubit/restc/plugin"
)

// The values of a bool option.
const (
	trueValue  = "true"
	falseValue = "false"
)

// resolveOptions checks the options of a build against the manifest and returns what the
// request carries: every given option, and every other one that has a default.
func resolveOptions(loaded loadedPlugin, given []string) (map[string]string, error) {
	resolved := map[string]string{}
	for _, option := range given {
		key, value, err := resolveOption(loaded, option)
		if err != nil {
			return nil, err
		}
		resolved[key] = value
	}
	return resolved, completeOptions(loaded, resolved)
}

// resolveOption splits one "key=value" or "key" and checks it. A key alone means true, which
// only a bool option can be.
func resolveOption(loaded loadedPlugin, option string) (string, string, error) {
	key, value, hasValue := strings.Cut(option, "=")

	spec, declared := findOptionSpec(loaded.manifest.Options, key)
	if !declared {
		return "", "", fmt.Errorf("%w: %q has no option %q", ErrUnknownPluginOption, loaded.id, key)
	}
	if !hasValue {
		if spec.Type != plugin.BOOL_OPTION {
			return "", "", fmt.Errorf("%w: %q option %q needs a value", ErrInvalidOptionValue, loaded.id, key)
		}
		value = trueValue
	}
	if !fitsOption(spec, value) {
		return "", "", fmt.Errorf("%w: %q option %q expects %s, got %s",
			ErrInvalidOptionValue, loaded.id, key, expectedValue(spec), strconv.Quote(value))
	}
	return key, value, nil
}

// completeOptions requires the required options and adds the defaults of the others.
func completeOptions(loaded loadedPlugin, resolved map[string]string) error {
	for _, spec := range loaded.manifest.Options {
		if _, given := resolved[spec.Name]; given {
			continue
		}
		if spec.Required {
			return fmt.Errorf("%w: %q needs %q", ErrMissingRequiredOption, loaded.id, spec.Name)
		}
		if spec.Default != "" {
			resolved[spec.Name] = spec.Default
		}
	}
	return nil
}

// findOptionSpec returns the declaration of the option.
func findOptionSpec(specs []plugin.OptionSpec, name string) (plugin.OptionSpec, bool) {
	for _, spec := range specs {
		if spec.Name == name {
			return spec, true
		}
	}
	return plugin.OptionSpec{}, false
}

// fitsOption reports whether value is one the option accepts.
func fitsOption(spec plugin.OptionSpec, value string) bool {
	switch spec.Type {
	case plugin.BOOL_OPTION:
		return value == trueValue || value == falseValue
	case plugin.ENUM_OPTION:
		return slices.Contains(spec.Values, value)
	default:
		return true
	}
}

// expectedValue says what a bool or enum option accepts.
func expectedValue(spec plugin.OptionSpec) string {
	if spec.Type == plugin.BOOL_OPTION {
		return trueValue + " or " + falseValue
	}
	return "one of " + strings.Join(spec.Values, ", ")
}
