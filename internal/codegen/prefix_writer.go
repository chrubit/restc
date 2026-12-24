// SPDX-License-Identifier: GPL-3.0-or-later

package codegen

import (
	"bytes"
	"fmt"
	"io"
)

// prefixWriter passes a plugin's stderr through line by line, each line marked with the
// plugin's id. Call flush when the plugin is done.
type prefixWriter struct {
	output io.Writer
	prefix string

	// pending is the start of a line that has no newline yet.
	pending []byte
}

// newPrefixWriter returns a writer for the stderr of the plugin.
func newPrefixWriter(output io.Writer, pluginID string) *prefixWriter {
	return &prefixWriter{output: output, prefix: "[" + pluginID + "] "}
}

// Write emits every line that data completes. It never fails, since losing a log line is no
// reason to fail the plugin that wrote it.
func (writer *prefixWriter) Write(data []byte) (int, error) {
	writer.pending = append(writer.pending, data...)
	for {
		line, rest, complete := bytes.Cut(writer.pending, []byte("\n"))
		if !complete {
			return len(data), nil
		}

		writer.writeLine(line)
		writer.pending = rest
	}
}

// flush emits a last line that has no newline.
func (writer *prefixWriter) flush() {
	if len(writer.pending) > 0 {
		writer.writeLine(writer.pending)
		writer.pending = nil
	}
}

// writeLine emits one prefixed line.
func (writer *prefixWriter) writeLine(line []byte) {
	fmt.Fprintf(writer.output, "%s%s\n", writer.prefix, line)
}
