// SPDX-License-Identifier: GPL-3.0-or-later

package codegen

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// The permissions of what restc creates.
const (
	directoryMode  fs.FileMode = 0o755
	fileMode       fs.FileMode = 0o644
	executableMode fs.FileMode = 0o755
)

// applyAll makes every output directory match its plan and prints a summary of each. It takes
// no context: once writing starts it finishes, rather than leave a directory half written.
func applyAll(plans []changePlan, stdout io.Writer) error {
	for _, planned := range plans {
		if err := apply(planned); err != nil {
			return fmt.Errorf("%w: %q: %w", ErrWriteFailed, planned.target.output.name, err)
		}
		printSummary(stdout, planned)
	}
	return nil
}

// apply writes what is missing or changed, then removes what is extra. Unchanged files are
// not opened, so they keep their modification time.
func apply(planned changePlan) error {
	root := planned.target.output.path
	if err := os.MkdirAll(root, directoryMode); err != nil {
		return err
	}

	pending := slices.Concat(planned.missing, planned.changed)
	for _, file := range planned.files {
		if !slices.Contains(pending, file.path) {
			continue
		}
		if err := writeFile(root, file); err != nil {
			return err
		}
	}

	for _, name := range planned.extra {
		if err := removeExtra(root, name, planned.files); err != nil {
			return err
		}
	}
	return pruneDirectories(root)
}

// writeFile puts one file in place through a temporary file, so that it is never seen half
// written.
func writeFile(root string, file outputFile) error {
	if err := makeParents(root, file.path); err != nil {
		return err
	}
	destination := filepath.Join(root, filepath.FromSlash(file.path))

	temporary, err := writeTemporary(filepath.Dir(destination), file)
	if err != nil {
		return err
	}

	if err := replace(temporary, destination); err != nil {
		os.Remove(temporary)
		return err
	}
	return nil
}

// makeParents creates the missing directories above a file. Whatever else is in the way of
// one is removed, a symlink included, so nothing is ever written through a link.
func makeParents(root, name string) error {
	parent := path.Dir(name)
	if parent == "." {
		return nil
	}

	current := root
	for element := range strings.SplitSeq(parent, "/") {
		current = filepath.Join(current, element)

		info, err := os.Lstat(current)
		if err == nil && info.IsDir() {
			continue
		}
		if err != nil && !isAbsent(err) {
			return err
		}
		if err == nil {
			if err := os.Remove(current); err != nil {
				return err
			}
		}
		if err := os.Mkdir(current, directoryMode); err != nil {
			return err
		}
	}
	return nil
}

// writeTemporary writes the file under a temporary name in the directory and returns it. It
// leaves nothing behind when it fails.
func writeTemporary(directory string, file outputFile) (string, error) {
	temporary, err := os.CreateTemp(directory, temporaryPrefix+"*")
	if err != nil {
		return "", err
	}

	if err := fillFile(temporary, file); err != nil {
		temporary.Close()
		os.Remove(temporary.Name())
		return "", err
	}

	if err := temporary.Close(); err != nil {
		os.Remove(temporary.Name())
		return "", err
	}
	return temporary.Name(), nil
}

// fillFile writes the content and sets the mode, which the umask must not narrow.
func fillFile(destination *os.File, file outputFile) error {
	if _, err := destination.Write(file.content); err != nil {
		return err
	}
	if file.executable {
		return destination.Chmod(executableMode)
	}
	return destination.Chmod(fileMode)
}

// replace renames the temporary file over the destination. A rename cannot replace a
// directory, so one that is there is removed first.
func replace(temporary, destination string) error {
	info, err := os.Lstat(destination)
	if err == nil && info.IsDir() {
		if err := os.RemoveAll(destination); err != nil {
			return err
		}
	}
	return os.Rename(temporary, destination)
}

// removeExtra removes an entry that was not generated. Writing may already have replaced it
// or a directory above it, and then there is nothing to do.
func removeExtra(root, name string, files []outputFile) error {
	location := filepath.Join(root, filepath.FromSlash(name))

	info, err := os.Lstat(location)
	switch {
	case isAbsent(err):
		return nil
	case err != nil:
		return err
	case info.IsDir(), isGenerated(root, name, info, files):
		return nil
	}
	return os.Remove(location)
}

// isGenerated reports whether an extra name is another spelling of a generated file, as
// happens on a file system that ignores case. Removing it would remove the file just written.
func isGenerated(root, name string, info fs.FileInfo, files []outputFile) bool {
	for _, file := range files {
		if !strings.EqualFold(file.path, name) {
			continue
		}
		generated, err := os.Lstat(filepath.Join(root, filepath.FromSlash(file.path)))
		if err == nil && os.SameFile(info, generated) {
			return true
		}
	}
	return false
}

// pruneDirectories removes the directories under root that are left empty, deepest first.
func pruneDirectories(root string) error {
	var directories []string
	err := filepath.WalkDir(root, func(location string, entry fs.DirEntry, err error) error {
		if err == nil && entry.IsDir() && location != root {
			directories = append(directories, location)
		}
		return err
	})
	if err != nil {
		return err
	}

	// A walk visits a directory before what is inside it, so backwards is deepest first.
	for _, directory := range slices.Backward(directories) {
		if err := removeIfEmpty(directory); err != nil {
			return err
		}
	}
	return nil
}

// removeIfEmpty removes a directory that holds nothing.
func removeIfEmpty(directory string) error {
	entries, err := os.ReadDir(directory)
	if err != nil || len(entries) > 0 {
		return err
	}
	return os.Remove(directory)
}
