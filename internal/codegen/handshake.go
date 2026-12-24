// SPDX-License-Identifier: GPL-3.0-or-later

package codegen

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"time"

	"github.com/chrubit/restc/plugin"
)

// handshakeCommand asks a plugin for its manifest.
const handshakeCommand = "handshake"

// The time limits of a handshake.
const (
	// handshakeTimeout is how long a plugin has to print its manifest.
	handshakeTimeout = 5 * time.Second

	// handshakePipeDelay is how long to wait, after the plugin is gone, for processes it
	// started to let go of its output.
	handshakePipeDelay = time.Second
)

// loadedPlugin is a plugin that has described itself.
type loadedPlugin struct {
	id       string
	path     string
	manifest plugin.Manifest
}

// loadPlugin finds the plugin, asks for its manifest and checks it.
func loadPlugin(ctx context.Context, id string, stderr io.Writer) (loadedPlugin, error) {
	path, err := findPlugin(id)
	if err != nil {
		return loadedPlugin{}, err
	}

	manifest, err := handshake(ctx, id, path, stderr)
	if err != nil {
		return loadedPlugin{}, err
	}

	if err := validateManifest(id, manifest); err != nil {
		return loadedPlugin{}, err
	}
	return loadedPlugin{id: id, path: path, manifest: manifest}, nil
}

// handshake runs the plugin's handshake and decodes what it prints. The plugin is killed when
// it takes too long.
func handshake(ctx context.Context, id, path string, stderr io.Writer) (plugin.Manifest, error) {
	limited, cancel := context.WithTimeout(ctx, handshakeTimeout)
	defer cancel()

	logs := newPrefixWriter(stderr, id)
	command := exec.CommandContext(limited, path, handshakeCommand)
	command.Stderr = logs
	command.WaitDelay = handshakePipeDelay

	output, err := command.Output()
	logs.flush()
	if ctx.Err() != nil {
		return plugin.Manifest{}, fmt.Errorf("%w: %q: handshake: %w", ErrPluginFailed, id, ctx.Err())
	}
	if errors.Is(limited.Err(), context.DeadlineExceeded) {
		return plugin.Manifest{}, fmt.Errorf("%w: %q did not answer within %s", ErrHandshakeTimeout, id, handshakeTimeout)
	}
	if err != nil {
		return plugin.Manifest{}, fmt.Errorf("%w: %q: handshake: %w", ErrNotAPlugin, id, err)
	}

	var manifest plugin.Manifest
	if err := json.Unmarshal(output, &manifest); err != nil {
		return plugin.Manifest{}, fmt.Errorf("%w: %q: handshake printed no manifest: %w", ErrNotAPlugin, id, err)
	}
	return manifest, nil
}
