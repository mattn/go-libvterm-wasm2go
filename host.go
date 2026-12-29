package vterm

// host is what the engine imports: the callbacks of the screen.
type host struct {
	screen *Screen
}

func (h *host) Xon_damage(startRow, endRow, startCol, endCol int32) int32 {
	if f := h.screen.OnDamage; f != nil {
		return int32(f(newRect(startRow, endRow, startCol, endCol)))
	}
	return 0
}

func (h *host) Xon_moverect(dsr, der, dsc, dec, ssr, ser, ssc, sec int32) int32 {
	if f := h.screen.OnMoveRect; f != nil {
		return int32(f(newRect(dsr, der, dsc, dec), newRect(ssr, ser, ssc, sec)))
	}
	return 0
}

func (h *host) Xon_movecursor(row, col, oldRow, oldCol, visible int32) int32 {
	if f := h.screen.OnMoveCursor; f != nil {
		return int32(f(NewPos(int(row), int(col)), NewPos(int(oldRow), int(oldCol)), visible != 0))
	}
	return 0
}

func (h *host) Xon_bell() int32 {
	if f := h.screen.OnBell; f != nil {
		return int32(f())
	}
	return 0
}

func (h *host) Xon_resize(rows, cols int32) int32 {
	if f := h.screen.OnResize; f != nil {
		return int32(f(int(rows), int(cols)))
	}
	return 0
}

// wasi is the part of WASI that wasi-libc links in for stderr, which
// libvterm does not write to.
type wasi struct{}

const wasiENOSYS = 52

func (wasi) Xclock_time_get(int32, int64, int32) int32  { return wasiENOSYS }
func (wasi) Xfd_close(int32) int32                      { return wasiENOSYS }
func (wasi) Xfd_seek(int32, int64, int32, int32) int32  { return wasiENOSYS }
func (wasi) Xfd_write(int32, int32, int32, int32) int32 { return wasiENOSYS }
