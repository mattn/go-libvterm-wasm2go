package engine

import (
	_ "embed"
	"math"
	"math/bits"
	"runtime"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"unsafe"
)

type EnvImports interface {
	On_damage(m *Module, l0 int32, l1 int32, l2 int32, l3 int32) int32
	On_moverect(m *Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32
	On_movecursor(m *Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32
	On_bell(m *Module) int32
	On_resize(m *Module, l0 int32, l1 int32) int32
}
type Module struct {
	memory      []byte
	maxMem      uint64
	M           unsafe.Pointer
	t0          []any
	g0          int32
	g1          int32
	env         EnvImports
	memMu       *sync.Mutex
	memSize     *atomic.Uint64
	dataEnd     uint32
	memShared   bool
	threads     *threadPool
	threadStart func(*Module, int32, int32)
	memReserve  []byte
}

func New(env EnvImports) *Module {
	m := &Module{env: env}
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	m.memMu = &sync.Mutex{}
	m.memSize = &atomic.Uint64{}
	m.threads = &threadPool{}
	m.maxMem = 4294967296
	m.memory = initLinearMemory(m, uint64(131072), uint64(163840))
	m.memSize.Store(131072)
	m.M = unsafe.Pointer(unsafe.SliceData(m.memory))
	m.t0 = make([]any, 42)
	m.g0 = int32(65536)
	m.g1 = int32(0)
	initElem0_0(m)
	m.dataEnd = 71724
	initData_0(m)
	return m
}

const InitialMemoryBytes = 131072

func NewWithMemory(env EnvImports, memory []byte, memSize uint64) *Module {
	m := &Module{env: env}
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	m.memMu = &sync.Mutex{}
	m.memSize = &atomic.Uint64{}
	m.threads = &threadPool{}
	m.maxMem = uint64(len(memory))
	m.memory = memory
	if memSize > 4294836224 {
		panic("wasm2go: memory size exceeds the implementation limit (4294836224 bytes)")
	}
	if memSize > uint64(len(memory)) {
		panic("wasm2go: memory size exceeds the memory handed in")
	}
	m.memory = adoptCallerMemory(m, memory, memSize, false)
	m.memSize.Store(memSize)
	m.M = unsafe.Pointer(unsafe.SliceData(m.memory))
	m.t0 = make([]any, 42)
	m.g0 = int32(65536)
	m.g1 = int32(0)
	initElem0_0(m)
	m.dataEnd = 71724
	return m
}
func NewFromSnapshot(env EnvImports, memory []byte, memSize uint64, globals []uint64) *Module {
	m := &Module{env: env}
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	m.memMu = &sync.Mutex{}
	m.memSize = &atomic.Uint64{}
	m.threads = &threadPool{}
	m.maxMem = uint64(len(memory))
	m.memory = memory
	if memSize > 4294836224 {
		panic("wasm2go: memory size exceeds the implementation limit (4294836224 bytes)")
	}
	if memSize > uint64(len(memory)) {
		panic("wasm2go: memory size exceeds the memory handed in")
	}
	m.memory = adoptCallerMemory(m, memory, memSize, false)
	m.memSize.Store(memSize)
	m.M = unsafe.Pointer(unsafe.SliceData(m.memory))
	m.t0 = make([]any, 42)
	m.g0 = int32(65536)
	m.g1 = int32(0)
	initElem0_0(m)
	m.dataEnd = 71724
	restoreGlobals(m, globals)
	return m
}
func initElem0_0(m *Module) {
	m.t0[1] = fn8
	m.t0[2] = fn9
	m.t0[3] = fn10
	m.t0[4] = fn11
	m.t0[5] = fn29
	m.t0[6] = fn30
	m.t0[7] = fn42
	m.t0[8] = fn43
	m.t0[9] = fn39
	m.t0[10] = fn40
	m.t0[11] = fn41
	m.t0[12] = fn44
	m.t0[13] = fn45
	m.t0[14] = fn46
	m.t0[15] = fn47
	m.t0[16] = fn48
	m.t0[17] = fn50
	m.t0[18] = fn51
	m.t0[19] = fn59
	m.t0[20] = fn61
	m.t0[21] = fn62
	m.t0[22] = fn64
	m.t0[23] = fn70
	m.t0[24] = fn71
	m.t0[25] = fn72
	m.t0[26] = fn73
	m.t0[27] = fn74
	m.t0[28] = fn75
	m.t0[29] = fn90
	m.t0[30] = fn91
	m.t0[31] = fn94
	m.t0[32] = fn120
	m.t0[33] = fn121
	m.t0[34] = fn122
	m.t0[35] = fn123
	m.t0[36] = fn124
	m.t0[37] = fn125
	m.t0[38] = fn129
	m.t0[39] = fn131
	m.t0[40] = fn133
	m.t0[41] = fn135
}
func initData_0(m *Module) {
	copy(m.memory[65536:], wasm2goData_data_bin[0:6188])
}

// InstallDataSegments copies the module's active data segments into
// memory, as New does into the memory it allocates. NewWithMemory takes
// its memory as it is: a fresh memory (all zeros, InitialMemoryBytes
// long or more) gets the segments from here first.
func InstallDataSegments(memory []byte) {
	m := &Module{}
	m.memory = memory
	initData_0(m)
}

var _consts = [64]uintptr{71724, 66128, 67024, 66072, 66108, 68132, 68128, 67236, 67232, 67192, 67224, 71728, 71732, 71736, 71740, 71752, 71720, 71756, 71812, 71808, 71804, 71768, 71764, 71760, 71776, 71892, 70864, 70959, 71488, 71920, 72368, 72376, 72380, 72372, 72388, 72340, 72344, 71912, 71932, 71928, 72348, 72332, 72328, 72212, 72200, 72204, 72220, 72208, 72228, 72216, 72224, 131020, 72384, 71924, 71908, 72412, 71896, 71944, 71900, 71904, 71916, 72336, 72356, 72352}

func (m *Module) Initialize() {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	fn6(m)
}
func (m *Module) TermNew(l0 int32, l1 int32) {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	fn92(m, l0, l1)
}
func (m *Module) BufNew(l0 int32) int32 {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	return fn93(m, l0)
}
func (m *Module) BufFree(l0 int32) {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	fn95(m, l0)
}
func (m *Module) TermRows() int32 {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	return fn96(m)
}
func (m *Module) TermCols() int32 {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	return fn97(m)
}
func (m *Module) TermSetSize(l0 int32, l1 int32) {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	fn98(m, l0, l1)
}
func (m *Module) TermGetUtf8() int32 {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	return fn99(m)
}
func (m *Module) TermSetUtf8(l0 int32) {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	fn100(m, l0)
}
func (m *Module) TermWrite(l0 int32, l1 int32) int32 {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	return fn101(m, l0, l1)
}
func (m *Module) TermRead(l0 int32, l1 int32) int32 {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	return fn102(m, l0, l1)
}
func (m *Module) TermStartPaste() {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	fn103(m)
}
func (m *Module) TermEndPaste() {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	fn104(m)
}
func (m *Module) ScreenFlush() {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	fn105(m)
}
func (m *Module) ScreenReset(l0 int32) {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	fn106(m, l0)
}
func (m *Module) ScreenEnableAltscreen(l0 int32) {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	fn107(m, l0)
}
func (m *Module) ScreenIsEol(l0 int32, l1 int32) int32 {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	return fn108(m, l0, l1)
}
func (m *Module) ScreenGetChars(l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	return fn109(m, l0, l1, l2, l3, l4, l5)
}
func (m *Module) ScreenGetCell(l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	return fn110(m, l0, l1, l2)
}
func (m *Module) StateToRgb(l0 int32) int32 {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	return fn111(m, l0)
}
func (m *Module) StateSetDefaultColors(l0 int32, l1 int32) {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	fn112(m, l0, l1)
}
func (m *Module) StateGetDefaultColor(l0 int32) int32 {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	return fn113(m, l0)
}
func (m *Module) StateSetPaletteColor(l0 int32, l1 int32) {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	fn114(m, l0, l1)
}
func (m *Module) StateGetPaletteColor(l0 int32) int32 {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	return fn115(m, l0)
}

// Memory returns the linear memory. A memory in a guarded reservation
// (on 64-bit linux and darwin) lives outside the Go heap, so
// the slice is valid only while m is reachable and its memory has
// not been released.
func (m *Module) Memory() []byte {
	return m.memory
}

// GrowMemory grows the module's linear memory by pages wasm pages (64 KiB
// each), as memory.grow does when the guest executes it, and returns the
// previous size in pages, or -1 when the memory cannot grow that far. It is
// the embedder's side of memory.grow: a module that imports its memory is
// given its size this way before it runs. It must not be called while
// guest code runs on another goroutine, unless the memory is shared.
func (m *Module) GrowMemory(pages int32) int32 {
	return memoryGrow(m, pages)
}

// ReleaseMemory gives back now the address space the runtime reserved for
// the module's linear memory (on 64-bit linux and darwin), instead of when
// the garbage collector finds the module unreachable: a process that makes
// modules faster than it collects them runs out of address space. Nothing
// may run the module's code or touch its memory any more; the module is left
// without a memory. A memory the constructor was handed stays its caller's
// to release (UnmapMemory), and a heap memory the collector's.
func (m *Module) ReleaseMemory() {
	releaseMemory(m)
}

// ui32 / ui64 reinterpret a signed integer as its unsigned bit
// equivalent at runtime. Used for the operands of wasm unsigned
// comparisons and shifts (i32.lt_u, i32.shr_u etc.) that may be
// constant expressions — emitting `uint32(int32(-N))` directly fails
// Go's compile-time constant rule because the negative typed constant
// isn't representable in uint32; routing through these function-call
// boundaries forces runtime conversion. An operand that is never
// constant is converted with plain uint32 / uint64 instead.
func ui32(x int32) uint32 { return uint32(x) }

// b2i32 materialises a wasm comparison result — an i32 that is 0 or 1 — from
// the Go bool the comparison expression evaluates to.
//
// It exists as a named helper rather than an inline `func() int32 { ... }()`
// because the gcasm backend requires every direct call left in the compiled
// output to be either a package-local FnN or something the Go inliner removed.
// A func literal is normally inlined at its call site, but the inliner gives up
// once the ENCLOSING function grows past its budget — and a single wasm function
// can translate to tens of thousands of lines of Go, as an interpreter's
// bytecode dispatch loop does. The literal is then outlined into a real closure
// symbol (FnN.funcA.funcB), which reaches the assembler as a direct call gcasm
// cannot marshal. A named helper this small is always inlined, and if it ever
// were not, it would fail loudly at its own symbol rather than as a nested
// closure.
func b2i32(b bool) int32 {
	if b {
		return 1
	}
	return 0
}

//go:noinline
func wasm_trap_div_zero() { panic("wasm: integer divide by zero") }

//go:noinline
func wasm_trap_int_overflow() { panic("wasm: integer overflow") }

//go:noinline
func wasm_trap_invalid_conv() { panic("wasm: invalid conversion to integer") }

//go:noinline
func wasm_trap_unreachable() { panic("wasm: unreachable") }

//go:noinline
func wasm_trap_memfill_oob() { panic(memoryOutOfBounds{}) }

//go:noinline
func wasm_trap_memcopy_oob() { panic(memoryOutOfBounds{}) }

// wasm_trap_memory_oob panics with memoryOutOfBounds: the target of the
// memory64 access checks, in generated code and in asm (directly, or
// through the asm bundle's gcasmTrapMemoryOOB).
//
//go:noinline
func wasm_trap_memory_oob() { panic(memoryOutOfBounds{}) }

func i32_div_s(x, y int32) int32 {
	if y == -1 && x == math.MinInt32 {
		wasm_trap_int_overflow()
	}
	if y == 0 {
		wasm_trap_div_zero()
	}
	return x / y
}

func i32_div_u(x, y uint32) uint32 {
	if y == 0 {
		wasm_trap_div_zero()
	}
	return x / y
}

func i64_div_u(x, y uint64) uint64 {
	if y == 0 {
		wasm_trap_div_zero()
	}
	return x / y
}

func i32_rem_u(x, y uint32) uint32 {
	if y == 0 {
		wasm_trap_div_zero()
	}
	return x % y
}

func i32_rotl(x, y int32) int32 { return int32(bits.RotateLeft32(uint32(x), int(y&31))) }

func f64_neg(x float64) float64 {
	return math.Float64frombits(math.Float64bits(x) ^ (1 << 63))
}

func i32_trunc_sat_f64_s(x float64) int32 {
	if x != x {
		return 0
	}
	if x <= -2147483648.0 {
		return math.MinInt32
	}
	if x >= 2147483648.0 {
		return math.MaxInt32
	}
	return int32(x)
}

func i32_trunc_sat_f64_u(x float64) int32 {
	if x != x || x <= 0 {
		return 0
	}
	if x >= 4294967296.0 {
		return -1
	}
	return int32(uint32(x))
}

// memorySize returns the current size of m.memory in wasm pages (each
// page is 64 KiB).
func memorySize(m *Module) int32 {
	return int32(m.memSize.Load() >> 16)
}

// wasmMemHardCap is the implementation limit on linear-memory size:
// 65534 pages, two short of wasm32's architectural 65536. Growth past
// it fails with -1 like any resource limit (the JS API allows an
// engine to refuse any grow). Keeping memSize strictly below 2^32
// minus a 128 KiB margin is what makes the coalesced SIMD bounds check
// (simd_v128_load_rng) exact: a group whose unwrapped address range
// reaches past memSize can then never be a group whose members all
// individually landed in bounds via u32 wraparound.
//
// A function rather than a const because the helper extractor carries
// only function declarations into the output (it must stay in sync
// with codegen's wasmMemHardCapBytes).
func wasmMemHardCap() uint64 { return (1 << 32) - (1 << 17) }

// initLinearMemory returns m's linear memory, minBytes long (see
// adoptLinearMemory). It panics when the host refuses the reservation:
// running without one would leave guest accesses unconfined.
func initLinearMemory(m *Module, minBytes, capBytes uint64) []byte {
	mem, err := adoptLinearMemory(m, minBytes, capBytes)
	if err != nil {
		panic("wasm2go: " + err.Error())
	}
	return mem
}

// reservationLimit is how far m's memory may grow in the reservation the
// runtime makes for it: linearMemoryLimit, or where each instance has a
// limit of its own (linearMemoryInstanceLimit), m's limit, maxMem, which
// the generated code compares m's memory64 accesses with. The constructor
// sets maxMem before it allocates the memory.
func reservationLimit(m *Module) uint64 {
	if linearMemoryInstanceLimit {
		return min(m.maxMem, linearMemoryLimit)
	}
	return linearMemoryLimit
}

// adoptLinearMemory allocates a linear memory for m: in a guarded reservation
// where the host supports one (see newLinearMemory), recorded in m.memReserve,
// and otherwise on the heap with capBytes capacity. The reservation is not Go
// heap. Its release is tied to m.threads, which m and every wasi-threads agent
// copy of it share (and which, holding pointers, is never a tiny allocation
// whose cleanup could be held back by its neighbours), so it is released once
// none of them is reachable — and a slice of it is valid only while one is.
func adoptLinearMemory(m *Module, minBytes, capBytes uint64) ([]byte, error) {
	mem, reserve, err := newLinearMemory(minBytes, capBytes, reservationLimit(m))
	if err != nil {
		return nil, err
	}
	if reserve != nil {
		m.memReserve = reserve
		c := runtime.AddCleanup(m.threads, releaseLinearMemory, reserve)
		m.threads.memCleanup = &c
	}
	return mem, nil
}

// releaseMemory gives back now the reservation the runtime made for m's
// memory, instead of when the garbage collector finds the instance
// unreachable: a reservation is address space, which a process that makes
// instances faster than it collects them runs out of. The caller vouches
// that nothing runs the instance's code or touches its memory any more;
// the instance is left without a memory. A memory the constructor was
// handed stays its caller's to release, and heap memory the collector's.
// Once the runtime has made a reservation for m, the memory never moves
// again, so the reservation is m.memReserve.
func releaseMemory(m *Module) {
	c := m.threads.memCleanup

	if c == nil || m.memReserve == nil {
		return
	}
	c.Stop()
	m.threads.memCleanup = nil
	reserve := m.memReserve
	m.memory, m.memReserve, m.M = nil, nil, nil
	m.memSize.Store(0)
	releaseLinearMemory(reserve)
}

// adoptCallerMemory returns the memory a constructor was handed, memSize
// bytes of which are the guest's, as the instance's memory; shared tells a
// shared memory, whose slice spans the whole memory handed in.
//
// Where memory is not guarded it is taken as it is. A mapping of
// linearmem's (SharedImage.Memory, MapMemory, ForkMemory) is taken in
// place: the pages past it fault, and those past memory.size are closed
// too, so that an access there traps; memory.grow opens them again as far
// as the mapping reaches (m.memReserve) and moves the memory into a
// reservation of the instance's own past that, as it moves a Go
// allocation: a mapping of a file has no file under its reservation's
// tail. The mapping stays its caller's to release. A shared
// memory's pages stay open as far as the mapping: other agents use them as
// memSize grows. Any other memory (a Go allocation) has nothing past it to
// fault on, so its first memSize bytes are copied into a reservation of the
// instance's own, which grows as far as the memory handed in; that memory
// is then no longer the guest's.
func adoptCallerMemory(m *Module, memory []byte, memSize uint64, shared bool) []byte {
	if !guardedLinearMemory {
		return memory
	}
	if reserve, ok := linearMappingReservation(memory); ok {
		if linearMemoryInstanceLimit {

			m.maxMem = min(m.maxMem, uint64(len(reserve))-linearMemoryGuard)
		}
		if shared {
			return memory
		}
		if err := decommitLinearMemory(reserve, memSize, uint64(len(memory))); err != nil {
			panic("wasm2go: " + err.Error())
		}
		m.memReserve = reserve[:len(memory)]
		return reserve[:memSize:memSize]
	}
	if memSize > linearMemoryLimit {
		panic("wasm2go: memory size exceeds the memory's limit")
	}
	open := memSize
	if shared {
		open = min(uint64(len(memory)), linearMemoryLimit)
	}
	mem, err := adoptLinearMemory(m, open, uint64(len(memory)))
	if err != nil {
		panic("wasm2go: " + err.Error())
	}
	copy(mem, memory[:memSize])
	return mem
}

// memoryAccessTrap maps a value recovered at an export entry point: a memory
// fault inside m's guarded linear-memory reservation is a guest out-of-bounds
// access and becomes the wasm trap, any other fault is a host bug and is
// re-raised, and every other value passes through unchanged.
func memoryAccessTrap(m *Module, r any) any {
	f, ok := r.(interface{ Addr() uintptr })
	if !ok {
		return r
	}
	if guardedLinearMemory && uint64(f.Addr()-uintptr(m.M)) < reservationLimit(m)+linearMemoryGuard {
		return memoryOutOfBounds{}
	}
	panic(r)
}

// setPanicOnFault is debug.SetPanicOnFault for the generated entry points,
// which call it without importing runtime/debug next to parameters named
// after the module's imports.
func setPanicOnFault(enabled bool) bool { return debug.SetPanicOnFault(enabled) }

// memoryGrow grows m.memory by n wasm pages (64 KiB each). Returns the
// previous page count, or -1 if the new size would exceed maxMem or
// wasmMemHardCap. n may be 0, which simply returns the current size.
//
// len(m.memory) must always equal the exact wasm memory size (memory.size
// and every bounds check depend on it), but the backing array is grown
// GEOMETRICALLY: a sequence of small memory.grow calls — which a C++ heap
// does constantly during start-up — would otherwise reallocate and recopy
// the whole linear memory on every page, i.e. O(n^2) total copying. Spare
// capacity makes the common grow a zero-copy reslice and amortizes the
// reallocations to O(n).
func memoryGrow(m *Module, n int32) int32 {

	m.memMu.Lock()
	defer m.memMu.Unlock()
	cur := m.memSize.Load()
	prev := int32(cur >> 16)
	if n == 0 {
		return prev
	}
	if n < 0 {
		return -1
	}
	want := cur + uint64(n)*65536
	if m.maxMem != 0 && want > m.maxMem {
		return -1
	}
	if want > wasmMemHardCap() {
		return -1
	}
	if m.memShared {

		if want > uint64(len(m.memory)) {
			return -1
		}
		m.memSize.Store(want)
		return prev
	}
	if m.memReserve != nil && want <= uint64(len(m.memReserve)) {

		if err := commitLinearMemory(m.memReserve, cur, want); err != nil {

			println("wasm2go: memory.grow:", err.Error())
			return -1
		}
		m.memory = m.memReserve[:want:want]
		m.memSize.Store(want)
		return prev
	}
	if want <= uint64(cap(m.memory)) {

		m.memory = m.memory[:want]
		m.memSize.Store(want)
		return prev
	}

	newCap := uint64(cap(m.memory)) * 2
	if newCap < want {
		newCap = want
	}
	if m.maxMem != 0 && newCap > m.maxMem {
		newCap = m.maxMem
	}
	if newCap > wasmMemHardCap() {
		newCap = wasmMemHardCap()
	}

	grown, err := adoptLinearMemory(m, want, newCap)
	if err != nil {

		println("wasm2go: memory.grow:", err.Error())
		return -1
	}
	copy(grown, m.memory)
	m.memory = grown
	m.memSize.Store(want)

	m.M = unsafe.Pointer(unsafe.SliceData(m.memory))
	return prev
}

// accessMemory runs f with the module's current linear memory while
// holding the same lock memoryGrow takes to mutate the memory slice
// header or relocate its backing array. It is the ONE safe way to
// touch linear memory from OUTSIDE the module's execution goroutine —
// e.g. a watchdog goroutine raising CPython's eval-breaker bit while
// an evaluation is running. For the duration of f the memory can
// neither be resliced nor relocated, so f's writes land in the array
// the guest observes; a grow that raced in just before blocks until f
// returns and then copies f's writes forward with the rest of the
// contents. Determinism notes for callers:
//
//   - f MUST NOT call back into the module or into memoryGrow — that
//     would self-deadlock.
//   - f should be short: a running guest blocks inside memory.grow
//     until f returns (ordinary guest loads/stores do not block).
//   - Bytes the guest reads or writes concurrently with f (that is
//     the point of an eval-breaker-style flag) are exchanged with
//     plain single-word accesses; keep such shared words
//     word-aligned and word-sized.
func accessMemory(m *Module, f func(mem []byte)) {
	m.memMu.Lock()
	defer m.memMu.Unlock()
	f(m.memory)
}

func i32_div_u_s(x, y int32) int32 { return int32(i32_div_u(uint32(x), uint32(y))) }
func i32_rem_u_s(x, y int32) int32 { return int32(i32_rem_u(uint32(x), uint32(y))) }
func i64_div_u_s(x, y int64) int64 { return int64(i64_div_u(uint64(x), uint64(y))) }

func f64_add(x, y float64) float64 { return float64(x + y) }
func f64_sub(x, y float64) float64 { return float64(x - y) }
func f64_mul(x, y float64) float64 { return float64(x * y) }

func i32_clz(x int32) int32 { return int32(bits.LeadingZeros32(uint32(x))) }
func i32_ctz(x int32) int32 { return int32(bits.TrailingZeros32(uint32(x))) }

func f64_eq(x, y float64) int32 {
	if x == y {
		return 1
	}
	return 0
}
func f64_ne(x, y float64) int32 {
	if x != y {
		return 1
	}
	return 0
}
func f64_lt(x, y float64) int32 {
	if x < y {
		return 1
	}
	return 0
}

func i32_wrap_i64(x int64) int32     { return int32(x) }
func i64_extend_i32_s(x int32) int64 { return int64(x) }
func i64_extend_i32_u(x int32) int64 { return int64(uint32(x)) }

func f64_convert_i32_s(x int32) float64 { return float64(x) }
func f64_convert_i32_u(x int32) float64 { return float64(uint32(x)) }

func i64_reinterpret_f64(x float64) int64 { return int64(math.Float64bits(x)) }

func f64_reinterpret_i64(x int64) float64 { return math.Float64frombits(uint64(x)) }

func i32_extend8_s(x int32) int32  { return int32(int8(x)) }
func i32_extend16_s(x int32) int32 { return int32(int16(x)) }

// freshPagesMin is the least zero fill that fillZero hands back to the OS
// instead of writing: below it, the system call and the page faults that
// bring the pages back cost more than the writes they save. A function, as
// the helpers a module uses are taken with the functions they call.
func freshPagesMin() int { return 1 << 20 }

// fillZero writes zeros over b, a part of m's memory. Writing a zero still
// gives the page memory of its own, so a large fill over a reservation the
// runtime made for m (private, anonymous memory) replaces its whole pages
// with fresh ones instead (zeroLinearPages): they read as zero and hold no
// memory until the guest touches them again. A start function that zeroes
// a large bss, for instance, then costs nothing. A shared memory is always
// written: the other agents use its pages while they would be replaced.
func fillZero(m *Module, b []byte) {
	if len(b) >= freshPagesMin() && !m.memShared && m.threads != nil &&
		m.threads.memCleanup != nil && zeroLinearPages(b) {
		return
	}
	clear(b)
}

func memoryFill(m *Module, dst int32, val int32, n int32) {
	if n == 0 {
		return
	}
	end := uint64(uint32(dst)) + uint64(uint32(n))
	if end > m.memSize.Load() {
		wasm_trap_memfill_oob()
	}
	b := m.memory[uint32(dst):uint32(end)]
	v := byte(val)

	if v == 0 {
		fillZero(m, b)
		return
	}
	b[0] = v
	for filled := 1; filled < len(b); filled *= 2 {
		copy(b[filled:], b[:filled])
	}
}

func memoryCopy(m *Module, dst int32, src int32, n int32) {
	if n == 0 {
		return
	}
	srcEnd := uint64(uint32(src)) + uint64(uint32(n))
	dstEnd := uint64(uint32(dst)) + uint64(uint32(n))
	if size := m.memSize.Load(); srcEnd > size || dstEnd > size {
		wasm_trap_memcopy_oob()
	}
	copy(m.memory[uint32(dst):uint32(dstEnd)], m.memory[uint32(src):uint32(srcEnd)])
}

// stopAgents ends the waits of m's agents on its memory with end, the end of
// the instance (threadPool.stop). The WASI host calls it when the instance
// ends.
func stopAgents(m *Module, end any) { m.threads.stop(end) }

// onAgentEnd has ended told of each agent of m's instance whose goroutine has
// returned, with the agent's module, once it has: the WASI host forgets the
// thread then. The last call's ended is the one.
func onAgentEnd(m *Module, ended func(agent *Module)) {
	m.threads.parkMu.Lock()
	defer m.threads.parkMu.Unlock()
	m.threads.ended = ended
}

var spinAgents int32
var spinOversubscribed uint32

type threadPool struct {
	nextTID atomic.Int32
	wg      sync.WaitGroup

	parkMu sync.Mutex
	parked map[uint64][]chan struct{}
	// end is what the instance ended with once it has (stop): the waits on
	// its memory end with it. Guarded by parkMu.
	end any
	// ended is told of each agent whose goroutine has returned
	// (onAgentEnd). Guarded by parkMu.
	ended func(agent *Module)
	// parkedHook, when not nil, is told the address of each wait once it is
	// parked: a test's notice that a waiter is there to be released.
	parkedHook chan<- uint64
	// memCleanup releases the reservation the runtime made for the
	// instance's memory once neither the Module nor an agent copy of it is
	// reachable (adoptLinearMemory); releaseMemory stops it when it gives
	// the reservation back first, so that it cannot unmap a later mapping
	// at the same address. Nil when the runtime made no reservation, or
	// once it has been given back.
	memCleanup *runtime.Cleanup
}

// stop ends the waits of the agents on the memory once the instance has
// ended with end, the panic value its threads unwind with: every parked
// waiter is released, and a wait that is released or begins from then on
// panics with end. The first end is the one.
func (p *threadPool) stop(end any) {
	p.parkMu.Lock()
	defer p.parkMu.Unlock()
	if p.end != nil {
		return
	}
	p.end = end
	for _, waiters := range p.parked {
		for _, ch := range waiters {
			close(ch)
		}
	}
	p.parked = nil
}

// endIfStopped panics with the end of the instance once it has ended (stop).
func (p *threadPool) endIfStopped() {
	p.parkMu.Lock()
	end := p.end
	p.parkMu.Unlock()
	if end != nil {
		panic(end)
	}
}

// agentEnded tells the ended of onAgentEnd, if any, of agent, whose goroutine
// is returning.
func (p *threadPool) agentEnded(agent *Module) {
	p.parkMu.Lock()
	ended := p.ended
	p.parkMu.Unlock()
	if ended != nil {
		ended(agent)
	}
}

// wake releases up to count waiters on ea and reports how many it woke.
func (p *threadPool) wake(ea uint64, count int32) int32 {
	p.parkMu.Lock()
	defer p.parkMu.Unlock()
	waiters := p.parked[ea]
	n := int32(len(waiters))
	if count >= 0 && count < n {
		n = count
	}
	for _, ch := range waiters[:n] {
		close(ch)
	}
	if int(n) == len(waiters) {
		delete(p.parked, ea)
	} else {
		p.parked[ea] = waiters[n:]
	}
	return n
}

// memoryOutOfBounds is the trap value of every out-of-bounds linear-memory
// access: a wasm32 access faulting in its guard reservation, a memory64
// access past its memory, and the range checks of the bulk, atomic and SIMD
// helpers. It is an error: Inv_* entry points wrap it (%w) into the error
// they return, and direct exports and constructors panic with it. The type
// is unexported, so only code inside the generated package can name it;
// there all its values are equal and compare with == or errors.Is.
type memoryOutOfBounds struct{}

func (memoryOutOfBounds) Error() string { return "wasm: memory access out of bounds" }

// saveGlobals returns the module's mutable globals, in a form that can be handed back
// to restoreGlobals. It is how a snapshot of an instance captures the state that does not
// live in linear memory.
func saveGlobals(m *Module) []uint64 {
	g := make([]uint64, 1)
	g[0] = uint64(uint32(m.g0))
	return g
}

// restoreGlobals puts a snapshot's globals back. A snapshot from a different module (or a
// different build of the same one) has a different global count; rather than
// index out of bounds, take what fits and leave the rest at their declared
// initializers.
func restoreGlobals(m *Module, g []uint64) {
	if len(g) != 1 {
		return
	}
	m.g0 = int32(uint32(g[0]))
}

//go:embed data.bin
var wasm2goData_data_bin []byte
