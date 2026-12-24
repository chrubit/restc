// SPDX-License-Identifier: GPL-3.0-or-later

package command

import "github.com/chrubit/restc/internal/codegen"

// jobsFromSpecs turns validated builds into jobs that still lack their schemas.
func jobsFromSpecs(specs []buildSpec) []codegen.Job {
	var jobs []codegen.Job
	for _, spec := range specs {
		job := codegen.Job{Role: codegen.Role(spec.role), SchemaDir: spec.directory, Out: spec.out}
		for _, plugin := range spec.plugins {
			job.Plugins = append(job.Plugins, codegen.PluginJob{ID: plugin.id, Options: plugin.options})
		}
		jobs = append(jobs, job)
	}
	return jobs
}

// loadSchemas checks each schema directory once, in the order the jobs first use them, and
// gives every job its model. The problems of all directories are printed together.
func loadSchemas(env environment, jobs []codegen.Job, strict bool) error {
	schemas := map[string]checkedSchema{}
	var found problems
	for _, job := range jobs {
		if _, loaded := schemas[job.SchemaDir]; loaded {
			continue
		}
		schema, err := checkDirectory(env.ctx, job.SchemaDir)
		if err != nil {
			return schemaReadFailure(err)
		}
		schemas[job.SchemaDir] = schema
		found = append(found, schema.problems...)
	}

	found.print(env.stderr, strict)
	if found.fail(strict) {
		return schemaFailure(nil)
	}
	for index := range jobs {
		jobs[index].Schema = schemas[jobs[index].SchemaDir].model
	}
	return nil
}
