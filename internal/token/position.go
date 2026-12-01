package token

import (
	"cmp"
	"slices"
	"strconv"
	"sync"
)

// Pos is a compact position: an offset into a FileSet's address space.
// A single int keeps tokens and AST nodes small; the file, line and column
// are looked up only when a position is shown to the user.
type Pos int

// NoPos is the zero Pos, which means no position.
const NoPos Pos = 0

// IsValid reports whether p is a position.
func (p Pos) IsValid() bool { return p != NoPos }

// A File records the line offsets of one source file, so that a Pos can be
// converted to a line and column. Files are created by FileSet.AddFile.
// AddLine must not be called concurrently with any other method.
type File struct {
	// name is the file name that appears in messages.
	name string

	// base is the Pos of the file's first byte within its FileSet.
	base int

	// size is the length of the file in bytes. It bounds valid offsets.
	size int

	// lineStarts holds the offset of the first byte of each line, in
	// increasing order. The first line always starts at 0.
	lineStarts []int
}

// Name returns the file name given to AddFile.
func (f *File) Name() string { return f.name }

// AddLine records that a line starts at offset. An offset that is not larger
// than the previous line's, or not smaller than the file size, is ignored.
// This lets a lexer report every newline it passes without checking whether
// the file already knows about it, and ignores the empty line after a final
// newline.
func (f *File) AddLine(offset int) {
	lastLineStart := f.lineStarts[len(f.lineStarts)-1]
	if offset > lastLineStart && offset < f.size {
		f.lineStarts = append(f.lineStarts, offset)
	}
}

// Pos returns the Pos of the byte at offset. The offset may be the file size,
// which is the position of the end of the file. Pos panics if offset is
// outside the file.
func (f *File) Pos(offset int) Pos {
	if offset < 0 || offset > f.size {
		panic("token: file offset out of range")
	}
	return Pos(f.base + offset)
}

// Offset returns the offset of p in the file. Offset panics if p is not in
// the file.
func (f *File) Offset(p Pos) int {
	if int(p) < f.base || int(p) > f.base+f.size {
		panic("token: Pos out of range")
	}
	return int(p) - f.base
}

// Position returns the line and column of p. It returns the zero Position
// if p is NoPos.
func (f *File) Position(p Pos) Position {
	if !p.IsValid() {
		return Position{}
	}
	offset := f.Offset(p)
	lineIndex, startsLine := slices.BinarySearch(f.lineStarts, offset)
	if !startsLine {
		// BinarySearch returns the insertion point, which is the line after
		// the one that contains offset.
		lineIndex--
	}
	return Position{
		Filename: f.name,
		Offset:   offset,
		Line:     lineIndex + 1,
		Column:   offset - f.lineStarts[lineIndex] + 1,
	}
}

// A FileSet assigns each File a distinct range of Pos values.
// It is safe for concurrent use.
type FileSet struct {
	// mu guards the fields below, so files can be added while others read.
	mu sync.RWMutex

	// nextBase is the Pos given to the first byte of the next file added.
	nextBase int

	// files is ordered by base, which makes File a binary search.
	files []*File
}

// NewFileSet returns an empty FileSet.
func NewFileSet() *FileSet {
	// Pos 0 is NoPos, so the first file starts at 1.
	return &FileSet{nextBase: 1}
}

// AddFile adds a file of size bytes to the set and returns it.
// It panics if size is negative.
func (s *FileSet) AddFile(name string, size int) *File {
	if size < 0 {
		panic("token: negative file size")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	f := &File{name: name, base: s.nextBase, size: size, lineStarts: []int{0}}

	// The extra byte gives the end of the file its own Pos, which an error
	// at the end of input needs and must not share with the next file.
	s.nextBase += size + 1
	s.files = append(s.files, f)
	return f
}

// File returns the file that contains p, or nil if there is none.
func (s *FileSet) File(p Pos) *File {
	if !p.IsValid() {
		return nil
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	fileIndex, startsFile := slices.BinarySearchFunc(s.files, int(p), func(f *File, target int) int {
		return cmp.Compare(f.base, target)
	})
	if !startsFile {
		// The insertion point is the file after the one that contains p.
		fileIndex--
	}
	if fileIndex < 0 {
		return nil
	}
	file := s.files[fileIndex]
	if int(p) > file.base+file.size {
		// p lies past the end of the last file.
		return nil
	}
	return file
}

// Position returns the line and column of p. It returns the zero Position
// if no file contains p.
func (s *FileSet) Position(p Pos) Position {
	f := s.File(p)
	if f == nil {
		return Position{}
	}
	return f.Position(p)
}

// Position is a resolved source location. Line and Column are 1-based;
// Column counts bytes, not characters, so it is cheap to compute and stable
// for any input. The language server converts it for editors.
type Position struct {
	// Filename is the name of the file, or empty if it is not known.
	Filename string

	// Offset is the byte offset in the file, starting at 0.
	Offset int

	// Line is the line number, starting at 1. It is 0 for no position.
	Line int

	// Column is the byte offset within the line, starting at 1.
	Column int
}

// IsValid reports whether p is a location.
func (p Position) IsValid() bool { return p.Line > 0 }

// String returns "file:line:col", or "-" if p is not valid.
func (p Position) String() string {
	if !p.IsValid() {
		return "-"
	}
	s := strconv.Itoa(p.Line) + ":" + strconv.Itoa(p.Column)
	if p.Filename != "" {
		s = p.Filename + ":" + s
	}
	return s
}
