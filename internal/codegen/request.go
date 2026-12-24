// SPDX-License-Identifier: GPL-3.0-or-later

package codegen

import (
	"github.com/chrubit/restc/model"
	"github.com/chrubit/restc/plugin"
)

// invocation is one call of a plugin's generate command.
type invocation struct {
	target  target
	plugin  loadedPlugin
	request plugin.Request
}

// prepareInvocation checks a target against its plugin and builds the request.
func prepareInvocation(wanted target, loaded loadedPlugin) (invocation, error) {
	if err := validateRole(loaded, wanted.job.Role); err != nil {
		return invocation{}, err
	}
	options, err := resolveOptions(loaded, wanted.plugin.Options)
	if err != nil {
		return invocation{}, err
	}
	return invocation{target: wanted, plugin: loaded, request: newRequest(wanted, options)}, nil
}

// newRequest describes to a plugin what to generate.
func newRequest(wanted target, options map[string]string) plugin.Request {
	return plugin.Request{
		Protocol:        plugin.ProtocolVersion,
		Role:            wanted.job.Role,
		CompilerVersion: CompilerVersion,
		ModelVersion:    model.VERSION,
		SchemaDir:       wanted.job.SchemaDir,
		OutputDir:       wanted.output.name,
		Options:         options,
		Model:           wanted.job.Schema,
	}
}
