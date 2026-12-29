// Package vterm is libvterm, a VT220/xterm terminal emulator library, in
// pure Go. The API follows github.com/mattn/go-libvterm.
package vterm

import (
	"encoding/binary"
	"errors"
	"image/color"
	"runtime"

	"github.com/mattn/go-libvterm-wasm2go/internal/engine"
)

// Attr is an attribute of the pen.
type Attr int

const (
	AttrNone       Attr = 0
	AttrBold       Attr = 1
	AttrUnderline  Attr = 2
	AttrItalic     Attr = 3
	AttrBlink      Attr = 4
	AttrReverse    Attr = 5
	AttrConceal    Attr = 6
	AttrStrike     Attr = 7
	AttrFont       Attr = 8
	AttrForeground Attr = 9
	AttrBackground Attr = 10
	AttrSmall      Attr = 11
	AttrBaseline   Attr = 12
)

// ErrClosed is returned by Read and Write after Close.
var ErrClosed = errors.New("vterm: closed")

// maxCells keeps the memory of a screen far below the 4 GiB an engine has.
const maxCells = 1 << 24

// The layout of what screen_get_cell writes, in 32 bit words.
const (
	cellChars = 6
	cellWidth = cellChars
	cellAttrs = cellWidth + 1
	cellFg    = cellAttrs + 12
	cellBg    = cellFg + 1
	cellFgRGB = cellFg + 2
	cellBgRGB = cellFg + 3
	cellWords = cellFg + 4
)

// VTerm is a terminal. Each has an engine and memory of its own: different
// terminals can be used at the same time, but one terminal must not be used
// from multiple goroutines at once.
//
// The callbacks of the Screen are called while Write, Flush and the like run,
// and may use the terminal.
type VTerm struct {
	mod    *engine.Module // nil once closed
	calls  int            // running calls that call back
	screen *Screen
	cell   int32 // buffer for screen_get_cell
}

// New returns a terminal of the given size. It panics if the size is not
// positive or unreasonably large.
func New(rows, cols int) *VTerm {
	checkSize(rows, cols)
	vt := &VTerm{}
	vt.screen = &Screen{vt: vt}
	vt.mod = engine.New(&host{screen: vt.screen})
	vt.mod.Initialize()
	vt.mod.TermNew(int32(rows), int32(cols))
	vt.cell = vt.mod.BufNew(4 * cellWords)
	return vt
}

func checkSize(rows, cols int) {
	if rows < 1 || cols < 1 || rows > maxCells/cols {
		panic("vterm: invalid size")
	}
}

// engine returns the engine, and panics if the terminal is closed.
func (vt *VTerm) engine() *engine.Module {
	if vt.mod == nil {
		panic(ErrClosed)
	}
	return vt.mod
}

func (vt *VTerm) memory(p int32) []byte {
	return vt.mod.Memory()[uint32(p):]
}

// enter returns the engine for a call that may call back, and what to do at
// the end of it: if a callback closed the terminal, the memory the engine
// runs in is released only then.
func (vt *VTerm) enter() (m *engine.Module, leave func()) {
	m = vt.engine()
	vt.calls++
	return m, func() {
		vt.calls--
		if vt.mod == nil && vt.calls == 0 {
			m.ReleaseMemory()
		}
	}
}

// Close releases the terminal, which must not be used anymore. The memory of
// a terminal that is not closed is released once the garbage collector finds
// the terminal, which sees little of the memory.
func (vt *VTerm) Close() error {
	m := vt.mod
	vt.mod = nil
	if m != nil && vt.calls == 0 {
		m.ReleaseMemory()
	}
	return nil
}

// Size returns the rows and columns.
func (vt *VTerm) Size() (int, int) {
	m := vt.engine()
	return int(m.TermRows()), int(m.TermCols())
}

// SetSize changes the size. It panics if the size is not positive or
// unreasonably large.
func (vt *VTerm) SetSize(rows, cols int) {
	checkSize(rows, cols)
	m, leave := vt.enter()
	defer leave()
	m.TermSetSize(int32(rows), int32(cols))
}

// KeyboardStartPaste starts a bracketed paste, if the program in the
// terminal asked for it.
func (vt *VTerm) KeyboardStartPaste() {
	vt.engine().TermStartPaste()
}

// KeyboardStopPaste ends a bracketed paste.
func (vt *VTerm) KeyboardStopPaste() {
	vt.engine().TermEndPaste()
}

// ObtainState returns the state of the terminal.
func (vt *VTerm) ObtainState() *State {
	return &State{vt: vt}
}

// Read reads what the terminal sends to the program in it, such as answers
// to queries. It returns 0 and no error when there is nothing to read.
// libvterm keeps up to 4096 bytes and drops the rest.
func (vt *VTerm) Read(b []byte) (int, error) {
	if vt.mod == nil {
		return 0, ErrClosed
	}
	n := min(len(b), 4096)
	if n == 0 {
		return 0, nil
	}
	p := vt.mod.BufNew(int32(n))
	defer vt.mod.BufFree(p)
	n = int(vt.mod.TermRead(p, int32(n)))
	return copy(b, vt.memory(p)[:n]), nil
}

// Write feeds the output of a program to the terminal.
func (vt *VTerm) Write(b []byte) (int, error) {
	if vt.mod == nil {
		return 0, ErrClosed
	}
	if len(b) == 0 {
		return 0, nil
	}
	m, leave := vt.enter() // a callback may close the terminal
	defer leave()
	size := min(len(b), 64<<10)
	p := m.BufNew(int32(size))
	defer m.BufFree(p)
	written := 0
	for written < len(b) {
		if vt.mod == nil {
			return written, ErrClosed
		}
		n := copy(vt.memory(p)[:size], b[written:])
		m.TermWrite(p, int32(n))
		written += n
	}
	return written, nil
}

// ObtainScreen returns the screen of the terminal, always the same.
func (vt *VTerm) ObtainScreen() *Screen {
	return vt.screen
}

// UTF8 reports whether the input is taken for UTF-8.
func (vt *VTerm) UTF8() bool {
	return vt.engine().TermGetUtf8() != 0
}

// SetUTF8 sets whether the input is UTF-8. It is not by default. Call
// Screen.Reset after it.
func (vt *VTerm) SetUTF8(b bool) {
	vt.engine().TermSetUtf8(boolInt(b))
}

func boolInt(b bool) int32 {
	if b {
		return 1
	}
	return 0
}

// Pos is a position on the screen.
type Pos struct {
	row, col int
}

// NewPos returns the position of a row and column, from 0.
func NewPos(row, col int) *Pos {
	return &Pos{row: row, col: col}
}

// Col returns the column.
func (pos *Pos) Col() int {
	return pos.col
}

// Row returns the row.
func (pos *Pos) Row() int {
	return pos.row
}

// Rect is an area of the screen. The end row and column are not in it.
type Rect struct {
	startRow, endRow, startCol, endCol int
}

// NewRect returns the area from the start up to, not including, the end.
func NewRect(start_row, end_row, start_col, end_col int) *Rect {
	return &Rect{startRow: start_row, endRow: end_row, startCol: start_col, endCol: end_col}
}

func newRect(startRow, endRow, startCol, endCol int32) *Rect {
	return NewRect(int(startRow), int(endRow), int(startCol), int(endCol))
}

// StartRow returns the first row.
func (rect *Rect) StartRow() int {
	return rect.startRow
}

// EndRow returns the row after the last.
func (rect *Rect) EndRow() int {
	return rect.endRow
}

// StartCol returns the first column.
func (rect *Rect) StartCol() int {
	return rect.startCol
}

// EndCol returns the column after the last.
func (rect *Rect) EndCol() int {
	return rect.endCol
}

// Screen is the screen of a terminal: its cells, and the callbacks for
// their changes. Reset must be called before the first use.
type Screen struct {
	vt *VTerm

	UserData     interface{}
	OnDamage     func(*Rect) int
	OnResize     func(int, int) int
	OnMoveRect   func(*Rect, *Rect) int // destination and source; return 0 to get OnDamage instead
	OnMoveCursor func(*Pos, *Pos, bool) int
	OnBell       func() int
}

// Flush calls the callbacks for the changes that were not reported yet.
func (scr *Screen) Flush() error {
	m, leave := scr.vt.enter()
	defer leave()
	m.ScreenFlush()
	return nil
}

// GetCellAt returns the cell at a row and column.
func (scr *Screen) GetCellAt(row, col int) (*ScreenCell, error) {
	return scr.GetCell(NewPos(row, col))
}

// GetCell returns the cell at pos. It fails outside of the screen.
func (scr *Screen) GetCell(pos *Pos) (*ScreenCell, error) {
	vt := scr.vt
	m := vt.engine()
	// The engine checks the position, as far as it fits.
	if int(int32(pos.row)) != pos.row || int(int32(pos.col)) != pos.col ||
		m.ScreenGetCell(int32(pos.row), int32(pos.col), vt.cell) == 0 {
		return nil, errors.New("GetCell")
	}
	var cell ScreenCell
	mem := vt.memory(vt.cell)
	for i := range cell.w {
		cell.w[i] = binary.LittleEndian.Uint32(mem[4*i:])
	}
	runtime.KeepAlive(m) // mem is not Go memory
	return &cell, nil
}

func (scr *Screen) contains(pos *Pos) bool {
	rows, cols := scr.vt.Size()
	return pos.row >= 0 && pos.row < rows && pos.col >= 0 && pos.col < cols
}

// GetChars reads the text of an area into r, up to its length, and sets the
// length of r to what was read. Lines are separated by '\n'. The part of the
// area outside of the screen is ignored.
func (scr *Screen) GetChars(r *[]rune, rect *Rect) int {
	m := scr.vt.engine()
	rows, cols := scr.vt.Size()
	startRow, endRow := max(rect.startRow, 0), min(rect.endRow, rows)
	startCol, endCol := max(rect.startCol, 0), min(rect.endCol, cols)
	if len(*r) == 0 || startRow >= endRow || startCol >= endCol {
		*r = []rune{}
		return 0
	}
	// 6 characters for each cell, and the line ends
	l := min(len(*r), (endRow-startRow)*((endCol-startCol)*cellChars+1))
	p := m.BufNew(int32(4 * l))
	defer m.BufFree(p)
	n := int(uint32(m.ScreenGetChars(p, int32(l), int32(startRow), int32(endRow), int32(startCol), int32(endCol))))
	n = min(n, l)
	*r = make([]rune, n)
	mem := scr.vt.memory(p)
	for i := range *r {
		(*r)[i] = rune(binary.LittleEndian.Uint32(mem[4*i:]))
	}
	return n
}

// Reset clears the screen and resets the terminal. A hard reset is like
// turning it on again.
func (scr *Screen) Reset(hard bool) {
	m, leave := scr.vt.enter()
	defer leave()
	m.ScreenReset(boolInt(hard))
}

// EnableAltScreen lets programs switch to the alternate screen. It is off by
// default, and cannot be turned off again.
func (scr *Screen) EnableAltScreen(e bool) {
	m, leave := scr.vt.enter()
	defer leave()
	m.ScreenEnableAltscreen(boolInt(e))
}

// IsEOL reports whether all cells from pos to the end of the line are empty.
func (scr *Screen) IsEOL(pos *Pos) bool {
	m := scr.vt.engine()
	return scr.contains(pos) && m.ScreenIsEol(int32(pos.row), int32(pos.col)) != 0
}

// ScreenCell is a copy of a cell of the screen.
type ScreenCell struct {
	w [cellWords]uint32
}

// Chars returns the character of the cell, followed by the characters
// combined with it. The first is 0 if the cell is empty, and -1 if it is the
// second half of a wide character. A wide character without combining ones is
// followed by a 0.
func (sc *ScreenCell) Chars() []rune {
	n := sc.Width()
	for n < cellChars && sc.w[n-1] != 0 && sc.w[n] != 0 {
		n++
	}
	chars := make([]rune, n)
	for i := range chars {
		chars[i] = rune(sc.w[i])
	}
	return chars
}

// Width returns the number of columns: 2 for a wide character, or 1.
func (sc *ScreenCell) Width() int {
	return int(sc.w[cellWidth])
}

// Attrs are the attributes of a cell.
type Attrs struct {
	Bold      int
	Underline int // 1: single, 2: double, 3: curly
	Italic    int
	Blink     int
	Reverse   int
	Strike    int
	Font      int // 0 to 9
	Dwl       int // double-width line
	Dhl       int // double-height line, 1: top, 2: bottom
	Conceal   int
	Small     int
	Baseline  int // 1: raised, 2: lowered
}

// Attrs returns the attributes of the cell.
func (sc *ScreenCell) Attrs() *Attrs {
	a := func(i int) int { return int(sc.w[cellAttrs+i]) }
	return &Attrs{
		Bold:      a(0),
		Underline: a(1),
		Italic:    a(2),
		Blink:     a(3),
		Reverse:   a(4),
		Conceal:   a(5),
		Strike:    a(6),
		Font:      a(7),
		Dwl:       a(8),
		Dhl:       a(9),
		Small:     a(10),
		Baseline:  a(11),
	}
}

// Fg returns the foreground color, a color.RGBA.
func (sc *ScreenCell) Fg() color.Color {
	return (&VTermColor{sc.w[cellFgRGB]}).rgba()
}

// Bg returns the background color, a color.RGBA.
func (sc *ScreenCell) Bg() color.Color {
	return (&VTermColor{sc.w[cellBgRGB]}).rgba()
}

// FgColor returns the foreground color as it was set, maybe an index into
// the palette.
func (sc *ScreenCell) FgColor() VTermColor {
	return VTermColor{sc.w[cellFg]}
}

// BgColor returns the background color as it was set, maybe an index into
// the palette.
func (sc *ScreenCell) BgColor() VTermColor {
	return VTermColor{sc.w[cellBg]}
}

// State is the state of a terminal.
type State struct {
	vt *VTerm
}

// ConvertVTermColorToRGB returns the RGB value of a color, looking it up in
// the palette if needed.
func (s *State) ConvertVTermColorToRGB(col VTermColor) color.RGBA {
	return (&VTermColor{uint32(s.vt.engine().StateToRgb(int32(col.v)))}).rgba()
}

// SetDefaultColors sets the colors of text without any. Call Screen.Reset
// after it.
func (s *State) SetDefaultColors(fg, bg color.RGBA) {
	s.vt.engine().StateSetDefaultColors(int32(NewVTermColorRGB(fg).v), int32(NewVTermColorRGB(bg).v))
}

// GetDefaultColors returns the colors of text without any.
func (s *State) GetDefaultColors() (fg, bg VTermColor) {
	m := s.vt.engine()
	return VTermColor{uint32(m.StateGetDefaultColor(0))}, VTermColor{uint32(m.StateGetDefaultColor(1))}
}

// SetPaletteColor sets a color of the palette. index is between 0 and 15,
// 0-7 are normal colors and 8-15 are bright colors.
func (s *State) SetPaletteColor(index int, col VTermColor) {
	checkIndex(index)
	s.vt.engine().StateSetPaletteColor(int32(index), int32(col.v))
}

// GetPaletteColor returns a color of the palette. index is between 0 and 15,
// 0-7 are normal colors and 8-15 are bright colors.
func (s *State) GetPaletteColor(index int) VTermColor {
	checkIndex(index)
	return VTermColor{uint32(s.vt.engine().StateGetPaletteColor(int32(index)))}
}

func checkIndex(index int) {
	if index < 0 || index >= 16 {
		panic("Index out of range")
	}
}
