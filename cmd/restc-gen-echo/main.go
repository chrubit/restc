// SPDX-License-Identifier: GPL-3.0-or-later

// Command restc-gen-echo is a reference plugin. Instead of generating code it reports what it
// was given, and its options make it behave in each way a plugin can, so that the protocol
// can be tried end to end.
package main

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"

	"github.com/chrubit/restc/model"
	"github.com/chrubit/restc/plugin"
)

// pluginName is the id in the executable's name.
const pluginName = "echo"

// pluginVersion is the version in the manifest.
const pluginVersion = "0.1.0"

// The options of the plugin, besides host-env.
const (
	modeOption      = "mode"
	extraFileOption = "extra-file"
	labelOption     = "label"
)

// The values of the mode option.
const (
	okMode      = "ok"
	warnMode    = "warn"
	errorMode   = "error"
	crashMode   = "crash"
	badPathMode = "bad-path"
)

// The files the plugin writes.
const (
	reportFile   = "echo.txt"
	extraFile    = "extra/extra.txt"
	outsideFile  = "../" + reportFile
	extraContent = "extra\n"
)

// crashStatus is the exit status of the crash mode.
const crashStatus = 3

// echoGenerator implements both roles by describing the request.
type echoGenerator struct{}

// main serves the plugin command line.
func main() {
	os.Exit(plugin.Serve(echoGenerator{}))
}

// Manifest declares the options of the plugin.
func (echoGenerator) Manifest() plugin.Manifest {
	return plugin.Manifest{
		Name:          pluginName,
		Version:       pluginVersion,
		ModelVersions: []int{model.VERSION},
		Options: []plugin.OptionSpec{
			plugin.HostEnvSpec(),
			{
				Name:        modeOption,
				Type:        plugin.ENUM_OPTION,
				Description: "How the plugin behaves",
				Values:      []string{okMode, warnMode, errorMode, crashMode, badPathMode},
				Default:     okMode,
			},
			{Name: extraFileOption, Type: plugin.BOOL_OPTION, Description: "Write a second file", Default: "false"},
			{Name: labelOption, Type: plugin.STRING_OPTION, Description: "Text to report"},
		},
	}
}

// GenerateClient reports the request of a client build.
func (generator echoGenerator) GenerateClient(request plugin.Request) (plugin.Result, error) {
	return generator.generate(request)
}

// GenerateServer reports the request of a server build.
func (generator echoGenerator) GenerateServer(request plugin.Request) (plugin.Result, error) {
	return generator.generate(request)
}

// generate behaves as the mode option asks.
func (echoGenerator) generate(request plugin.Request) (plugin.Result, error) {
	fmt.Fprintf(os.Stderr, "generating a %s from %s\n", request.Role, request.SchemaDir)

	hostEnv, err := plugin.ResolveHostEnv(request)
	if err != nil {
		return plugin.Result{}, err
	}

	position := request.Model.Service.Pos
	result := plugin.Result{
		Files:       []plugin.File{{Path: reportFile, Content: describe(request, hostEnv)}},
		Diagnostics: []plugin.Diagnostic{{Severity: plugin.INFO_SEVERITY, Message: "echoed the request"}},
	}
	if request.Options[extraFileOption] == "true" {
		result.Files = append(result.Files, plugin.File{Path: extraFile, Content: extraContent})
	}

	switch request.Options[modeOption] {
	case warnMode:
		result.Diagnostics = append(result.Diagnostics,
			plugin.Diagnostic{Severity: plugin.WARNING_SEVERITY, Message: "asked to warn", Pos: &position})
	case errorMode:
		return result, errors.New("asked to fail")
	case crashMode:
		os.Exit(crashStatus)
	case badPathMode:
		result.Files[0].Path = outsideFile
	}
	return result, nil
}

// describe writes what the request holds, in an order that depends on the request alone.
func describe(request plugin.Request, hostEnv string) string {
	var report strings.Builder
	fmt.Fprintf(&report, "role: %s\n", request.Role)
	fmt.Fprintf(&report, "schema_dir: %s\n", request.SchemaDir)
	fmt.Fprintf(&report, "output_dir: %s\n", request.OutputDir)
	fmt.Fprintf(&report, "host_env: %s\n", hostEnv)

	report.WriteString("options:\n")
	for _, name := range slices.Sorted(maps.Keys(request.Options)) {
		fmt.Fprintf(&report, "  %s=%s\n", name, request.Options[name])
	}
	fmt.Fprintf(&report, "endpoints: %d\n", countEndpoints(request.Model))
	return report.String()
}

// countEndpoints returns the number of declared endpoints.
func countEndpoints(checked *model.Model) int {
	count := 0
	for _, resource := range checked.Resources {
		count += len(resource.Endpoints)
	}
	return count
}
