// SPDX-License-Identifier: GPL-3.0-or-later

package project

import "errors"

// The errors of reading a project file.
var (
	// ErrProjectFileNotFound reports a directory without a project file.
	ErrProjectFileNotFound = errors.New("project file not found")

	// ErrInvalidProjectFile reports a file that cannot be read or breaks the structure.
	ErrInvalidProjectFile = errors.New("invalid project file")

	// ErrUnsupportedProjectVersion reports a missing or unknown version.
	ErrUnsupportedProjectVersion = errors.New("unsupported project file version")
)
