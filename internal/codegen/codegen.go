// SPDX-License-Identifier: GPL-3.0-or-later

// Package codegen is the compiler side of restc plugins: it finds them, talks to them, checks
// what they return and keeps the output directories in step with it.
package codegen

import (
	"context"
	"io"

	"github.com/chrubit/restc/model"
	"github.com/chrubit/restc/plugin"
)

// CompilerVersion is the version of restc, sent to plugins. Releases set it with -ldflags.
var CompilerVersion = "dev"

// Role is the side of an API a job generates.
type Role = plugin.Role

// PluginJob is one plugin of a job with the options the build gave it.
type PluginJob struct {
	ID      string
	Options []string // "key=value" or "key"
}

// Job is one build: a checked schema and the plugins that generate from it.
type Job struct {
	Role Role

	// SchemaDir is relative to the current directory, with forward slashes.
	SchemaDir string

	// Out is the output root; each plugin's directory lies under it.
	Out     string
	Schema  *model.Model
	Plugins []PluginJob
}

// Batch is every job of one run, which succeeds or fails as a whole.
type Batch struct {
	Jobs []Job

	// Check reports how the output differs from the disk instead of writing it.
	Check bool

	// Strict fails the run on a warning from a plugin.
	Strict bool
}

// target is one plugin of one job, with the directory it owns.
type target struct {
	job    Job
	plugin PluginJob
	output resolvedDirectory
}

// Build runs the plugins of every job and brings their output directories up to date, or
// reports the differences under Batch.Check. Nothing is written unless every plugin of every
// job succeeded, so a failed run leaves the output as it was.
func Build(ctx context.Context, batch Batch, stdout, stderr io.Writer) error {
	targets, err := resolveLayout(batch.Jobs)
	if err != nil {
		return err
	}

	plugins, err := loadPlugins(ctx, targets, stderr)
	if err != nil {
		return err
	}

	invocations, err := prepareInvocations(targets, plugins)
	if err != nil {
		return err
	}

	outputs, err := generateAll(ctx, invocations, batch.Strict, stderr)
	if err != nil {
		return err
	}

	plans, err := compareAll(outputs)
	if err != nil {
		return err
	}

	if batch.Check {
		return reportDrift(plans, stdout, stderr)
	}

	if err := ctx.Err(); err != nil {
		return err
	}
	return applyAll(plans, stdout)
}

// loadPlugins finds and handshakes every plugin of the targets, once per id.
func loadPlugins(ctx context.Context, targets []target, stderr io.Writer) (map[string]loadedPlugin, error) {
	loaded := map[string]loadedPlugin{}
	for _, wanted := range targets {
		id := wanted.plugin.ID
		if _, done := loaded[id]; done {
			continue
		}

		found, err := loadPlugin(ctx, id, stderr)
		if err != nil {
			return nil, err
		}
		loaded[id] = found
	}
	return loaded, nil
}

// prepareInvocations checks every target against its plugin's manifest and builds the
// requests, so that a mistake in any of them stops the run before a plugin generates.
func prepareInvocations(targets []target, plugins map[string]loadedPlugin) ([]invocation, error) {
	var invocations []invocation
	for _, wanted := range targets {
		prepared, err := prepareInvocation(wanted, plugins[wanted.plugin.ID])
		if err != nil {
			return nil, err
		}
		invocations = append(invocations, prepared)
	}
	return invocations, nil
}

// generateAll runs the invocations one after another, so stderr is in a fixed order.
func generateAll(ctx context.Context, invocations []invocation, strict bool, stderr io.Writer) ([]generatedOutput, error) {
	var outputs []generatedOutput
	for _, prepared := range invocations {
		files, err := generate(ctx, prepared, strict, stderr)
		if err != nil {
			return nil, err
		}
		outputs = append(outputs, generatedOutput{target: prepared.target, files: files})
	}
	return outputs, nil
}
