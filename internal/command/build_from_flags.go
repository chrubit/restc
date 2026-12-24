// SPDX-License-Identifier: GPL-3.0-or-later

package command

import (
	"fmt"
	"slices"
	"strings"

	"github.com/chrubit/restc/internal/project"
)

// pluginIDSeparator ends the plugin id in front of a --plugin-opt value.
const pluginIDSeparator = ":"

// buildForms shows the ways to describe a build.
const buildForms = `write restc.yaml and run "restc build", or describe one build:
  restc build server --dir <path> --out <dir> --plugin <id>
  restc build client --dir <path> --out <dir> --plugin <id>...`

// specsFromFlags returns the one build the command line describes.
func specsFromFlags(flags buildFlags) ([]buildSpec, error) {
	if len(flags.names) > 0 {
		return nil, fmt.Errorf("%w: build names such as %q are selected from %s\n%s",
			ErrNoBuildSource, flags.names[0], project.FILE_NAME, buildForms)
	}

	if flags.role == "" {
		return nil, fmt.Errorf("%w\n%s", ErrNoBuildSource, buildForms)
	}

	if err := requireBuildFlags(flags); err != nil {
		return nil, err
	}

	spec := buildSpec{role: flags.role, directory: flags.directory, out: flags.out}
	for _, id := range flags.plugins {
		spec.plugins = append(spec.plugins, pluginSpec{id: id})
	}

	// Checked before the options, which are addressed by plugin id.
	if err := validatePlugins(spec.role, spec.plugins); err != nil {
		return nil, err
	}

	if err := assignOptions(spec.plugins, flags.options); err != nil {
		return nil, err
	}
	return []buildSpec{spec}, nil
}

// requireBuildFlags fails on the first flag a command-line build lacks.
func requireBuildFlags(flags buildFlags) error {
	required := []struct {
		name  string
		given bool
	}{
		{directoryFlag, flags.directory != ""},
		{outFlag, flags.out != ""},
		{pluginFlag, len(flags.plugins) > 0},
	}

	for _, flag := range required {
		if !flag.given {
			return fmt.Errorf("%w: --%s", ErrMissingFlag, flag.name)
		}
	}
	return nil
}

// assignOptions gives each --plugin-opt value to the plugin it names, or to the only plugin.
func assignOptions(plugins []pluginSpec, options []string) error {
	for _, written := range options {
		id, option, addressed := splitPluginID(written)
		if !addressed {
			if len(plugins) > 1 {
				return fmt.Errorf("%w: write %q as <id>%s%s",
					ErrAmbiguousPluginOption, written, pluginIDSeparator, written)
			}
			id = plugins[0].id
		}

		index := slices.IndexFunc(plugins, func(plugin pluginSpec) bool { return plugin.id == id })
		if index < 0 {
			return fmt.Errorf("%w: %q names a plugin the build does not have", ErrInvalidPluginOption, written)
		}
		plugins[index].options = append(plugins[index].options, option)
	}
	return nil
}

// splitPluginID divides "[<id>:]key=value". Only a colon in front of the value counts, since
// a value may hold colons of its own.
func splitPluginID(written string) (id, option string, addressed bool) {
	key, _, _ := strings.Cut(written, optionSeparator)
	prefix, _, found := strings.Cut(key, pluginIDSeparator)
	if !found {
		return "", written, false
	}
	return prefix, written[len(prefix)+len(pluginIDSeparator):], true
}
