// SPDX-License-Identifier: GPL-3.0-or-later

package plugin

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
)

// The words of a plugin's command line.
const (
	handshakeCommand = "handshake"
	generateCommand  = "generate"
)

// The exit statuses of a plugin.
const (
	successExitCode = 0

	// failureExitCode is for a failure that leaves no response to write.
	failureExitCode = 1

	// usageExitCode is for a command line the plugin cannot follow.
	usageExitCode = 2
)

// errUsage marks a command line the plugin cannot follow.
var errUsage = errors.New("usage: handshake | generate client|server")

// generateFunc is the generator method that serves one role.
type generateFunc func(Request) (Result, error)

// Serve handles the whole command line of a plugin and returns the process exit status. It
// writes nothing to stdout but the manifest or the response. An error returned by the
// generator becomes an error diagnostic in the response.
func Serve(generator Generator) int {
	err := serve(generator, os.Args[1:], os.Stdin, os.Stdout)
	if err == nil {
		return successExitCode
	}
	fmt.Fprintln(os.Stderr, err)
	if errors.Is(err, errUsage) {
		return usageExitCode
	}
	return failureExitCode
}

// serve runs the command named by args.
func serve(generator Generator, args []string, input io.Reader, output io.Writer) error {
	switch {
	case len(args) == 1 && args[0] == handshakeCommand:
		return writeResponse(output, manifestOf(generator))
	case len(args) == 2 && args[0] == generateCommand:
		return serveGenerate(generator, Role(args[1]), input, output)
	default:
		return errUsage
	}
}

// serveGenerate reads the request, calls the generator of the role and writes its result.
func serveGenerate(generator Generator, role Role, input io.Reader, output io.Writer) error {
	generate, implemented := generatorFor(generator, role)
	if !implemented {
		return fmt.Errorf("%w: the plugin does not generate %q", errUsage, role)
	}
	request, err := readRequest(input, role)
	if err != nil {
		return err
	}

	result, err := generate(request)
	if err != nil {
		result.Diagnostics = append(result.Diagnostics, Diagnostic{Severity: ERROR_SEVERITY, Message: err.Error()})
	}
	return writeResponse(output, result)
}

// generatorFor returns the method that serves the role, if the generator implements it.
func generatorFor(generator Generator, role Role) (generateFunc, bool) {
	switch role {
	case CLIENT_ROLE:
		if client, implemented := generator.(ClientGenerator); implemented {
			return client.GenerateClient, true
		}
	case SERVER_ROLE:
		if server, implemented := generator.(ServerGenerator); implemented {
			return server.GenerateServer, true
		}
	}
	return nil, false
}

// manifestOf completes the generator's manifest with what Serve knows.
func manifestOf(generator Generator) Manifest {
	manifest := generator.Manifest()
	manifest.Protocol = ProtocolVersion

	manifest.Generates = []Role{}
	for _, role := range []Role{CLIENT_ROLE, SERVER_ROLE} {
		if _, implemented := generatorFor(generator, role); implemented {
			manifest.Generates = append(manifest.Generates, role)
		}
	}
	manifest.Options = slices.Concat([]OptionSpec{}, manifest.Options)
	return manifest
}

// readRequest decodes the request and checks that it is for the role. Numbers in the model
// stay json.Number, so large integers reach the generator exactly as written.
func readRequest(input io.Reader, role Role) (Request, error) {
	var request Request

	decoder := json.NewDecoder(input)
	decoder.UseNumber()
	if err := decoder.Decode(&request); err != nil {
		return Request{}, fmt.Errorf("cannot read the request: %w", err)
	}
	if request.Protocol != ProtocolVersion {
		return Request{}, fmt.Errorf("unsupported request protocol %d", request.Protocol)
	}
	if request.Role != role {
		return Request{}, fmt.Errorf("request is for role %q, not %q", request.Role, role)
	}
	if request.Model == nil {
		return Request{}, errors.New("request has no model")
	}
	return request, nil
}

// writeResponse writes a manifest or a result as JSON.
func writeResponse(output io.Writer, response any) error {
	encoder := json.NewEncoder(output)
	encoder.SetEscapeHTML(false)
	return encoder.Encode(response)
}
