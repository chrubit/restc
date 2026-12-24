// SPDX-License-Identifier: GPL-3.0-or-later

package codegen

import (
	"fmt"
	"os/exec"
	"regexp"
)

// executablePrefix starts the file name of every plugin, before its id.
const executablePrefix = "restc-gen-"

// pluginIDPattern is the shape of a plugin id. It leaves no room for a path.
var pluginIDPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)

// IsPluginID reports whether id can name a plugin.
func IsPluginID(id string) bool {
	return pluginIDPattern.MatchString(id)
}

// findPlugin returns the path of the executable that runs for the id.
func findPlugin(id string) (string, error) {
	path, err := exec.LookPath(executablePrefix + id)
	if err != nil {
		return "", fmt.Errorf("%w: %q: %w", ErrPluginNotFound, executablePrefix+id, err)
	}
	return path, nil
}
