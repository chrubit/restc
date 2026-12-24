// SPDX-License-Identifier: GPL-3.0-or-later

package command

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/chrubit/restc/internal/codegen"
)

// buildNamePattern is the shape of a build name.
var buildNamePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)

// optionSeparator divides the key of a plugin option from its value.
const optionSeparator = "="

// buildSpec describes one build, the same whether it comes from restc.yaml or from flags.
type buildSpec struct {
	// name is empty for a build without one.
	name string

	// label starts the errors about a build of restc.yaml; empty for the command line.
	label string

	role      string
	directory string
	out       string
	plugins   []pluginSpec
}

// pluginSpec is one plugin of a build with its options as "key=value" or "key".
type pluginSpec struct {
	id      string
	options []string
}

// validateSpecs checks every build and reduces its directory to the project path.
func validateSpecs(specs []buildSpec) error {
	names := map[string]bool{}
	for index := range specs {
		spec := &specs[index]
		if err := validateSpec(spec, names); err != nil {
			return labelled(spec.label, err)
		}
		names[spec.name] = true
	}
	return nil
}

// labelled names the build an error is about, when the build has a name to give.
func labelled(label string, err error) error {
	if label == "" {
		return err
	}
	return fmt.Errorf("%s: %w", label, err)
}

// validateSpec checks one build against the rules and the names of the builds before it.
func validateSpec(spec *buildSpec, names map[string]bool) error {
	if spec.name != "" {
		if err := checkBuildName(spec.name); err != nil {
			return err
		}
		if names[spec.name] {
			return fmt.Errorf("%w: %q", ErrDuplicateBuildName, spec.name)
		}
	}
	if spec.out == "" {
		return fmt.Errorf("%w: --%s", ErrMissingFlag, outFlag)
	}
	if err := validatePlugins(spec.role, spec.plugins); err != nil {
		return err
	}

	directory, err := buildDirectory(spec.directory)
	if err != nil {
		return err
	}
	spec.directory = directory
	return nil
}

// checkBuildName rejects a name that no build can have.
func checkBuildName(name string) error {
	if isRoleWord(name) {
		return fmt.Errorf("%w: %q", ErrReservedBuildName, name)
	}
	if !buildNamePattern.MatchString(name) {
		return fmt.Errorf("%w: %q must match %s", ErrInvalidBuildName, name, buildNamePattern)
	}
	return nil
}

// buildDirectory returns the project path of a build's schema directory. It must lie inside
// the project, so that generated output holds no path of this machine, and below its root,
// which the output directory mirrors.
func buildDirectory(directory string) (string, error) {
	if directory == "" {
		return "", fmt.Errorf("%w: --%s", ErrMissingFlag, directoryFlag)
	}
	relative, inside, err := projectPath(directory)
	switch {
	case err != nil:
		return "", err
	case !inside:
		return "", fmt.Errorf("%w: %q", ErrDirectoryOutsideWorkingDirectory, directory)
	case relative == currentDirectory:
		return "", fmt.Errorf("%w: %q", ErrDirectoryIsWorkingDirectory, directory)
	}
	return relative, nil
}

// validatePlugins checks how many plugins a build has, their ids and their options.
func validatePlugins(role string, plugins []pluginSpec) error {
	if len(plugins) == 0 {
		return fmt.Errorf("%w: --%s", ErrMissingFlag, pluginFlag)
	}
	if role == serverRoleWord && len(plugins) > 1 {
		return ErrTooManyServerPlugins
	}

	ids := map[string]bool{}
	for _, plugin := range plugins {
		if !codegen.IsPluginID(plugin.id) {
			return fmt.Errorf("%w: %q", ErrInvalidPluginID, plugin.id)
		}
		if ids[plugin.id] {
			return fmt.Errorf("%w: %q", ErrDuplicatePlugin, plugin.id)
		}
		ids[plugin.id] = true

		if err := validatePluginOptions(plugin); err != nil {
			return err
		}
	}
	return nil
}

// validatePluginOptions checks the shape of every option. Whether a plugin has the option is
// known only from its manifest.
func validatePluginOptions(plugin pluginSpec) error {
	keys := map[string]bool{}
	for _, option := range plugin.options {
		key, _, _ := strings.Cut(option, optionSeparator)
		if !codegen.IsOptionName(key) {
			return fmt.Errorf("%w: %q for %q has no valid key", ErrInvalidPluginOption, option, plugin.id)
		}
		if keys[key] {
			return fmt.Errorf("%w: %q is given twice for %q", ErrInvalidPluginOption, key, plugin.id)
		}
		keys[key] = true
	}
	return nil
}
