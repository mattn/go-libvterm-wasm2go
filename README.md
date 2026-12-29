# go-libvterm-wasm2go

[libvterm](https://www.leonerd.org.uk/code/libvterm/), a VT220/xterm terminal
emulator library, in pure Go. No cgo, no libvterm to install.

libvterm is compiled to WebAssembly with wasi-sdk and then translated to Go
by [wasm2go](https://github.com/goccy/wasm2go). No wasm runtime is
involved at run time: the engine is ordinary Go code, so `CGO_ENABLED=0`
builds and cross-compiles work. There are no dependencies outside the
standard library.

The API follows [github.com/mattn/go-libvterm](https://github.com/mattn/go-libvterm),
so a program written for it usually needs only its import changed.

## Usage

```go
import vterm "github.com/mattn/go-libvterm-wasm2go"
```

```go
vt := vterm.New(25, 80)
defer vt.Close()

vt.SetUTF8(true)

screen := vt.ObtainScreen()
screen.Reset(true)

_, err := vt.Write([]byte("\033[31mHello \033[32mGolang\033[0m"))
if err != nil {
	log.Fatal(err)
}
screen.Flush()

cell, err := screen.GetCellAt(0, 0)
```

Set `OnDamage`, `OnMoveRect`, `OnMoveCursor`, `OnBell` and `OnResize` of the
screen to be told about changes. They may read the screen.

Each terminal has an engine and memory of its own. Different terminals can
run at the same time, but use one terminal from one goroutine at a time.
`Close` a terminal you are done with: the garbage collector does not see how
large its memory is.

## Differences from go-libvterm

- **`Fg` and `Bg` return the color to draw.** With libvterm 0.3, go-libvterm
  returns the index of a palette color as its red value. `FgColor` and
  `BgColor` return the color as it was set.
- **`Chars` includes combining characters.** go-libvterm drops them.
- **The functions for `VTermColor` are always there**, without a build tag.
  `SetDefaultColors` takes `color.RGBA`, as go-libvterm does without the tag.
- **`GetChars` and `IsEOL` accept positions outside of the screen**, which
  crash go-libvterm.

## Bugs of libvterm

libvterm 0.3.3 can be made to write outside of its memory, to stop the
program or to loop forever by the output it is given, some of it together
with a resize. `wasm/libvterm.patch` fixes what was found:

- more than 16 arguments in a CSI sequence
- a scroll region or a saved cursor that is outside of the screen after a
  resize
- a resize that loses the cursor
- repeating (`CSI b`) a character without a width
- C1 control characters in UTF-8, which moved the cursor backwards
- wide characters and double-width lines in a terminal of one column
- an escape sequence that is split between two writes
- numbers that overflow

Vim has fixed most of these in its copy of libvterm, too. On 64-bit Linux and
macOS, a bug that is left can not reach the memory of the Go program: the
engine has only its own, and accesses outside of it panic. On other systems
nothing stops them, as with cgo.

## Performance

Linux amd64, Ryzen 7 7735HS, a terminal of 25x80:

| | go-libvterm (cgo) | go-libvterm-wasm2go |
|---|---|---|
| Write, 5.8 KB of colored text | 0.84 ms | 0.48 ms |
| GetCellAt | 96 ns | 164 ns |
| New | 5 µs | 127 µs |

`Write` is faster because the callbacks do not cross cgo. A terminal takes
about 100 KB.

## Building the engine

`internal/engine` is generated. To regenerate it, on Linux amd64:

```sh
make engine
```

`wasm/build.sh` downloads wasi-sdk and libvterm into `build/`, applies the
patch and builds `build/vterm.wasm`. `make engine` then translates it with
wasm2go.

## License

The Go code of this repository is under the [MIT license](LICENSE).

The engine in `internal/engine` is translated from libvterm, Copyright (c)
2008 Paul Evans, which is under the MIT license, and the C library it is
linked with, under its own licenses. A program that uses this package
contains all of them. See [THIRD-PARTY.md](THIRD-PARTY.md) for the list, and
[licenses](licenses) for the texts to distribute with it.

## Author

Yasuhiro Matsumoto (a.k.a. mattn)
