// SPDX-License-Identifier: GPL-3.0-or-later

package command

import "errors"

// The errors of the command line. All of them are usage errors.
var (
	// ErrUnknownSubject reports an inspection of nothing that can be inspected.
	ErrUnknownSubject = errors.New("unknown subject")

	// ErrUnknownItem reports a name that the schema does not have.
	ErrUnknownItem = errors.New("unknown name")

	// ErrInvalidFilterValue reports a filter value outside its choices.
	ErrInvalidFilterValue = errors.New("invalid flag value")

	// ErrConflictingFlags reports flags that cannot be used together.
	ErrConflictingFlags = errors.New("flags cannot be combined")

	// ErrAmbiguousDirectory reports a project file whose builds read several directories.
	ErrAmbiguousDirectory = errors.New("restc.yaml names several schema directories")

	// ErrUnknownCommand reports words that name no command.
	ErrUnknownCommand = errors.New("unknown command")

	// ErrMissingFlag reports a flag that is required, or one without its value.
	ErrMissingFlag = errors.New("missing flag or flag value")

	// ErrUnknownFlag reports a flag or argument the command does not take.
	ErrUnknownFlag = errors.New("unknown flag or argument")

	// ErrInvalidFormat reports a --format value the command cannot produce.
	ErrInvalidFormat = errors.New("invalid output format")

	// ErrMissingOutputFormat reports a command without a default format that was given none.
	ErrMissingOutputFormat = errors.New("restc model needs an output format")

	// ErrInvalidDirectory reports a schema directory that cannot be read as one.
	ErrInvalidDirectory = errors.New("invalid schema directory")

	// ErrNoSchemaFiles reports a schema directory without schema files.
	ErrNoSchemaFiles = errors.New("no schema files")

	// ErrDirectoryOutsideWorkingDirectory reports a build of a directory outside the project.
	ErrDirectoryOutsideWorkingDirectory = errors.New("schema directory is outside the current directory")

	// ErrDirectoryIsWorkingDirectory reports a build of the project directory itself.
	ErrDirectoryIsWorkingDirectory = errors.New("schema directory is the current directory")

	// ErrParameterInBothSources reports build parameters given next to a project file.
	ErrParameterInBothSources = errors.New("build parameters on the command line are also defined by restc.yaml")

	// ErrNoBuildSource reports a build that nothing describes.
	ErrNoBuildSource = errors.New("there is no restc.yaml and no build on the command line")

	// ErrUnknownBuild reports a selected name that no build of the project file has.
	ErrUnknownBuild = errors.New("unknown build")

	// ErrDuplicateBuildSelection reports a build selected twice.
	ErrDuplicateBuildSelection = errors.New("build is selected twice")

	// ErrInvalidBuildName reports a badly formed build name.
	ErrInvalidBuildName = errors.New("invalid build name")

	// ErrReservedBuildName reports a role word used as a build name.
	ErrReservedBuildName = errors.New("build name is reserved")

	// ErrDuplicateBuildName reports two builds with one name.
	ErrDuplicateBuildName = errors.New("build name is used twice")

	// ErrInvalidPluginID reports a badly formed plugin id.
	ErrInvalidPluginID = errors.New("invalid plugin id")

	// ErrDuplicatePlugin reports a plugin listed twice in one build.
	ErrDuplicatePlugin = errors.New("plugin is listed twice")

	// ErrTooManyServerPlugins reports a server build with several plugins.
	ErrTooManyServerPlugins = errors.New("a build generates one server")

	// ErrInvalidPluginOption reports a badly formed or misaddressed plugin option.
	ErrInvalidPluginOption = errors.New("invalid plugin option")

	// ErrAmbiguousPluginOption reports an option without a plugin id when there are several
	// plugins.
	ErrAmbiguousPluginOption = errors.New("plugin option needs a plugin id")
)
