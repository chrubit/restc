// SPDX-License-Identifier: GPL-3.0-or-later

package command

import (
	"errors"

	"github.com/chrubit/restc/internal/codegen"
)

// buildName is the name of the build command.
const buildName = "build"

// buildUsage is the help text of the build command.
const buildUsage = `Usage: restc build [<name>...] [--check] [--strict]
       restc build server --dir <path> --out <dir> --plugin <id> [--plugin-opt key=value]... [--check] [--strict]
       restc build client --dir <path> --out <dir> --plugin <id>... [--plugin-opt [<id>:]key=value]... [--check] [--strict]

Generate code through plugins. The first form runs the builds of restc.yaml, all of them or
the named ones. The other two describe one build, and need a directory without restc.yaml.

The output directories belong to restc: files that a plugin no longer returns are deleted.
A server is written to <out>/<dir>, a client to <out>/<plugin id>/<dir>.

  --dir <path>          directory of the .rsl files, inside the current directory
  --out <dir>           output root
  --plugin <id>         plugin to run, the executable restc-gen-<id>; repeat it for a client
  --plugin-opt <opt>    plugin option as [<id>:]key=value, or a key alone for true
  --check               report differences from the disk and write nothing
  --strict              fail on warnings
`

// buildCommand describes "restc build".
func buildCommand() command {
	return command{name: buildName, summary: "generate code through plugins", usage: buildUsage, run: runBuild}
}

// runBuild describes the builds, rejects unsafe output before any schema is read, checks the
// schemas and hands the jobs to codegen.
func runBuild(env environment, args []string) error {
	flags, err := parseBuildFlags(args)
	if err != nil {
		return flagFailure(err)
	}
	specs, err := chooseBuildSpecs(flags)
	if err != nil {
		return usageFailure(err)
	}
	if err := validateSpecs(specs); err != nil {
		return usageFailure(err)
	}

	jobs := jobsFromSpecs(specs)
	if err := codegen.ValidateLayout(jobs); err != nil {
		return buildFailure(err)
	}
	if err := loadSchemas(env, jobs, flags.strict); err != nil {
		return err
	}

	batch := codegen.Batch{Jobs: jobs, Check: flags.check, Strict: flags.strict}
	return buildFailure(codegen.Build(env.ctx, batch, env.stdout, env.stderr))
}

// buildFailure gives an error of codegen its exit status. Drift is reported in full where it
// is found, so it has no message of its own.
func buildFailure(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, codegen.ErrOutputDrift):
		return schemaFailure(nil)
	case errors.Is(err, codegen.ErrUnsafeOutputDirectory):
		return usageFailure(err)
	default:
		return pluginFailure(err)
	}
}
