// SPDX-License-Identifier: GPL-3.0-or-later

package codegen

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"time"
)

// generateCommand asks a plugin to generate; the role follows it.
const generateCommand = "generate"

// generatePipeDelay is how long to wait, after a plugin is gone, for processes it started to
// let go of its output.
const generatePipeDelay = 5 * time.Second

// generate runs one invocation and returns the files of a response that passed every check.
func generate(ctx context.Context, prepared invocation, strict bool, stderr io.Writer) ([]outputFile, error) {
	output, err := runGenerate(ctx, prepared, stderr)
	if err != nil {
		return nil, err
	}
	return readResponse(prepared.plugin.id, output, strict, stderr)
}

// runGenerate sends the request to the plugin and returns what it printed. There is no time
// limit, since generation may rightly take long; cancelling ctx stops the process.
func runGenerate(ctx context.Context, prepared invocation, stderr io.Writer) ([]byte, error) {
	id := prepared.plugin.id
	input, err := json.Marshal(prepared.request)
	if err != nil {
		return nil, fmt.Errorf("%w: %q: cannot write the request: %w", ErrPluginFailed, id, err)
	}

	var output bytes.Buffer
	logs := newPrefixWriter(stderr, id)
	command := exec.CommandContext(ctx, prepared.plugin.path, generateCommand, string(prepared.request.Role))
	command.Stdin = bytes.NewReader(input)
	command.Stdout = &output
	command.Stderr = logs
	command.WaitDelay = generatePipeDelay

	err = command.Run()
	logs.flush()
	if ctx.Err() != nil {
		return nil, fmt.Errorf("%w: %q: %w", ErrPluginFailed, id, ctx.Err())
	}

	// A wait delay alone means the plugin succeeded and left a process holding its output.
	if err != nil && !errors.Is(err, exec.ErrWaitDelay) {
		return nil, fmt.Errorf("%w: %q: %w", ErrPluginFailed, id, err)
	}
	return output.Bytes(), nil
}
