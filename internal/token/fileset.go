// SPDX-License-Identifier: GPL-3.0-or-later

package token

import (
	"fmt"
	"sort"
)

// Pos is a compact source location: a file's base plus a byte offset.
// Resolve it to a line and column with FileSet.Position.
type Pos int

// NoPos is the zero Pos; it never refers to a real location.
const NoPos Pos = 0

// Position is a resolved, human-readable location. Line and Column are
// 1-based, Offset is a 0-based byte offset, and Column counts bytes.
type Position struct {
	File   string
	Offset int
	Line   int
	Column int
}

func (position Position) IsValid() bool {
	return position.Line > 0
}

func (position Position) String() string {
	if !position.IsValid() {
		return "-"
	}
	return fmt.Sprintf("%s:%d:%d", position.File, position.Line, position.Column)
}

// File describes one source file inside a FileSet.
type File struct {
	name        string
	base        int
	size        int
	lineOffsets []int // byte offset where each line starts; the first is always 0
}

// Pos converts a byte offset within this file to a Pos.
func (file *File) Pos(offset int) Pos {
	return Pos(file.base + offset)
}

// AddLine records that a new line starts at offset. The lexer calls this
// after every newline; offsets that are not increasing are ignored.
func (file *File) AddLine(offset int) {
	lastLineStart := file.lineOffsets[len(file.lineOffsets)-1]
	if offset > lastLineStart && offset <= file.size {
		file.lineOffsets = append(file.lineOffsets, offset)
	}
}

func (file *File) position(offset int) Position {
	lineIndex := sort.Search(len(file.lineOffsets), func(index int) bool {
		return file.lineOffsets[index] > offset
	}) - 1

	return Position{
		File:   file.name,
		Offset: offset,
		Line:   lineIndex + 1,
		Column: offset - file.lineOffsets[lineIndex] + 1,
	}
}

// FileSet gives every file a unique range of Pos values, so one Pos is
// enough to identify a location across all files. It is not safe for
// concurrent use.
type FileSet struct {
	files    []*File
	nextBase int
}

func NewFileSet() *FileSet {
	return &FileSet{nextBase: 1} // base 0 is reserved for NoPos
}

// AddFile registers a file of the given size and returns it for the lexer to fill in.
func (set *FileSet) AddFile(name string, size int) *File {
	file := &File{name: name, base: set.nextBase, size: size, lineOffsets: []int{0}}
	set.files = append(set.files, file)
	set.nextBase += size + 1 // +1 so a file's end-of-file Pos never collides with the next file
	return file
}

// Position resolves a Pos to its file, line and column. It returns an
// invalid Position for NoPos or a Pos that belongs to no file.
func (set *FileSet) Position(pos Pos) Position {
	file := set.fileContaining(pos)
	if file == nil {
		return Position{}
	}
	return file.position(int(pos) - file.base)
}

func (set *FileSet) fileContaining(pos Pos) *File {
	index := sort.Search(len(set.files), func(index int) bool {
		return set.files[index].base > int(pos)
	}) - 1
	if index < 0 {
		return nil
	}
	file := set.files[index]
	if int(pos) > file.base+file.size {
		return nil
	}
	return file
}
