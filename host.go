package vterm

import "github.com/mattn/go-libvterm-wasm2go/internal/engine"

// host is what the engine imports: the callbacks of the screen.
type host struct {
	screen *Screen
}

func (h *host) On_damage(_ *engine.Module, startRow, endRow, startCol, endCol int32) int32 {
	if f := h.screen.OnDamage; f != nil {
		return int32(f(newRect(startRow, endRow, startCol, endCol)))
	}
	return 0
}

func (h *host) On_moverect(_ *engine.Module, dsr, der, dsc, dec, ssr, ser, ssc, sec int32) int32 {
	if f := h.screen.OnMoveRect; f != nil {
		return int32(f(newRect(dsr, der, dsc, dec), newRect(ssr, ser, ssc, sec)))
	}
	return 0
}

func (h *host) On_movecursor(_ *engine.Module, row, col, oldRow, oldCol, visible int32) int32 {
	if f := h.screen.OnMoveCursor; f != nil {
		return int32(f(NewPos(int(row), int(col)), NewPos(int(oldRow), int(oldCol)), visible != 0))
	}
	return 0
}

func (h *host) On_bell(*engine.Module) int32 {
	if f := h.screen.OnBell; f != nil {
		return int32(f())
	}
	return 0
}

func (h *host) On_resize(_ *engine.Module, rows, cols int32) int32 {
	if f := h.screen.OnResize; f != nil {
		return int32(f(int(rows), int(cols)))
	}
	return 0
}
