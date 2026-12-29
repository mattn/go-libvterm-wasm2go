#!/bin/sh
# build.sh builds libvterm, with wasm/libvterm.patch, and wasm/glue.c into build/vterm.wasm, a
# wasm32-wasip1 reactor.
#
# It downloads wasi-sdk and libvterm into build/ the first time.
set -eu
# The order of the objects, and so the output, depends on the locale.
export LC_ALL=C

WASI_SDK_VERSION=34
LIBVTERM_VERSION=0.3.3
LIBVTERM_SHA256=09156f43dd2128bd347cbeebe50d9a571d32c64e0cf18d211197946aff7226e0

ROOT=$(cd "$(dirname "$0")/.." && pwd)
B=$ROOT/build
W=$B/wasi-sdk-$WASI_SDK_VERSION.0-x86_64-linux
V=$B/libvterm-$LIBVTERM_VERSION
mkdir -p "$B"

if [ ! -d "$W" ]; then
	curl -fsSL "https://github.com/WebAssembly/wasi-sdk/releases/download/wasi-sdk-$WASI_SDK_VERSION/wasi-sdk-$WASI_SDK_VERSION.0-x86_64-linux.tar.gz" | tar xz -C "$B"
fi
T=libvterm-$LIBVTERM_VERSION.tar.gz
if [ ! -f "$B/$T" ]; then
	curl -fsSL --retry 3 -o "$B/$T" "https://www.leonerd.org.uk/code/libvterm/$T" ||
		curl -fsSL --retry 3 -o "$B/$T" "https://launchpad.net/libvterm/trunk/v${LIBVTERM_VERSION%.*}/+download/$T"
	echo "$LIBVTERM_SHA256  $B/$T" | sha256sum -c -
fi
rm -rf "$V"
tar xzf "$B/$T" -C "$B"
patch -s -p1 -d "$V" < "$ROOT/wasm/libvterm.patch"

WRAP=
for f in clock_time_get fd_close fd_seek fd_write; do
	WRAP="$WRAP -Wl,--wrap=__wasi_$f"
done

# -ffile-prefix-map: the output must not depend on the directory.
"$W/bin/clang" --target=wasm32-wasip1 -mexec-model=reactor -std=c99 -O2 -Wall \
	-ffile-prefix-map="$ROOT/=" -I"$V/include" \
	-o "$B/vterm.wasm" "$V"/src/*.c "$ROOT/wasm/glue.c" \
	$WRAP -Wl,--strip-debug -Wl,-z,stack-size=65536
ls -l "$B/vterm.wasm"
