// SPDX-License-Identifier: GPL-3.0-or-later

package command

import "errors"

// The exit statuses of restc.
const (
	successExitCode = 0

	// schemaExitCode is for a rejected schema, drift and unexpected failures.
	schemaExitCode = 1

	// usageExitCode is for a command line or project file that cannot be followed.
	usageExitCode = 2

	// pluginExitCode is for a plugin that fails and for output that cannot be written.
	pluginExitCode = 3
)

// exitError carries the exit status a failure ends with. A nil err means everything there is
// to say has been printed.
type exitError struct {
	code int
	err  error
}

// Error returns the message to print, or "" when there is none.
func (failure *exitError) Error() string {
	if failure.err == nil {
		return ""
	}
	return failure.err.Error()
}

// Unwrap returns the cause, so errors.Is sees through the status.
func (failure *exitError) Unwrap() error { return failure.err }

// usageFailure marks an error of the command line or the project file.
func usageFailure(err error) error {
	return &exitError{code: usageExitCode, err: err}
}

// schemaFailure marks a rejected schema or drifted output.
func schemaFailure(err error) error {
	return &exitError{code: schemaExitCode, err: err}
}

// pluginFailure marks a failed plugin or output that could not be written.
func pluginFailure(err error) error {
	return &exitError{code: pluginExitCode, err: err}
}

// schemaReadFailure gives a status to a failure to read a schema: a directory that cannot be
// used is a usage error.
func schemaReadFailure(err error) error {
	if errors.Is(err, ErrInvalidDirectory) || errors.Is(err, ErrNoSchemaFiles) {
		return usageFailure(err)
	}
	return schemaFailure(err)
}

// exitCode returns the status an error ends the run with.
func exitCode(err error) int {
	var failure *exitError
	if errors.As(err, &failure) {
		return failure.code
	}
	return schemaExitCode
}
