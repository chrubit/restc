// SPDX-License-Identifier: GPL-3.0-or-later

package codegen

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/chrubit/restc/plugin"
)

// resolvedDirectory is a directory of the layout: an output restc owns, or a schema.
type resolvedDirectory struct {
	// name is relative to the current directory with forward slashes, as shown and as sent to
	// the plugin.
	name string

	// path is absolute with symlinks resolved, and is what gets compared and written.
	path string
}

// ValidateLayout checks that no output directory of the jobs could delete a schema, another
// output or the project. It needs no schemas, so call it before loading any.
func ValidateLayout(jobs []Job) error {
	_, err := resolveLayout(jobs)
	return err
}

// resolveLayout gives every plugin of every job its output directory and applies the safety
// rules across all of them.
func resolveLayout(jobs []Job) ([]target, error) {
	working, err := resolvePath(".")
	if err != nil {
		return nil, err
	}
	schemas, err := resolveSchemaDirectories(jobs)
	if err != nil {
		return nil, err
	}

	var targets []target
	for _, job := range jobs {
		for _, wanted := range job.Plugins {
			output, err := newOutputDirectory(job, wanted.ID)
			if err != nil {
				return nil, err
			}
			if err := guardOutput(output, working, schemas, targets); err != nil {
				return nil, err
			}
			targets = append(targets, target{job: job, plugin: wanted, output: output})
		}
	}
	return targets, nil
}

// resolveSchemaDirectories returns the schema directory of every job, resolved.
func resolveSchemaDirectories(jobs []Job) ([]resolvedDirectory, error) {
	var directories []resolvedDirectory
	for _, job := range jobs {
		path, err := resolvePath(job.SchemaDir)
		if err != nil {
			return nil, err
		}
		directories = append(directories, resolvedDirectory{name: job.SchemaDir, path: path})
	}
	return directories, nil
}

// outputPath maps a job and a plugin to the output directory. Clients have a directory per
// plugin, since several of them share one output root.
func outputPath(job Job, pluginID string) string {
	if job.Role == plugin.SERVER_ROLE {
		return filepath.Join(job.Out, job.SchemaDir)
	}
	return filepath.Join(job.Out, pluginID, job.SchemaDir)
}

// newOutputDirectory names and resolves the output directory of one plugin of a job.
func newOutputDirectory(job Job, pluginID string) (resolvedDirectory, error) {
	mapped := outputPath(job, pluginID)

	name, err := relativeName(mapped)
	if err != nil {
		return resolvedDirectory{}, err
	}

	path, err := resolvePath(mapped)
	if err != nil {
		return resolvedDirectory{}, err
	}
	return resolvedDirectory{name: name, path: path}, nil
}

// relativeName returns the path relative to the current directory with forward slashes.
func relativeName(path string) (string, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}

	working, err := os.Getwd()
	if err != nil {
		return "", err
	}

	relative, err := filepath.Rel(working, absolute)
	if err != nil {
		return filepath.ToSlash(absolute), nil
	}
	return filepath.ToSlash(relative), nil
}

// resolvePath returns the absolute path with every symlink resolved. The end of the path need
// not exist. A link that leads nowhere is rejected, since where it points cannot be judged.
func resolvePath(path string) (string, error) {
	existing, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}

	missing := ""
	for {
		resolved, err := filepath.EvalSymlinks(existing)
		if err == nil {
			return filepath.Join(resolved, missing), nil
		}

		if _, statError := os.Lstat(existing); !isAbsent(statError) {
			return "", fmt.Errorf("%w: cannot resolve %q: %w", ErrUnsafeOutputDirectory, path, err)
		}
		missing = filepath.Join(filepath.Base(existing), missing)
		existing = filepath.Dir(existing)
	}
}

// isAbsent reports whether an error says that there is nothing at a path.
func isAbsent(err error) bool {
	return errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR)
}

// guardOutput applies the three safety rules to one output directory.
func guardOutput(output resolvedDirectory, working string, schemas []resolvedDirectory, others []target) error {
	if err := guardWorkingDirectory(output, working); err != nil {
		return err
	}
	if err := guardSchemas(output, schemas); err != nil {
		return err
	}
	return guardOutputs(output, others)
}

// guardWorkingDirectory rejects an output that holds the project.
func guardWorkingDirectory(output resolvedDirectory, working string) error {
	if contains(output.path, working) {
		return fmt.Errorf("%w: output directory %q equals or contains the current directory %q",
			ErrUnsafeOutputDirectory, output.name, filepath.ToSlash(working))
	}
	return nil
}

// guardSchemas rejects an output that overlaps a schema directory of the run.
func guardSchemas(output resolvedDirectory, schemas []resolvedDirectory) error {
	for _, schema := range schemas {
		if overlaps(output.path, schema.path) {
			return fmt.Errorf("%w: output directory %q overlaps schema directory %q",
				ErrUnsafeOutputDirectory, output.name, schema.name)
		}
	}
	return nil
}

// guardOutputs rejects an output that overlaps another one of the run.
func guardOutputs(output resolvedDirectory, others []target) error {
	for _, other := range others {
		if overlaps(output.path, other.output.path) {
			return fmt.Errorf("%w: output directories %q and %q overlap",
				ErrUnsafeOutputDirectory, other.output.name, output.name)
		}
	}
	return nil
}

// overlaps reports whether either directory equals or contains the other.
func overlaps(first, second string) bool {
	return contains(first, second) || contains(second, first)
}

// contains reports whether child is parent or lies inside it. Both must be resolved.
func contains(parent, child string) bool {
	relative, err := filepath.Rel(parent, child)
	if err != nil {
		return false
	}
	return relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator))
}
