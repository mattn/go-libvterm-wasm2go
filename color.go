package vterm

import "image/color"

// VTermColor is a color of libvterm: RGB, or an index into the palette. To
// get the RGB value of any, call State.ConvertVTermColorToRGB.
type VTermColor struct {
	// type | red or index << 8 | green << 16 | blue << 24
	v uint32
}

const colorIndexed = 1

// NewVTermColorRGB returns an RGB color. Alpha is ignored.
func NewVTermColorRGB(col color.Color) VTermColor {
	c, ok := col.(color.RGBA)
	if !ok {
		r, g, b, _ := col.RGBA()
		c = color.RGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8)}
	}
	return VTermColor{uint32(c.R)<<8 | uint32(c.G)<<16 | uint32(c.B)<<24}
}

// NewVTermColorIndexed returns a color of the palette.
func NewVTermColorIndexed(index uint8) VTermColor {
	return VTermColor{colorIndexed | uint32(index)<<8}
}

// IsIndex reports whether the color is an index into the palette.
func (c *VTermColor) IsIndex() bool {
	return c.v&colorIndexed != 0
}

// IsRGB reports whether the color is RGB.
func (c *VTermColor) IsRGB() bool {
	return !c.IsIndex()
}

// GetRGB returns the values of an RGB color. ok is false for others.
func (c *VTermColor) GetRGB() (r, g, b uint8, ok bool) {
	if c.IsIndex() {
		return 0, 0, 0, false
	}
	rgb := c.rgba()
	return rgb.R, rgb.G, rgb.B, true
}

// GetIndex returns the index of a color of the palette. ok is false for
// others.
func (c *VTermColor) GetIndex() (index uint8, ok bool) {
	if c.IsIndex() {
		return uint8(c.v >> 8), true
	}
	return 0, false
}

func (c *VTermColor) rgba() color.RGBA {
	return color.RGBA{R: uint8(c.v >> 8), G: uint8(c.v >> 16), B: uint8(c.v >> 24), A: 255}
}
