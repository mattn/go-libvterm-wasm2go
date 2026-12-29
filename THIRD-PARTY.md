# Third-party software

`internal/engine` is generated from `build/vterm.wasm`, which is compiled
from the following software. Each keeps its own license.

| Component | License | Text |
|---|---|---|
| [libvterm](https://www.leonerd.org.uk/code/libvterm/) 0.3.3, Copyright (c) 2008 Paul Evans | MIT | [libvterm.txt](licenses/libvterm.txt) |
| [wasi-libc](https://github.com/WebAssembly/wasi-libc) | Apache-2.0 WITH LLVM-exception, Apache-2.0 or MIT | [wasi-libc.txt](licenses/wasi-libc.txt) |
| musl, in wasi-libc | MIT | [musl.txt](licenses/musl.txt) |
| cloudlibc, in wasi-libc | BSD-2-Clause | [cloudlibc.txt](licenses/cloudlibc.txt) |
| dlmalloc, in wasi-libc | CC0-1.0 | |
| [compiler-rt](https://github.com/llvm/llvm-project), of wasi-sdk 34 | Apache-2.0 WITH LLVM-exception | [llvm.txt](licenses/llvm.txt) |

The runtime code that wasm2go generates with the engine is under the license
of [wasm2go](https://github.com/ncruces/wasm2go), MIT:
[wasm2go.txt](licenses/wasm2go.txt).

`wasm/libvterm.patch` changes libvterm, and is under the license of libvterm.
