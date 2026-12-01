package token

import "testing"

func TestFilePosition(t *testing.T) {
	// "ab\ncd\n\nf" has lines starting at offsets 0, 3, 6 and 7.
	const src = "ab\ncd\n\nf"
	fset := NewFileSet()
	file := fset.AddFile("a.rsl", len(src))
	for offset, char := range []byte(src) {
		if char == '\n' {
			file.AddLine(offset + 1)
		}
	}

	tests := []struct {
		// offset is the byte offset to convert.
		offset int

		// line is the expected 1-based line.
		line int

		// column is the expected 1-based column.
		column int
	}{
		{0, 1, 1},
		{1, 1, 2},

		// The newline itself belongs to the line it ends.
		{2, 1, 3},
		{3, 2, 1},
		{5, 2, 3},
		{6, 3, 1},
		{7, 4, 1},

		// The end of the file is a valid position.
		{8, 4, 2},
	}
	for _, tt := range tests {
		got := file.Position(file.Pos(tt.offset))
		if got.Line != tt.line || got.Column != tt.column || got.Offset != tt.offset || got.Filename != "a.rsl" {
			t.Errorf("Position(offset %d) = %+v, want line %d column %d", tt.offset, got, tt.line, tt.column)
		}
		if offset := file.Offset(file.Pos(tt.offset)); offset != tt.offset {
			t.Errorf("Offset(Pos(%d)) = %d", tt.offset, offset)
		}
	}
}

func TestAddLineIgnoresBadOffsets(t *testing.T) {
	file := NewFileSet().AddFile("a.rsl", 10)
	file.AddLine(5)

	// None of these may add a line: the offsets repeat or go backwards, or
	// are at or beyond the end of the file.
	file.AddLine(5)
	file.AddLine(3)
	file.AddLine(10)
	file.AddLine(0)
	if got := len(file.lineStarts); got != 2 {
		t.Errorf("lineStarts = %v, want 2 entries", file.lineStarts)
	}
}

func TestFileName(t *testing.T) {
	if got := NewFileSet().AddFile("a.rsl", 0).Name(); got != "a.rsl" {
		t.Errorf("Name() = %q, want %q", got, "a.rsl")
	}
}

// A valid Pos in a set with no files belongs to none of them.
func TestFileSetWithoutFiles(t *testing.T) {
	if got := NewFileSet().File(1); got != nil {
		t.Errorf("File(1) = %v, want nil", got)
	}
}

func TestNoPos(t *testing.T) {
	fset := NewFileSet()
	file := fset.AddFile("a.rsl", 1)
	if NoPos.IsValid() {
		t.Error("NoPos.IsValid() = true")
	}
	if !file.Pos(0).IsValid() {
		t.Error("first position of the first file is not valid")
	}
	if got := file.Position(NoPos); got.IsValid() {
		t.Errorf("File.Position(NoPos) = %+v, want zero", got)
	}
	if got := fset.Position(NoPos); got.IsValid() {
		t.Errorf("FileSet.Position(NoPos) = %+v, want zero", got)
	}
}

func TestFileSet(t *testing.T) {
	fset := NewFileSet()
	a := fset.AddFile("a.rsl", 4)
	empty := fset.AddFile("empty.rsl", 0)
	b := fset.AddFile("b.rsl", 4)
	a.AddLine(2)
	b.AddLine(2)

	tests := []struct {
		// name describes the lookup.
		name string

		// pos is the position to look up.
		pos Pos

		// wantFile is the file that must contain pos, or nil for none.
		wantFile *File

		// wantString is the expected text of the resolved Position.
		wantString string
	}{
		{"first byte of a", a.Pos(0), a, "a.rsl:1:1"},
		{"end of a", a.Pos(4), a, "a.rsl:2:3"},

		// A file of size 0 still owns one Pos, for its end of file.
		{"empty file", empty.Pos(0), empty, "empty.rsl:1:1"},

		// The end of a file does not collide with the start of the next.
		{"first byte of b", b.Pos(0), b, "b.rsl:1:1"},
		{"line 2 of b", b.Pos(3), b, "b.rsl:2:2"},
		{"past the last file", b.Pos(4) + 1, nil, "-"},
		{"no position", NoPos, nil, "-"},
	}
	for _, tt := range tests {
		if got := fset.File(tt.pos); got != tt.wantFile {
			t.Errorf("%s: File() = %v, want %v", tt.name, got, tt.wantFile)
		}
		if got := fset.Position(tt.pos).String(); got != tt.wantString {
			t.Errorf("%s: Position().String() = %q, want %q", tt.name, got, tt.wantString)
		}
	}
}

func TestPositionString(t *testing.T) {
	tests := []struct {
		// pos is the position to format.
		pos Position

		// want is the expected text.
		want string
	}{
		{Position{Filename: "a.rsl", Line: 3, Column: 7}, "a.rsl:3:7"},

		// Without a file name, only the line and column are shown.
		{Position{Line: 3, Column: 7}, "3:7"},

		// Without a line the position is not valid, whatever the file name.
		{Position{Filename: "a.rsl"}, "-"},
		{Position{}, "-"},
	}
	for _, tt := range tests {
		if got := tt.pos.String(); got != tt.want {
			t.Errorf("%+v.String() = %q, want %q", tt.pos, got, tt.want)
		}
	}
}

func TestPosPanicsOutsideFile(t *testing.T) {
	file := NewFileSet().AddFile("a.rsl", 2)
	tests := []struct {
		// name describes the misuse.
		name string

		// call performs it.
		call func()
	}{
		{"negative offset", func() { file.Pos(-1) }},
		{"offset past the end", func() { file.Pos(3) }},
		{"Pos before the file", func() { file.Offset(NoPos) }},
		{"Pos after the file", func() { file.Offset(file.Pos(2) + 1) }},
		{"negative file size", func() { NewFileSet().AddFile("b.rsl", -1) }},
	}
	for _, tt := range tests {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s: no panic", tt.name)
				}
			}()
			tt.call()
		}()
	}
}
