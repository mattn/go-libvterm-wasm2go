package vterm

import (
	"errors"
	"fmt"
	"image/color"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
)

func newTerm(t testing.TB, rows, cols int) (*VTerm, *Screen) {
	t.Helper()
	vt := New(rows, cols)
	t.Cleanup(func() { vt.Close() })
	vt.SetUTF8(true)
	screen := vt.ObtainScreen()
	screen.Reset(true)
	return vt, screen
}

func write(t testing.TB, vt *VTerm, s string) {
	t.Helper()
	if n, err := vt.Write([]byte(s)); n != len(s) || err != nil {
		t.Fatalf("Write: %d, %v", n, err)
	}
}

func cellAt(t testing.TB, screen *Screen, row, col int) *ScreenCell {
	t.Helper()
	cell, err := screen.GetCellAt(row, col)
	if err != nil {
		t.Fatal(err)
	}
	return cell
}

func text(vt *VTerm) string {
	rows, cols := vt.Size()
	r := make([]rune, rows*(cols+1))
	vt.ObtainScreen().GetChars(&r, NewRect(0, rows, 0, cols))
	return string(r)
}

func TestText(t *testing.T) {
	vt, screen := newTerm(t, 3, 20)
	write(t, vt, "Hello\r\n  世界\x1b[3;10Hx")
	if got, want := text(vt), "Hello\n  世界\n         x"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	for _, tt := range []struct {
		row, col int
		want     bool
	}{{0, 4, false}, {0, 5, true}, {2, 0, false}, {-1, 0, false}, {3, 0, false}, {0, 20, false}} {
		if got := screen.IsEOL(NewPos(tt.row, tt.col)); got != tt.want {
			t.Errorf("IsEOL(%d, %d) = %v", tt.row, tt.col, got)
		}
	}
	r := make([]rune, 3)
	if n := screen.GetChars(&r, NewRect(-5, 100, -5, 100)); n != 3 || string(r) != "Hel" {
		t.Errorf("GetChars into a short slice: %d, %q", n, string(r))
	}
	if n := screen.GetChars(&r, NewRect(2, 1, 0, 5)); n != 0 || len(r) != 0 {
		t.Errorf("GetChars of nothing: %d, %q", n, string(r))
	}
}

func TestChars(t *testing.T) {
	vt, screen := newTerm(t, 2, 10)
	write(t, vt, "a世e\u0301")
	for _, tt := range []struct {
		col, width int
		chars      []rune
	}{
		{0, 1, []rune{'a'}},
		{1, 2, []rune{'世', 0}},
		{2, 1, []rune{-1}},
		{3, 1, []rune{'e', 0x301}},
		{4, 1, []rune{0}},
	} {
		cell := cellAt(t, screen, 0, tt.col)
		if cell.Width() != tt.width || !reflect.DeepEqual(cell.Chars(), tt.chars) {
			t.Errorf("column %d: width %d, chars %q", tt.col, cell.Width(), cell.Chars())
		}
	}
	for _, p := range [][2]int{{-1, 0}, {0, -1}, {2, 0}, {0, 10}} {
		if _, err := screen.GetCellAt(p[0], p[1]); err == nil {
			t.Errorf("GetCellAt%v did not fail", p)
		}
	}
}

func TestAttrs(t *testing.T) {
	vt, screen := newTerm(t, 2, 20)
	write(t, vt, "\x1b[1;4:3;3;5;7;8;9;12mA\x1b[0;73mB\x1b[0mC")
	want := Attrs{Bold: 1, Underline: 3, Italic: 1, Blink: 1, Reverse: 1, Conceal: 1, Strike: 1, Font: 2}
	if got := *cellAt(t, screen, 0, 0).Attrs(); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
	if got, want := *cellAt(t, screen, 0, 1).Attrs(), (Attrs{Small: 1, Baseline: 1}); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
	if got := *cellAt(t, screen, 0, 2).Attrs(); got != (Attrs{}) {
		t.Errorf("got %+v, want none", got)
	}
}

func TestColor(t *testing.T) {
	vt, screen := newTerm(t, 2, 20)
	state := vt.ObtainState()
	write(t, vt, "\x1b[31;44mA\x1b[38;2;1;2;3;48;5;196mB\x1b[0mC")

	a := cellAt(t, screen, 0, 0)
	if got, want := a.Fg(), (color.RGBA{224, 0, 0, 255}); got != want {
		t.Errorf("red is %v, want %v", got, want)
	}
	fg, bg := a.FgColor(), a.BgColor()
	if i, ok := fg.GetIndex(); i != 1 || !ok || fg.IsRGB() {
		t.Errorf("index of red: %d, %v", i, ok)
	}
	if i, ok := bg.GetIndex(); i != 4 || !ok {
		t.Errorf("index of blue: %d, %v", i, ok)
	}

	b := cellAt(t, screen, 0, 1)
	fg = b.FgColor()
	if r, g, b, ok := fg.GetRGB(); r != 1 || g != 2 || b != 3 || !ok || fg.IsIndex() {
		t.Errorf("RGB: %d, %d, %d, %v", r, g, b, ok)
	}
	if got, want := b.Bg(), (color.RGBA{255, 0, 0, 255}); got != want {
		t.Errorf("color 196 is %v, want %v", got, want)
	}
	if got := state.ConvertVTermColorToRGB(NewVTermColorIndexed(196)); got != b.Bg() {
		t.Errorf("ConvertVTermColorToRGB: %v", got)
	}

	state.SetPaletteColor(1, NewVTermColorRGB(color.RGBA{10, 20, 30, 255}))
	if got, want := cellAt(t, screen, 0, 0).Fg(), (color.RGBA{10, 20, 30, 255}); got != want {
		t.Errorf("changed red is %v, want %v", got, want)
	}
	if got, want := state.GetPaletteColor(1), NewVTermColorRGB(color.NRGBA{10, 20, 30, 255}); got != want {
		t.Errorf("GetPaletteColor: %v, want %v", got, want)
	}

	state.SetDefaultColors(color.RGBA{1, 1, 1, 255}, color.RGBA{2, 2, 2, 255})
	screen.Reset(true)
	write(t, vt, "x")
	c := cellAt(t, screen, 0, 0)
	if c.Fg() != (color.RGBA{1, 1, 1, 255}) || c.Bg() != (color.RGBA{2, 2, 2, 255}) {
		t.Errorf("default colors: %v, %v", c.Fg(), c.Bg())
	}
	fg, bg = state.GetDefaultColors()
	if r, _, _, ok := fg.GetRGB(); r != 1 || !ok {
		t.Errorf("GetDefaultColors: %v, %v", fg, bg)
	}
}

func TestCallbacks(t *testing.T) {
	vt, screen := newTerm(t, 4, 10)
	screen.Flush()
	var log []string
	screen.OnDamage = func(r *Rect) int {
		// Reading the screen here is what it is for.
		cell := cellAt(t, screen, r.StartRow(), r.StartCol())
		log = append(log, fmt.Sprintf("damage %d-%d,%d-%d %q", r.StartRow(), r.EndRow(), r.StartCol(), r.EndCol(), cell.Chars()[0]))
		return 1
	}
	screen.OnMoveCursor = func(pos, old *Pos, visible bool) int {
		log = append(log, fmt.Sprintf("cursor %d,%d from %d,%d %v", pos.Row(), pos.Col(), old.Row(), old.Col(), visible))
		return 1
	}
	screen.OnBell = func() int { log = append(log, "bell"); return 1 }
	screen.OnMoveRect = func(dst, src *Rect) int {
		log = append(log, fmt.Sprintf("move %v to %v", *src, *dst))
		return 1
	}
	screen.OnResize = func(rows, cols int) int {
		log = append(log, fmt.Sprintf("resize %d,%d", rows, cols))
		return 1
	}
	write(t, vt, "x\a")
	want := []string{`damage 0-1,0-1 'x'`, "cursor 0,1 from 0,0 true", "bell"}
	if !reflect.DeepEqual(log, want) {
		t.Errorf("got %q, want %q", log, want)
	}
	log = nil
	write(t, vt, "\x1b[4;1H\n")
	if s := strings.Join(log, "|"); !strings.Contains(s, "move {1 4 0 10} to {0 3 0 10}") {
		t.Errorf("scroll: %q", log)
	}
	log = nil
	vt.SetSize(6, 12)
	if s := strings.Join(log, "|"); !strings.Contains(s, "resize 6,12") {
		t.Errorf("resize: %q", log)
	}
	if rows, cols := vt.Size(); rows != 6 || cols != 12 {
		t.Errorf("Size: %d, %d", rows, cols)
	}
}

func TestRead(t *testing.T) {
	vt, _ := newTerm(t, 4, 10)
	b := make([]byte, 100)
	if n, err := vt.Read(b); n != 0 || err != nil {
		t.Errorf("Read of nothing: %d, %v", n, err)
	}
	write(t, vt, "\x1b[2;3H\x1b[6n\x1b[?2004h")
	vt.KeyboardStartPaste()
	vt.KeyboardStopPaste()
	if n, err := vt.Read(nil); n != 0 || err != nil {
		t.Errorf("Read into nil: %d, %v", n, err)
	}
	n, err := vt.Read(b[:4])
	m, _ := vt.Read(b[n:])
	if got, want := string(b[:n+m]), "\x1b[2;3R\x1b[200~\x1b[201~"; n != 4 || got != want || err != nil {
		t.Errorf("got %q, want %q, %v", got, want, err)
	}
}

func TestAltScreen(t *testing.T) {
	vt, screen := newTerm(t, 2, 10)
	screen.EnableAltScreen(true)
	write(t, vt, "main\x1b[?1049h\x1b[Halt")
	if got := text(vt); got != "alt\n" {
		t.Errorf("alternate screen: %q", got)
	}
	write(t, vt, "\x1b[?1049l")
	if got := text(vt); got != "main\n" {
		t.Errorf("main screen: %q", got)
	}
}

// Input is written in pieces: neither a sequence nor a character may be lost
// between two of them.
func TestLargeWrite(t *testing.T) {
	vt, _ := newTerm(t, 2, 30)
	write(t, vt, strings.Repeat("\x1b[31m世界\r", 20000)+"\x1b[Kend")
	if got := text(vt); got != "end\n" {
		t.Errorf("got %q", got)
	}
}

func TestClose(t *testing.T) {
	vt := New(2, 10)
	screen := vt.ObtainScreen()
	screen.Reset(true)
	screen.OnBell = func() int { vt.Close(); return 1 }
	if _, err := vt.Write([]byte("a\a")); err != nil {
		t.Error(err)
	}
	if _, err := vt.Write([]byte("a")); !errors.Is(err, ErrClosed) {
		t.Errorf("Write: %v", err)
	}
	if _, err := vt.Read(make([]byte, 1)); !errors.Is(err, ErrClosed) {
		t.Errorf("Read: %v", err)
	}
	if err := vt.Close(); err != nil {
		t.Errorf("second Close: %v", err)
	}
	defer func() {
		if r := recover(); r != ErrClosed {
			t.Errorf("Size: %v", r)
		}
	}()
	vt.Size()
}

// The memory is released at Close, but not while the engine runs.
func TestCloseReleases(t *testing.T) {
	vt, screen := newTerm(t, 2, 10)
	m := vt.mod
	screen.OnBell = func() int {
		vt.Close()
		if len(m.Memory()) == 0 {
			t.Error("released in a callback")
		}
		return 1
	}
	write(t, vt, "a\ab")
	if len(m.Memory()) != 0 && runtime.GOOS == "linux" && strconv.IntSize == 64 {
		t.Error("not released")
	}
}

// Terminals that are not closed are left to the garbage collector.
func TestNoClose(t *testing.T) {
	for range 20000 {
		New(2, 10)
	}
}

func TestInvalidSize(t *testing.T) {
	for _, size := range [][2]int{{0, 80}, {25, 0}, {-1, 80}, {1 << 20, 1 << 20}} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("New%v did not panic", size)
				}
			}()
			New(size[0], size[1])
		}()
	}
}

func TestParallel(t *testing.T) {
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			vt := New(5, 20)
			defer vt.Close()
			vt.ObtainScreen().Reset(true)
			for j := range 200 {
				fmt.Fprintf(vt, "\x1b[Hterm %d %03d", i, j)
			}
			if got, want := strings.TrimSpace(text(vt)), fmt.Sprintf("term %d 199", i); got != want {
				t.Errorf("got %q, want %q", got, want)
			}
		}()
	}
	wg.Wait()
}

// Whatever the input, the terminal must neither stop nor leave its size.
func FuzzWrite(f *testing.F) {
	f.Add([]byte("\x1b[31mred\x1b[0m\r\n世界"), uint8(5), uint8(10))
	f.Add([]byte("\x1b[?1049h\x1b[2;3r\x1b[5S\x1b[3T\x1b#6\x1b]0;t\a\x1bP$qm\x1b\\"), uint8(1), uint8(1))
	f.Fuzz(func(t *testing.T, b []byte, rows, cols uint8) {
		vt, screen := newTerm(t, 10, 20)
		screen.EnableAltScreen(true)
		write(t, vt, string(b))
		vt.SetSize(int(rows)+1, int(cols)+1)
		write(t, vt, string(b))
		screen.Flush()
		text(vt)
	})
}

func BenchmarkNew(b *testing.B) {
	for b.Loop() {
		New(25, 80).Close()
	}
}

func BenchmarkWrite(b *testing.B) {
	vt, _ := newTerm(b, 25, 80)
	in := []byte(strings.Repeat("\x1b[32mHello \x1b[1;31mGolang\x1b[0m 世界, the quick brown fox\r\n", 100))
	b.SetBytes(int64(len(in)))
	for b.Loop() {
		vt.Write(in)
	}
}

func BenchmarkGetCell(b *testing.B) {
	vt, screen := newTerm(b, 25, 80)
	write(b, vt, "\x1b[32mHello")
	for b.Loop() {
		screen.GetCellAt(0, 0)
	}
}

// Input that corrupts the memory of libvterm 0.3.3, stops the program or
// never ends. See wasm/libvterm.patch.
func TestHostileInput(t *testing.T) {
	for _, tt := range []struct {
		name       string
		rows, cols int
		in         []string // each a write
		newRows    int      // resize after the first write if not 0
		newCols    int
	}{
		{"arguments", 5, 20, []string{"\x1b[" + strings.Repeat("1;", 1000) + "m"}, 0, 0},
		{"subarguments", 5, 20, []string{"\x1b[" + strings.Repeat("4:", 1000) + "m"}, 0, 0},
		{"scroll region", 20, 20, []string{"\x1b[10;15r", "\x1b[3S\x1b[2T"}, 5, 20},
		{"margins", 5, 40, []string{"\x1b[?69h\x1b[30;35s", "\x1b[1S\x1b[3@\x1b['}"}, 5, 10},
		{"saved cursor", 20, 20, []string{"\x1b[20;20H\x1b7", "\x1b8text"}, 3, 3},
		{"cursor after resize", 10, 20, []string{"\u0093\xfc", "x"}, 76, 162},
		{"repeat of nothing", 5, 20, []string{"\x1b[9b"}, 0, 0},
		{"repeat of a combining character", 5, 20, []string{"\u0301\x1b[9b"}, 0, 0},
		{"negative width", 5, 20, []string{"\x1b[4h\u0093\u0093text"}, 0, 0},
		{"wide character in one column", 5, 1, []string{"世界"}, 0, 0},
		{"double width in one column", 5, 1, []string{"\x1b#6\x1b[5Ctext"}, 0, 0},
		{"split escape", 5, 20, []string{"\x1bP$q\x1b", "\x00"}, 0, 0},
		{"large numbers", 5, 20, []string{"\x1b[5C\x1b[2147483646C\x1b[2147483646B\x1b]99999999999;x\a"}, 0, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			vt, screen := newTerm(t, tt.rows, tt.cols)
			onscreen := true
			screen.OnMoveCursor = func(pos, _ *Pos, _ bool) int {
				rows, cols := vt.Size()
				onscreen = pos.Row() >= 0 && pos.Row() < rows && pos.Col() >= 0 && pos.Col() < cols
				return 1
			}
			for i, in := range tt.in {
				write(t, vt, in)
				if i == 0 && tt.newRows != 0 {
					vt.SetSize(tt.newRows, tt.newCols)
				}
			}
			if !onscreen {
				t.Error("the cursor is outside of the screen")
			}
			write(t, vt, "\x1bc\x1b[Hz")
			if got := cellAt(t, screen, 0, 0).Chars()[0]; got != 'z' {
				t.Errorf("got %q after a reset", got)
			}
		})
	}
}

// A number too large for the screen moves to its edge.
func TestLargeNumber(t *testing.T) {
	vt, _ := newTerm(t, 5, 20)
	write(t, vt, "\x1b[5C\x1b[2147483646C\x1b[6n")
	b := make([]byte, 20)
	n, _ := vt.Read(b)
	if got, want := string(b[:n]), "\x1b[1;20R"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
