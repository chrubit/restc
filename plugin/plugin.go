// SPDX-License-Identifier: GPL-3.0-or-later

// Package plugin is what a restc code generation plugin is written with.
//
// A plugin is an executable named restc-gen-<id> on PATH. It implements Generator and at
// least one of ClientGenerator and ServerGenerator, and its main function passes it to Serve:
//
//	func main() { os.Exit(plugin.Serve(generator{})) }
//
// The files a generator returns must depend only on the request. They must not contain
// timestamps, absolute paths, the compiler version or anything ordered by map iteration.
// restc cannot enforce this, and a plugin that breaks it makes "restc build --check" report
// drift on every run and makes "restc build" rewrite files that did not change.
//
// The compiler makes the output directory match the returned files: a file that is no longer
// returned is deleted. Always return the complete set.
package plugin

import "github.com/chrubit/restc/model"

// ProtocolVersion is the version of the protocol between restc and its plugins.
const ProtocolVersion = 1

// HostEnvOption is the conventional name of the option that sets the environment variable an
// API's host is read from: the address a server listens on, and the base host its SDKs call.
const HostEnvOption = "host-env"

// Role is the side of an API a plugin generates.
type Role string

// The roles a build asks for.
const (
	CLIENT_ROLE Role = "client"
	SERVER_ROLE Role = "server"
)

// The types an option can have. Use ENUM_OPTION with OptionSpec.Values.
const (
	STRING_OPTION = "string"
	BOOL_OPTION   = "bool"
	ENUM_OPTION   = "enum"
)

// The severities of a diagnostic. An error fails the build, a warning fails it only under
// --strict, and information never does.
const (
	ERROR_SEVERITY   = "error"
	WARNING_SEVERITY = "warning"
	INFO_SEVERITY    = "info"
)

// BASE64_ENCODING marks a File whose content is binary. Leave File.Encoding empty for text.
const BASE64_ENCODING = "base64"

// Manifest describes a plugin to the compiler.
type Manifest struct {
	Protocol      int    `json:"protocol"`
	Name          string `json:"name"`
	Version       string `json:"version"`
	ModelVersions []int  `json:"model_versions"`

	// Generates is derived by Serve from the interfaces the generator implements.
	Generates []Role       `json:"generates"`
	Options   []OptionSpec `json:"options"`
}

// OptionSpec declares one option a build can give the plugin.
type OptionSpec struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Description string `json:"description"`
	Default     string `json:"default"`
	Required    bool   `json:"required"`

	// Values are the accepted values of an enum option.
	Values []string `json:"values,omitempty"`
}

// Request is what a generator works from.
type Request struct {
	Protocol        int    `json:"protocol"`
	Role            Role   `json:"role"`
	CompilerVersion string `json:"compiler_version"`
	ModelVersion    int    `json:"model_version"`

	// SchemaDir and OutputDir are slash-separated and relative to the project directory,
	// which is the plugin's working directory.
	SchemaDir string `json:"schema_dir"`
	OutputDir string `json:"output_dir"`

	// Options holds every option that was given or has a default.
	Options map[string]string `json:"options"`
	Model   *model.Model      `json:"model"`
}

// File is one generated file.
type File struct {
	// Path is relative to the output directory, with forward slashes.
	Path       string `json:"path"`
	Content    string `json:"content"`
	Encoding   string `json:"encoding,omitempty"`
	Executable bool   `json:"executable,omitempty"`
}

// Diagnostic is a message a plugin has for the person running the build.
type Diagnostic struct {
	Severity string `json:"severity"`
	Message  string `json:"message"`

	// Pos is copied from the model item the message is about, when there is one.
	Pos *model.Position `json:"pos,omitempty"`
}

// Result is what a generator returns.
type Result struct {
	Files       []File       `json:"files"`
	Diagnostics []Diagnostic `json:"diagnostics"`
}

// Generator is what every plugin implements.
type Generator interface {
	// Manifest describes the plugin. Serve fills in Protocol and Generates.
	Manifest() Manifest
}

// ClientGenerator is implemented by a plugin that generates clients.
type ClientGenerator interface {
	GenerateClient(request Request) (Result, error)
}

// ServerGenerator is implemented by a plugin that generates servers.
type ServerGenerator interface {
	GenerateServer(request Request) (Result, error)
}
