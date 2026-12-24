// SPDX-License-Identifier: GPL-3.0-or-later

package command

import (
	"fmt"
	"io"
	"text/tabwriter"

	"github.com/chrubit/restc/internal/codegen"
)

// pluginListName is the name of the list subcommand of plugin.
const pluginListName = "list"

// pluginListUsage is the help text of the plugin list command.
const pluginListUsage = `Usage: restc plugin list [--format text|json]

List the plugins on PATH that "restc build" could run. No plugin is started.

  --format text|json    output format (default "text")
`

// noPluginsMessage is what the text form says when there is nothing to list.
const noPluginsMessage = "no plugins found in PATH"

// pluginListView is the JSON form of the plugin list.
type pluginListView struct {
	Plugins []installedPluginView `json:"plugins"`
}

// installedPluginView is one plugin of the list.
type installedPluginView struct {
	ID         string `json:"id"`
	Executable string `json:"executable"`
	Path       string `json:"path"`
}

// pluginListCommand describes "restc plugin list".
func pluginListCommand() command {
	return command{name: pluginListName, summary: "list the plugins on PATH", usage: pluginListUsage, run: runPluginList}
}

// runPluginList prints the installed plugins in the chosen format.
func runPluginList(env environment, args []string) error {
	flags := newFlagSet(pluginListName)
	formatValue := addFormatFlag(flags)
	if err := parseFlags(flags, args); err != nil {
		return flagFailure(err)
	}
	if err := rejectArguments(flags); err != nil {
		return usageFailure(err)
	}
	format, err := parseFormat(*formatValue)
	if err != nil {
		return usageFailure(err)
	}

	installed, err := codegen.Discover()
	if err != nil {
		return schemaFailure(err)
	}
	if format == jsonFormat {
		return writeJSON(env.stdout, newPluginListView(installed))
	}
	if len(installed) == 0 {
		fmt.Fprintln(env.stderr, noPluginsMessage)
		return nil
	}
	return printPluginTable(env.stdout, installed)
}

// newPluginListView converts the list, which is empty rather than null without plugins.
func newPluginListView(installed []codegen.InstalledPlugin) pluginListView {
	view := pluginListView{Plugins: []installedPluginView{}}
	for _, plugin := range installed {
		view.Plugins = append(view.Plugins, installedPluginView(plugin))
	}
	return view
}

// printPluginTable writes the ids and executables in two columns.
func printPluginTable(output io.Writer, installed []codegen.InstalledPlugin) error {
	table := tabwriter.NewWriter(output, 0, 0, 2, ' ', 0)
	fmt.Fprintln(table, "ID\tEXECUTABLE")
	for _, plugin := range installed {
		fmt.Fprintf(table, "%s\t%s\n", plugin.ID, plugin.Executable)
	}
	return table.Flush()
}
