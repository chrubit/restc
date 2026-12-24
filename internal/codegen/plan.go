// SPDX-License-Identifier: GPL-3.0-or-later

package codegen

import (
	"bytes"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

// executableBits are the permission bits that make a file executable.
const executableBits = 0o111

// generatedOutput is what one plugin wants its output directory to hold.
type generatedOutput struct {
	target target
	files  []outputFile
}

// changePlan is how an output directory differs from what was generated. The lists are
// sorted and hold paths relative to the directory.
type changePlan struct {
	generatedOutput
	missing []string
	changed []string
	extra   []string
}

// writeCount is how many files have to be written.
func (planned changePlan) writeCount() int {
	return len(planned.missing) + len(planned.changed)
}

// hasDrift reports whether the directory differs at all.
func (planned changePlan) hasDrift() bool {
	return planned.writeCount() > 0 || len(planned.extra) > 0
}

// compareAll compares every output with the disk before any of them is changed.
func compareAll(outputs []generatedOutput) ([]changePlan, error) {
	var plans []changePlan
	for _, output := range outputs {
		planned, err := compare(output)
		if err != nil {
			return nil, fmt.Errorf("%w: cannot read %q: %w", ErrWriteFailed, output.target.output.name, err)
		}
		plans = append(plans, planned)
	}
	return plans, nil
}

// compare classifies every path as missing, changed, extra or unchanged. It only reads.
func compare(output generatedOutput) (changePlan, error) {
	planned := changePlan{generatedOutput: output}
	planned.files = slices.SortedFunc(slices.Values(output.files), func(left, right outputFile) int {
		return strings.Compare(left.path, right.path)
	})
	root := output.target.output.path

	entries, err := scanDirectory(root)
	if err != nil {
		return planned, err
	}

	returned := map[string]bool{}
	for _, file := range planned.files {
		returned[file.path] = true

		mode, found := entries[file.path]
		if !found {
			planned.missing = append(planned.missing, file.path)
			continue
		}

		same, err := isUnchanged(filepath.Join(root, filepath.FromSlash(file.path)), mode, file)
		if err != nil {
			return planned, err
		}
		if !same {
			planned.changed = append(planned.changed, file.path)
		}
	}

	// Directories are never extra: the ones left empty are removed after the files.
	for _, name := range slices.Sorted(maps.Keys(entries)) {
		if !entries[name].IsDir() && !returned[name] {
			planned.extra = append(planned.extra, name)
		}
	}
	return planned, nil
}

// scanDirectory returns the mode of every entry under root, by slash-separated path. Symlinks
// are reported as themselves and never followed. A root that is not there holds nothing.
func scanDirectory(root string) (map[string]fs.FileMode, error) {
	entries := map[string]fs.FileMode{}

	info, err := os.Lstat(root)
	if isAbsent(err) || (err == nil && !info.IsDir()) {
		return entries, nil
	}
	if err != nil {
		return nil, err
	}

	err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || path == root {
			return err
		}

		info, err := entry.Info()
		if err != nil {
			return err
		}

		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}

		entries[filepath.ToSlash(relative)] = info.Mode()
		return nil
	})
	return entries, err
}

// isUnchanged reports whether the entry on disk already is the file. Windows keeps no
// executable flag, so there it cannot differ.
func isUnchanged(path string, mode fs.FileMode, file outputFile) (bool, error) {
	if !mode.IsRegular() {
		return false, nil
	}
	if runtime.GOOS != "windows" && (mode.Perm()&executableBits != 0) != file.executable {
		return false, nil
	}

	content, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	return bytes.Equal(content, file.content), nil
}
