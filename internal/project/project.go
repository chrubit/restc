// SPDX-License-Identifier: GPL-3.0-or-later

// Package project reads restc.yaml, the file that lists the builds of a project.
package project

// FILE_NAME is the name of the project file, read from the current directory only.
const FILE_NAME = "restc.yaml"

// SUPPORTED_VERSION is the version a project file must declare.
const SUPPORTED_VERSION = 1

// File is a project file.
type File struct {
	Version int
	Builds  []Build
}

// Build is one entry of the builds list, as written.
type Build struct {
	// Name is empty for a build that can only run with all the others.
	Name    string
	Role    string
	Dir     string
	Out     string
	Plugins []Plugin
}

// Plugin is one plugin of a build.
type Plugin struct {
	ID string

	// Options are in the order of the file.
	Options []Option
}

// Option is one plugin option. A boolean is held as "true" or "false".
type Option struct {
	Key   string
	Value string
}
