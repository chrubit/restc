// SPDX-License-Identifier: GPL-3.0-or-later

package codegen

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"path"
	"regexp"
	"strings"

	"github.com/chrubit/restc/plugin"
)

// temporaryPrefix starts the name of the files restc writes before renaming them into place.
// Plugins may not use it.
const temporaryPrefix = ".restc-tmp-"

// driveLetterPattern matches a path that starts on a Windows drive.
var driveLetterPattern = regexp.MustCompile(`^[A-Za-z]:`)

// outputFile is one file as it goes to disk.
type outputFile struct {
	// path is relative to the output directory, with forward slashes.
	path       string
	content    []byte
	executable bool
}

// readResponse decodes a response, prints its diagnostics and returns its files.
func readResponse(id string, output []byte, strict bool, stderr io.Writer) ([]outputFile, error) {
	result, err := decodeResponse(id, output)
	if err != nil {
		return nil, err
	}

	printDiagnostics(stderr, id, result.Diagnostics)
	if err := checkDiagnostics(id, result.Diagnostics, strict); err != nil {
		return nil, err
	}

	files, err := decodeFiles(id, result.Files)
	if err != nil {
		return nil, err
	}
	return files, validatePaths(id, files)
}

// decodeResponse parses the response, which must be one JSON object with known severities.
func decodeResponse(id string, output []byte) (plugin.Result, error) {
	var result plugin.Result
	if !bytes.HasPrefix(bytes.TrimSpace(output), []byte("{")) {
		return result, fmt.Errorf("%w: %q did not print a JSON object", ErrInvalidResponse, id)
	}
	if err := json.Unmarshal(output, &result); err != nil {
		return result, fmt.Errorf("%w: %q: %w", ErrInvalidResponse, id, err)
	}

	for _, diagnostic := range result.Diagnostics {
		switch diagnostic.Severity {
		case plugin.ERROR_SEVERITY, plugin.WARNING_SEVERITY, plugin.INFO_SEVERITY:
		default:
			return result, fmt.Errorf("%w: %q: unknown severity %q", ErrInvalidResponse, id, diagnostic.Severity)
		}
	}
	return result, nil
}

// checkDiagnostics fails on an error, and with strict on a warning.
func checkDiagnostics(id string, diagnostics []plugin.Diagnostic, strict bool) error {
	warned := false
	for _, diagnostic := range diagnostics {
		if diagnostic.Severity == plugin.ERROR_SEVERITY {
			return fmt.Errorf("%w: %q", ErrPluginReportedErrors, id)
		}
		warned = warned || diagnostic.Severity == plugin.WARNING_SEVERITY
	}
	if warned && strict {
		return fmt.Errorf("%w: %q, and --strict is set", ErrPluginReportedWarnings, id)
	}
	return nil
}

// decodeFiles turns the content of every file into bytes.
func decodeFiles(id string, files []plugin.File) ([]outputFile, error) {
	var decoded []outputFile
	for _, file := range files {
		content, err := decodeContent(file)
		if err != nil {
			return nil, fmt.Errorf("%w: %q: file %q: %w", ErrInvalidResponse, id, file.Path, err)
		}
		decoded = append(decoded, outputFile{path: file.Path, content: content, executable: file.Executable})
	}
	return decoded, nil
}

// decodeContent reads the content in its encoding.
func decodeContent(file plugin.File) ([]byte, error) {
	switch file.Encoding {
	case "":
		return []byte(file.Content), nil
	case plugin.BASE64_ENCODING:
		return base64.StdEncoding.DecodeString(file.Content)
	default:
		return nil, fmt.Errorf("unknown encoding %q", file.Encoding)
	}
}

// validatePaths checks every path by itself and against the others. Paths that differ only by
// case are one file on some systems, so they are rejected on all of them.
func validatePaths(id string, files []outputFile) error {
	taken := map[string]string{}
	for _, file := range files {
		if problem := pathProblem(file.path); problem != "" {
			return fmt.Errorf("%w: %q returned %q: %s", ErrInvalidOutputPath, id, file.path, problem)
		}
		folded := strings.ToLower(file.path)
		if first, found := taken[folded]; found {
			return fmt.Errorf("%w: %q returned %q and %q", ErrDuplicateOutputPath, id, first, file.path)
		}
		taken[folded] = file.path
	}
	return validateNesting(id, files, taken)
}

// validateNesting rejects a file that another file needs as its directory.
func validateNesting(id string, files []outputFile, taken map[string]string) error {
	for _, file := range files {
		for parent := path.Dir(file.path); parent != "."; parent = path.Dir(parent) {
			if other, found := taken[strings.ToLower(parent)]; found {
				return fmt.Errorf("%w: %q returned %q as a file and as the directory of %q",
					ErrInvalidOutputPath, id, other, file.path)
			}
		}
	}
	return nil
}

// pathProblem says why a path may not be written, or returns "" when it may.
func pathProblem(filePath string) string {
	switch {
	case strings.ContainsAny(filePath, "\\\x00"):
		return "it has a backslash or a NUL byte"
	case strings.HasPrefix(filePath, "/") || driveLetterPattern.MatchString(filePath):
		return "it is not relative"
	}
	for segment := range strings.SplitSeq(filePath, "/") {
		switch {
		case segment == "":
			return "it has an empty element"
		case segment == "." || segment == "..":
			return `it has a "." or ".." element`
		case strings.HasPrefix(segment, temporaryPrefix):
			return "names starting with " + temporaryPrefix + " belong to restc"
		}
	}
	return ""
}
