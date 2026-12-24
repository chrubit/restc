// SPDX-License-Identifier: GPL-3.0-or-later

package command

import (
	"bufio"
	"fmt"
	"io"

	"github.com/chrubit/restc/internal/token"
)

// positionView is a resolved position in JSON output.
type positionView struct {
	File   string `json:"file"`
	Line   int    `json:"line"`
	Column int    `json:"column"`
}

// newPositionView converts a resolved position.
func newPositionView(position token.Position) positionView {
	return positionView{File: position.File, Line: position.Line, Column: position.Column}
}

// tokenDump is the JSON form of the tokenize command.
type tokenDump struct {
	Files []tokenFileView `json:"files"`
}

// tokenFileView is the tokens of one file.
type tokenFileView struct {
	File   string      `json:"file"`
	Tokens []tokenView `json:"tokens"`
}

// tokenView is one token.
type tokenView struct {
	Kind string       `json:"kind"`
	Text string       `json:"text"`
	Pos  positionView `json:"pos"`
}

// newTokenDump resolves the positions of every token.
func newTokenDump(lexed *program) tokenDump {
	dump := tokenDump{Files: []tokenFileView{}}
	for _, file := range lexed.files {
		view := tokenFileView{File: file.name, Tokens: []tokenView{}}
		for _, tok := range file.tokens {
			view.Tokens = append(view.Tokens, tokenView{
				Kind: tok.Kind.String(),
				Text: tok.Text,
				Pos:  newPositionView(lexed.fileSet.Position(tok.Pos)),
			})
		}
		dump.Files = append(dump.Files, view)
	}
	return dump
}

// printTokenDump writes the tokens of every file under its name.
func printTokenDump(output io.Writer, lexed *program) error {
	buffered := bufio.NewWriter(output)
	for _, file := range lexed.files {
		fmt.Fprintf(buffered, "# %s\n\n", file.name)
		printTokens(buffered, lexed.fileSet, file.tokens)
		fmt.Fprintln(buffered)
	}
	return buffered.Flush()
}

// printTokens writes one tab-separated line per token: KIND, then its text.
// Illegal tokens get a third column with their position and error message.
func printTokens(output io.Writer, fileSet *token.FileSet, tokens []token.Token) {
	for _, tok := range tokens {
		fmt.Fprintf(output, "%s\t%s", tok.Kind, tok.Text)

		if tok.Kind == token.ILLEGAL {
			fmt.Fprintf(output, "\t%s: %s", fileSet.Position(tok.Pos), tok.Error)
		}
		fmt.Fprintln(output)
	}
}
