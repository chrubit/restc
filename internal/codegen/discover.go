// SPDX-License-Identifier: GPL-3.0-or-later

package codegen

import (
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

// InstalledPlugin is a plugin found on PATH.
type InstalledPlugin struct {
	ID         string
	Executable string // file name, for example restc-gen-go
	Path       string // absolute path of the executable that restc would run
}

// Discover lists the plugins a build could run, sorted by id. It starts none of them. An
// error comes only from the system: directories and entries that do not qualify are skipped.
func Discover() ([]InstalledPlugin, error) {
	var installed []InstalledPlugin
	for _, id := range candidateIDs(filepath.SplitList(os.Getenv("PATH"))) {
		if found, ok := installedPlugin(id); ok {
			installed = append(installed, found)
		}
	}
	return installed, nil
}

// candidateIDs returns the ids that some file name in the directories could stand for.
func candidateIDs(directories []string) []string {
	ids := map[string]bool{}
	for _, directory := range directories {
		entries, err := os.ReadDir(directory)
		if err != nil {
			continue
		}

		for _, entry := range entries {
			id, prefixed := strings.CutPrefix(withoutExecutableExtension(entry.Name()), executablePrefix)
			if prefixed && IsPluginID(id) {
				ids[id] = true
			}
		}
	}
	return slices.Sorted(maps.Keys(ids))
}

// installedPlugin describes the executable a build would run for the id, if there is one.
// Asking findPlugin keeps the list and the build in agreement about shadowing and about which
// files can run.
func installedPlugin(id string) (InstalledPlugin, bool) {
	path, err := findPlugin(id)
	if err != nil {
		return InstalledPlugin{}, false
	}

	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return InstalledPlugin{}, false
	}
	return InstalledPlugin{ID: id, Executable: filepath.Base(path), Path: path}, true
}

// withoutExecutableExtension removes the extension that Windows leaves out of a command name.
func withoutExecutableExtension(name string) string {
	if runtime.GOOS != "windows" {
		return name
	}

	extension := filepath.Ext(name)
	for _, executable := range filepath.SplitList(os.Getenv("PATHEXT")) {
		if strings.EqualFold(extension, executable) {
			return strings.TrimSuffix(name, extension)
		}
	}
	return name
}
