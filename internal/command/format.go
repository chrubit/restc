// SPDX-License-Identifier: GPL-3.0-or-later

package command

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/spf13/pflag"
)

// outputFormat is a value of --format.
type outputFormat string

// The output formats. Text is for people and is the default, JSON is for programs.
const (
	textFormat outputFormat = "text"
	jsonFormat outputFormat = "json"
)

// jsonIndent is one level of indentation in JSON output.
const jsonIndent = "  "

// addFormatFlag declares --format with its default.
func addFormatFlag(flags *pflag.FlagSet) *string {
	return flags.String(formatFlag, string(textFormat), "output format: text or json")
}

// parseFormat returns the format named by the value of --format.
func parseFormat(value string) (outputFormat, error) {
	switch format := outputFormat(value); format {
	case textFormat, jsonFormat:
		return format, nil
	default:
		return "", fmt.Errorf("%w: %q, expected %q or %q", ErrInvalidFormat, value, textFormat, jsonFormat)
	}
}

// writeJSON writes value as indented JSON. HTML characters stay as they are, since the output
// is read by programs and people rather than embedded in pages.
func writeJSON(output io.Writer, value any) error {
	encoder := json.NewEncoder(output)
	encoder.SetIndent("", jsonIndent)
	encoder.SetEscapeHTML(false)
	return encoder.Encode(value)
}
