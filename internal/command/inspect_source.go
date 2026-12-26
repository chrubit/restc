// SPDX-License-Identifier: GPL-3.0-or-later

package command

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/chrubit/restc/internal/project"
)

// inspectDirectory is --dir when written. Otherwise it is the directory the builds of restc.yaml
// read, or the current directory without that file.
func inspectDirectory(arguments inspectArguments) (string, error) {
	if arguments.directoryGiven {
		return arguments.directory, nil
	}
	file, err := project.Load(currentDirectory)
	switch {
	case errors.Is(err, project.ErrProjectFileNotFound):
		return arguments.directory, nil
	case err != nil:
		return "", err
	}

	var directories []string
	for _, build := range file.Builds {
		if !slices.Contains(directories, build.Dir) {
			directories = append(directories, build.Dir)
		}
	}
	if len(directories) != 1 {
		return "", fmt.Errorf("%w: choose one with --%s: %s",
			ErrAmbiguousDirectory, directoryFlag, strings.Join(directories, ", "))
	}
	return directories[0], nil
}
