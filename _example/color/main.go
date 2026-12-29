// color shows the screen of a terminal after some colored output.
package main

import (
	"fmt"
	"image/color"
	"log"

	vterm "github.com/mattn/go-libvterm-wasm2go"
)

func main() {
	vt := vterm.New(6, 40)
	defer vt.Close()

	vt.SetUTF8(true)

	screen := vt.ObtainScreen()
	screen.Reset(true)

	for i := 0; i < 5; i++ {
		if _, err := fmt.Fprintf(vt, "\033[32mHello \033[%dm世界\033[0m\r\n", 31+i); err != nil {
			log.Fatal(err)
		}
	}
	screen.Flush()

	rows, cols := vt.Size()
	for row := 0; row < rows; row++ {
		for col := 0; col < cols; col++ {
			cell, err := screen.GetCellAt(row, col)
			if err != nil {
				log.Fatal(err)
			}
			if c := cell.Chars()[0]; c > 0 {
				fg := cell.Fg().(color.RGBA)
				fmt.Printf("%d,%d %c #%02x%02x%02x\n", row, col, c, fg.R, fg.G, fg.B)
			}
		}
	}
}
