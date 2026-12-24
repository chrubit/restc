// SPDX-License-Identifier: GPL-3.0-or-later

package codegen

import "errors"

// The errors of a build. Those of plugins and writing come first, then the two that are not
// failures of either.
var (
	// ErrPluginNotFound reports a plugin without an executable on PATH.
	ErrPluginNotFound = errors.New("plugin not found")

	// ErrNotAPlugin reports an executable that does not answer the handshake.
	ErrNotAPlugin = errors.New("not a restc plugin")

	// ErrHandshakeTimeout reports a handshake that took too long.
	ErrHandshakeTimeout = errors.New("plugin handshake timed out")

	// ErrInvalidManifest reports a manifest that contradicts itself or the protocol.
	ErrInvalidManifest = errors.New("invalid plugin manifest")

	// ErrUnsupportedProtocol reports a plugin that speaks another protocol version.
	ErrUnsupportedProtocol = errors.New("unsupported plugin protocol")

	// ErrPluginNameMismatch reports a manifest that names another plugin.
	ErrPluginNameMismatch = errors.New("plugin name does not match its id")

	// ErrUnsupportedRole reports a build whose role the plugin does not generate.
	ErrUnsupportedRole = errors.New("plugin does not generate this role")

	// ErrUnsupportedModelVersion reports a plugin that cannot read this model.
	ErrUnsupportedModelVersion = errors.New("plugin does not support the model version")

	// ErrUnknownPluginOption reports an option the plugin does not declare.
	ErrUnknownPluginOption = errors.New("unknown plugin option")

	// ErrInvalidOptionValue reports a value that does not fit the option's type.
	ErrInvalidOptionValue = errors.New("invalid plugin option value")

	// ErrMissingRequiredOption reports a required option the build did not give.
	ErrMissingRequiredOption = errors.New("missing required plugin option")

	// ErrPluginFailed reports a plugin process that did not finish successfully.
	ErrPluginFailed = errors.New("plugin failed")

	// ErrInvalidResponse reports a response that cannot be understood.
	ErrInvalidResponse = errors.New("invalid plugin response")

	// ErrPluginReportedErrors reports a response with error diagnostics.
	ErrPluginReportedErrors = errors.New("plugin reported errors")

	// ErrPluginReportedWarnings reports a response with warnings under --strict.
	ErrPluginReportedWarnings = errors.New("plugin reported warnings")

	// ErrInvalidOutputPath reports a file path that may not be written.
	ErrInvalidOutputPath = errors.New("invalid output path")

	// ErrDuplicateOutputPath reports two files that would be one on disk.
	ErrDuplicateOutputPath = errors.New("duplicate output path")

	// ErrWriteFailed reports output that could not be read or written.
	ErrWriteFailed = errors.New("cannot write output")

	// ErrUnsafeOutputDirectory reports an output directory whose cleanup could delete what
	// restc did not generate.
	ErrUnsafeOutputDirectory = errors.New("unsafe output directory")

	// ErrOutputDrift reports output that differs from what would be generated.
	ErrOutputDrift = errors.New("output is out of date")
)
