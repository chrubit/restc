// SPDX-License-Identifier: GPL-3.0-or-later

package command

import (
	"fmt"
	"slices"
	"strings"

	"github.com/chrubit/restc/internal/project"
)

// specsFromProject returns the builds of the file, all of them or the selected ones, in the
// order of the file.
func specsFromProject(file *project.File, names []string) ([]buildSpec, error) {
	if err := checkSelection(file, names); err != nil {
		return nil, err
	}

	var specs []buildSpec
	for index, build := range file.Builds {
		if len(names) == 0 || slices.Contains(names, build.Name) {
			specs = append(specs, specFromBuild(build, index))
		}
	}
	return specs, nil
}

// checkSelection requires every selected name to be a build of the file, given once.
func checkSelection(file *project.File, names []string) error {
	selected := map[string]bool{}
	for _, name := range names {
		if err := checkBuildName(name); err != nil {
			return err
		}
		if selected[name] {
			return fmt.Errorf("%w: %q", ErrDuplicateBuildSelection, name)
		}
		if !slices.ContainsFunc(file.Builds, func(build project.Build) bool { return build.Name == name }) {
			return fmt.Errorf("%w: %s has no build %q", ErrUnknownBuild, project.FILE_NAME, name)
		}
		selected[name] = true
	}
	return nil
}

// specFromBuild converts one entry of the builds list.
func specFromBuild(build project.Build, index int) buildSpec {
	spec := buildSpec{
		name:      build.Name,
		label:     buildLabel(build, index),
		role:      build.Role,
		directory: build.Dir,
		out:       build.Out,
	}
	for _, plugin := range build.Plugins {
		spec.plugins = append(spec.plugins, pluginSpec{id: plugin.ID, options: optionStrings(plugin.Options)})
	}
	return spec
}

// optionStrings writes the options of the file as "key=value", sorted by key.
func optionStrings(options []project.Option) []string {
	sorted := slices.SortedFunc(slices.Values(options), func(left, right project.Option) int {
		return strings.Compare(left.Key, right.Key)
	})

	var written []string
	for _, option := range sorted {
		written = append(written, option.Key+optionSeparator+option.Value)
	}
	return written
}

// buildLabel names a build of the file by its name, or else by its position.
func buildLabel(build project.Build, index int) string {
	if build.Name != "" {
		return "build " + build.Name
	}
	return fmt.Sprintf("builds[%d]", index)
}
