package engine

import (
	_ "embed"
	"math"
	"unsafe"
)

func fn5(m *Module) {
	return
}
func fn6(m *Module) {
	a := m.M
	var b, c, d int32
	b = m.g1
	c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	if c == 0 {
		d = m.g1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[0]))) = 1
		return
	}
	wasm_trap_unreachable()
	for {
	}
}
func fn7(m *Module, l0 int32, l1 int32) int32 {
	f := m.M
	var d, c, a, e, b int32
	_ = d
	if l0 != 0 {
		goto b
	}
	if l1 != 117 {
		goto b
	}
	a = 66064
a:
	e = *(*int32)(unsafe.Add(f, uint32(a)+8))
	b = e
c:
	return b
b:
	d = b2i32(l0 != 1)
	if l0 != 1 {
		goto d
	}
	if l1 == 48 {
		a = 66076
		goto a
	}
d:
	if l0 != 1 {
		goto e
	}
	if l1 == 65 {
		a = 66088
		goto a
	}
e:
	c = 0
	if l0 != 1 {
		b = c
		goto c
	}
	if l1 != 66 {
		b = c
		goto c
	}
	a = 66100
	goto a
}
func fn8(m *Module, l0 int32, l1 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	return
}
func fn9(m *Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var i, f, b, c, q, r, g, j, k, s, d, t, l, e, n, o int32
	var p, u, v, w, x, y, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l6)))
	if uint32(l7) <= uint32(i) {
		goto d
	}
	f = i
e:
	b = *(*int32)(unsafe.Add(a, uint32(l3)))
	if l4 <= b {
		goto d
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l5+f))))
	if uint32(c) < 32 {
		goto d
	}
	if 126 < uint32(c) {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q == 0 {
		g = b
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 1
	*(*int32)(unsafe.Add(a, uint32(l2+b<<2))) = 65533
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	g = r
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(l2+g<<2))) = c
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
a:
	h = f + 1
	*(*int32)(unsafe.Add(a, uint32(l6))) = h
	if l7 != h {
		f = h
		goto e
	}
d:
	return
f:
	if c == 127 {
		goto d
	}
	if 191 < uint32(c) {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 1
	*(*int32)(unsafe.Add(a, uint32(l2+b<<2))) = 65533
	goto a
h:
	if 223 < uint32(c) {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 1
	*(*int32)(unsafe.Add(a, uint32(l2+b<<2))) = 65533
k:
	*(*int64)(unsafe.Add(a, uint32(l1))) = 8589934593
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c & 31
	goto a
i:
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = s<<6 | c&63
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	if k != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	switch t + -2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto p
	default:
		e = d
	}
b:
	if e&-2048 == 55296 {
		goto q
	}
	if e&-2 != 65534 {
		o = e
		goto r
	}
q:
	n = 65533
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	o = n
r:
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(l2+p<<2))) = o
	goto a
c:
	l = 65533
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	e = l
	goto b
p:
	if 67108863 < d {
		e = d
		goto b
	}
	goto c
o:
	if d < 2097152 {
		goto c
	}
	e = d
	goto b
n:
	if d < 65536 {
		goto c
	}
	e = d
	goto b
m:
	if d < 2048 {
		goto c
	}
	e = d
	goto b
l:
	if d < 128 {
		goto c
	}
	e = d
	goto b
j:
	if 239 < uint32(c) {
		goto s
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 1
	*(*int32)(unsafe.Add(a, uint32(l2+b<<2))) = 65533
t:
	*(*int64)(unsafe.Add(a, uint32(l1))) = 12884901890
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c & 15
	goto a
s:
	if 247 < uint32(c) {
		goto u
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 1
	*(*int32)(unsafe.Add(a, uint32(l2+b<<2))) = 65533
v:
	*(*int64)(unsafe.Add(a, uint32(l1))) = 17179869187
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c & 7
	goto a
u:
	if 251 < uint32(c) {
		goto w
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if x == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 1
	*(*int32)(unsafe.Add(a, uint32(l2+b<<2))) = 65533
x:
	*(*int64)(unsafe.Add(a, uint32(l1))) = 21474836484
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c & 3
	goto a
w:
	if 253 < uint32(c) {
		goto y
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if y == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 1
	*(*int32)(unsafe.Add(a, uint32(l2+b<<2))) = 65533
z:
	*(*int64)(unsafe.Add(a, uint32(l1))) = 25769803781
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c & 1
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 1
	*(*int32)(unsafe.Add(a, uint32(l2+b<<2))) = 65533
	goto a
}
func fn10(m *Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var b, l, c, d, n, f, g, h, i, j, e, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l6)))
	if uint32(l7) <= uint32(b) {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l5+b))))
	c = b
b:
	d = *(*int32)(unsafe.Add(a, uint32(l3)))
	if l4 <= d {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l5+c))))
	f = n ^ l&-128
	if 94 < uint32((f+-32)&255) {
		goto a
	}
	g = f & 255
	h = 2
	i = *(*int32)(unsafe.Add(a, uint32(l0+8+g<<(uint(h)%32))))
	j = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = d + j
	e = c + j
	*(*int32)(unsafe.Add(a, uint32(l6))) = e
	if i != 0 {
		goto c
	}
	k = g
d:
	*(*int32)(unsafe.Add(a, uint32(l2+d<<(uint(h)%32)))) = k
	if l7 != e {
		c = e
		goto b
	}
a:
	return
c:
	k = i
	goto d
}
func fn11(m *Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var b, h, c, d, i, f, g, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l6)))
	if uint32(l7) <= uint32(b) {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l5+b))))
	c = b
b:
	d = *(*int32)(unsafe.Add(a, uint32(l3)))
	if l4 <= d {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l5+c))))
	f = i ^ h&-128
	if 94 < uint32((f+-32)&255) {
		goto a
	}
	g = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = d + g
	e = c + g
	*(*int32)(unsafe.Add(a, uint32(l6))) = e
	*(*int32)(unsafe.Add(a, uint32(l2+d<<2))) = f & 255
	if l7 != e {
		c = e
		goto b
	}
a:
	return
}
func fn12(m *Module, l0 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+113)))
	if c&32 == 0 {
	} else {
		fn86(m, l0, 155, 66652, 0)
		a = m.M
	}
	return
}
func fn13(m *Module, l0 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+113)))
	if c&32 == 0 {
	} else {
		fn86(m, l0, 155, 66647, 0)
		a = m.M
	}
	return
}
func fn14(m *Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, aD, q, i, n, o, b, e, h, f, aE, j, aF, D, E, aG int32
	var aH, k, aI, aJ, aK, F, G, aL, aM, aN, aO, aP, aQ, H, aR, r int32
	var I, aS, aT, J, aU, g, K, L, s, p, aV, N, O, P, Q, R int32
	var S, aW, T, U, t, aX, V, aY, aZ, W, a0, a1, X, a2, u, Y int32
	var Z, a3, v, a4, aa, ab, ac, a5, ad, a6, a7, ae, a8, a9, af, ag int32
	var ah, ai, aj, w, ak, al, x, am, y, an, ba, bb, ao, ap, bc, aq int32
	var bd, ar, as, be, bf, z, at, au, bg, av, A, aw, ax, ay, az, bh int32
	var bi, bj, aA, d, c, B, aB, l, aC, bk int32
	_, _, _, _, _ = aH, aM, a9, bf, bi
	C = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aD+-6) < 5 {
		goto m
	}
	q = C
n:
	if l2 == 0 {
		aB = C
		l = q
		goto o
	}
	i = l0 + 72
	n = l0 + 52
	o = l0 + 32
	b = 0
	e = q
p:
	h = l1 + b
	f = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if f == 127 {
		goto q
	}
	if f != 0 {
		goto r
	}
q:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aE) < 5 {
		j = e
		goto s
	}
	fn15(m, l0, e, h-e, 0)
	a = m.M
	j = h + 1
s:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+145)))
	if aF != 1 {
		d = b
		c = j
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if D == 0 {
		d = b
		c = j
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if E == 0 {
		d = b
		c = j
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	aH = m.t0[E].(func(*Module, int32, int32) int32)(m, f, aG)
	a = m.M
	d = b
	c = j
a:
	B = d + 1
	if uint32(B) < uint32(l2) {
		b = B
		e = c
		goto p
	}
	aB = B
	l = c
o:
	if l == 0 {
		goto t
	}
	aC = l1 + aB
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	fn15(m, l0, l, aC-l-b2i32(aC != l)&bk, 0)
	a = m.M
t:
	return l2
m:
	q = l1
	goto n
r:
	if f&253 != 24 {
		goto u
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	aJ = aI & 254
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(aJ)
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+145)))
	if aK != 1 {
		d = b
		c = k
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if F == 0 {
		d = b
		c = k
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if G == 0 {
		d = b
		c = k
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	aM = m.t0[G].(func(*Module, int32, int32) int32)(m, f, aL)
	a = m.M
	d = b
	c = k
	goto a
u:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if f == 7 {
		goto v
	}
	if f != 27 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 4 < uint32(aO) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
x:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	aQ = aP | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(aQ)
	d = b
	c = e
	goto a
c:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if ay == 0 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if az == 0 {
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bi = m.t0[az].(func(*Module, int32, int32) int32)(m, f, bh)
	a = m.M
f:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 4 < uint32(bj) {
		goto y
	}
	aA = e
z:
	d = b
	c = aA
	goto a
g:
	r = h - e
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if I&1 != 0 {
		goto A
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = f
	K = aS
	L = r
	s = aN ^ 1
B:
	switch K {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto E
	case 5:
		goto F
	case 6, 7, 8, 9, 10:
		w = e
		ak = L
		goto j
	default:
		d = b
		c = e
		goto a
	}
v:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aR) < 5 {
		goto c
	}
	goto g
w:
	if 31 < uint32(f) {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if H == 10 {
		d = b
		c = e
		goto a
	}
	if uint32(H) < 5 {
		goto c
	}
	fn15(m, l0, e, h-e, 0)
	a = m.M
	goto c
b:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ax
	d = b
	c = ax
	goto a
C:
	if s&b2i32(i32_extend8_s(g) < -96) != 1 {
		goto G
	}
	ao = g & 255
	switch ao + -144 {
	case 0:
		goto H
	default:
	case 8:
		goto I
	case 11:
		goto J
	case 13:
		goto K
	case 14:
		goto L
	case 15:
		goto M
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if ar == 0 {
		d = b
		c = e
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if as == 0 {
		d = b
		c = e
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bf = m.t0[as].(func(*Module, int32, int32) int32)(m, ao, be)
	a = m.M
	d = b
	c = e
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	if f&240 != 32 {
		goto N
	}
	am = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 14 < y {
		d = b
		c = am
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = y + 1
	*(*uint8)(unsafe.Add(a, uint32(o+y))) = uint8(f)
	d = b
	c = am
	goto a
A:
	if f&224 != 64 {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aT != 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == 92 {
		goto O
	}
	if 4 < uint32(J) {
		goto d
	}
O:
	aU = I & 254
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(aU)
	g = f + 64
	K = J
	L = r - b2i32(r != 0)
	s = 1
	goto B
E:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if 15 < x {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = x + 1
	*(*uint8)(unsafe.Add(a, uint32(n+x))) = uint8(g)
P:
	if 62 < uint32((g+-64)&255) {
		d = b
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 7
	d = b
	c = h + 1
	goto a
Q:
	d = b
	c = h + 1
	goto a
j:
	al = g & 255
	if al == 7 {
		goto R
	}
	if s&b2i32(al == 156) == 0 {
		d = b
		c = w
		goto a
	}
R:
	fn15(m, l0, w, ak, 1)
	a = m.M
	goto b
F:
	if 9 < uint32((g+-48)&255) {
		goto S
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if af == -1 {
		goto T
	}
	ag = af * 10
U:
	ah = g&255 + ag + -48
	ai = 16777216
	if ah < ai {
		goto V
	}
	aj = ai
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aj
	d = b
	c = e
	goto a
i:
	if g&240 != 32 {
		goto X
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 14 < v {
		d = b
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = v + 1
	*(*uint8)(unsafe.Add(a, uint32(o+v))) = uint8(g)
	d = b
	c = e
	goto a
h:
	N = 255
	O = g & N
	if 9 < uint32((g+-48)&N) {
		goto Y
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Q = i + P<<2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R != 2147483647 {
		T = P
		U = R
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	S = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aW = *(*int32)(unsafe.Add(a, uint32(i+S<<2)))
	T = S
	U = aW
Z:
	t = 2
	*(*int32)(unsafe.Add(a, uint32(i+T<<(uint(t)%32)))) = U * 10
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	V = i + aX<<(uint(t)%32)
	aY = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = O + aY + -48
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	W = i + aZ<<(uint(t)%32)
	a0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if a0 < 16777217 {
		d = b
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = 16777216
	d = b
	c = e
	goto a
D:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if g&252 != 60 {
		goto aa
	}
	if 14 < p {
		d = b
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = p + 1
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(g)
	d = b
	c = e
	goto a
aa:
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(aV)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0)+68)) = 9223372032559808512
	goto h
Y:
	switch O + -58 {
	case 0:
		goto ab
	case 1:
		goto k
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 3
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = a3 + 1
	goto i
k:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if 14 < u {
		Z = u
		goto ac
	}
	Y = u + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = Y
	Z = Y
ac:
	*(*int32)(unsafe.Add(a, uint32(i+Z<<2))) = 2147483647
	d = b
	c = e
	goto a
ab:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	X = i + a1<<2
	a2 = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = a2 | -2147483648
	goto k
X:
	if 62 < uint32((g+-64)&255) {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(o+a4))) = uint8(aa)
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if ab == aa {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if ac == 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if a5 != 0 {
		goto ad
	}
	ad = 0
ae:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if a7 != 0 {
		goto af
	}
	ae = 0
ag:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	a9 = m.t0[ac].(func(*Module, int32, int32, int32, int32, int32, int32) int32)(m, ad, i, a6, ae, i32_extend8_s(g), a8)
	a = m.M
	goto b
ad:
	ad = n
	goto ae
af:
	ae = o
	goto ag
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 6
	if g&255 == 59 {
		goto Q
	}
	w = h
	ak = 0
	goto j
T:
	ag = 0
	goto U
V:
	aj = ah
	goto W
N:
	if 78 < uint32((f+-48)&255) {
		d = b
		c = 0
		goto a
	}
	fn16(m, l0, i32_extend8_s(f))
	a = m.M
	an = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = an
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	bb = ba & 254
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(bb)
	d = b
	c = an
	goto a
e:
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+144)) = uint8(aw)
	d = b
	c = h + aw
	goto a
G:
	z = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if at == z {
		A = z
		goto l
	}
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if au == 0 {
		A = z
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	av = m.t0[au].(func(*Module, int32, int32, int32) int32)(m, h, l2-b, bg)
	a = m.M
	A = av - b2i32(av != 0)
l:
	d = A + b
	c = e
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 8
	goto e
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 9
	goto e
K:
	bd = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+144)) = uint8(bd)
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 5
	d = b
	c = 0
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aq
	d = b
	c = aq
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 10
	goto e
H:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ap
	bc = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+144)) = uint8(bc)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 4
	d = b
	c = ap
	goto a
y:
	aA = h + 1
	goto z
}
func fn15(m *Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, p, c, q, d, e, r, s, t, f, g, u, v, w, h int32
	var i, x, y, j, k, z, A, l, n, B, C, D int32
	var E, F, G, H, I int64
	_, _, _, _, _ = t, w, y, A, C
	o = m.g0
	b = o - 48
	m.g0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+144)))
	if l3 != 0 {
		c = -2147483648
	} else {
		c = 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p<<30 | c | l2&1073741823
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	switch q + -6 {
	case 0:
		d = *(*int32)(unsafe.Add(a, uint32(l0)+136))
		if d == 0 {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(d)+16))
			if e == 0 {
			} else {
				r = *(*int32)(unsafe.Add(a, uint32(l0)+140))
				s = *(*int32)(unsafe.Add(a, uint32(l0)+48))
				E = *(*int64)(unsafe.Add(a, uint32(b)+40))
				*(*int64)(unsafe.Add(a, uint32(b))) = E
				t = m.t0[e].(func(*Module, int32, int32, int32) int32)(m, s, b, r)
				a = m.M
			}
		}
	case 1:
		f = *(*int32)(unsafe.Add(a, uint32(l0)+136))
		if f == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(f)+20))
			if g == 0 {
			} else {
				u = *(*int32)(unsafe.Add(a, uint32(l0)+140))
				v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
				F = *(*int64)(unsafe.Add(a, uint32(b)+40))
				*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
				w = m.t0[g].(func(*Module, int32, int32, int32, int32) int32)(m, l0+52, v, b+8, u)
				a = m.M
			}
		}
	case 2:
		h = *(*int32)(unsafe.Add(a, uint32(l0)+136))
		if h == 0 {
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(h)+24))
			if i == 0 {
			} else {
				x = *(*int32)(unsafe.Add(a, uint32(l0)+140))
				G = *(*int64)(unsafe.Add(a, uint32(b)+40))
				*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
				y = m.t0[i].(func(*Module, int32, int32) int32)(m, b+16, x)
				a = m.M
			}
		}
	case 3:
		j = *(*int32)(unsafe.Add(a, uint32(l0)+136))
		if j == 0 {
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(j)+28))
			if k == 0 {
			} else {
				z = *(*int32)(unsafe.Add(a, uint32(l0)+140))
				H = *(*int64)(unsafe.Add(a, uint32(b)+40))
				*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
				A = m.t0[k].(func(*Module, int32, int32) int32)(m, b+24, z)
				a = m.M
			}
		}
	case 4:
		l = *(*int32)(unsafe.Add(a, uint32(l0)+136))
		if l == 0 {
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(l)+32))
			if n == 0 {
			} else {
				B = *(*int32)(unsafe.Add(a, uint32(l0)+140))
				I = *(*int64)(unsafe.Add(a, uint32(b)+40))
				*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
				C = m.t0[n].(func(*Module, int32, int32) int32)(m, b+32, B)
				a = m.M
			}
		}
	default:
	}
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+144)) = uint8(D)
	m.g0 = b + 48
	return
}
func fn16(m *Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, d, b, c, k, e, f, g, h, l, n int32
	_, _ = k, n
	i = l1
	j = m.g0
	d = 32
	b = j - d
	m.g0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = fn137(m, b, l0+d, c)
	a = m.M
	e = c + 1
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(b+e))) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(b+c))) = uint8(i)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if g == f {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(g)+8))
		if h == 0 {
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(l0)+140))
			n = m.t0[h].(func(*Module, int32, int32, int32) int32)(m, b, e, l)
			a = m.M
		}
	}
	m.g0 = b + 32
	return
}
func fn17(m *Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = l1
	return
}
func fn18(m *Module, l0 int32) {
	a := m.M
	var g, d, b, c, h, i, e, j, k, f int32
	*(*int64)(unsafe.Add(a, uint32(l0)+240)) = 4042321922
	g = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+244)) = uint8(g)
	d = -64
	b = 66976
	for {
		c = l0 + d
		h = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
		*(*uint8)(unsafe.Add(a, uint32(c+319))) = uint8(h)
		i = int32(*(*uint16)(unsafe.Add(a, uint32(b+3))))
		*(*uint16)(unsafe.Add(a, uint32(c+317))) = uint16(i)
		e = 0
		*(*uint8)(unsafe.Add(a, uint32(c+316))) = uint8(e)
		j = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
		*(*uint8)(unsafe.Add(a, uint32(c+315))) = uint8(j)
		k = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
		*(*uint16)(unsafe.Add(a, uint32(c+313))) = uint16(k)
		*(*uint8)(unsafe.Add(a, uint32(c+312))) = uint8(e)
		f = d + 8
		if f != 0 {
			d = f
			b = b + 6
			continue
		}
		break
		break
	}
	return
}
func fn19(m *Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, d, c, e int32
	if l1 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l0)+240)) = b
		d = b&249 | 2
		*(*uint8)(unsafe.Add(a, uint32(l0)+240)) = uint8(d)
	}
	if l2 == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l0)+244)) = c
		e = c&249 | 4
		*(*uint8)(unsafe.Add(a, uint32(l0)+244)) = uint8(e)
	}
	return
}
func fn20(m *Module, l0 int32) {
	a := m.M
	var aD, b, c, aE, d, x, y, aF, aG, z, aH, e, A, f, B, C int32
	var aI, aJ, D, aK, g, E, h, F, G, aL, aM, H, aN, i, I, j int32
	var J, K, aO, aP, L, aQ, k, N, l, O, P, aR, aS, Q, aT, n int32
	var R, o, S, T, aU, aV, U, aW, p, V, q, W, X, aX, aY, Y int32
	var aZ, r, Z, s, aa, ab, ac, a0, a1, ad, a2, t, ae, u, af, a3 int32
	var a4, a5, ag, a6, a7, v, ah, ai, a8, a9, aj, ak, al, w, am, an int32
	var ba, bb, ao, ap, aq, ar, as, bc, bd, at, au, av, aw, ax, ay, az int32
	var aA, aB, aC, be, bf, bg int32
	_, _, _, _, _, _, _, _, _, _, _, _ = aG, aJ, aM, aP, aS, aV, aY, a1, a5, a9, bb, bd
	aD = m.g0
	b = aD - 16
	m.g0 = b
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	aE = c & 65534
	*(*uint16)(unsafe.Add(a, uint32(l0)+236)) = uint16(aE)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d != 0 {
		goto b
	}
	at = c & 65528
c:
	au = at & 65521
d:
	av = au & 65511
	*(*uint16)(unsafe.Add(a, uint32(l0)+236)) = uint16(av)
	aw = av
e:
	ax = aw & 65487
f:
	ay = ax & 65439
g:
	az = ay & 65343
	*(*uint16)(unsafe.Add(a, uint32(l0)+236)) = uint16(az)
	aA = az
h:
	aB = aA & 61567
i:
	aC = aB & 57599
j:
	be = aC & 36863
	*(*uint16)(unsafe.Add(a, uint32(l0)+236)) = uint16(be)
k:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = bf
l:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = bg
a:
	m.g0 = b + 16
	return
b:
	x = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if x != 0 {
		goto m
	}
	y = c & 65528
	*(*uint16)(unsafe.Add(a, uint32(l0)+236)) = uint16(y)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	A = y
	f = d
n:
	B = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if B != 0 {
		goto o
	}
	C = A & 65521
	*(*uint16)(unsafe.Add(a, uint32(l0)+236)) = uint16(C)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	E = C
	h = f
p:
	F = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if F != 0 {
		goto q
	}
	G = E & 65511
	*(*uint16)(unsafe.Add(a, uint32(l0)+236)) = uint16(G)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	I = G
	j = h
r:
	J = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if J != 0 {
		goto s
	}
	K = I & 65487
	*(*uint16)(unsafe.Add(a, uint32(l0)+236)) = uint16(K)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	N = K
	l = j
t:
	O = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if O != 0 {
		goto u
	}
	P = N & 65439
	*(*uint16)(unsafe.Add(a, uint32(l0)+236)) = uint16(P)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	R = P
	o = l
v:
	S = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if S != 0 {
		goto w
	}
	T = R & 65343
	*(*uint16)(unsafe.Add(a, uint32(l0)+236)) = uint16(T)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	V = T
	q = o
x:
	W = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if W != 0 {
		goto y
	}
	X = V & 61567
	*(*uint16)(unsafe.Add(a, uint32(l0)+236)) = uint16(X)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	Z = X
	s = q
z:
	aa = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if aa != 0 {
		goto A
	}
	ab = Z & 57599
	*(*uint16)(unsafe.Add(a, uint32(l0)+236)) = uint16(ab)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	ae = ab
	u = s
B:
	af = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if af != 0 {
		goto C
	}
	a3 = ae & 36863
	*(*uint16)(unsafe.Add(a, uint32(l0)+236)) = uint16(a3)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	v = u
D:
	ah = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if ah != 0 {
		goto E
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	w = v
F:
	am = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if am != 0 {
		goto G
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	ar = w
H:
	as = *(*int32)(unsafe.Add(a, uint32(ar)+24))
	if as == 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bd = m.t0[as].(func(*Module, int32, int32, int32) int32)(m, 10, b+8, bc)
	a = m.M
	goto a
m:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aG = m.t0[x].(func(*Module, int32, int32, int32) int32)(m, 1, b+8, aF)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	e = aH & -7
	*(*uint16)(unsafe.Add(a, uint32(l0)+236)) = uint16(e)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	if z == 0 {
		at = e
		goto c
	}
	A = e
	f = z
	goto n
o:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aJ = m.t0[B].(func(*Module, int32, int32, int32) int32)(m, 2, b+8, aI)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	g = aK & -9
	*(*uint16)(unsafe.Add(a, uint32(l0)+236)) = uint16(g)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	if D == 0 {
		au = g
		goto d
	}
	E = g
	h = D
	goto p
q:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aM = m.t0[F].(func(*Module, int32, int32, int32) int32)(m, 3, b+8, aL)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	i = aN & -17
	*(*uint16)(unsafe.Add(a, uint32(l0)+236)) = uint16(i)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	if H == 0 {
		aw = i
		goto e
	}
	I = i
	j = H
	goto r
s:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aP = m.t0[J].(func(*Module, int32, int32, int32) int32)(m, 4, b+8, aO)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	k = aQ & -33
	*(*uint16)(unsafe.Add(a, uint32(l0)+236)) = uint16(k)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	if L == 0 {
		ax = k
		goto f
	}
	N = k
	l = L
	goto t
u:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aS = m.t0[O].(func(*Module, int32, int32, int32) int32)(m, 5, b+8, aR)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	n = aT & -65
	*(*uint16)(unsafe.Add(a, uint32(l0)+236)) = uint16(n)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	if Q == 0 {
		ay = n
		goto g
	}
	R = n
	o = Q
	goto v
w:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aV = m.t0[S].(func(*Module, int32, int32, int32) int32)(m, 6, b+8, aU)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	p = aW & -129
	*(*uint16)(unsafe.Add(a, uint32(l0)+236)) = uint16(p)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	if U == 0 {
		aA = p
		goto h
	}
	V = p
	q = U
	goto x
y:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aY = m.t0[W].(func(*Module, int32, int32, int32) int32)(m, 7, b+8, aX)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	r = aZ & -3841
	*(*uint16)(unsafe.Add(a, uint32(l0)+236)) = uint16(r)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	if Y == 0 {
		aB = r
		goto i
	}
	Z = r
	s = Y
	goto z
A:
	ac = 8
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a1 = m.t0[aa].(func(*Module, int32, int32, int32) int32)(m, ac, b+ac, a0)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	t = a2 & -4097
	*(*uint16)(unsafe.Add(a, uint32(l0)+236)) = uint16(t)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	if ad == 0 {
		aC = t
		goto j
	}
	ae = t
	u = ad
	goto B
C:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a5 = m.t0[af].(func(*Module, int32, int32, int32) int32)(m, 11, b+8, a4)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	a7 = a6 & 40959
	*(*uint16)(unsafe.Add(a, uint32(l0)+236)) = uint16(a7)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	if ag == 0 {
		goto k
	}
	v = ag
	goto D
E:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a9 = m.t0[ah].(func(*Module, int32, int32, int32) int32)(m, 12, b+8, a8)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = ak
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	if aj == al {
		goto l
	}
	w = aj
	goto F
G:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bb = m.t0[am].(func(*Module, int32, int32, int32) int32)(m, 9, b+8, ba)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = ap
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ap
	if ao == aq {
		goto a
	}
	ar = ao
	goto H
}
func fn21(m *Module, l0 int32, l1 int32) {
	a := m.M
	var at, b, au, c, w, d, x, y, av, aw, z, A, B, e, f, C int32
	var ax, ay, D, E, F, g, h, G, az, aA, H, I, J, i, j, K int32
	var aB, aC, L, N, O, k, l, P, aD, aE, Q, R, S, n, o, T int32
	var aF, aG, U, V, W, p, q, X, Y, aH, aI, Z, aa, ab, r, s int32
	var ac, ad, aJ, aK, ae, af, ag, t, ah, ai, aL, aM, aj, aN, ak, u int32
	var al, aO, aP, aQ, am, aR, an, v, ao, aS, aT, aU, ap, aV, aq, ar int32
	var as, aW, aX int32
	var aY, aZ int64
	_, _, _, _, _, _, _, _, _, _, _, _ = aw, ay, aA, aC, aE, aG, aI, aK, aM, aQ, aU, aX
	at = m.g0
	b = at - 16
	m.g0 = b
	if l1 == 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = au
	aY = *(*int64)(unsafe.Add(a, uint32(l0)+228))
	*(*int64)(unsafe.Add(a, uint32(l0)+328)) = aY
a:
	m.g0 = b + 16
	return
b:
	aZ = *(*int64)(unsafe.Add(a, uint32(l0)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+228)) = aZ
	c = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = c
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c & 1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == w {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if x != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = int32(uint32(c)>>1) & 3
	e = d
	f = c
d:
	C = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if C != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = int32(uint32(f)>>3) & 1
	g = e
	h = f
f:
	G = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if G != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = int32(uint32(h)>>4) & 1
	i = g
	j = h
h:
	K = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if K != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = int32(uint32(j)>>5) & 1
	k = i
	l = j
j:
	P = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if P != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = int32(uint32(l)>>6) & 1
	n = k
	o = l
l:
	T = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if T != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = int32(uint32(o)>>7) & 1
	p = n
	q = o
n:
	X = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if X != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = int32(uint32(q)>>8) & 15
	r = p
	s = q
p:
	ac = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if ac != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = int32(uint32(s)>>12) & 1
	t = r
	ah = s
r:
	ai = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if ai != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = int32(uint32(ah)>>13) & 3
	u = t
t:
	al = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if al != 0 {
		goto u
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0+228)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aO
	v = u
v:
	ao = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if ao != 0 {
		goto w
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aS
	ar = v
x:
	as = *(*int32)(unsafe.Add(a, uint32(ar)+24))
	if as == 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aX = m.t0[as].(func(*Module, int32, int32, int32) int32)(m, 10, b+8, aW)
	a = m.M
	goto a
c:
	y = 1
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aw = m.t0[x].(func(*Module, int32, int32, int32) int32)(m, y, b+8, av)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = int32(uint32(A)>>(uint(y)%32)) & 3
	if z == B {
		goto a
	}
	e = z
	f = A
	goto d
e:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ay = m.t0[C].(func(*Module, int32, int32, int32) int32)(m, 2, b+8, ax)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = int32(uint32(E)>>3) & 1
	if D == F {
		goto a
	}
	g = D
	h = E
	goto f
g:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aA = m.t0[G].(func(*Module, int32, int32, int32) int32)(m, 3, b+8, az)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = int32(uint32(I)>>4) & 1
	if H == J {
		goto a
	}
	i = H
	j = I
	goto h
i:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aC = m.t0[K].(func(*Module, int32, int32, int32) int32)(m, 4, b+8, aB)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = int32(uint32(N)>>5) & 1
	if L == O {
		goto a
	}
	k = L
	l = N
	goto j
k:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aE = m.t0[P].(func(*Module, int32, int32, int32) int32)(m, 5, b+8, aD)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = int32(uint32(R)>>6) & 1
	if Q == S {
		goto a
	}
	n = Q
	o = R
	goto l
m:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aG = m.t0[T].(func(*Module, int32, int32, int32) int32)(m, 6, b+8, aF)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = int32(uint32(V)>>7) & 1
	if U == W {
		goto a
	}
	p = U
	q = V
	goto n
o:
	Y = 8
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aI = m.t0[X].(func(*Module, int32, int32, int32) int32)(m, 7, b+Y, aH)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = int32(uint32(aa)>>(uint(Y)%32)) & 15
	if Z == ab {
		goto a
	}
	r = Z
	s = aa
	goto p
q:
	ad = 8
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aK = m.t0[ac].(func(*Module, int32, int32, int32) int32)(m, ad, b+ad, aJ)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = int32(uint32(af)>>12) & 1
	if ae == ag {
		goto a
	}
	t = ae
	ah = af
	goto r
s:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aM = m.t0[ai].(func(*Module, int32, int32, int32) int32)(m, 11, b+8, aL)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = int32(uint32(aN)>>13) & 3
	if aj == ak {
		goto a
	}
	u = aj
	goto t
u:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aQ = m.t0[al].(func(*Module, int32, int32, int32) int32)(m, 12, b+8, aP)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aR
	if am == an {
		goto a
	}
	v = am
	goto v
w:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aU = m.t0[ao].(func(*Module, int32, int32, int32) int32)(m, 9, b+8, aT)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aV
	if ap == aq {
		goto a
	}
	ar = ap
	goto x
}
func fn22(m *Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	return
}
func fn23(m *Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, f, g, k, c, l, d, h, n, o, p, q, e int32
	if 15 < uint32(l1) {
		b = l1 + -16
		if 215 < uint32(b) {
			if 23 < uint32(l1+-232) {
			} else {
				q = 0
				*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(q)
				e = int32(*(*uint8)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[1]))))
				*(*uint8)(unsafe.Add(a, uint32(l2)+3)) = uint8(e)
				*(*uint8)(unsafe.Add(a, uint32(l2)+2)) = uint8(e)
				*(*uint8)(unsafe.Add(a, uint32(l2)+1)) = uint8(e)
			}
			return
		}
		j = 0
		*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(j)
		f = 255
		g = b & f
		k = i32_div_u_s(g, int32(36))
		c = 2
		l = *(*int32)(unsafe.Add(a, uint32(k<<(uint(c)%32))+uint32(_consts[2])))
		*(*uint8)(unsafe.Add(a, uint32(l2)+1)) = uint8(l)
		d = 6
		h = i32_div_u_s(g, d)
		n = i32_rem_u_s(h, d)
		o = *(*int32)(unsafe.Add(a, uint32(n<<(uint(c)%32))+uint32(_consts[2])))
		*(*uint8)(unsafe.Add(a, uint32(l2)+2)) = uint8(o)
		p = *(*int32)(unsafe.Add(a, uint32((b-h*d)&f<<(uint(c)%32))+uint32(_consts[2])))
		*(*uint8)(unsafe.Add(a, uint32(l2)+3)) = uint8(p)
		return
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+l1<<2)+248))
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	return
}
func fn24(m *Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b int32
	if 15 < uint32(l1) {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l0+l1<<2)+248)) = b
	}
	return
}
func fn25(m *Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, k, n, c, o, d, l, p, q, r, e, f int32
	var s int32
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if g&1 == 0 {
		f = g
	} else {
		b = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
		if 15 < uint32(b) {
			if 231 < uint32(b) {
				e = int32(*(*uint8)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[1]))))
				*(*uint8)(unsafe.Add(a, uint32(l1)+3)) = uint8(e)
				*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(e)
				*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(e)
			} else {
				i = b + -16
				j = 255
				k = i & j
				n = i32_div_u_s(k, int32(36))
				c = 2
				o = *(*int32)(unsafe.Add(a, uint32(n<<(uint(c)%32))+uint32(_consts[2])))
				*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(o)
				d = 6
				l = i32_div_u_s(k, d)
				p = i32_rem_u_s(l, d)
				q = *(*int32)(unsafe.Add(a, uint32(p<<(uint(c)%32))+uint32(_consts[2])))
				*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(q)
				r = *(*int32)(unsafe.Add(a, uint32((i-l*d)&j<<(uint(c)%32))+uint32(_consts[2])))
				*(*uint8)(unsafe.Add(a, uint32(l1)+3)) = uint8(r)
			}
			f = 0
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l0+b<<2)+248))
			*(*int32)(unsafe.Add(a, uint32(l1))) = h
			f = h
		}
	}
	s = f & 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(s)
	return
}
func fn26(m *Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a9, d, b, e, g, f, ba, bb, x, y, bc, bd, be, z, bf, bg int32
	var bh, bi, bj, A, B, C, bk, bl, bm, bn, D, E, bo, bp, F, l int32
	var n, bq, o, br, k, h, p, G, H, I, bs, bt, bu, bv, J, K int32
	var bw, bx, by, bz, L, N, bA, bB, bC, bD, O, P, bE, bF, bG, bH int32
	var Q, R, bI, bJ, bK, S, T, bL, U, V, W, X, bM, bN, bO, bP int32
	var Y, Z, bQ, bR, bS, bT, aa, ab, bU, bV, bW, bX, ac, ad, bY, bZ int32
	var b0, b1, ae, af, b2, b3, b4, b5, ag, ah, b6, b7, b8, b9, ai, aj int32
	var ca, cb, cc, cd, ak, al, ce, cf, cg, ch, am, an, ci, cj, ao, ck int32
	var cl, ap, aq, cm, cn, ar, as, at, co, cp, au, av, q, cq, cr, cs int32
	var ct, cu, aw, ax, ay, i, cv, az, aA, aB, cw, cx, aC, aD, aE, aF int32
	var cy, cz, cA, cB, cC, aG, aH, aI, cD, cE, aJ, aK, r, cF, cG, cH int32
	var cI, cJ, aL, aM, aN, j, cK, aO, aP, aQ, cL, cM, aR, aS, aT, aU int32
	var cN, cO, aV, s, cP, t, cQ, aW, u, aX, cR, cS, aY, cT, aZ, a0 int32
	var a1, cU, cV, cW, cX, cY, a2, a3, a4, cZ, c0, c1, c2, c3, a5, a6 int32
	var a7, c4, c5, c, a8, v, w, c6 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bd, bl, bp, bt, bx, bB, bF, bJ, bN, bR, bV, bZ, b3, b7, cb, cf
	_, _, _, _, _, _, _, _, _, _, _ = cj, cp, cx, cz, cE, cM, cO, cS, cV, c0, c5
	a9 = m.g0
	d = a9 - 16
	m.g0 = d
	if l2 < 1 {
		goto i
	}
	b = 0
j:
	e = l1 + b<<2
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	f = g & 2147483647
	switch f {
	case 0:
		goto k
	case 1:
		goto l
	case 2, 6, 20, 26, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 98, 99:
		c = b
		goto a
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 7:
		goto p
	case 8:
		goto q
	case 9:
		goto r
	case 10, 11, 12, 13, 14, 15, 16, 17, 18, 19:
		goto s
	case 21:
		goto t
	case 22:
		goto u
	case 23:
		goto v
	case 24:
		goto w
	case 25:
		goto x
	case 27:
		goto y
	case 28:
		goto z
	case 29:
		goto A
	case 30, 31, 32, 33, 34, 35, 36, 37:
		goto B
	case 38:
		goto C
	case 39:
		goto D
	case 40, 41, 42, 43, 44, 45, 46, 47:
		goto E
	case 48:
		goto F
	case 49:
		goto G
	case 73, 74, 75:
		goto H
	case 90, 91, 92, 93, 94, 95, 96, 97:
		goto I
	case 100, 101, 102, 103, 104, 105, 106, 107:
		goto J
	default:
	}
	if f != 2147483647 {
		c = b
		goto a
	}
k:
	fn20(m, l0)
	a = m.M
	c = b
a:
	a8 = c
	v = l1 + c<<2
K:
	w = a8 + 1
	c6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if c6 <= -1 {
		a8 = w
		v = v + 4
		goto K
	}
	if w < l2 {
		b = w
		goto j
	}
i:
	m.g0 = d + 16
	return
J:
	c1 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+232)) = uint8(c1)
	c2 = g + -92
	*(*uint8)(unsafe.Add(a, uint32(l0)+233)) = uint8(c2)
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c3
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if a6 == a5 {
		c = b
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+24))
	if a7 == 0 {
		c = b
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c5 = m.t0[a7].(func(*Module, int32, int32, int32) int32)(m, 10, d+8, c4)
	a = m.M
	c = b
	goto a
I:
	cW = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+228)) = uint8(cW)
	cX = g + -82
	*(*uint8)(unsafe.Add(a, uint32(l0)+229)) = uint8(cX)
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cY
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if a3 == a2 {
		c = b
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+24))
	if a4 == 0 {
		c = b
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c0 = m.t0[a4].(func(*Module, int32, int32, int32) int32)(m, 9, d+8, cZ)
	a = m.M
	c = b
	goto a
H:
	if f == 74 {
		goto L
	}
	aV = 0
M:
	if f == 73 {
		goto N
	}
	s = aV
O:
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	if f == 75 {
		goto P
	}
	t = 4096
Q:
	cQ = s | cP&36863 | t
	*(*uint16)(unsafe.Add(a, uint32(l0)+236)) = uint16(cQ)
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = int32(uint32(t) >> 12)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if u == aW {
		c = b
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if aX != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = int32(uint32(s) >> 13)
	a0 = u
S:
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+24))
	if a1 == 0 {
		c = b
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cV = m.t0[a1].(func(*Module, int32, int32, int32) int32)(m, 12, d+8, cU)
	a = m.M
	c = b
	goto a
G:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = aR
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aR
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aT == aS {
		c = b
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+24))
	if aU == 0 {
		c = b
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cO = m.t0[aU].(func(*Module, int32, int32, int32) int32)(m, 10, d+8, cN)
	a = m.M
	c = b
	goto a
F:
	aJ = l2 - b
	aK = -2
	r = aJ + aK
	cF = *(*int32)(unsafe.Add(a, uint32(e+4)))
	switch cF&2147483647 + aK {
	case 0:
		goto T
	default:
		j = 0
	case 3:
		goto U
	}
b:
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cK
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aP == aO {
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+24))
	if aQ == 0 {
		goto e
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cM = m.t0[aQ].(func(*Module, int32, int32, int32) int32)(m, 10, d+8, cL)
	a = m.M
e:
	c = b + j + 1
	goto a
E:
	cA = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+232)) = uint8(cA)
	cB = g + -40
	*(*uint8)(unsafe.Add(a, uint32(l0)+233)) = uint8(cB)
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cC
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aH == aG {
		c = b
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+24))
	if aI == 0 {
		c = b
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cE = m.t0[aI].(func(*Module, int32, int32, int32) int32)(m, 10, d+8, cD)
	a = m.M
	c = b
	goto a
D:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = aC
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aC
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aE == aD {
		c = b
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+24))
	if aF == 0 {
		c = b
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cz = m.t0[aF].(func(*Module, int32, int32, int32) int32)(m, 9, d+8, cy)
	a = m.M
	c = b
	goto a
C:
	au = l2 - b
	av = -2
	q = au + av
	cq = *(*int32)(unsafe.Add(a, uint32(e+4)))
	switch cq&2147483647 + av {
	case 0:
		goto V
	default:
		i = 0
	case 3:
		goto W
	}
c:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	az = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cv
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aA == az {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+24))
	if aB == 0 {
		goto f
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cx = m.t0[aB].(func(*Module, int32, int32, int32) int32)(m, 9, d+8, cw)
	a = m.M
f:
	c = b + i + 1
	goto a
B:
	ao = f + -30
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+236)))
	if ck&1 == 0 {
		aq = ao
		goto X
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if cl != 0 {
		goto Y
	}
	ap = ao
Z:
	aq = ap
X:
	*(*uint8)(unsafe.Add(a, uint32(l0)+229)) = uint8(aq)
	cm = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+228)) = uint8(cm)
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cn
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if as == ar {
		c = b
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(as)+24))
	if at == 0 {
		c = b
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cp = m.t0[at].(func(*Module, int32, int32, int32) int32)(m, 9, d+8, co)
	a = m.M
	c = b
	goto a
A:
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	ch = cg & 65407
	*(*uint16)(unsafe.Add(a, uint32(l0)+236)) = uint16(ch)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if am == 0 {
		c = b
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(am)+24))
	if an == 0 {
		c = b
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cj = m.t0[an].(func(*Module, int32, int32, int32) int32)(m, 7, d+8, ci)
	a = m.M
	c = b
	goto a
z:
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	cd = cc & 65471
	*(*uint16)(unsafe.Add(a, uint32(l0)+236)) = uint16(cd)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ak == 0 {
		c = b
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(ak)+24))
	if al == 0 {
		c = b
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cf = m.t0[al].(func(*Module, int32, int32, int32) int32)(m, 6, d+8, ce)
	a = m.M
	c = b
	goto a
y:
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	b9 = b8 & 65503
	*(*uint16)(unsafe.Add(a, uint32(l0)+236)) = uint16(b9)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ai == 0 {
		c = b
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+24))
	if aj == 0 {
		c = b
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cb = m.t0[aj].(func(*Module, int32, int32, int32) int32)(m, 5, d+8, ca)
	a = m.M
	c = b
	goto a
x:
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	b5 = b4 & 65519
	*(*uint16)(unsafe.Add(a, uint32(l0)+236)) = uint16(b5)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ag == 0 {
		c = b
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	if ah == 0 {
		c = b
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b7 = m.t0[ah].(func(*Module, int32, int32, int32) int32)(m, 4, d+8, b6)
	a = m.M
	c = b
	goto a
w:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	b1 = b0 & 65529
	*(*uint16)(unsafe.Add(a, uint32(l0)+236)) = uint16(b1)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ae == 0 {
		c = b
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	if af == 0 {
		c = b
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b3 = m.t0[af].(func(*Module, int32, int32, int32) int32)(m, 2, d+8, b2)
	a = m.M
	c = b
	goto a
v:
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	bX = bW & 65527
	*(*uint16)(unsafe.Add(a, uint32(l0)+236)) = uint16(bX)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ac == 0 {
		c = b
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	if ad == 0 {
		c = b
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bZ = m.t0[ad].(func(*Module, int32, int32, int32) int32)(m, 3, d+8, bY)
	a = m.M
	c = b
	goto a
u:
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	bT = bS & 65534
	*(*uint16)(unsafe.Add(a, uint32(l0)+236)) = uint16(bT)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aa == 0 {
		c = b
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	if ab == 0 {
		c = b
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bV = m.t0[ab].(func(*Module, int32, int32, int32) int32)(m, 1, d+8, bU)
	a = m.M
	c = b
	goto a
t:
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	bP = bO&65529 | 4
	*(*uint16)(unsafe.Add(a, uint32(l0)+236)) = uint16(bP)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 2
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if Y == 0 {
		c = b
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	if Z == 0 {
		c = b
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bR = m.t0[Z].(func(*Module, int32, int32, int32) int32)(m, 2, d+8, bQ)
	a = m.M
	c = b
	goto a
s:
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	S = 8
	T = g<<(uint(S)%32) + 1536
	bL = bK&61695 | T&3840
	*(*uint16)(unsafe.Add(a, uint32(l0)+236)) = uint16(bL)
	U = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = int32(uint32(T)>>(uint(S)%32)) & 15
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if V == U {
		c = b
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(V)+24))
	if W == 0 {
		c = b
		goto a
	}
	X = 8
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bN = m.t0[W].(func(*Module, int32, int32, int32) int32)(m, X, d+X, bM)
	a = m.M
	c = b
	goto a
r:
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	bH = bG | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+236)) = uint16(bH)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 1
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if Q == 0 {
		c = b
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if R == 0 {
		c = b
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bJ = m.t0[R].(func(*Module, int32, int32, int32) int32)(m, 7, d+8, bI)
	a = m.M
	c = b
	goto a
q:
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	bD = bC | 64
	*(*uint16)(unsafe.Add(a, uint32(l0)+236)) = uint16(bD)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if O == 0 {
		c = b
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)+24))
	if P == 0 {
		c = b
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bF = m.t0[P].(func(*Module, int32, int32, int32) int32)(m, 6, d+8, bE)
	a = m.M
	c = b
	goto a
p:
	by = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	bz = by | 32
	*(*uint16)(unsafe.Add(a, uint32(l0)+236)) = uint16(bz)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if L == 0 {
		c = b
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)+24))
	if N == 0 {
		c = b
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bB = m.t0[N].(func(*Module, int32, int32, int32) int32)(m, 5, d+8, bA)
	a = m.M
	c = b
	goto a
o:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	bv = bu | 16
	*(*uint16)(unsafe.Add(a, uint32(l0)+236)) = uint16(bv)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if J == 0 {
		c = b
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if K == 0 {
		c = b
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bx = m.t0[K].(func(*Module, int32, int32, int32) int32)(m, 4, d+8, bw)
	a = m.M
	c = b
	goto a
n:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	l = F & -7
	n = l | 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+236)) = uint16(n)
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if -1 < bq {
		h = b
		p = n
		goto g
	}
	o = b + 1
	br = *(*int32)(unsafe.Add(a, uint32(l1+o<<2)))
	switch br & 2147483647 {
	case 0:
		k = l
		goto d
	default:
		h = o
		p = n
	case 2:
		goto aa
	case 3:
		goto ab
	}
g:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = int32(uint32(p)>>1) & 3
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if H == G {
		c = h
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if I == 0 {
		c = h
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bt = m.t0[I].(func(*Module, int32, int32, int32) int32)(m, 2, d+8, bs)
	a = m.M
	c = h
	goto a
m:
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	bn = bm | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+236)) = uint16(bn)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if D == 0 {
		c = b
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if E == 0 {
		c = b
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bp = m.t0[E].(func(*Module, int32, int32, int32) int32)(m, 3, d+8, bo)
	a = m.M
	c = b
	goto a
l:
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	bb = ba | 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+236)) = uint16(bb)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if x == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if y == 0 {
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bd = m.t0[y].(func(*Module, int32, int32, int32) int32)(m, 1, d+8, bc)
	a = m.M
h:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+228)))
	if be&3 != 1 {
		c = b
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+229)))
	if 7 < uint32(z) {
		c = b
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if bf == 0 {
		c = b
		goto a
	}
	bg = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+228)) = uint8(bg)
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+236)))
	bi = bh<<3&8 | z
	*(*uint8)(unsafe.Add(a, uint32(l0)+229)) = uint8(bi)
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bj
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if B == A {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if C == 0 {
		c = b
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bl = m.t0[C].(func(*Module, int32, int32, int32) int32)(m, 9, d+8, bk)
	a = m.M
	c = b
	goto a
d:
	*(*uint16)(unsafe.Add(a, uint32(l0)+236)) = uint16(k)
	h = o
	p = k
	goto g
ab:
	k = F | 6
	goto d
aa:
	k = l | 4
	goto d
Y:
	ap = f + -22
	goto Z
W:
	if q == 0 {
		goto ac
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ax = 2147483647
	if aw&ax != ax {
		goto ad
	}
ac:
	i = b2i32(q != 0)
	goto c
V:
	if au < 5 {
		i = q
		goto c
	}
	cr = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*uint8)(unsafe.Add(a, uint32(l0)+231)) = uint8(ct)
	*(*uint8)(unsafe.Add(a, uint32(l0)+230)) = uint8(cs)
	*(*uint8)(unsafe.Add(a, uint32(l0)+229)) = uint8(cr)
	cu = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+228)) = uint8(cu)
	i = 3
	goto c
ad:
	*(*uint8)(unsafe.Add(a, uint32(l0)+229)) = uint8(aw)
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+228)) = uint8(ay)
	i = ay
	goto c
U:
	if r == 0 {
		goto ae
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aM = 2147483647
	if aL&aM != aM {
		goto af
	}
ae:
	j = b2i32(r != 0)
	goto b
T:
	if aJ < 5 {
		j = r
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*uint8)(unsafe.Add(a, uint32(l0)+235)) = uint8(cI)
	*(*uint8)(unsafe.Add(a, uint32(l0)+234)) = uint8(cH)
	*(*uint8)(unsafe.Add(a, uint32(l0)+233)) = uint8(cG)
	cJ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+232)) = uint8(cJ)
	j = 3
	goto b
af:
	*(*uint8)(unsafe.Add(a, uint32(l0)+233)) = uint8(aL)
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+232)) = uint8(aN)
	j = aN
	goto b
L:
	aV = 16384
	goto M
N:
	s = 8192
	goto O
P:
	t = 0
	goto Q
R:
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cS = m.t0[aX].(func(*Module, int32, int32, int32) int32)(m, 11, d+8, cR)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aZ
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = int32(uint32(cT)>>13) & 3
	if aY == aZ {
		c = b
		goto a
	}
	a0 = aY
	goto S
}
func fn27(m *Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, C, D, R, g, s, S, h, t, T, i, u, E, F, U, j int32
	var v, V, k, w, W, l, x, X, n, y, Y, o, z, G, Z, p int32
	var H, c, I, e, J, q, aa, K, ab, ac, b, L, f, N, r, ad int32
	var O, ae, af, d, P, Q, A int32
	B = 0
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	if C&1 == B {
		g = B
		s = C
		goto e
	}
	D = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	g = D
	s = R
e:
	if s&8 == 0 {
		h = g
		t = s
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1+g<<2))) = 3
	S = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	h = g + 1
	t = S
f:
	if t&6 != 2 {
		i = h
		u = t
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1+h<<2))) = 4
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	i = h + 1
	u = T
g:
	E = 6
	if u&E != E {
		j = i
		v = u
		goto h
	}
	F = 2
	*(*int64)(unsafe.Add(a, uint32(l1+i<<(uint(F)%32)))) = 15032385540
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	j = i + F
	v = U
h:
	if v&16 == 0 {
		k = j
		w = v
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1+j<<2))) = 5
	V = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	k = j + 1
	w = V
i:
	if w&32 == 0 {
		l = k
		x = w
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1+k<<2))) = 7
	W = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	l = k + 1
	x = W
j:
	if x&64 == 0 {
		n = l
		y = x
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1+l<<2))) = 8
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	n = l + 1
	y = X
k:
	if y&128 == 0 {
		o = n
		z = y
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1+n<<2))) = 9
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	o = n + 1
	z = Y
l:
	G = int32(uint32(z)>>8) & 15
	if G == 0 {
		p = o
		H = z
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1+o<<2))) = G + 10
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	p = o + 1
	H = Z
m:
	if H&6 != 4 {
		c = p
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1+p<<2))) = 21
	c = p + 1
n:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+228)))
	if I&2 != 0 {
		b = c
		goto a
	}
	if I&1 == 0 {
		goto o
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+229)))
	if 7 < uint32(e) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1+c<<2))) = e + 30
	b = c + 1
a:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+232)))
	if L&4 != 0 {
		d = b
		goto b
	}
	if L&1 == 0 {
		goto q
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+233)))
	if 7 < uint32(f) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1+b<<2))) = f | 40
	d = b + 1
b:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	if P&4096 == 0 {
		A = d
		goto c
	}
	switch int32(uint32(P)>>13)&3 + -1 {
	case 0:
		Q = 73
		goto d
	case 1:
		goto s
	default:
		A = d
	}
c:
	return A
o:
	q = l1 + c<<2
	*(*int64)(unsafe.Add(a, uint32(q))) = -9223372026117357530
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+229)))
	K = -2147483648
	*(*int32)(unsafe.Add(a, uint32(q+8))) = aa | K
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+230)))
	*(*int32)(unsafe.Add(a, uint32(q+12))) = ab | K
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+231)))
	*(*int32)(unsafe.Add(a, uint32(q+16))) = ac
	b = c + 5
	goto a
p:
	if !(15 < uint32(e)) {
		*(*int32)(unsafe.Add(a, uint32(l1+c<<2))) = e + 82
		b = c + 1
		goto a
	}
	J = l1 + c<<2
	*(*int64)(unsafe.Add(a, uint32(J))) = -9223372013232455642
	*(*int32)(unsafe.Add(a, uint32(J+8))) = e
	b = c + 3
	goto a
q:
	r = l1 + b<<2
	*(*int64)(unsafe.Add(a, uint32(r))) = -9223372026117357520
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+233)))
	O = -2147483648
	*(*int32)(unsafe.Add(a, uint32(r+8))) = ad | O
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+234)))
	*(*int32)(unsafe.Add(a, uint32(r+12))) = ae | O
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+235)))
	*(*int32)(unsafe.Add(a, uint32(r+16))) = af
	d = b + 5
	goto b
r:
	if !(15 < uint32(f)) {
		*(*int32)(unsafe.Add(a, uint32(l1+b<<2))) = f + 92
		d = b + 1
		goto b
	}
	N = l1 + b<<2
	*(*int64)(unsafe.Add(a, uint32(N))) = -9223372013232455632
	*(*int32)(unsafe.Add(a, uint32(N+8))) = f
	d = b + 3
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1+d<<2))) = Q
	A = d + 1
	goto c
s:
	Q = 74
	goto d
}
func fn28(m *Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, d, i, c, j, k, l, e, n, f, g, o, p int32
	var q, r, s, t int64
	_ = p
	h = m.g0
	b = h - 32
	m.g0 = b
	d = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fn53(m, i, l1)
	a = m.M
	c = l0 + 20
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if j == d {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		e = l0 + 36
		q = *(*int64)(unsafe.Add(a, uint32(e)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
		r = *(*int64)(unsafe.Add(a, uint32(e)))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
		fn89(m, b+16, l, k, 5, 6, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = -1
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n == -1 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if f == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(f)))
			if g == 0 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
				s = *(*int64)(unsafe.Add(a, uint32(c)+8))
				*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
				t = *(*int64)(unsafe.Add(a, uint32(c)))
				*(*int64)(unsafe.Add(a, uint32(b))) = t
				p = m.t0[g].(func(*Module, int32, int32) int32)(m, b, o)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(c))) = -1
	}
	m.g0 = b + 32
	return
}
func fn29(m *Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, d, k, l, n, o, p, h, q, c, r, e, i, s, t int32
	var u, f, g, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H int64
	_ = t
	j = m.g0
	b = j - 80
	m.g0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if l == 3 {
		g = d
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if n == -1 {
		c = d
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	p = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	h = l2 + 36
	y = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	fn89(m, b+64, p, o, 5, 6, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = -1
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	c = q
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if r == -1 {
		g = c
		goto b
	}
	e = l2 + 20
	if c != 0 {
		goto e
	}
	f = 0
c:
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	g = f
b:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	w = *(*int32)(unsafe.Add(a, uint32(g)+4))
	C = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	x = m.t0[w].(func(*Module, int32, int32, int32) int32)(m, b+32, b+16, v)
	a = m.M
	if x != 0 {
		goto f
	}
a:
	G = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	fn38(m, l2, b)
	a = m.M
f:
	m.g0 = b + 80
	return 1
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i == 0 {
		f = c
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	A = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	t = m.t0[i].(func(*Module, int32, int32) int32)(m, b+48, s)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = u
	goto c
}
func fn30(m *Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, c, a int32
	var e, f int64
	d = m.g0
	c = 16
	a = d - c
	m.g0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	fn38(m, l2, a)
	b = m.M
	m.g0 = a + c
	return 1
}
func fn31(m *Module, l0 int32) {
	a := m.M
	var g, b, h, i, j, d, k, c, e, f, l, n int32
	var o, p, q, r int64
	_ = n
	g = m.g0
	b = g - 32
	m.g0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == -1 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		j = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		d = l0 + 36
		o = *(*int64)(unsafe.Add(a, uint32(d)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
		p = *(*int64)(unsafe.Add(a, uint32(d)))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
		fn89(m, b+16, j, i, 5, 6, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = -1
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k == -1 {
	} else {
		c = l0 + 20
		e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if e == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if f == 0 {
			} else {
				l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
				q = *(*int64)(unsafe.Add(a, uint32(c)+8))
				*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
				r = *(*int64)(unsafe.Add(a, uint32(c)))
				*(*int64)(unsafe.Add(a, uint32(b))) = r
				n = m.t0[f].(func(*Module, int32, int32) int32)(m, b, l)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(c))) = -1
	}
	m.g0 = b + 32
	return
}
func fn32(m *Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, o, C, D, E, p, i, q, aa, g, d, r, ab, F, h, G int32
	var H, j, I, s, k, J, t, K, u, L, e, N, v, f, O, w int32
	var P, x, Q, y, R, z, S, l, b, c, T, n, U, V, W, A int32
	var X, Y, Z int32
	B = *(*int32)(unsafe.Add(a, uint32(l3)))
	o = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if o <= B {
		Z = 0
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	E = 0
	p = E
	i = B
	q = E
l:
	if C <= D {
		n = p
		U = q
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	g = p
	d = q
	r = D
n:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	F = 36
	h = aa + ab*i*F + r*F
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	switch G + 1 {
	case 0:
		b = g
		c = d
		goto a
	case 1:
		goto o
	default:
	}
	if d == 0 {
		e = g
		N = G
		goto p
	}
	if d&1 != 0 {
		goto q
	}
	j = g
	I = d
r:
	if d == 1 {
		u = j
		goto s
	}
	s = j
	k = l1 + j<<2
	J = I
t:
	if l1 == 0 {
		goto b
	}
	if uint32(l2) < uint32(s+1) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 32
b:
	t = s + 2
	if l1 == 0 {
		goto c
	}
	if uint32(l2) < uint32(t) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 32
c:
	K = J + -2
	if K != 0 {
		s = t
		k = k + 8
		J = K
		goto t
	}
	u = t
s:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if L == 0 {
		goto u
	}
	e = u
	N = L
p:
	v = e + 1
	if l1 == 0 {
		goto d
	}
	if uint32(l2) < uint32(v) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1+e<<2))) = N
d:
	f = 0
	O = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if O != 0 {
		goto v
	}
	b = v
	c = f
a:
	T = r + 1
	if T != C {
		g = b
		d = c
		r = T
		goto n
	}
	n = b
	U = c
m:
	if o+-1 <= i {
		A = n
		X = U
		goto w
	}
	V = n + 1
	W = 0
	if l1 == W {
		goto e
	}
	if uint32(l2) < uint32(V) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1+n<<2))) = 10
e:
	A = V
	X = W
w:
	Y = i + 1
	if Y != o {
		p = A
		i = Y
		q = X
		goto l
	}
	Z = A
k:
	return Z
o:
	b = g
	c = d + 1
	goto a
v:
	w = e + 2
	if l1 == 0 {
		goto f
	}
	if uint32(l2) < uint32(w) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1+v<<2))) = O
f:
	P = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if P != 0 {
		goto x
	}
	b = w
	c = f
	goto a
u:
	b = u
	c = 0
	goto a
q:
	H = g + 1
	if l1 == 0 {
		goto g
	}
	if uint32(l2) < uint32(H) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1+g<<2))) = 32
g:
	j = H
	I = d + -1
	goto r
x:
	x = e + 3
	if l1 == 0 {
		goto h
	}
	if uint32(l2) < uint32(x) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1+w<<2))) = P
h:
	Q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if Q == 0 {
		b = x
		c = f
		goto a
	}
	y = e + 4
	if l1 == 0 {
		goto i
	}
	if uint32(l2) < uint32(y) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1+x<<2))) = Q
i:
	R = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if R == 0 {
		b = y
		c = f
		goto a
	}
	z = e + 5
	if l1 == 0 {
		goto j
	}
	if uint32(l2) < uint32(z) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1+y<<2))) = R
j:
	S = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if S == 0 {
		b = z
		c = f
		goto a
	}
	l = e + 6
	if l1 == 0 {
		b = l
		c = f
		goto a
	}
	if uint32(l2) < uint32(l) {
		b = l
		c = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1+z<<2))) = S
	b = l
	c = f
	goto a
}
func fn33(m *Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, f, d, e, H, k, l, n, b, o, p, q, r, s, I, g int32
	var J, K, t, L, u, N, v, O, w, P, Q, x, R, y, S, z int32
	var T, A, U, B, C, V, D, W, E, F, X, Y, Z, G, h, aa int32
	var ab, i, c int32
	j = 0
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f < j {
		c = j
	} else {
		d = 0
		e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		if e < d {
			c = d
		} else {
			H = *(*int32)(unsafe.Add(a, uint32(l0)+60))
			if H <= f {
				c = d
			} else {
				k = *(*int32)(unsafe.Add(a, uint32(l0)+64))
				if k <= e {
					c = d
				} else {
					l = *(*int32)(unsafe.Add(a, uint32(l0)+80))
					if l == 0 {
						c = d
					} else {
						n = 36
						b = l + k*f*n + e*n
						o = *(*int32)(unsafe.Add(a, uint32(b)))
						*(*int32)(unsafe.Add(a, uint32(l2))) = o
						if o == 0 {
						} else {
							p = *(*int32)(unsafe.Add(a, uint32(b)+4))
							*(*int32)(unsafe.Add(a, uint32(l2)+4)) = p
							if p == 0 {
							} else {
								q = *(*int32)(unsafe.Add(a, uint32(b)+8))
								*(*int32)(unsafe.Add(a, uint32(l2)+8)) = q
								if q == 0 {
								} else {
									r = *(*int32)(unsafe.Add(a, uint32(b)+12))
									*(*int32)(unsafe.Add(a, uint32(l2)+12)) = r
									if r == 0 {
									} else {
										s = *(*int32)(unsafe.Add(a, uint32(b)+16))
										*(*int32)(unsafe.Add(a, uint32(l2)+16)) = s
										if s == 0 {
										} else {
											I = *(*int32)(unsafe.Add(a, uint32(b)+20))
											*(*int32)(unsafe.Add(a, uint32(l2)+20)) = I
										}
									}
								}
							}
						}
						g = 1
						J = *(*int32)(unsafe.Add(a, uint32(l2)+28))
						K = *(*int32)(unsafe.Add(a, uint32(b)+32))
						t = J&-2 | K&g
						*(*int32)(unsafe.Add(a, uint32(l2)+28)) = t
						L = *(*int32)(unsafe.Add(a, uint32(b)+32))
						u = t&-7 | L&6
						*(*int32)(unsafe.Add(a, uint32(l2)+28)) = u
						N = *(*int32)(unsafe.Add(a, uint32(b)+32))
						v = u&-9 | N&8
						*(*int32)(unsafe.Add(a, uint32(l2)+28)) = v
						O = *(*int32)(unsafe.Add(a, uint32(b)+32))
						w = v&-17 | O&16
						*(*int32)(unsafe.Add(a, uint32(l2)+28)) = w
						P = *(*int32)(unsafe.Add(a, uint32(b)+32))
						Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
						x = (P^Q<<5)&32 | w&-33
						*(*int32)(unsafe.Add(a, uint32(l2)+28)) = x
						R = *(*int32)(unsafe.Add(a, uint32(b)+32))
						y = x&-65 | R&64
						*(*int32)(unsafe.Add(a, uint32(l2)+28)) = y
						S = *(*int32)(unsafe.Add(a, uint32(b)+32))
						z = y&-129 | S&128
						*(*int32)(unsafe.Add(a, uint32(l2)+28)) = z
						T = *(*int32)(unsafe.Add(a, uint32(b)+32))
						A = z&-3841 | T&3840
						*(*int32)(unsafe.Add(a, uint32(l2)+28)) = A
						U = *(*int32)(unsafe.Add(a, uint32(b)+32))
						B = 3
						C = A&-32769 | U<<(uint(B)%32)&32768
						*(*int32)(unsafe.Add(a, uint32(l2)+28)) = C
						V = *(*int32)(unsafe.Add(a, uint32(b)+32))
						D = C&-196609 | V<<(uint(B)%32)&196608
						*(*int32)(unsafe.Add(a, uint32(l2)+28)) = D
						W = *(*int32)(unsafe.Add(a, uint32(b)+32))
						E = 4
						F = D&-4097 | int32(uint32(W)>>(uint(E)%32))&4096
						*(*int32)(unsafe.Add(a, uint32(l2)+28)) = F
						X = *(*int32)(unsafe.Add(a, uint32(b)+32))
						*(*int32)(unsafe.Add(a, uint32(l2)+28)) = F&-24577 | int32(uint32(X)>>(uint(E)%32))&24576
						Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
						*(*int32)(unsafe.Add(a, uint32(l2)+32)) = Y
						Z = *(*int32)(unsafe.Add(a, uint32(b)+28))
						*(*int32)(unsafe.Add(a, uint32(l2)+36)) = Z
						G = *(*int32)(unsafe.Add(a, uint32(l0)+64))
						if G+-1 <= e {
							i = g
						} else {
							h = 36
							aa = *(*int32)(unsafe.Add(a, uint32(l0)+80))
							ab = *(*int32)(unsafe.Add(a, uint32(e*h+(aa+G*f*h)+h)))
							if ab != -1 {
								i = g
							} else {
								i = 2
							}
						}
						*(*uint8)(unsafe.Add(a, uint32(l2)+24)) = uint8(i)
						c = 1
					}
				}
			}
		}
	}
	return c
}
func fn34(m *Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, h, i, e, f, d, j, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b <= c {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = 36
	f = b - c
	d = h + (b*i*e + c*e)
b:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j == 0 {
		goto c
	}
	return 0
a:
	return 1
c:
	g = f + -1
	if g != 0 {
		f = g
		d = d + 36
		goto b
	}
	goto a
	goto a
}
func fn35(m *Module, l0 int32) int32 {
	a := m.M
	var B, e, p, q, b, r, s, C, D, g, f, E, F, j, d, t int32
	var h, u, c, v, i, G, H, I, J, k, w, l, x, n, K, y int32
	var z, L, N, O, P, o, A int32
	var Q, R, S, T, U int64
	B = m.g0
	e = B - 16
	m.g0 = e
	p = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if p != 0 {
		A = p
		goto b
	}
	q = fn52(m, l0)
	a = m.M
	if q != 0 {
		goto c
	}
	o = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = o
	A = o
b:
	m.g0 = e + 16
	return A
c:
	b = fn79(m, l0, 100)
	a = m.M
	r = e + 12
	s = e + 8
	if r == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = C
e:
	if s == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(s))) = D
f:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	F = E & 252
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(F)
	j = fn79(m, l0, g*f*36)
	a = m.M
	if g < 1 {
		goto a
	}
	if f < 1 {
		goto a
	}
	d = b + 88
	t = f & 3
	h = j
	u = 0
g:
	if uint32(f) < 4 {
		w = 0
		goto h
	}
	c = h
	v = 0
i:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	Q = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c+24))) = Q
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c+32))) = G
	*(*int32)(unsafe.Add(a, uint32(c+36))) = i
	R = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c+60))) = R
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c+68))) = H
	*(*int32)(unsafe.Add(a, uint32(c+72))) = i
	S = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c+96))) = S
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c+104))) = I
	*(*int32)(unsafe.Add(a, uint32(c+108))) = i
	T = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c+132))) = T
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c+140))) = J
	k = v + 4
	if f&2147483644 != k {
		c = c + 144
		v = k
		goto i
	}
	if t == 0 {
		goto j
	}
	w = k
h:
	l = w * 36
	x = t
k:
	n = h + l
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	U = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(n+24))) = U
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(n+32))) = K
	y = x + -1
	if y != 0 {
		l = l + 36
		x = y
		goto k
	}
j:
	z = u + 1
	if z != g {
		h = h + f*36
		u = z
		goto g
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = fn79(m, L, N*40)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fn56(m, P, 71528, b)
	a = m.M
	o = b
	goto d
}
func fn36(m *Module, l0 int32, l1 int32) {
	a := m.M
	var x, d, y, l, n, o, z, A, B, h, e, p, c, q, f, r int32
	var b, s, g, C, D, E, F, i, t, j, u, k, G, v, w int32
	var H, I, J, K, L int64
	x = m.g0
	d = x - 16
	m.g0 = d
	if l1 == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if y != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = d + 12
	o = d + 8
	if n == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(n))) = z
c:
	if o == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(o))) = A
d:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = fn79(m, B, h*e*36)
	a = m.M
	if h < 1 {
		goto b
	}
	if e < 1 {
		goto b
	}
	c = l0 + 88
	q = e & 3
	f = p
	r = 0
e:
	if uint32(e) < 4 {
		t = 0
		goto f
	}
	b = f
	s = 0
g:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	H = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b+24))) = H
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = C
	*(*int32)(unsafe.Add(a, uint32(b+36))) = g
	I = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b+60))) = I
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b+68))) = D
	*(*int32)(unsafe.Add(a, uint32(b+72))) = g
	J = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b+96))) = J
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b+104))) = E
	*(*int32)(unsafe.Add(a, uint32(b+108))) = g
	K = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b+132))) = K
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b+140))) = F
	i = s + 4
	if e&2147483644 != i {
		b = b + 144
		s = i
		goto g
	}
	if q == 0 {
		goto h
	}
	t = i
f:
	j = t * 36
	u = q
i:
	k = f + j
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	L = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(k+24))) = L
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(k+32))) = G
	v = u + -1
	if v != 0 {
		j = j + 36
		u = v
		goto i
	}
h:
	w = r + 1
	if w != h {
		f = f + e*36
		r = w
		goto e
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = p
a:
	m.g0 = d + 16
	return
}
func fn37(m *Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func fn38(m *Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, e, x, y, h, z, A, B, i, C, f, j, k, D, E int32
	var c, l, F, n, G, o, g, p, q, H, r, I, s, J, t, d int32
	var u, v, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	_, _ = E, L
	w = m.g0
	b = w - 64
	m.g0 = b
	e = b + 48
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch x {
	case 0:
		d = e
		goto b
	case 1:
		goto d
	case 2, 3:
		goto e
	default:
	}
a:
	m.g0 = b + 64
	return
b:
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d))) = Y
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	L = m.t0[v].(func(*Module, int32, int32) int32)(m, b, K)
	a = m.M
	goto a
f:
	V = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	d = c
	goto b
e:
	g = l0 + 20
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p != -1 {
		goto g
	}
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(g))) = U
	goto a
d:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if y <= h+1 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if z == -1 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	i = l0 + 36
	N = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	O = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	fn89(m, b+32, B, A, 5, 6, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = -1
i:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if C == -1 {
		d = e
		goto b
	}
	f = l0 + 20
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	E = m.t0[k].(func(*Module, int32, int32) int32)(m, b+16, D)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	d = e
	goto b
h:
	c = l0 + 20
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l == -1 {
		R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = R
		S = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(c))) = S
		goto a
	}
	if h != l {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if F <= n {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = n
j:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if o <= G {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = o
	goto a
g:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if p <= q {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = q
k:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if H <= r {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = r
l:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if s <= I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s
m:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if t <= J {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = t
	goto a
}
func fn39(m *Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, K, e, g, j, f, L, u, v, w, b, x, N, y, c, d int32
	var O, P, z, Q, R, A, S, T, B, U, V, C, W, X, D, h int32
	var Y, l, E, n, Z, F, o, G, p, q, H, k, r, aa, s, ab int32
	var I, ac, J, ad, i int32
	var ae, af, ag, ah, ai, aj, ak, al int64
	t = 0
	K = m.g0
	e = K - 32
	m.g0 = e
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g < t {
		i = t
		goto a
	}
	j = 0
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f < j {
		i = j
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	if L <= g {
		i = j
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	if u <= f {
		i = j
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	if v == 0 {
		i = j
		goto a
	}
	w = 36
	b = v + u*g*w + f*w
	x = 0
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(N)))
	if y == x {
		h = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	c = b + 24
	d = l2 + 88
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	ae = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ae
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if z != 0 {
		goto d
	}
	h = 1
b:
	*(*int32)(unsafe.Add(a, uint32(b+h<<2))) = 0
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l < 2 {
		k = l
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	if E <= f+1 {
		k = l
		goto c
	}
	n = 36
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	F = 1
	o = f*n + Z + n
	G = E
f:
	*(*int32)(unsafe.Add(a, uint32(o+g*n*G))) = -1
	p = F + 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q <= p {
		k = q
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	if f+p < H {
		F = p
		o = o + 36
		G = H
		goto f
	}
	k = q
c:
	r = 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	s = 15
	ab = *(*int32)(unsafe.Add(a, uint32(b)+32))
	I = aa&r<<(uint(s)%32) | ab&-32769
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	J = ac<<(uint(s)%32)&65536 | I&-65537
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J&-393217 | ad<<(uint(s)%32)&393216
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = k + f
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = g + r
	ak = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = al
	fn38(m, l2, e)
	a = m.M
	i = r
a:
	m.g0 = e + 32
	return i
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	aj = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aj
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Y
	goto e
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	af = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = af
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if A == 0 {
		h = 2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S
	ag = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ag
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if B == 0 {
		h = 3
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	ah = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ah
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if C == 0 {
		h = 4
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = W
	ai = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ai
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if D != 0 {
		goto g
	}
	h = 5
	goto b
}
func fn40(m *Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, g, b, e, f, h, i, d int32
	var j, k int64
	c = 0
	g = m.g0
	b = g - 16
	m.g0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if e == c {
		d = c
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(e)+8))
		if f == 0 {
			d = c
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l3)+12))
			j = *(*int64)(unsafe.Add(a, uint32(l0)))
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
			k = *(*int64)(unsafe.Add(a, uint32(l1)))
			*(*int64)(unsafe.Add(a, uint32(b))) = k
			i = m.t0[f].(func(*Module, int32, int32, int32, int32) int32)(m, b+8, b, l2, h)
			a = m.M
			d = i
		}
	}
	m.g0 = b + 16
	return d
}
func fn41(m *Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, Y, Z, aa, z, ab, n, A, B, ac, ad, d, C, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, D, E, ao, F, G, ap, aq int32
	var f, H, ar, as, at, au, av, aw, ax, I, J, ay, az, K, aA, L int32
	var N, aB, aC, g, c, aD, aE, h, e, O, i, P, j, o, p, q int32
	var r, s, t, Q, R, k, l, aF, aG, u, S, v, T, w, x, U int32
	var y, V int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var aX, aY, aZ, a0, a1, a2 int64
	_, _, _ = ad, aq, aC
	W = m.g0
	b = W - 144
	m.g0 = b
	X = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if X == 3 {
		goto k
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aI
	fn89(m, b+128, l1, l2, 7, 8, l3)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if Y == -1 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	z = l3 + 36
	aJ = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aK
	fn89(m, b+112, aa, Z, 5, 6, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3)+36)) = -1
l:
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if ab == -1 {
		goto m
	}
	n = l3 + 20
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	aL = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aM
	ad = m.t0[B].(func(*Module, int32, int32) int32)(m, b+96, ac)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(n))) = -1
m:
	aN = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aO
	fn89(m, b+80, l1, l2, 5, 6, l3)
	a = m.M
a:
	m.g0 = b + 144
	return 1
k:
	d = l3 + 20
	C = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if C == -1 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if af < ae {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ag < C {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if ai < ah {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aj <= ak {
		goto c
	}
d:
	al = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if al == -1 {
		goto n
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	an = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	D = l3 + 36
	aP = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	fn89(m, b+64, an, am, 5, 6, l3)
	a = m.M
	E = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+36)) = E
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if ao == E {
		goto c
	}
n:
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	aR = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aS
	aq = m.t0[G].(func(*Module, int32, int32) int32)(m, b+48, ap)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
c:
	f = l3 + 36
	H = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if H != -1 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+56)) = l2
	*(*int32)(unsafe.Add(a, uint32(l3)+52)) = l1
	aT = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(f))) = aU
h:
	a1 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a2
	fn89(m, b, l1, l2, 7, 8, l3)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if g == -1 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c <= g {
		goto p
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = aE
	l = aD
e:
	if l < k {
		goto a
	}
	if l2 != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if aF < aG {
		goto a
	}
	if g < c {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if u <= g {
		goto i
	}
	S = g - l1
	if c < S {
		goto q
	}
	v = c
r:
	if v < u {
		goto s
	}
	T = u
t:
	*(*int32)(unsafe.Add(a, uint32(d))) = T
i:
	w = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if w < c {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if x <= w {
		goto a
	}
	U = w - l1
	if c < U {
		goto u
	}
	y = c
v:
	if y < x {
		goto w
	}
	V = x
x:
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = V
	goto a
o:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	if H != ar {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if as != at {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if au != av {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aw != ax {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	J = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	if J|l1 == 0 {
		goto y
	}
	if I|l2 != 0 {
		goto b
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l3)+56)) = I + l2
	*(*int32)(unsafe.Add(a, uint32(l3)+52)) = J + l1
	goto h
b:
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	az = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	aV = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aW
	fn89(m, b+32, az, ay, 5, 6, l3)
	a = m.M
	K = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+36)) = K
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if aA == K {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	aX = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aC = m.t0[N].(func(*Module, int32, int32) int32)(m, b+16, aB)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
z:
	*(*int32)(unsafe.Add(a, uint32(l3)+56)) = l2
	*(*int32)(unsafe.Add(a, uint32(l3)+52)) = l1
	aZ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(f))) = a0
	goto h
p:
	h = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h < e {
		k = e
		l = h
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i < O {
		k = e
		l = h
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j < P {
		k = e
		l = h
		goto e
	}
	o = P - l2
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = o
	p = h - l2
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = p
	q = O - l1
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = q
	r = g - l1
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = r
	if c <= r {
		s = r
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	s = c
A:
	if e <= p {
		t = p
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = e
	t = e
B:
	if q <= i {
		Q = q
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = i
	Q = i
C:
	if o <= j {
		R = o
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = j
	R = j
D:
	if s <= Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = s
E:
	if t <= R {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = t
	goto a
q:
	v = S
	goto r
s:
	T = v
	goto t
u:
	y = U
	goto v
w:
	V = y
	goto x
}
func fn42(m *Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var an, d, j, A, ao, ap, aq, ar, as, at, B, p, C, D, q, E int32
	var au, b, k, f, av, F, G, H, c, I, J, K, L, N, aw, r int32
	var ax, ay, O, az, P, aA, Q, aB, R, aC, aD, S, aE, T, aF, U int32
	var aG, V, aH, W, X, aI, Y, aJ, Z, aa, aK, aL, aM, ab, s, aN int32
	var aO, t, u, ac, ad, aP, aQ, aR, aS, aT, ae, af, aU, g, aV, v int32
	var w, ag, aW, l, ah, x, e, y, n, aX, ai, aY, aj, h, z, o int32
	var aZ, ak, a0, al, i, am int32
	var a1 int64
	_, _ = aT, aV
	an = m.g0
	d = an - 16
	m.g0 = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if A == 0 {
	} else {
		ao = *(*int32)(unsafe.Add(a, uint32(A)+24))
		if ao == 0 {
		} else {
			if j != 0 {
			} else {
				ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				if ap != 0 {
				} else {
					aq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
					ar = *(*int32)(unsafe.Add(a, uint32(l2)+64))
					if aq != ar {
					} else {
						as = *(*int32)(unsafe.Add(a, uint32(l2)+80))
						at = *(*int32)(unsafe.Add(a, uint32(l2)+72))
						if as != at {
						} else {
							B = *(*int32)(unsafe.Add(a, uint32(l1)))
							if B < 1 {
							} else {
								p = 0
								for {
									*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
									*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
									C = *(*int32)(unsafe.Add(a, uint32(l2)+64))
									if C < 1 {
										ad = C
									} else {
										D = 0
										q = D
										E = D
										for {
											au = *(*int32)(unsafe.Add(a, uint32(l2)+84))
											a1 = *(*int64)(unsafe.Add(a, uint32(d)+8))
											*(*int64)(unsafe.Add(a, uint32(d))) = a1
											b = au + q
											k = *(*int32)(unsafe.Add(a, uint32(d)))
											if k < 0 {
											} else {
												f = *(*int32)(unsafe.Add(a, uint32(d)+4))
												if f < 0 {
												} else {
													av = *(*int32)(unsafe.Add(a, uint32(l2)+60))
													if av <= k {
													} else {
														F = *(*int32)(unsafe.Add(a, uint32(l2)+64))
														if F <= f {
														} else {
															G = *(*int32)(unsafe.Add(a, uint32(l2)+80))
															if G == 0 {
															} else {
																H = 36
																c = G + F*k*H + f*H
																I = *(*int32)(unsafe.Add(a, uint32(c)))
																*(*int32)(unsafe.Add(a, uint32(b))) = I
																if I == 0 {
																} else {
																	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
																	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
																	if J == 0 {
																	} else {
																		K = *(*int32)(unsafe.Add(a, uint32(c)+8))
																		*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
																		if K == 0 {
																		} else {
																			L = *(*int32)(unsafe.Add(a, uint32(c)+12))
																			*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
																			if L == 0 {
																			} else {
																				N = *(*int32)(unsafe.Add(a, uint32(c)+16))
																				*(*int32)(unsafe.Add(a, uint32(b)+16)) = N
																				if N == 0 {
																				} else {
																					aw = *(*int32)(unsafe.Add(a, uint32(c)+20))
																					*(*int32)(unsafe.Add(a, uint32(b)+20)) = aw
																				}
																			}
																		}
																	}
																}
																r = 1
																ax = *(*int32)(unsafe.Add(a, uint32(b)+28))
																ay = *(*int32)(unsafe.Add(a, uint32(c)+32))
																O = ax&-2 | ay&r
																*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
																az = *(*int32)(unsafe.Add(a, uint32(c)+32))
																P = O&-7 | az&6
																*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
																aA = *(*int32)(unsafe.Add(a, uint32(c)+32))
																Q = P&-9 | aA&8
																*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
																aB = *(*int32)(unsafe.Add(a, uint32(c)+32))
																R = Q&-17 | aB&16
																*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
																aC = *(*int32)(unsafe.Add(a, uint32(c)+32))
																aD = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+68)))
																S = (aC^aD<<5)&32 | R&-33
																*(*int32)(unsafe.Add(a, uint32(b)+28)) = S
																aE = *(*int32)(unsafe.Add(a, uint32(c)+32))
																T = S&-65 | aE&64
																*(*int32)(unsafe.Add(a, uint32(b)+28)) = T
																aF = *(*int32)(unsafe.Add(a, uint32(c)+32))
																U = T&-129 | aF&128
																*(*int32)(unsafe.Add(a, uint32(b)+28)) = U
																aG = *(*int32)(unsafe.Add(a, uint32(c)+32))
																V = U&-3841 | aG&3840
																*(*int32)(unsafe.Add(a, uint32(b)+28)) = V
																aH = *(*int32)(unsafe.Add(a, uint32(c)+32))
																W = 3
																X = V&-32769 | aH<<(uint(W)%32)&32768
																*(*int32)(unsafe.Add(a, uint32(b)+28)) = X
																aI = *(*int32)(unsafe.Add(a, uint32(c)+32))
																Y = X&-196609 | aI<<(uint(W)%32)&196608
																*(*int32)(unsafe.Add(a, uint32(b)+28)) = Y
																aJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
																Z = 4
																aa = Y&-4097 | int32(uint32(aJ)>>(uint(Z)%32))&4096
																*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
																aK = *(*int32)(unsafe.Add(a, uint32(c)+32))
																*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa&-24577 | int32(uint32(aK)>>(uint(Z)%32))&24576
																aL = *(*int32)(unsafe.Add(a, uint32(c)+24))
																*(*int32)(unsafe.Add(a, uint32(b)+32)) = aL
																aM = *(*int32)(unsafe.Add(a, uint32(c)+28))
																*(*int32)(unsafe.Add(a, uint32(b)+36)) = aM
																ab = *(*int32)(unsafe.Add(a, uint32(l2)+64))
																if ab+-1 <= f {
																	t = r
																} else {
																	s = 36
																	aN = *(*int32)(unsafe.Add(a, uint32(l2)+80))
																	aO = *(*int32)(unsafe.Add(a, uint32(f*s+(aN+ab*k*s)+s)))
																	if aO != -1 {
																		t = r
																	} else {
																		t = 2
																	}
																}
																*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(t)
															}
														}
													}
												}
											}
											u = E + 1
											*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
											ac = *(*int32)(unsafe.Add(a, uint32(l2)+64))
											if u < ac {
												q = q + 40
												E = u
												continue
											}
											break
											break
										}
										ad = ac
									}
									aP = *(*int32)(unsafe.Add(a, uint32(l2)+84))
									aQ = *(*int32)(unsafe.Add(a, uint32(l2)+12))
									aR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
									aS = *(*int32)(unsafe.Add(a, uint32(aR)+24))
									aT = m.t0[aS].(func(*Module, int32, int32, int32) int32)(m, ad, aP, aQ)
									a = m.M
									ae = p + 1
									if ae != B {
										p = ae
										continue
									}
									break
									break
								}
							}
						}
					}
				}
			}
		}
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = aU - j
	aV = b2i32(g < 0)
	if g < 0 {
		v = af + -1
	} else {
		v = j
	}
	if g < 0 {
		w = j + -1
	} else {
		w = af
	}
	if v == w {
	} else {
		if g < 0 {
			ag = -1
		} else {
			ag = 1
		}
		aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		ah = (aW - l) * 36
		x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		e = v
		for {
			y = 0
			if e < y {
				h = y
			} else {
				n = 0
				if x < n {
					h = n
				} else {
					aX = *(*int32)(unsafe.Add(a, uint32(l2)+60))
					if aX <= e {
						h = n
					} else {
						ai = *(*int32)(unsafe.Add(a, uint32(l2)+64))
						if ai <= x {
							h = n
						} else {
							aY = *(*int32)(unsafe.Add(a, uint32(l2)+80))
							aj = 36
							h = aY + ai*e*aj + x*aj
						}
					}
				}
			}
			z = g + e
			if z < 0 {
				i = y
			} else {
				o = 0
				if l < o {
					i = o
				} else {
					aZ = *(*int32)(unsafe.Add(a, uint32(l2)+60))
					if aZ <= z {
						i = o
					} else {
						ak = *(*int32)(unsafe.Add(a, uint32(l2)+64))
						if ak <= l {
							i = o
						} else {
							a0 = *(*int32)(unsafe.Add(a, uint32(l2)+80))
							al = 36
							i = a0 + ak*z*al + l*al
						}
					}
				}
			}
			if ah == 0 {
			} else {
				memoryCopy(m, h, i, ah)
			}
			am = e + ag
			if w != am {
				e = am
				continue
			}
			break
			break
		}
	}
	m.g0 = d + 16
	return 1
}
func fn43(m *Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, k, y, l, n, g, o, c, p, h, z, q, e, i, r, f int32
	var A, s, B, b, C, t, D, u, v, E, w, j, x, F int32
	var G int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	y = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if y <= d {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l <= d {
		goto b
	}
	n = 36
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = d
	p = k
	h = d * n
c:
	z = *(*int32)(unsafe.Add(a, uint32(p)+68))
	q = z + c<<2
	if o <= g {
		goto d
	}
	e = g
	i = g * n
e:
	r = 0
	if c < r {
		b = r
		goto a
	}
	f = 0
	if e < f {
		b = f
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	if A <= c {
		b = f
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	if s <= e {
		b = f
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	b = B + h*s + i
a:
	if l1 == 0 {
		goto f
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	if C&128 != 0 {
		goto g
	}
f:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	G = *(*int64)(unsafe.Add(a, uint32(l2)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	D = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	u = 16
	v = D & 1 << (uint(u) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	E = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E<<(uint(u)%32)&393216 | v
g:
	w = e + 1
	if o != w {
		e = w
		i = i + 36
		goto e
	}
d:
	j = c + 1
	x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	F = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if F <= j {
		goto b
	}
	if j < l {
		c = j
		p = x
		h = h + 36
		goto c
	}
b:
	return 1
}
func fn44(m *Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, c, e, f, n, B, o, p, i, q, d, r, j, s, g, k int32
	var t, h, C, u, D, b, E, v, F, w, x, G, y, l, z, H int32
	var I, J, K, L, N int64
	A = m.g0
	c = A - 32
	m.g0 = c
	I = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = J
	e = c + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	B = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if B <= f {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if o <= f {
		goto b
	}
	p = 36
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d = f
	r = n
	j = f * p
c:
	s = fn58(m, r, d)
	a = m.M
	if q <= i {
		goto d
	}
	g = i
	k = i * p
e:
	t = 0
	if d < t {
		b = t
		goto a
	}
	h = 0
	if g < h {
		b = h
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	if C <= d {
		b = h
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	if u <= g {
		b = h
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	b = D + j*u + k
a:
	if l1 == 0 {
		goto f
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	if E&128 != 0 {
		goto g
	}
f:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	K = *(*int64)(unsafe.Add(a, uint32(l2)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	F = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	w = 16
	x = F & 1 << (uint(w) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	G = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G<<(uint(w)%32)&393216 | x
g:
	y = g + 1
	if q != y {
		g = y
		k = k + 36
		goto e
	}
d:
	l = d + 1
	z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	H = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if H <= l {
		goto b
	}
	if l < o {
		d = l
		r = z
		j = j + 36
		goto c
	}
b:
	L = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c))) = N
	fn38(m, l2, c)
	a = m.M
	m.g0 = c + 32
	return 1
}
func fn45(m *Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, h, c, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, d int32
	switch l0 + -1 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	case 6:
		goto h
	case 7:
		goto i
	case 8:
		goto j
	case 9:
		goto k
	case 10:
		goto l
	case 11:
		goto m
	default:
		d = 0
	}
n:
	return d
a:
	d = 1
	goto n
m:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l2)+96)) = z&-24577 | A<<13&24576
	goto a
l:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l2)+96)) = x&-4097 | y<<12&4096
	goto a
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l2)+92)) = w
	goto a
j:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l2)+88)) = v
	goto a
i:
	t = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l2)+96)) = t&-3841 | u<<8&3840
	goto a
h:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l2)+96)) = r&-129 | s<<7&128
	goto a
g:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l2)+96)) = p&-65 | q<<6&64
	goto a
f:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l2)+96)) = n&-33 | o<<5&32
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l2)+96)) = k&-17 | l<<4&16
	goto a
d:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l2)+96)) = i&-9 | j<<3&8
	goto a
c:
	g = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+96)) = g&-7 | h<<(uint(c)%32)&6
	return c
b:
	e = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+96)) = e&-2 | f&b
	return b
}
func fn46(m *Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, l, n, d, o, p, q, e, r, s, f, t, g, u, v int32
	var h, i, j, w, x, c int32
	var y, z, A, B int64
	k = m.g0
	b = k - 48
	m.g0 = b
	switch l0 + -3 {
	case 0:
		goto d
	default:
	case 3:
		goto e
	}
a:
	h = 1
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == 0 {
		c = h
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if j == 0 {
		c = h
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	x = m.t0[j].(func(*Module, int32, int32, int32) int32)(m, l0, l1, w)
	a = m.M
	c = x
b:
	m.g0 = b + 48
	return c
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+80)) = f
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if t != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	u = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	v = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	A = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	fn38(m, l2, b)
	a = m.M
	goto a
e:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+68)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	q = o&254 | p&1
	*(*uint8)(unsafe.Add(a, uint32(l2)+68)) = uint8(q)
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	r = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	s = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	y = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	fn38(m, l2, b+16)
	a = m.M
	goto a
d:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(l2)+72))
		f = n
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	if d != 0 {
		f = d
		goto c
	}
	c = 0
	goto b
}
func fn47(m *Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, g, c int32
	b = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == b {
		c = b
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(d)+16))
		if e == 0 {
			c = b
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			g = m.t0[e].(func(*Module, int32) int32)(m, f)
			a = m.M
			c = g
		}
	}
	return c
}
func fn48(m *Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, b, k, D, d, E, l, n, F, G, H, o, I, J, K, L int32
	var f, p, c, q, r, g, s, h, t, u, v, N, w, O, P, Q int32
	var R, S, x, y, i, z, A, B, T, U, j int32
	var e, V, W int64
	C = m.g0
	b = C - 32
	m.g0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	if k != 0 {
		goto d
	}
	d = 0
e:
	E = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	l = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	if l1 <= l {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	if n == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)))
	fn80(m, F, n)
	a = m.M
g:
	G = *(*int32)(unsafe.Add(a, uint32(l3)))
	H = fn79(m, G, l1*40)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3)+84)) = H
f:
	o = 0
	fn49(m, l3, o, l0, l1, d^1, l2)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	if I == o {
		goto h
	}
	fn49(m, l3, 1, l0, l1, d, l2)
	a = m.M
a:
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = l1
	*(*int32)(unsafe.Add(a, uint32(l3)+60)) = l0
	if d != 0 {
		goto i
	}
	v = 72
j:
	N = *(*int32)(unsafe.Add(a, uint32(l3+v)))
	*(*int32)(unsafe.Add(a, uint32(l3)+80)) = N
	if l < l1 {
		x = l1
		y = l0
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	if w == 0 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)))
	fn80(m, O, w)
	a = m.M
l:
	P = *(*int32)(unsafe.Add(a, uint32(l3)))
	Q = fn79(m, P, l1*40)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3)+84)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	S = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	x = R
	y = S
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	V = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	fn38(m, l3, b)
	a = m.M
	z = 1
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A == i {
		j = z
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if B == 0 {
		j = z
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	U = m.t0[B].(func(*Module, int32, int32, int32) int32)(m, l0, l1, T)
	a = m.M
	j = U
b:
	m.g0 = b + 32
	return j
d:
	D = *(*int32)(unsafe.Add(a, uint32(l3)+80))
	d = b2i32(D == k)
	goto e
h:
	if l0 == E {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)))
	K = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	fn80(m, J, K)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(l3)))
	f = fn79(m, L, l0<<2)
	a = m.M
	if l0 < 1 {
		goto c
	}
	p = l0 & 7
	if uint32(l0) < 8 {
		s = 0
		goto m
	}
	c = f
	q = 0
n:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	*(*int64)(unsafe.Add(a, uint32(c+24))) = e
	*(*int64)(unsafe.Add(a, uint32(c+16))) = e
	r = 8
	*(*int64)(unsafe.Add(a, uint32(c+r))) = e
	g = q + r
	if l0&2147483640 != g {
		c = c + 32
		q = g
		goto n
	}
	if p == 0 {
		goto c
	}
	s = g
m:
	h = f + s<<2
	t = p
o:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	u = t + -1
	if u != 0 {
		h = h + 4
		t = u
		goto o
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = f
	goto a
i:
	v = 76
	goto j
}
func fn49(m *Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var da, n, aA, bo, bp, aB, bq, br, bs, Y, bt, aC, g, db, J, o int32
	var dc, y, z, A, bu, j, aD, B, bv, s, t, Z, u, aE, I, dd int32
	var aF, aG, aa, de, bw, ab, bx, C, by, K, bz, aH, df, aI, ac, dg int32
	var ad, D, bA, ae, bB, dh, af, v, E, ag, aJ, ah, aK, bC, w, bD int32
	var bE, bF, bG, bH, L, N, p, aL, aM, F, aN, aO, ai, aP, O, aj int32
	var bI, G, bJ, ak, P, al, bK, Q, di, bL, am, an, bM, bN, dj, aQ int32
	var aR, aS, aT, aU, R, ao, q, bO, bP, bQ, aV, aW, bR, aX, dk, bS int32
	var aY, aZ, bT, h, ap, dl, dm, dn, do, bU, a0, a1, bV, dp, bW, dq int32
	var a2, a3, bX, bY, bZ, b0, b1, b2, b3, b4, b5, a4, r, S, a5, x int32
	var a6, dr, aq, ar, b6, b7, b8, b9, as, ca, cb, ds, at, cc, cd, a7 int32
	var ce, dt, b, au, T, du, cf, cg, ch, c, ci, cj, ck, cl, cm, dv int32
	var a8, dw, dx, cn, dy, co, dz, cp, dA, cq, dB, dC, cr, dD, cs, dE int32
	var ct, dF, cu, dG, cv, cw, dH, cx, dI, cy, cz, dJ, dK, dL, cA, a9 int32
	var dM, dN, ba, bb, cB, cC, dO, dP, dQ, dR, dS, dT, cD, dU, k, bc int32
	var U, av, dV, dW, dX, dY, dZ, d0, cE, V, d, cF, e, cG, cH, cI int32
	var cJ, cK, d1, d2, d3, cL, d4, cM, d5, cN, d6, cO, d7, d8, cP, d9 int32
	var cQ, ea, cR, eb, cS, ec, cT, cU, ed, ee, ef, eg, cV, eh, bd, H int32
	var be, cW, bf, bg, ei, cX, bh, bi, cY, i, aw, ej, ek, el, em, cZ int32
	var en, W, bj, X, c0, c1, c2, c3, l, c4, bk, ax, f, c5, ay, eo int32
	var ep, eq, er, bl, c6, bm, c7, bn, es, c8, c9, az, et, eu int32
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK int64
	var eL, eM, eN, eO int64
	_, _ = dr, dS
	da = m.g0
	n = da - 16
	m.g0 = n
	aA = -1
	bo = l2 + aA
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aB = bp + aA
	bq = 2
	br = l1 << (uint(bq) % 32)
	bs = l5 + br
	Y = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	bt = l0 + br
	aC = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	db = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = l3 * 36
	o = fn79(m, db, J*l2)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = fn79(m, dc, l2<<(uint(bq)%32))
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	A = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < bp {
		goto w
	}
	bu = -1
	a4 = aA
	r = bo
	S = l3 + bu
	a5 = bu
	x = aB
j:
	if z < S {
		goto x
	}
	a6 = S
y:
	dr = b2i32(x < A)
	if x < A {
		goto z
	}
	aq = a6
A:
	if x < A {
		goto B
	}
	ar = 0
C:
	if l4 == 0 {
		as = ar
		ca = aq
		goto D
	}
	b6 = -1
	b7 = b2i32(ar == b6) | b2i32(aq == b6)
	if b7 != 0 {
		goto E
	}
	b8 = aq
F:
	if b7 != 0 {
		goto G
	}
	b9 = ar
H:
	as = b9
	ca = b8
D:
	if l1 != 0 {
		goto e
	}
	if x < 0 {
		goto e
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if cb == 0 {
		goto k
	}
	ds = *(*int32)(unsafe.Add(a, uint32(cb)+24))
	if ds == 0 {
		goto k
	}
	at = 0
I:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = at
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if cc < 1 {
		cC = cc
		goto J
	}
	cd = 0
	a7 = cd
	ce = cd
K:
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	eE = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(n))) = eE
	b = dt + a7
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if au < 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if T < 0 {
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if du <= au {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if cf <= T {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if cg == 0 {
		goto a
	}
	ch = 36
	c = cg + cf*au*ch + T*ch
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ci
	if ci == 0 {
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cj
	if cj == 0 {
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ck
	if ck == 0 {
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cl
	if cl == 0 {
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cm
	if cm == 0 {
		goto b
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dv
b:
	a8 = 1
	dw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dx = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cn = dw&-2 | dx&a8
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cn
	dy = *(*int32)(unsafe.Add(a, uint32(c)+32))
	co = cn&-7 | dy&6
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = co
	dz = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cp = co&-9 | dz&8
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cp
	dA = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cq = cp&-17 | dA&16
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cq
	dB = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	cr = (dB^dC<<5)&32 | cq&-33
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cr
	dD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cs = cr&-65 | dD&64
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cs
	dE = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ct = cs&-129 | dE&128
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ct
	dF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cu = ct&-3841 | dF&3840
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cu
	dG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cv = 3
	cw = cu&-32769 | dG<<(uint(cv)%32)&32768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cw
	dH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cx = cw&-196609 | dH<<(uint(cv)%32)&196608
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cx
	dI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cy = 4
	cz = cx&-4097 | int32(uint32(dI)>>(uint(cy)%32))&4096
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cz
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cz&-24577 | int32(uint32(dJ)>>(uint(cy)%32))&24576
	dK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dL
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if cA+-1 <= T {
		ba = a8
		goto l
	}
	a9 = 36
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dN = *(*int32)(unsafe.Add(a, uint32(T*a9+(dM+cA*au*a9)+a9)))
	if dN != -1 {
		ba = a8
		goto l
	}
	ba = 2
l:
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(ba)
a:
	bb = ce + 1
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bb
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if bb < cB {
		a7 = a7 + 40
		ce = bb
		goto K
	}
	cC = cB
J:
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+24))
	dS = m.t0[dR].(func(*Module, int32, int32, int32) int32)(m, cC, dO, dP)
	a = m.M
	if at != x {
		at = at + 1
		goto I
	}
k:
	if l4 == 0 {
		goto e
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = dT + (x ^ -1)
e:
	if l1 != 0 {
		goto m
	}
	if r < 0 {
		goto m
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if cD == 0 {
		W = r
		goto d
	}
	dU = *(*int32)(unsafe.Add(a, uint32(cD)+28))
	if dU == 0 {
		W = r
		goto d
	}
	k = l0 + 88
	if g < l3 {
		goto L
	}
	bc = l3
M:
	U = r
	av = o + r*l3*36
N:
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+28))
	dZ = m.t0[dY].(func(*Module, int32, int32, int32) int32)(m, g, dV, dW)
	a = m.M
	if dZ == 0 {
		W = U
		goto d
	}
	if b2i32(bc < 1) == 0 {
		goto O
	}
	H = 0
P:
	if l3 <= H {
		goto n
	}
	be = (l3 - H) & 3
	if be == 0 {
		bh = H
		goto Q
	}
	cW = 36
	bf = 0
R:
	bg = av + H*cW + bf
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	eF = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(bg+24))) = eF
	ei = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(bg+32))) = ei
	cX = bf + 36
	if be*cW != cX {
		bf = cX
		goto R
	}
	bh = H + be
Q:
	if 4294967292 < uint32(H-l3) {
		goto n
	}
	bi = av
	cY = l3 - bh
S:
	i = bi + bh*36
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	eG = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(i+24))) = eG
	ej = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(i+32))) = ej
	*(*int32)(unsafe.Add(a, uint32(i+36))) = aw
	eH = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(i+60))) = eH
	ek = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(i+68))) = ek
	*(*int32)(unsafe.Add(a, uint32(i+72))) = aw
	eI = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(i+96))) = eI
	el = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(i+104))) = el
	*(*int32)(unsafe.Add(a, uint32(i+108))) = aw
	eJ = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(i+132))) = eJ
	em = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(i+140))) = em
	cZ = cY + -4
	if cZ != 0 {
		bi = bi + 144
		cY = cZ
		goto S
	}
n:
	if l4 == 0 {
		goto T
	}
	en = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = en + 1
T:
	if 0 < U {
		U = U + -1
		av = av + l3*-36
		goto N
	}
	az = as
f:
	et = *(*int32)(unsafe.Add(a, uint32(l0)))
	fn80(m, et, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bt+72))) = o
	eu = *(*int32)(unsafe.Add(a, uint32(l0)))
	fn80(m, eu, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs+8))) = y
	if l4 == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(l5))) = az
U:
	m.g0 = n + 16
	return
w:
	j = l0 + 88
	aD = -1
	B = l3 + aD
	bv = g & (g >> 31)
	s = aD
	t = bo
	Z = aD
	u = aB
	aE = l2
	I = l2
V:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	aF = dd & 2
	if aF == 0 {
		C = u
		goto g
	}
	if Y == 0 {
		C = u
		goto g
	}
	aG = Y + u<<2
	aa = u
W:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if de&8 != 0 {
		goto X
	}
	ab = aa
Y:
	if ab <= u {
		C = ab
		goto g
	}
	if I == aE {
		goto Z
	}
	bx = I
aa:
	af = 1
	v = ab
	E = bx
	ag = 0
h:
	aJ = t - af
	ah = aJ + 1
	if -2 < aJ {
		L = s
		N = t
		p = ah
		aL = E
		goto o
	}
	aK = l2 - E
	if aK < 0 {
		L = s
		N = t
		p = ah
		aL = E
		goto o
	}
	if l4^1|b2i32(s == -1) != 0 {
		goto ab
	}
	if l2 <= s-ah {
		b0 = s
		b1 = t
		goto p
	}
ab:
	bC = aJ ^ -1
	if uint32(aK) < uint32(bC) {
		goto ac
	}
	w = bC
ad:
	bD = l2 - w
	bE = J * bD
	if bE == 0 {
		goto ae
	}
	memoryCopy(m, o+w*l3*36, o, bE)
ae:
	bF = bD << 2
	if bF == 0 {
		goto af
	}
	memoryCopy(m, y+w<<2, y, bF)
af:
	bG = -1
	if bG < s {
		goto ag
	}
	bH = bG
ah:
	L = bH
	N = w + t
	p = ah + w
	aL = w + E
o:
	if p < 0 {
		b0 = L
		b1 = N
		goto p
	}
	if N < p {
		a2 = L
		a3 = Z
		goto ai
	}
	aM = L
	F = p
	aN = Z
	aO = 0
	ai = ag
	aP = v
	O = o + J*p
aj:
	if ai < l3 {
		goto ak
	}
	aj = l3
al:
	if aj != 0 {
		goto am
	}
	aT = aM
	aU = aN
	R = aO
	ao = aP
	q = 0
q:
	bO = z - R + q
	if bO < B {
		goto an
	}
	bP = B
ao:
	bQ = b2i32(A != ao) | b2i32(z < R)
	if l3 <= q {
		goto r
	}
	aV = (l3 - q) & 3
	if aV == 0 {
		aY = q
		goto ap
	}
	aW = q * 36
	bR = aV
aq:
	aX = O + aW
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	ez = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(aX+24))) = ez
	dk = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(aX+32))) = dk
	bS = bR + -1
	if bS != 0 {
		aW = aW + 36
		bR = bS
		goto aq
	}
	aY = q + aV
ap:
	if 4294967292 < uint32(q-l3) {
		goto r
	}
	aZ = O
	bT = l3 - aY
ar:
	h = aZ + aY*36
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	eA = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(h+24))) = eA
	dl = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(h+32))) = dl
	*(*int32)(unsafe.Add(a, uint32(h+36))) = ap
	eB = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(h+60))) = eB
	dm = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(h+68))) = dm
	*(*int32)(unsafe.Add(a, uint32(h+72))) = ap
	eC = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(h+96))) = eC
	dn = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(h+104))) = dn
	*(*int32)(unsafe.Add(a, uint32(h+108))) = ap
	eD = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(h+132))) = eD
	do = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(h+140))) = do
	bU = bT + -4
	if bU != 0 {
		aZ = aZ + 144
		bT = bU
		goto ar
	}
r:
	if bQ != 0 {
		goto as
	}
	a0 = bP
at:
	if bQ != 0 {
		goto au
	}
	a1 = F
av:
	bV = y + F<<2
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if p < F {
		goto aw
	}
	bW = 0
ax:
	dq = dp&247 | bW
	*(*uint8)(unsafe.Add(a, uint32(bV))) = uint8(dq)
	if F != N {
		aM = a1
		F = F + 1
		aN = a0
		aO = R
		ai = ai - aj
		aP = ao
		O = O + J
		goto aj
	}
	a2 = a1
	a3 = a0
ai:
	bX = -1
	bY = p + bX
	bZ = v + bX
	if 0 < v {
		s = a2
		t = bY
		Z = a3
		u = bZ
		aE = p
		I = aL
		goto V
	}
	a4 = a2
	r = bY
	S = B
	a5 = a3
	x = bZ
	goto j
p:
	if z < B {
		goto ay
	}
	b2 = B
az:
	b3 = b2i32(A < u) & b2i32(v <= A)
	if b3 != 0 {
		goto aA
	}
	b4 = Z
aB:
	if b3 != 0 {
		goto aC
	}
	b5 = b0
aD:
	a4 = b5
	r = b1
	S = B
	a5 = b4
	x = v
	goto j
g:
	by = 36
	K = C
	bz = 0
	aH = aC + -36 + g*(C*by+by)
aE:
	if aF == 0 {
		goto s
	}
	if aB <= K {
		goto s
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(Y+K<<2+4))))
	if df&8 != 0 {
		ad = g
		goto i
	}
s:
	if g < 1 {
		ad = bv
		goto i
	}
	aI = aH
	ac = g
aF:
	dg = *(*int32)(unsafe.Add(a, uint32(aI)))
	if dg != 0 {
		goto aG
	}
	if b2i32(ac < 2) == 0 {
		aI = aI + -36
		ac = ac + -1
		goto aF
	}
	ad = bv
i:
	D = ad + bz
	if K != u {
		K = K + 1
		bz = D
		aH = aH + g*36
		goto aE
	}
	if D != 0 {
		goto aH
	}
	bA = t
aI:
	if I == aE {
		goto aJ
	}
	ae = I
aK:
	bB = 1
	if aF == 0 {
		af = bB
		v = C
		E = ae
		ag = D
		goto h
	}
	if D == 0 {
		af = bB
		v = C
		E = ae
		ag = D
		goto h
	}
	dh = i32_div_s(B+D, l3)
	af = dh
	v = C
	E = ae
	ag = D
	goto h
aL:
	ab = bw
	goto Y
X:
	bw = -1
	if 0 < aa {
		aG = aG + -4
		aa = aa + bw
		goto W
	}
	goto aL
Z:
	bx = t
	goto aa
aG:
	ad = ac
	goto i
aH:
	bA = I
	goto aI
aJ:
	ae = bA
	goto aK
ac:
	w = aK
	goto ad
ag:
	bH = w + s
	goto ah
am:
	bI = aM
	G = O
	bJ = aN
	ak = aO
	P = aP
	al = 0
aM:
	bK = 36
	Q = aC + P*g*bK + ak*bK
	di = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = di
	ev = *(*int64)(unsafe.Add(a, uint32(Q)+24))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(G))) = ey
	bL = b2i32(A == P) & b2i32(z == ak)
	if bL != 0 {
		goto aN
	}
	am = bJ
aO:
	if bL != 0 {
		goto aP
	}
	an = bI
aQ:
	bM = ak + 1
	if bM != g {
		aQ = bM
		aR = P
		goto t
	}
	bN = P + 1
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if dj&2 != 0 {
		aQ = 0
		aR = bN
		goto t
	}
	aT = an
	aU = am
	R = g
	ao = bN
	q = al + 1
	goto q
ak:
	aj = ai
	goto al
aR:
	aT = an
	aU = am
	R = aQ
	ao = aR
	q = aS
	goto q
aN:
	am = al
	goto aO
aP:
	an = F
	goto aQ
t:
	aS = al + 1
	if aj != aS {
		bI = an
		G = G + 36
		bJ = am
		ak = aQ
		P = aR
		al = aS
		goto aM
	}
	goto aR
an:
	bP = bO
	goto ao
as:
	a0 = aU
	goto at
au:
	a1 = aT
	goto av
aw:
	bW = 8
	goto ax
ay:
	b2 = z
	goto az
aA:
	b4 = b2
	goto aB
aC:
	b5 = 0
	goto aD
x:
	a6 = z
	goto y
z:
	aq = a5
	goto A
B:
	ar = a4
	goto C
E:
	b8 = a6
	goto F
G:
	b9 = 0
	goto H
d:
	bj = W + 1
	X = l2 + (W ^ -1)
	c0 = J * X
	if c0 == 0 {
		goto aS
	}
	memoryCopy(m, o, o+bj*l3*36, c0)
aS:
	c1 = X << 2
	if c1 == 0 {
		goto aT
	}
	memoryCopy(m, y, y+bj<<2, c1)
aT:
	c2 = as - bj
	if l2 <= X {
		az = c2
		goto f
	}
	c3 = l3 & 3
	l = l0 + 88
	c4 = l3 * 36
	bk = X
	ax = o + c4*X
aU:
	if l3 < 1 {
		goto u
	}
	if uint32(l3) < 4 {
		c6 = 0
		goto aV
	}
	f = ax
	c5 = 0
aW:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	eK = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(f+24))) = eK
	eo = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(f+32))) = eo
	*(*int32)(unsafe.Add(a, uint32(f+36))) = ay
	eL = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(f+60))) = eL
	ep = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(f+68))) = ep
	*(*int32)(unsafe.Add(a, uint32(f+72))) = ay
	eM = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(f+96))) = eM
	eq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(f+104))) = eq
	*(*int32)(unsafe.Add(a, uint32(f+108))) = ay
	eN = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(f+132))) = eN
	er = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(f+140))) = er
	bl = c5 + -4
	if 0-l3&2147483644 != bl {
		f = f + 144
		c5 = bl
		goto aW
	}
	if c3 == 0 {
		goto u
	}
	c6 = 0 - bl
aV:
	bm = c6 * 36
	c7 = c3
aX:
	bn = ax + bm
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	eO = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(bn+24))) = eO
	es = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(bn+32))) = es
	c8 = c7 + -1
	if c8 != 0 {
		bm = bm + 36
		c7 = c8
		goto aX
	}
u:
	*(*int32)(unsafe.Add(a, uint32(y+bk<<2))) = 0
	c9 = bk + 1
	if c9 != l2 {
		bk = c9
		ax = ax + c4
		goto aU
	}
	az = c2
	goto f
m:
	if r < 0 {
		az = as
		goto f
	}
	W = r
	goto d
L:
	bc = g
	goto M
O:
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cE = d0
	V = 0
aY:
	d = o + U*l3*36 + V*36
	cF = V * 40
	e = cE + cF
	cG = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cG
	if cG == 0 {
		goto c
	}
	cH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cH
	if cH == 0 {
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cI
	if cI == 0 {
		goto c
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cJ
	if cJ == 0 {
		goto c
	}
	cK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cK
	if cK == 0 {
		goto c
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d1
c:
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	d3 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cL = d2&-2 | d3&1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cL
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cM = cL&-7 | d4&6
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cM
	d5 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cN = cM&-9 | d5&8
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cN
	d6 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cO = cN&-17 | d6&16
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cO
	d7 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	cP = (d7^d8<<5)&32 | cO&-33
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cP
	d9 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cQ = cP&-65 | d9&64
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cQ
	ea = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cR = cQ&-129 | ea&128
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cR
	eb = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cS = cR&-3841 | eb&3840
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cS
	ec = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cT = 3
	cU = cS&-4097 | int32(uint32(ec)>>(uint(cT)%32))&4096
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cU
	ed = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cU&-24577 | int32(uint32(ed)>>(uint(cT)%32))&24576
	ee = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ef
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if eg != 2 {
		goto v
	}
	if S <= V {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = -1
v:
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	eh = int32(*(*int8)(unsafe.Add(a, uint32(cV+cF)+24)))
	bd = V + eh
	if bd < bc {
		cE = cV
		V = bd
		goto aY
	}
	H = bd
	goto P
}
func fn50(m *Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, b, I, l, c, d, n, o, J, p, e, K, q, r, L, s int32
	var N, t, f, O, u, g, v, P, w, Q, h, x, y, R, S, z int32
	var i, A, T, U, B, j, C, k, V, D, E, F, W, G int32
	var X, Y, Z int64
	H = m.g0
	b = H - 32
	m.g0 = b
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if (I^l)&7 == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l3)+64))
		if c < 1 {
			u = l
			g = c
		} else {
			d = 32
			n = c
			o = 0
			for {
				J = *(*int32)(unsafe.Add(a, uint32(l3)+80))
				p = 36
				e = J + n*l0*p + d
				K = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
				q = 1
				r = 16
				L = *(*int32)(unsafe.Add(a, uint32(e)))
				s = K&q<<(uint(r)%32) | L&-65537
				*(*int32)(unsafe.Add(a, uint32(e))) = s
				N = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
				*(*int32)(unsafe.Add(a, uint32(e))) = N<<(uint(r)%32)&393216 | s&-393217
				t = o + q
				f = *(*int32)(unsafe.Add(a, uint32(l3)+64))
				if t < f {
					d = d + p
					n = f
					o = t
					continue
				}
				break
				break
			}
			O = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
			u = O
			g = f
		}
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
		v = 1
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + v
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		P = i32_div_s(g, int32(2))
		if u&v != 0 {
			w = P
		} else {
			w = g
		}
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
		X = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(b))) = X
		Y = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
		fn38(m, l3, b)
		a = m.M
		Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
		if Q&1 == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l3)+64))
			x = i32_div_s(h, int32(2))
			y = *(*int32)(unsafe.Add(a, uint32(l3)+4))
			R = *(*int32)(unsafe.Add(a, uint32(y)+20))
			if R <= l0 {
			} else {
				S = *(*int32)(unsafe.Add(a, uint32(y)+68))
				z = S + l0<<2
				if h < 1 {
				} else {
					i = x * 36
					A = x
					for {
						T = *(*int32)(unsafe.Add(a, uint32(l3)+80))
						U = *(*int32)(unsafe.Add(a, uint32(l3)+64))
						B = 36
						j = T + U*l0*B + i
						C = 0
						*(*int32)(unsafe.Add(a, uint32(j))) = C
						Z = *(*int64)(unsafe.Add(a, uint32(l3)+88))
						k = j + 32
						*(*int32)(unsafe.Add(a, uint32(k))) = C
						*(*int64)(unsafe.Add(a, uint32(j+24))) = Z
						V = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
						D = 1
						E = 16
						F = V & D << (uint(E) % 32)
						*(*int32)(unsafe.Add(a, uint32(k))) = F
						W = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
						*(*int32)(unsafe.Add(a, uint32(k))) = W<<(uint(E)%32)&393216 | F
						G = A + D
						if h != G {
							i = i + B
							A = G
							continue
						}
						break
						break
					}
				}
			}
		}
	}
	m.g0 = b + 32
	return 1
}
func fn51(m *Module, l0 int32) int32 {
	a := m.M
	var b, c, e, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if c == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = m.t0[c].(func(*Module, int32) int32)(m, e)
	a = m.M
	if f != 0 {
		d = 1
		goto b
	}
a:
	d = 0
b:
	return d
}
func fn52(m *Module, l0 int32) int32 {
	a := m.M
	var i, b, e, p, f, c, d, q, r, j, s, t, k, u, v, w int32
	var x, y, z, A, B, l, C, D, E, F, G, g, n, o int32
	var h, H int64
	i = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if i != 0 {
		o = i
	} else {
		b = fn79(m, l0, 372)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b))) = l0
		e = 0
		*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
		h = 0
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+364)) = e
		*(*int64)(unsafe.Add(a, uint32(b)+356)) = h
		*(*int64)(unsafe.Add(a, uint32(b)+4)) = h
		H = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+20)) = H
		*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4042321922
		p = 4
		*(*uint8)(unsafe.Add(a, uint32(b)+244)) = uint8(p)
		f = -64
		c = 66976
		for {
			d = b + f
			q = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
			*(*uint8)(unsafe.Add(a, uint32(d+319))) = uint8(q)
			r = int32(*(*uint16)(unsafe.Add(a, uint32(c+3))))
			*(*uint16)(unsafe.Add(a, uint32(d+317))) = uint16(r)
			j = 0
			*(*uint8)(unsafe.Add(a, uint32(d+316))) = uint8(j)
			s = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
			*(*uint8)(unsafe.Add(a, uint32(d+315))) = uint8(s)
			t = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
			*(*uint16)(unsafe.Add(a, uint32(d+313))) = uint16(t)
			*(*uint8)(unsafe.Add(a, uint32(d+312))) = uint8(j)
			k = f + 8
			if k != 0 {
				f = k
				c = c + 6
				continue
			}
			break
			break
		}
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = 16
		*(*int32)(unsafe.Add(a, uint32(b)+312)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(b)))
		v = fn79(m, u, 64)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
		w = *(*int32)(unsafe.Add(a, uint32(b)))
		x = *(*int32)(unsafe.Add(a, uint32(b)+24))
		y = i32_div_s(x+7, int32(8))
		z = fn79(m, w, y)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
		A = *(*int32)(unsafe.Add(a, uint32(b)))
		B = *(*int32)(unsafe.Add(a, uint32(b)+20))
		l = 2
		C = fn79(m, A, B<<(uint(l)%32))
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
		D = *(*int32)(unsafe.Add(a, uint32(b)))
		E = *(*int32)(unsafe.Add(a, uint32(b)+20))
		F = fn79(m, D, E<<(uint(l)%32))
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
		G = *(*int32)(unsafe.Add(a, uint32(b)+60))
		*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
		g = *(*int32)(unsafe.Add(a, _consts[3]))
		*(*int32)(unsafe.Add(a, uint32(b)+196)) = g
		n = *(*int32)(unsafe.Add(a, uint32(g)))
		if n == 0 {
		} else {
			m.t0[n].(func(*Module, int32, int32))(m, g, b+200)
			a = m.M
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+176)) = b
		*(*int32)(unsafe.Add(a, uint32(l0)+140)) = b
		*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 67152
		o = b
	}
	return o
}
func fn53(m *Module, l0 int32, l1 int32) {
	a := m.M
	var q, Y, b, Z, aa, r, ab, ac, ad, d, s, ae, t, af, ag, ah int32
	var u, ai, aj, v, ak, al, w, e, g, h, x, y, am, z, A, an int32
	var ao, ap, i, aq, B, ar, C, D, as, at, au, av, aw, ax, c, E int32
	var F, G, H, I, ay, az, J, K, L, aA, aB, aC, j, aD, aE, N int32
	var O, P, aF, aG, aH, k, aI, aJ, Q, R, S, aK, aL, aM, l, aN int32
	var aO, f, n, aP, T, o, p, aQ, aR, U, aS, aT, V, W, aU, aV int32
	var X, aW, aX int64
	_, _, _ = ao, at, aV
	q = 0
	Y = m.g0
	b = Y - 32
	m.g0 = b
	X = -4294967296
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = X
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = X
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = q
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+112)))
	aa = Z&35296 | 4
	*(*uint16)(unsafe.Add(a, uint32(l0)+112)) = uint16(aa)
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	ac = ab & 253
	*(*uint8)(unsafe.Add(a, uint32(r)+16)) = uint8(ac)
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ad < 1 {
		goto i
	}
	d = q
j:
	s = d & 7
	if s != 0 {
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	t = ae + int32(uint32(d)>>3)
	af = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ag = af | 1
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(ag)
l:
	v = d + 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if v < ak {
		d = v
		goto j
	}
i:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if al < 1 {
		goto m
	}
	w = 0
	e = w
	g = w
n:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	x = h + e
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	am = y & 248
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(am)
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if z == 0 {
		i = h
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+40))
	if A == 0 {
		i = h
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ao = m.t0[A].(func(*Module, int32, int32, int32, int32) int32)(m, g, b+16, x, an)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	i = ap
c:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(i+e))) = aq
	B = g + 1
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if B < ar {
		e = e + 4
		g = B
		goto n
	}
m:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if C == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if D == 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	at = m.t0[D].(func(*Module, int32) int32)(m, as)
	a = m.M
d:
	fn20(m, l0)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+16)))
	if av&1 == 0 {
		goto o
	}
	aw = *(*int32)(unsafe.Add(a, _consts[3]))
	c = aw
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = c
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if E != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = c
a:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = I
	*(*int64)(unsafe.Add(a, uint32(l0)+216)) = 4294967296
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+316)))
	az = ay & 254
	*(*uint8)(unsafe.Add(a, uint32(l0)+316)) = uint8(az)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1
	J = 32
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if K == I {
		j = J
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)+28))
	if L == 0 {
		j = J
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aB = m.t0[L].(func(*Module, int32, int32, int32) int32)(m, 1, b+16, aA)
	a = m.M
	if aB == 0 {
		goto r
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	j = aC << 5 & 32
e:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+112)))
	aE = j | aD&65503
	*(*uint16)(unsafe.Add(a, uint32(l0)+112)) = uint16(aE)
r:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1
	N = 64
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if O == 0 {
		k = N
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)+28))
	if P == 0 {
		k = N
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aG = m.t0[P].(func(*Module, int32, int32, int32) int32)(m, 2, b+16, aF)
	a = m.M
	if aG == 0 {
		goto s
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	k = aH << 6 & 64
f:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+112)))
	aJ = k | aI&65471
	*(*uint16)(unsafe.Add(a, uint32(l0)+112)) = uint16(aJ)
s:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1
	Q = 128
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if R == 0 {
		l = Q
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)+28))
	if S == 0 {
		l = Q
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aL = m.t0[S].(func(*Module, int32, int32, int32) int32)(m, 7, b+16, aK)
	a = m.M
	if aL == 0 {
		goto t
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	l = aM << 7 & 384
g:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+112)))
	aO = l | aN&65151
	*(*uint16)(unsafe.Add(a, uint32(l0)+112)) = uint16(aO)
t:
	if l1 == 0 {
		goto b
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if n < 1 {
		goto h
	}
	T = f
	o = 4
u:
	p = T + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aQ <= p {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	U = aR + o
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	aT = aS & 247
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aT)
	if n != p {
		T = p
		o = o + 4
		goto u
	}
h:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if V == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if W == 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aW = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = aX
	aV = m.t0[W].(func(*Module, int32, int32, int32) int32)(m, b, 0, aU)
	a = m.M
b:
	m.g0 = b + 32
	return
k:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	u = ah + int32(uint32(d)>>3)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	aj = ai & i32_rotl(int32(-2), s)
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(aj)
	goto l
o:
	ax = *(*int32)(unsafe.Add(a, _consts[4]))
	c = ax
	goto p
q:
	m.t0[E].(func(*Module, int32, int32))(m, c, l0+120)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = c
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if F == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+156)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+176)) = c
		goto a
	}
	m.t0[F].(func(*Module, int32, int32))(m, c, l0+140)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = c
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+176)) = c
		goto a
	}
	m.t0[G].(func(*Module, int32, int32))(m, c, l0+160)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = c
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if H == 0 {
		goto a
	}
	m.t0[H].(func(*Module, int32, int32))(m, c, l0+180)
	a = m.M
	goto a
}
func fn54(m *Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, b, e, f, g, c, d, h, i, l, n, o, j, p int32
	k = m.g0
	b = k - 16
	m.g0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	f = e + l1<<2
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = g&-8 | l3
	switch l4 {
	case 0:
		d = c
		goto a
	case 1:
		goto d
	default:
	}
	d = c | 4
a:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(d)
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if i == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.t0[i].(func(*Module, int32, int32, int32, int32) int32)(m, l1, b+12, f, l)
	a = m.M
	if n|l2 == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	j = o
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(j+l1<<2))) = p
c:
	m.g0 = b + 16
	return
d:
	d = c | 2
	goto a
b:
	if l2 == 0 {
		goto c
	}
	j = e
	goto e
}
func fn55(m *Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, c, f, g, d, e, o, p, h, q, r, i, j int32
	var s, t int32
	var u, v int64
	_ = t
	k = m.g0
	b = k - 16
	m.g0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l != n {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f <= c {
		goto a
	}
	g = c
	d = c<<2 + 4
c:
	e = g + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o <= e {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	h = p + d
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	r = q & 247
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(r)
	if f != e {
		g = e
		d = d + 4
		goto c
	}
a:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if j == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	t = m.t0[j].(func(*Module, int32, int32, int32) int32)(m, b, l2, s)
	a = m.M
b:
	m.g0 = b + 16
	return
}
func fn56(m *Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c int32
	_ = c
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if b != 0 {
		c = m.t0[b].(func(*Module, int32) int32)(m, l2)
		a = m.M
		return
	}
b:
	return
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto b
}
func fn57(m *Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, b, j, k, z, A, d, B, C, D, E, F, G, H, I, J int32
	var K, L, N, l, n, O, P, o, Q, e, R, f, p, g, h, S int32
	var T, q, U, V, r, s, W, X, t, Y, i, u, v, Z, w, x int32
	var aa, ab, ac, c int32
	var ad, ae int64
	_ = X
	y = m.g0
	b = y - 32
	m.g0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if k == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = m.t0[k].(func(*Module, int32, int32, int32) int32)(m, l1, l2, z)
	a = m.M
	if A == 0 {
		goto e
	}
b:
	d = 1
	switch l1 + -1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3, 4:
		c = d
		goto a
	case 5:
		goto i
	case 6:
		goto j
	case 7:
		goto k
	case 8:
		goto l
	default:
	}
e:
	c = 0
a:
	m.g0 = b + 32
	return c
l:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+112)))
	ac = aa<<14&16384 | ab&49151
	*(*uint16)(unsafe.Add(a, uint32(l0)+112)) = uint16(ac)
	c = d
	goto a
k:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = t
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = b2i32(Y != t)
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = i
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if u != 2 {
		w = i
		x = u
		goto m
	}
	v = i | 2
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = v
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	w = v
	x = Z
m:
	if x != 3 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = w | 4
	c = d
	goto a
h:
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = l << 9 & 512
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+112)))
	P = n | O&65023
	*(*uint16)(unsafe.Add(a, uint32(l0)+112)) = uint16(P)
	o = 1
	Q = *(*int32)(unsafe.Add(a, uint32(l0+l&o<<2)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = Q
	if n == 0 {
		c = o
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if e < 1 {
		goto c
	}
	p = f
	g = 4
n:
	h = p + 1
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if S <= h {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	q = T + g
	U = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	V = U & 247
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(V)
	if e != h {
		p = h
		g = g + 4
		goto n
	}
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if r == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if s == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ad = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	X = m.t0[s].(func(*Module, int32, int32, int32) int32)(m, b, 0, W)
	a = m.M
d:
	c = 1
	goto a
i:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+112)))
	N = K<<11&2048 | L&63487
	*(*uint16)(unsafe.Add(a, uint32(l0)+112)) = uint16(N)
	c = d
	goto a
j:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+112)))
	J = H<<7&384 | I&65151
	*(*uint16)(unsafe.Add(a, uint32(l0)+112)) = uint16(J)
	c = d
	goto a
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+112)))
	G = E<<6&64 | F&65471
	*(*uint16)(unsafe.Add(a, uint32(l0)+112)) = uint16(G)
	c = d
	goto a
f:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+112)))
	D = B<<5&32 | C&65503
	*(*uint16)(unsafe.Add(a, uint32(l0)+112)) = uint16(D)
	c = d
	goto a
}
func fn58(m *Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	return a + l1<<2
}
func fn59(m *Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, b7, b, F, i, b8, aS, G, b9, ca, cb, cc, j, t, aT, cd int32
	var ce, cf, H, I, J, K, L, aU, cg, ch, N, O, aV, ci, cj, ck int32
	var cl, cm, cn, u, co, v, cp, P, w, x, aW, Q, R, S, T, aX int32
	var cq, cr, U, V, aY, W, cs, ct, X, cu, aZ, cv, cw, cx, a0, cy int32
	var a1, y, cz, z, k, Y, cA, cB, Z, cC, a2, cD, cE, cF, aa, a3 int32
	var A, cG, cH, cI, a4, cJ, cK, a5, a6, cL, cM, e, ab, cN, cO, a7 int32
	var f, a8, l, n, a9, cP, ac, ad, ae, af, ba, cQ, cR, ag, ah, bb int32
	var bc, B, bd, c, ai, aj, ak, be, cS, cT, al, am, bf, an, ao, ap int32
	var bg, cU, cV, aq, ar, bh, bi, g, d, bj, bk, bl, bm, o, p, cW int32
	var as, at, au, av, aw, ax, bn, cX, cY, ay, az, bo, aA, cZ, q, h int32
	var c0, c1, aB, bp, bq, br, bs, c2, bt, aC, c3, bu, bv, bw, c4, c5 int32
	var c6, bx, c7, by, c8, bz, bA, aD, c9, bB, da, db, dc, aE, dd, aF int32
	var de, aG, bC, bD, bE, df, bF, dg, bG, dh, aH, bH, di, dj, bI, bJ int32
	var dk, dl, dm, dn, do, bK, bL, bM, aI, r, s, bN, dp, dq, aJ, dr int32
	var bO, ds, dt, du, bP, dv, aK, bQ, bR, bS, bT, bU, aL, C, dw, dx int32
	var aM, dy, bV, dz, dA, dB, bW, D, bX, aN, aO, bY, bZ, b0, dC, dD int32
	var b1, dE, aP, dF, b2, dG, b3, b4, dH, dI, dJ, dK int32
	var aQ, b5, dL, dM, dN, dO, dP, b6, dQ, aR, dR, dS int64
	_, _, _ = cM, dl, dJ
	E = 0
	b7 = m.g0
	b = b7 - 144
	m.g0 = b
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aQ
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = *(*int32)(unsafe.Add(a, uint32(F)+168))
	b8 = *(*int32)(unsafe.Add(a, uint32(F)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+224))
	if aS == E {
		goto n
	}
	j = l2 + aS*20 + 116
	t = 1
e:
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	cd = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	m.t0[cd].(func(*Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, aT, j+4, i, b+108, t, l0, b+104, l1)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ce == 0 {
		goto d
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l2)+224))
	if cf == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+224)) = 0
o:
	H = 0
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(I+-918000) < 4294050064 {
		goto p
	}
	J = 141
	K = 0
q:
	L = i32_div_s(J+K, int32(2))
	aU = L << 3
	cg = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[5])))
	if uint32(I) <= uint32(cg) {
		goto r
	}
	N = J
	O = L + 1
s:
	if O <= N {
		J = N
		K = O
		goto q
	}
p:
	aV = 0
t:
	if aV == 0 {
		e = H
		goto c
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	cj = *(*int32)(unsafe.Add(a, uint32(l2)+104))
	if ci != cj {
		e = H
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	cl = *(*int32)(unsafe.Add(a, uint32(l2)+100))
	cm = *(*int32)(unsafe.Add(a, uint32(l2)+108))
	if ck != cl+cm {
		e = H
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l2)+92))
	u = 0
u:
	co = *(*int32)(unsafe.Add(a, uint32(cn+u)))
	if co != 0 {
		u = u + 4
		goto u
	}
	v = (u + 0) >> 2
	cp = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 1 <= cp {
		goto v
	}
	z = v
	k = 0
f:
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	if uint32(Y) <= uint32(z) {
		goto w
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l2)+92))
	aa = cA
x:
	a3 = 2
	A = 0
	*(*int32)(unsafe.Add(a, uint32(aa+z<<(uint(a3)%32)))) = A
	cG = *(*int32)(unsafe.Add(a, uint32(l2)+100))
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	cH = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(cH+i32_wrap_i64(b5)<<(uint(a3)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(b)+73)) = uint16(A)
	*(*uint8)(unsafe.Add(a, uint32(b)+75)) = uint8(A)
	a4 = 1
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+316)))
	cK = cI<<(uint(a4)%32)&14 | cJ&a4
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(cK)
	a5 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if a5 == A {
		e = k
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if a6 == 0 {
		e = k
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dL = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dL
	cM = m.t0[a6].(func(*Module, int32, int32, int32) int32)(m, b+64, b+56, cL)
	a = m.M
	e = k
c:
	ab = l2 + 28
	cN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if e < cN {
		goto y
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	b2 = cO
z:
	if b2 != i32_wrap_i64(int64(uint64(aQ)>>32)) {
		goto A
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ab)))
	if dG == i32_wrap_i64(aQ) {
		goto d
	}
A:
	b3 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if b3 == 0 {
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	if b4 == 0 {
		goto d
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+112)))
	dR = *(*int64)(unsafe.Add(a, uint32(ab)))
	dS = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dR
	dJ = m.t0[b4].(func(*Module, int32, int32, int32, int32) int32)(m, b+8, b, int32(uint32(dI)>>5)&1, dH)
	a = m.M
d:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	m.g0 = b + 144
	return dK
n:
	G = int32(uint32(b8) >> 2)
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	if !(b9 < 0) {
		ca = *(*int32)(unsafe.Add(a, uint32(l2)+216))
		j = l2 + ca*20 + 116
		t = G
		goto e
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	if cb&1 != 0 {
		j = l2 + 196
		t = G
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l2)+220))
	j = l2 + cc*20 + 116
	t = G
	goto e
r:
	ch = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[6])))
	if !(uint32(I) < uint32(ch)) {
		aV = 1
		goto t
	}
	N = L + -1
	O = K
	goto s
v:
	P = v << 2
	w = i
	x = 0
B:
	aW = v + x
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(Q+-918000) < 4294050064 {
		goto C
	}
	R = 141
	S = 0
D:
	T = i32_div_s(R+S, int32(2))
	aX = T << 3
	cq = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[5])))
	if uint32(Q) <= uint32(cq) {
		goto E
	}
	U = R
	V = T + 1
F:
	if V <= U {
		R = U
		S = V
		goto D
	}
C:
	aY = 0
G:
	if aY == 0 {
		goto H
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	if uint32(W) <= uint32(aW) {
		goto I
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l2)+92))
	a0 = cs
J:
	cy = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(a0+P))) = cy
	a1 = 4
	y = x + 1
	cz = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y < cz {
		P = P + a1
		w = w + a1
		x = y
		goto B
	}
	z = v + y
	k = y
	goto f
H:
	z = aW
	k = x
	goto f
E:
	cr = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[6])))
	if !(uint32(Q) < uint32(cr)) {
		aY = 1
		goto G
	}
	U = T + -1
	V = S
	goto F
I:
	ct = *(*int32)(unsafe.Add(a, uint32(l2)))
	X = fn79(m, ct, W<<3)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	aZ = cu << 2
	if aZ == 0 {
		goto K
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l2)+92))
	memoryCopy(m, X, cv, aZ)
K:
	cw = *(*int32)(unsafe.Add(a, uint32(l2)))
	cx = *(*int32)(unsafe.Add(a, uint32(l2)+92))
	fn80(m, cw, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2)+96)) = W << 1
	*(*int32)(unsafe.Add(a, uint32(l2)+92)) = X
	a0 = X
	goto J
w:
	cB = *(*int32)(unsafe.Add(a, uint32(l2)))
	Z = fn79(m, cB, Y<<3)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	a2 = cC << 2
	if a2 == 0 {
		goto L
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l2)+92))
	memoryCopy(m, Z, cD, a2)
L:
	cE = *(*int32)(unsafe.Add(a, uint32(l2)))
	cF = *(*int32)(unsafe.Add(a, uint32(l2)+92))
	fn80(m, cE, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2)+96)) = Y << 1
	*(*int32)(unsafe.Add(a, uint32(l2)+92)) = Z
	aa = Z
	goto x
y:
	a7 = b + 129
	f = e
M:
	a8 = i + f<<2
	l = f
	n = 4
N:
	a9 = l + 1
	cP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cP <= a9 {
		goto g
	}
	if f+5 <= l {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(a8+n)))
	if uint32(ac+-918000) < 4294050064 {
		goto O
	}
	ad = 141
	ae = 0
P:
	af = i32_div_s(ad+ae, int32(2))
	ba = af << 3
	cQ = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[5])))
	if uint32(ac) <= uint32(cQ) {
		goto Q
	}
	ag = ad
	ah = af + 1
R:
	if ah <= ag {
		ad = ag
		ae = ah
		goto P
	}
O:
	bb = 0
S:
	if bb != 0 {
		l = a9
		n = n + 4
		goto N
	}
g:
	if l < f {
		o = 0
		p = f
		goto T
	}
	bc = 0
	B = bc
	bd = bc
U:
	c = *(*int32)(unsafe.Add(a, uint32(a8+B)))
	*(*int32)(unsafe.Add(a, uint32(b+64+B))) = c
	if uint32(c) < 4352 {
		goto V
	}
	if 129685 < uint32(c) {
		goto h
	}
	ai = 110
	aj = 0
W:
	ak = i32_div_s(ai+aj, int32(2))
	be = ak << 3
	cS = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[7])))
	if uint32(c) <= uint32(cS) {
		goto X
	}
	al = ai
	am = ak + 1
Y:
	if am <= al {
		ai = al
		aj = am
		goto W
	}
V:
	if c != 0 {
		goto h
	}
	d = 0
a:
	bj = 0
	if bj < d {
		goto Z
	}
	bk = bj
aa:
	bl = bk + bd
	bm = B + 4
	if n != bm {
		B = bm
		bd = bl
		goto U
	}
	o = bl
	p = l + 1
T:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cW <= p {
		q = p
		goto i
	}
	as = i + p<<2
	at = p
ab:
	au = *(*int32)(unsafe.Add(a, uint32(as)))
	if uint32(au+-918000) < 4294050064 {
		goto ac
	}
	av = 141
	aw = 0
ad:
	ax = i32_div_s(av+aw, int32(2))
	bn = ax << 3
	cX = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[5])))
	if uint32(au) <= uint32(cX) {
		goto ae
	}
	ay = av
	az = ax + 1
af:
	if az <= ay {
		av = ay
		aw = az
		goto ad
	}
ac:
	bo = 0
ag:
	if bo == 0 {
		q = at
		goto i
	}
	aA = at + 1
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aA < cZ {
		as = as + 4
		at = aA
		goto ab
	}
	q = aA
i:
	*(*int32)(unsafe.Add(a, uint32(b+64+n))) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	c0 = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if c0 != 0 {
		goto ah
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bp = 2
	if bp < aB {
		goto ai
	}
	bq = bp
aj:
	br = 1
	bs = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(bs+h<<2))))
	if c2&br != 0 {
		goto ak
	}
	bt = aB
al:
	if c1+o <= bt {
		aE = bs
		goto am
	}
ah:
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if aC < 0 {
		goto an
	}
	if h == aC+-1 {
		bw = aC
		goto j
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	bz = c3 + -1
ao:
	if bz <= h {
		aD = h
		goto k
	}
	bA = h + 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bA
	aD = bA
k:
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	bB = c9 + aD<<2
	da = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	db = da | 8
	*(*uint8)(unsafe.Add(a, uint32(bB))) = uint8(db)
	dc = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	aE = dc
am:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+112)))
	if dd&8 == 0 {
		bG = aE
		goto ap
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aF + 1
	de = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = de
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bC = 2
	if bC < aG {
		goto aq
	}
	bD = bC
ar:
	bE = 1
	df = int32(*(*uint8)(unsafe.Add(a, uint32(aE+aF<<2))))
	if df&bE != 0 {
		goto as
	}
	bF = aG
at:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bF
	dO = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dP
	fn60(m, l2, b+24, 0, -1)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	bG = dg
ap:
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 64
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(bG+i32_wrap_i64(b6)<<2))))
	aH = 0
	*(*uint16)(unsafe.Add(a, uint32(a7))) = uint16(aH)
	*(*uint8)(unsafe.Add(a, uint32(a7)+2)) = uint8(aH)
	bH = 1
	di = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+316)))
	dj = dh<<(uint(bH)%32)&14 | di&bH
	*(*uint8)(unsafe.Add(a, uint32(b)+128)) = uint8(dj)
	bI = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bI == aH {
		goto l
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if bJ == 0 {
		goto l
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dQ
	dl = m.t0[bJ].(func(*Module, int32, int32, int32) int32)(m, b+120, b+16, dk)
	a = m.M
l:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if q == dm {
		goto au
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	do = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	D = do
	bX = dn
av:
	aN = D + o
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bY = 2
	if bY < aO {
		goto aw
	}
	bZ = bY
ax:
	b0 = 1
	dC = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(dC+bX<<2))))
	if dD&b0 != 0 {
		goto ay
	}
	b1 = aO
az:
	if aN < b1 {
		goto aA
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+112)))
	if dE&4 == 0 {
		aP = D
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = 1
	aP = D
m:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if q < dF {
		f = q
		goto M
	}
	b2 = aP
	goto z
Q:
	cR = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[6])))
	if !(uint32(ac) < uint32(cR)) {
		bb = 1
		goto S
	}
	ag = af + -1
	ah = ae
	goto R
h:
	bf = -1
	if uint32(c) < 32 {
		g = bf
		goto b
	}
	if uint32(c+-127) < 33 {
		g = bf
		goto b
	}
	if 768 <= uint32(c) {
		goto aB
	}
	d = 1
	goto a
X:
	cT = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[8])))
	if !(uint32(c) < uint32(cT)) {
		d = 2
		goto a
	}
	al = ak + -1
	am = aj
	goto Y
b:
	d = g
	goto a
aB:
	if 917999 < uint32(c) {
		goto aC
	}
	an = 141
	ao = 0
aD:
	ap = i32_div_s(an+ao, int32(2))
	bg = ap << 3
	cU = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[5])))
	if uint32(c) <= uint32(cU) {
		goto aE
	}
	aq = an
	ar = ap + 1
aF:
	if ar <= aq {
		an = aq
		ao = ar
		goto aD
	}
	if !(4352 <= uint32(c)) {
		d = 1
		goto a
	}
aC:
	bh = 2
	if uint32(c) < 4448 {
		g = bh
		goto b
	}
	if uint32(c+-9001) < 2 {
		g = bh
		goto b
	}
	if 65534 <= uint32(c+-131072) {
		goto aG
	}
	d = 2
	goto a
aE:
	cV = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[6])))
	if !(uint32(c) < uint32(cV)) {
		d = 0
		goto a
	}
	aq = ap + -1
	ar = ao
	goto aF
aG:
	if !(7 <= uint32(c+-65504)) {
		d = 2
		goto a
	}
	if !(97 <= uint32(c+-65280)) {
		d = 2
		goto a
	}
	if !(64 <= uint32(c+-65072)) {
		d = 2
		goto a
	}
	if !(10 <= uint32(c+-65040)) {
		d = 2
		goto a
	}
	if !(512 <= uint32(c+-63744)) {
		d = 2
		goto a
	}
	if !(11172 <= uint32(c+-44032)) {
		d = 2
		goto a
	}
	if b2i32(c != 12351)&b2i32(uint32(c+-11904) < 30288) != 0 {
		g = 2
		goto b
	}
	if uint32(c+-196608) < 65534 {
		goto aH
	}
	bi = 1
aI:
	g = bi
	goto b
aH:
	bi = 2
	goto aI
Z:
	bk = d
	goto aa
ae:
	cY = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[6])))
	if !(uint32(au) < uint32(cY)) {
		bo = 1
		goto ag
	}
	ay = ax + -1
	az = aw
	goto af
ai:
	bq = aB
	goto aj
ak:
	bt = int32(uint32(bq) >> (uint(br) % 32))
	goto al
j:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bw
	c4 = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c4
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+113)))
	if c5&16 != 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
aK:
	c7 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	by = c7
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = by
	dM = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dN
	fn60(m, l2, b+40, 1, 0)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	aD = c8
	goto k
an:
	bu = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	bv = bu + -1
	if h != bv {
		bz = bv
		goto ao
	}
	bw = bu
	goto j
aJ:
	c6 = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c6
	bx = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	if -1 < bx {
		by = bx
		goto aL
	}
	goto aK
aq:
	bD = aG
	goto ar
as:
	bF = int32(uint32(bD) >> (uint(bE) % 32))
	goto at
au:
	bK = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bL != 0 {
		goto aM
	}
	aL = 0
	C = bK
aN:
	if uint32(C) <= uint32(aL) {
		goto aO
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l2)+92))
	bW = dw
aP:
	*(*int32)(unsafe.Add(a, uint32(bW+aL<<2))) = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+100)) = o
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+28))
	*(*int64)(unsafe.Add(a, uint32(l2)+104)) = aR
	D = i32_wrap_i64(int64(uint64(aR) >> 32))
	bX = i32_wrap_i64(aR)
	goto av
aM:
	bM = 0
	aI = bM
	r = bM
	s = bK
	bN = bL
aQ:
	if uint32(s) <= uint32(aI) {
		goto aR
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l2)+92))
	aK = s
	bQ = dp
	bR = bN
aS:
	*(*int32)(unsafe.Add(a, uint32(bQ+r))) = bR
	bS = aI + 1
	bT = 4
	bU = *(*int32)(unsafe.Add(a, uint32(b+64+r+bT)))
	if bU != 0 {
		aI = bS
		r = r + bT
		s = aK
		bN = bU
		goto aQ
	}
	aL = bS
	C = aK
	goto aN
aR:
	dq = *(*int32)(unsafe.Add(a, uint32(l2)))
	aJ = fn79(m, dq, s<<3)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	bO = dr << 2
	if bO == 0 {
		goto aT
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l2)+92))
	memoryCopy(m, aJ, ds, bO)
aT:
	dt = *(*int32)(unsafe.Add(a, uint32(l2)))
	du = *(*int32)(unsafe.Add(a, uint32(l2)+92))
	fn80(m, dt, du)
	a = m.M
	bP = s << 1
	*(*int32)(unsafe.Add(a, uint32(l2)+96)) = bP
	*(*int32)(unsafe.Add(a, uint32(l2)+92)) = aJ
	dv = *(*int32)(unsafe.Add(a, uint32(b+64+r)))
	aK = bP
	bQ = aJ
	bR = dv
	goto aS
aO:
	dx = *(*int32)(unsafe.Add(a, uint32(l2)))
	aM = fn79(m, dx, C<<3)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	bV = dy << 2
	if bV == 0 {
		goto aU
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l2)+92))
	memoryCopy(m, aM, dz, bV)
aU:
	dA = *(*int32)(unsafe.Add(a, uint32(l2)))
	dB = *(*int32)(unsafe.Add(a, uint32(l2)+92))
	fn80(m, dA, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2)+96)) = C << 1
	*(*int32)(unsafe.Add(a, uint32(l2)+92)) = aM
	bW = aM
	goto aP
aA:
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = aN
	aP = aN
	goto m
aw:
	bZ = aO
	goto ax
ay:
	b1 = int32(uint32(bZ) >> (uint(b0) % 32))
	goto az
}
func fn60(m *Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var G, c, o, p, h, q, r, f, e, d, i, s, t, b, H, u int32
	var v, I, g, w, x, y, j, z, J, A, B, k, C, K, D, l int32
	var E, L, N, F, n, O, P, Q int32
	var R, S, T, U int64
	G = m.g0
	c = G - 32
	m.g0 = c
	if l3|l2 == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = o - p
	q = 0 - h
	if q < l3 {
		goto c
	}
	r = q
d:
	if h < l3 {
		goto e
	}
	f = r
f:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = e - d
	s = 0 - i
	if s < l2 {
		goto g
	}
	t = s
h:
	if i < l2 {
		goto i
	}
	b = t
j:
	if p != 0 {
		goto a
	}
	if f != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o != H {
		goto a
	}
	u = b >> 31
	v = e - (d + (b ^ u - u))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	g = I + d<<2
	if b < 1 {
		goto k
	}
	w = 2
	x = b << (uint(w) % 32)
	y = v << (uint(w) % 32)
	if y == 0 {
		goto l
	}
	memoryCopy(m, g, g+x, y)
l:
	j = e<<2 - x
	z = e - b
m:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(J+j))) = 0
	A = z + 1
	if A < e {
		j = j + 4
		z = A
		goto m
	}
a:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if E == 0 {
		n = l
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = S
	N = m.t0[E].(func(*Module, int32, int32, int32, int32) int32)(m, c+16, b, f, L)
	a = m.M
	if N != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if F == 0 {
		goto b
	}
	n = F
n:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	P = *(*int32)(unsafe.Add(a, uint32(n)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(n)+12))
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c))) = U
	fn89(m, c, b, f, Q, P, O)
	a = m.M
b:
	m.g0 = c + 32
	return
c:
	r = l3
	goto d
e:
	f = h
	goto f
g:
	t = l2
	goto h
i:
	b = i
	goto j
k:
	B = v << 2
	if B == 0 {
		goto o
	}
	memoryCopy(m, g-b<<2, g, B)
o:
	if -1 < b {
		goto a
	}
	k = d << 2
	C = d
p:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(K+k))) = 0
	D = C + 1
	if D < d-b {
		k = k + 4
		C = D
		goto p
	}
	goto a
	goto a
}
func fn61(m *Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, b, d, e, c, p, q, aa, ab, ac, h, i, r, j, ad, s int32
	var t, g, ae, af, k, ag, u, v, w, ah, ai, aj, x, ak, y, l int32
	var al, z, A, B, am, an, ao, C, ap, D, n, aq, E, F, G, ar int32
	var as, at, H, au, I, av, J, aw, ax, ay, K, az, L, aA, aB, N int32
	var aC, O, P, Q, aD, aE, R, S, T, aF, aG, aH, U, V, W, X int32
	var aI, aJ, Y, aK, f int32
	var o, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int64
	_, _ = ab, aK
	Z = m.g0
	b = Z - 112
	m.g0 = b
	o = *(*int64)(unsafe.Add(a, uint32(l1)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	d = l1 + 28
	e = i32_wrap_i64(int64(uint64(o) >> 32))
	c = i32_wrap_i64(o)
	switch l0 + -7 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3, 4, 5:
		goto p
	case 6:
		goto q
	case 7:
		goto r
	case 8:
		goto s
	default:
	case 125:
		goto t
	case 126:
		goto u
	case 129:
		goto v
	case 134:
		goto w
	case 135:
		goto x
	case 136:
		goto y
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if P == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q == 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aE = m.t0[Q].(func(*Module, int32, int32) int32)(m, l0, aD)
	a = m.M
	if aE == 0 {
		goto c
	}
	f = 1
b:
	m.g0 = b + 112
	return f
a:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if aG != e {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if aH != c {
		goto f
	}
	f = 1
	goto b
d:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+112)))
	if aF&16 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 0
	goto a
g:
	if T <= c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c + 1
	goto d
h:
	if S <= c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c + 1
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 0
	goto a
i:
	if R <= c {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c + 1
	goto e
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 0
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+224)) = 3
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+224)) = 2
	goto a
w:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if ay != c {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	K = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if -1 < K {
		L = K
		goto A
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	L = az
A:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+113)))
	if aA&16 != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
C:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	O = aC
D:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	aR = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aS
	fn60(m, l1, b+72, -1, 0)
	a = m.M
	goto a
v:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	J = av + e>>3
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	ax = int32(int64(aw) | int64(int32(1)<<(uint(e&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(ax)
	goto a
u:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if n < 0 {
		goto E
	}
	if n+-1 == c {
		G = n
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	R = aq + -1
	goto i
t:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if l < 0 {
		goto F
	}
	if l+-1 == c {
		B = l
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	S = al + -1
	goto h
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+216)) = 0
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+216)) = 1
	goto a
p:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if k < 0 {
		goto G
	}
	if k+-1 == c {
		w = k
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	T = ag + -1
	goto g
o:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	h = 2
	i = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if h < i {
		goto H
	}
	r = h
I:
	j = e
J:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac+c<<(uint(h)%32)))))
	if ad&1 != 0 {
		goto K
	}
	s = i
L:
	if s+-1 <= j {
		goto a
	}
	t = 1
	g = j + t
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = g
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+g>>3))))
	if int32(uint32(af)>>(uint(g&7)%32))&t == 0 {
		j = g
		goto J
	}
	goto a
n:
	if e < 1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = e + -1
	goto a
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if p == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if q == 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = m.t0[q].(func(*Module, int32) int32)(m, aa)
	a = m.M
	goto a
H:
	r = i
	goto I
K:
	s = int32(uint32(r) >> 1)
	goto L
l:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ah
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+113)))
	if ai&16 != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
N:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	y = ak
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	aL = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aM
	fn60(m, l1, b+24, 1, 0)
	a = m.M
	goto d
G:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	v = u + -1
	if v != c {
		T = v
		goto g
	}
	w = u
	goto l
M:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	x = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if -1 < x {
		y = x
		goto O
	}
	goto N
k:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	am = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+113)))
	if an&16 != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
Q:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	D = ap
R:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	aN = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aO
	fn60(m, l1, b+40, 1, 0)
	a = m.M
	goto a
F:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	A = z + -1
	if A != c {
		S = A
		goto h
	}
	B = z
	goto k
P:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ao
	C = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if -1 < C {
		D = C
		goto R
	}
	goto Q
j:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+113)))
	if as&16 != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
T:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = au
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	aP = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	fn60(m, l1, b+56, 1, 0)
	a = m.M
	goto e
E:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	F = E + -1
	if F != c {
		R = F
		goto i
	}
	G = E
	goto j
S:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	H = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if -1 < H {
		I = H
		goto U
	}
	goto T
z:
	if c < 1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c + -1
	goto a
B:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	N = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if -1 < N {
		O = N
		goto D
	}
	goto C
c:
	f = 0
	goto b
f:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = U
	V = 1
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if W == U {
		f = V
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if X == 0 {
		f = V
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+112)))
	aT = *(*int64)(unsafe.Add(a, uint32(d)))
	aU = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
	Y = 1
	aK = m.t0[X].(func(*Module, int32, int32, int32, int32) int32)(m, b+16, b+8, int32(uint32(aJ)>>5)&Y, aI)
	a = m.M
	f = Y
	goto b
}
func fn62(m *Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, c, d, r, s, ae, t, af, ag, u, v, ah, ai, w, aj, x int32
	var ak, al, y, am, z, an, A, ao, ap, i, B, aq, ar, C, as, D int32
	var f, j, E, F, G, at, H, I, au, J, K, k, l, av, n, aw int32
	var ax, L, N, ay, az, O, o, P, Q, R, aA, S, aB, T, U, aC int32
	var g, p, q, aD, e, V, W, aE, X, aF, aG, Y, Z, aH, aI, aJ int32
	var aK, h, aa, ab, aL, aM, aN, ac, b int32
	var aO, aP, aQ, aR, aS int64
	_, _ = az, aN
	ad = m.g0
	c = ad - 64
	m.g0 = c
	d = 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch r + -32 {
	case 0:
		goto d
	default:
	case 3:
		goto e
	case 8, 9, 10, 11:
		goto f
	case 23:
		goto g
	case 24:
		goto h
	case 28:
		b = d
		goto a
	case 29:
		goto i
	case 30:
		goto j
	case 67:
		goto k
	case 78:
		goto l
	case 79:
		goto m
	case 92:
		goto n
	case 93:
		goto o
	case 94:
		goto p
	}
q:
	b = 0
a:
	m.g0 = c + 64
	return b
n:
	*(*int32)(unsafe.Add(a, uint32(l2)+220)) = 3
	b = d
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l2)+220)) = 2
	b = d
	goto a
p:
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+220)) = ac
	b = ac
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l2)+216)) = 3
	b = d
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l2)+216)) = 2
	b = d
	goto a
k:
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aQ
	h = 1
	fn53(m, l2, h)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if aa == 0 {
		b = h
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if ab == 0 {
		b = h
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+112)))
	aR = *(*int64)(unsafe.Add(a, uint32(l2+28)))
	aS = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aS
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aR
	aN = m.t0[ab].(func(*Module, int32, int32, int32, int32) int32)(m, c+24, c+16, int32(uint32(aM)>>5)&1, aL)
	a = m.M
	b = h
	goto a
j:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+112)))
	aK = aJ & 65534
	*(*uint16)(unsafe.Add(a, uint32(l2)+112)) = uint16(aK)
	b = d
	goto a
i:
	Z = 1
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+112)))
	aI = aH | Z
	*(*uint16)(unsafe.Add(a, uint32(l2)+112)) = uint16(aI)
	b = Z
	goto a
h:
	fn63(m, l2, 0)
	a = m.M
	b = d
	goto a
g:
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+28))
	*(*int64)(unsafe.Add(a, uint32(l2)+320)) = aP
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+112)))
	X = int32(uint32(aE) >> 5)
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+340)))
	aG = X&3 | aF&240 | X&12
	*(*uint8)(unsafe.Add(a, uint32(l2)+340)) = uint8(aG)
	Y = 1
	fn21(m, l2, Y)
	a = m.M
	b = Y
	goto a
f:
	g = 2
	if l1 != g {
		goto q
	}
	p = int32(*(*int8)(unsafe.Add(a, uint32(l0)+1)))
	if p != 48 {
		goto r
	}
	q = 66076
b:
	aD = *(*int32)(unsafe.Add(a, uint32(q)+8))
	e = aD
s:
	if e == 0 {
		b = g
		goto a
	}
	V = l2 + r*20
	*(*int32)(unsafe.Add(a, uint32(V+-684))) = e
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if W == 0 {
		b = g
		goto a
	}
	m.t0[W].(func(*Module, int32, int32))(m, e, V+-680)
	a = m.M
	b = g
	goto a
e:
	w = 0
	if l1 != 2 {
		b = w
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	switch aj + -51 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	default:
		b = w
		goto a
	case 5:
		goto x
	}
d:
	s = 0
	if l1 != 2 {
		b = s
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	switch ae + -70 {
	case 0:
		goto y
	case 1:
	default:
		b = s
		goto a
	}
	u = 2
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	ai = ah | u
	*(*uint8)(unsafe.Add(a, uint32(v)+16)) = uint8(ai)
	b = u
	goto a
y:
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	ag = af & 253
	*(*uint8)(unsafe.Add(a, uint32(t)+16)) = uint8(ag)
	b = 2
	goto a
x:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 69
	as = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if as < 1 {
		goto z
	}
	D = c + 57
	f = 0
A:
	j = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	E = 2
	if E < j {
		goto B
	}
	F = E
C:
	G = 1
	at = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	H = f << 2
	I = at + H
	au = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if au&G != 0 {
		goto D
	}
	J = j
E:
	if J < 1 {
		goto F
	}
	K = I
	k = 0
G:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 32
	l = 1
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l
	av = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	n = 0
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(n)
	*(*uint8)(unsafe.Add(a, uint32(D)+2)) = uint8(n)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+316)))
	ax = av<<(uint(l)%32)&14 | aw&l
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(ax)
	L = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if L == n {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N == 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aO = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aO
	az = m.t0[N].(func(*Module, int32, int32, int32) int32)(m, c+48, c+8, ay)
	a = m.M
c:
	O = k + 1
	o = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	P = 2
	if P < o {
		goto H
	}
	Q = P
I:
	R = 1
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	S = aA + H
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aB&R != 0 {
		goto J
	}
	T = o
K:
	if O < T {
		K = S
		k = O
		goto G
	}
F:
	U = f + 1
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if U < aC {
		f = U
		goto A
	}
z:
	b = 2
	goto a
w:
	B = 2
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+113)))
	if aq&16 != 0 {
		b = B
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	C = 0
	fn54(m, l2, ar, C, 1, C)
	a = m.M
	b = B
	goto a
v:
	A = 2
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+113)))
	if ao&16 != 0 {
		b = A
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	i = 0
	fn54(m, l2, ap, i, i, i)
	a = m.M
	b = A
	goto a
u:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+113)))
	if am&16 == 0 {
		goto L
	}
	b = 2
	goto a
t:
	x = 2
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+113)))
	if ak&16 != 0 {
		b = x
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	y = 1
	fn54(m, l2, al, 0, y, y)
	a = m.M
	b = x
	goto a
L:
	z = 2
	an = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	fn54(m, l2, an, 0, 1, z)
	a = m.M
	b = z
	goto a
B:
	F = j
	goto C
D:
	J = int32(uint32(F) >> (uint(G) % 32))
	goto E
H:
	Q = o
	goto I
J:
	T = int32(uint32(Q) >> (uint(R) % 32))
	goto K
r:
	if p == 65 {
		q = 66088
		goto b
	}
	if p != 66 {
		e = 0
		goto s
	}
	q = 66100
	goto b
}
func fn63(m *Module, l0 int32, l1 int32) {
	a := m.M
	var C, b, D, l, E, F, c, n, o, G, p, d, q, r, H, I int32
	var J, e, K, L, N, s, t, f, u, v, O, P, Q, g, R, S int32
	var T, w, h, x, y, U, V, W, i, X, Y, Z, aa, z, A, B int32
	var ab, ac, ad int32
	var ae, j, k, af, ag int64
	_ = ad
	C = m.g0
	b = C - 32
	m.g0 = b
	if l1 == 0 {
		goto e
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+320)) = ae
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+112)))
	l = int32(uint32(D) >> 5)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+340)))
	F = l&3 | E&240 | l&12
	*(*uint8)(unsafe.Add(a, uint32(l0)+340)) = uint8(F)
	fn21(m, l0, 1)
	a = m.M
a:
	m.g0 = b + 32
	return
e:
	c = l0 + 28
	j = *(*int64)(unsafe.Add(a, uint32(l0)+28))
	k = *(*int64)(unsafe.Add(a, uint32(l0)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i32_wrap_i64(k) < n {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + -1
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if i32_wrap_i64(int64(uint64(k)>>32)) < o {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = o + -1
g:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+340)))
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	d = G & 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q == p {
		e = d
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if r == 0 {
		e = d
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = m.t0[r].(func(*Module, int32, int32, int32) int32)(m, 1, b+24, H)
	a = m.M
	if I == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	e = J
b:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+112)))
	L = e<<5&32 | K&65503
	*(*uint16)(unsafe.Add(a, uint32(l0)+112)) = uint16(L)
h:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+340)))
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	t = 1
	f = int32(uint32(N)>>(uint(t)%32)) & t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if u == s {
		g = f
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+28))
	if v == 0 {
		g = f
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	P = m.t0[v].(func(*Module, int32, int32, int32) int32)(m, 2, b+24, O)
	a = m.M
	if P == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = Q
c:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+112)))
	S = g<<6&64 | R&65471
	*(*uint16)(unsafe.Add(a, uint32(l0)+112)) = uint16(S)
i:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+340)))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	h = int32(uint32(T)>>2) & 3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if x == w {
		i = h
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+28))
	if y == 0 {
		i = h
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	V = m.t0[y].(func(*Module, int32, int32, int32) int32)(m, 7, b+24, U)
	a = m.M
	if V == 0 {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+24))
	i = W
d:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+112)))
	Y = i<<7&384 | X&65151
	*(*uint16)(unsafe.Add(a, uint32(l0)+112)) = uint16(Y)
j:
	fn21(m, l0, 0)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if Z != i32_wrap_i64(int64(uint64(j)>>32)) {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if aa == i32_wrap_i64(j) {
		goto a
	}
k:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if A == z {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if B == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+112)))
	af = *(*int64)(unsafe.Add(a, uint32(c)))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	ad = m.t0[B].(func(*Module, int32, int32, int32, int32) int32)(m, b+8, b, int32(uint32(ac)>>5)&1, ab)
	a = m.M
	goto a
}
func fn64(m *Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var H, gC, b, bz, ab, bA, gD, k, bB, ac, gE, bC, bD, gF, ad, l int32
	var e, d, g, gG, bE, ae, bF, gH, af, bG, ag, ah, gI, gJ, gK, bH int32
	var bI, gL, I, gM, bJ, bK, bL, gN, gO, gP, gQ, gR, bM, bN, J, gS int32
	var bO, bP, bQ, r, bR, ai, h, K, aj, bS, bT, bU, ak, gT, bV, gU int32
	var bW, bX, L, gV, bY, bZ, b0, s, b1, al, i, t, am, an, ao, b2 int32
	var gW, gX, ap, b3, gY, b4, gZ, b5, aq, g1, b6, g2, b7, g3, b8, u int32
	var b9, ca, g4, cb, g5, cc, cd, g6, ce, g7, cf, ar, g8, as, cg, g9 int32
	var ch, ha, ci, at, hb, cj, hc, ck, hd, cl, v, cm, cn, he, co, hf int32
	var cp, cq, hg, cr, hh, cs, ct, cu, cv, hi, hj, cw, hk, cx, cy, j int32
	var hl, cz, cA, cB, cC, hm, hn, cD, ho, hp, cE, hq, hr, cF, hs, ht int32
	var cG, hu, hv, cH, hw, hx, cI, hy, cJ, cK, cL, cM, hz, hA, cN, hB int32
	var cO, cP, cQ, hC, cR, cS, cT, hD, cU, cV, cW, cX, hE, hF, N, hG int32
	var cY, cZ, au, c0, hH, c1, hI, hJ, hK, c2, O, hL, c3, hM, hN, c4 int32
	var hO, c5, hP, c6, c7, av, hQ, c8, c9, da, aw, db, hR, dc, hS, dd int32
	var de, hT, df, dg, dh, hU, di, dj, ax, hV, hW, hX, dk, ay, dl, hY int32
	var az, dm, dn, do, hZ, h0, P, aA, h1, dp, dq, dr, ds, dt, w, aB int32
	var h2, h3, h4, aC, du, h5, h6, dv, dw, dx, h7, h8, h9, ia, n, aD int32
	var aE, aF, aG, dy, ib, dz, dA, ic, dB, dC, aH, id, dD, dE, dF, aI int32
	var ie, dG, dH, ig, dI, aJ, Q, ih, dJ, dK, ii, dL, dM, aK, R, ij int32
	var ik, dN, dO, dP, dQ, dR, il, im, dS, dT, dU, in, dV, dW, io, ip int32
	var dX, iq, dY, aL, ir, is, dZ, d0, d1, it, d2, d3, iu, iv, d4, iw int32
	var d5, d6, ix, aM, d7, iy, d8, iz, d9, aN, iA, ea, iB, eb, iC, ec int32
	var x, ed, ee, iD, ef, iE, aO, eg, eh, ei, iF, iG, ej, aP, ek, iH int32
	var aQ, el, iI, em, iJ, en, aR, iK, eo, iL, ep, iM, eq, y, er, es int32
	var et, iN, eu, ev, iO, iP, ew, iQ, ex, ey, iR, aS, ez, iS, eA, iT int32
	var eB, aT, iU, eC, iV, eD, iW, eE, z, eF, eG, eH, iX, eI, eJ, iY int32
	var iZ, eK, i0, eL, aU, i1, eM, aV, eN, eO, eP, i2, i3, eQ, eR, eS int32
	var aW, eT, eU, eV, i4, i5, eW, S, aX, eX, A, T, i6, eY, eZ, e0 int32
	var i7, B, aY, aZ, a0, U, a1, e1, e2, i8, e3, e4, i9, ja, jb, a2 int32
	var jc, e5, e6, e7, e8, a3, V, a4, e9, fa, jd, fb, fc, je, jf, jg int32
	var a5, jh, fd, ji, fe, ff, a6, a7, jj, fg, a8, W, a9, fh, fi, jk int32
	var fj, fk, jl, jm, jn, ba, jo, fl, fm, fn, jp, jq, jr, fo, fp, js int32
	var fq, bb, bc, fr, fs, ft, jt, ju, jv, fu, X, jw, jx, fv, fw, jy int32
	var fx, fy, bd, jz, fz, fA, fB, be, fC, jA, fD, jB, fE, fF, bf, jC int32
	var fG, fH, fI, jD, fJ, fK, jE, fL, fM, fN, jF, fO, fP, fQ, jG, fR int32
	var fS, fT, jH, fU, fV, jI, bg, fW, jJ, fX, jK, fY, bh, jL, fZ, jM int32
	var f0, jN, f1, C, f2, f3, jO, f4, jP, bi, f5, f6, f7, jQ, jR, f8 int32
	var bj, bk, f9, bl, ga, jS, gb, gc, gd, bm, ge, jT, gf, gg, gh, c int32
	var Y, bn, bo, D, bp, gi, gj, gk, o, Z, gl, bq, gm, br, E, bs int32
	var jU, jV, bt, gn, bu, gp, gq, F, gr, gs, G, aa, jW, jX, gt, gu int32
	var gv, gw, bv, gx, p, q, bw, jY, jZ, gy, gz, j0, gA, j1, f int32
	var bx, j2, j3, j4, j5, gB, by, j6, j7, j8, j9, ka, kb, kc, kd, ke int64
	var kf, kg, kh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, ku int64
	var kv, kw, kx, ky int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, h8, ja, jf, jm
	_ = j1
	H = 0
	gC = m.g0
	b = gC - 368
	m.g0 = b
	if l0 == H {
		k = H
		goto q
	}
	bz = 0
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ab == bz {
		k = bz
		goto q
	}
	bA = 0
	if ab&254 != 62 {
		f = bA
		goto b
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if gD&255 != 0 {
		f = bA
		goto b
	}
	k = ab
q:
	if l3 == 0 {
		ad = H
		goto r
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if bB == 0 {
		ad = H
		goto r
	}
	ac = 0
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+1)))
	if gE != 0 {
		f = ac
		goto b
	}
	bC = bB + -32
	bD = bC & 255
	if 7 < uint32(bD) {
		f = ac
		goto b
	}
	if int32(ui32(int32(151))>>(uint(bD)%32))&1 == 0 {
		f = ac
		goto b
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bC&255<<2)+uint32(_consts[9])))
	ad = gF
r:
	bx = *(*int64)(unsafe.Add(a, uint32(l5)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bx
	l = l5 + 28
	e = i32_wrap_i64(int64(uint64(bx) >> 32))
	d = i32_wrap_i64(bx)
	g = ad | k<<8 | l4
	if 16201 < g {
		goto Z
	}
	switch g + -64 {
	case 0:
		goto aa
	case 1:
		goto ab
	case 2:
		goto ac
	case 3:
		goto ad
	case 4:
		goto ae
	case 5:
		goto af
	case 6:
		goto ag
	case 7:
		goto ah
	case 8:
		goto ai
	case 9:
		goto aj
	case 10:
		goto s
	case 11:
		goto t
	case 12:
		goto ak
	case 13:
		goto al
	case 14, 15, 17, 18, 21, 22, 23, 25, 27, 28, 29, 30, 31, 41, 47, 48, 49:
		goto c
	case 16:
		goto am
	case 19:
		goto an
	case 20:
		goto ao
	case 24:
		goto ap
	case 26:
		goto aq
	case 32:
		goto ar
	case 33:
		goto as
	case 34:
		goto at
	case 35:
		goto au
	case 36:
		goto av
	case 37:
		goto aw
	case 38:
		goto ax
	case 39:
		goto ay
	case 40:
		goto az
	case 42:
		goto aA
	case 43:
		goto aB
	case 44:
		goto aC
	case 45:
		goto aD
	case 46:
		goto u
	case 50:
		goto aE
	case 51:
		goto aF
	default:
	}
	switch g + -15971 {
	case 0:
		goto aG
	default:
	case 14:
		goto aH
	}
c:
	cu = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	if cu == 0 {
		goto l
	}
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	if cv == 0 {
		goto l
	}
	hi = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	hj = m.t0[cv].(func(*Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4, hi)
	a = m.M
	if hj == 0 {
		goto l
	}
	f = 1
b:
	m.g0 = b + 368
	return f
a:
	Y = *(*int32)(unsafe.Add(a, uint32(l5)+28))
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+112)))
	if bn&1024 == 0 {
		goto aI
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l5)+40))
	if bo <= Y {
		D = Y
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bo
	D = bo
aJ:
	bp = *(*int32)(unsafe.Add(a, uint32(l5)+44))
	if bp < 0 {
		goto aK
	}
	if bp <= D {
		gj = bp
		goto v
	}
	o = D
w:
	Z = *(*int32)(unsafe.Add(a, uint32(l5)+32))
	if bn&4096 != 0 {
		goto aL
	}
	if -1 < Z {
		bq = Z
		goto aM
	}
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(l5)+32)) = gl
	bq = gl
aM:
	gm = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	if gm <= bq {
		bt = gm
		goto m
	}
	p = bq
	q = o
d:
	bw = 1
	jY = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if p != jY {
		goto aN
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if q == jZ {
		f = bw
		goto b
	}
aN:
	if c != 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+36)) = 0
aO:
	gy = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if gy == 0 {
		f = bw
		goto b
	}
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+4))
	if gz == 0 {
		f = bw
		goto b
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	kx = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ky
	gA = 1
	j1 = m.t0[gz].(func(*Module, int32, int32, int32, int32) int32)(m, b+16, b+8, int32(uint32(bn)>>5)&gA, j0)
	a = m.M
	f = gA
	goto b
aP:
	if 1 <= l2 {
		goto aQ
	}
	c = 0
	goto a
aR:
	f9 = 0
	if l2 < 1 {
		c = f9
		goto a
	}
	bl = l1
	ga = l2
aS:
	jS = *(*int32)(unsafe.Add(a, uint32(bl)))
	gb = 2147483647
	gc = jS & gb
	if gc == gb {
		goto aT
	}
	fn69(m, l5, gc, 1)
	a = m.M
aT:
	gd = ga + -1
	if gd != 0 {
		bl = bl + 4
		ga = gd
		goto aS
	}
	c = f9
	goto a
aa:
	jI = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = 0
	fW = *(*int32)(unsafe.Add(a, uint32(l5)+28))
	jJ = *(*int32)(unsafe.Add(a, uint32(l5)+40))
	if fW < jJ {
		C = bg
		goto e
	}
	fX = *(*int32)(unsafe.Add(a, uint32(l5)+44))
	if -1 < fX {
		fY = fX
		goto aU
	}
	jK = *(*int32)(unsafe.Add(a, uint32(l5)+20))
	fY = jK
aU:
	if fY <= fW {
		C = bg
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l5)+32))
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+113)))
	if jL&16 != 0 {
		goto aV
	}
	fZ = 0
	if fZ <= bh {
		goto x
	}
	C = fZ
e:
	if C != 0 {
		goto aW
	}
	c = 0
	goto a
ac:
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(l5)+36)) = fT
	jH = *(*int32)(unsafe.Add(a, uint32(l1)))
	fU = jH & 2147483647
	if uint32(fU+-1) < 2147483646 {
		goto aX
	}
	fV = 1
aY:
	*(*int32)(unsafe.Add(a, uint32(l5)+28)) = fV + d
	c = fT
	goto a
ad:
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(l5)+36)) = fQ
	jG = *(*int32)(unsafe.Add(a, uint32(l1)))
	fR = jG & 2147483647
	if uint32(fR+-1) < 2147483646 {
		goto aZ
	}
	fS = 1
a0:
	*(*int32)(unsafe.Add(a, uint32(l5)+32)) = fS + e
	c = fQ
	goto a
ae:
	fN = 0
	*(*int32)(unsafe.Add(a, uint32(l5)+36)) = fN
	jF = *(*int32)(unsafe.Add(a, uint32(l1)))
	fO = jF & 2147483647
	if uint32(fO+-1) < 2147483646 {
		goto a1
	}
	fP = 1
a2:
	*(*int32)(unsafe.Add(a, uint32(l5)+32)) = e - fP
	c = fN
	goto a
af:
	*(*int64)(unsafe.Add(a, uint32(l5)+32)) = 0
	jE = *(*int32)(unsafe.Add(a, uint32(l1)))
	fL = jE & 2147483647
	if uint32(fL+-1) < 2147483646 {
		goto a3
	}
	fM = 1
a4:
	*(*int32)(unsafe.Add(a, uint32(l5)+28)) = fM + d
	c = 0
	goto a
ag:
	*(*int64)(unsafe.Add(a, uint32(l5)+32)) = 0
	jD = *(*int32)(unsafe.Add(a, uint32(l1)))
	fJ = jD & 2147483647
	if uint32(fJ+-1) < 2147483646 {
		goto a5
	}
	fK = 1
a6:
	*(*int32)(unsafe.Add(a, uint32(l5)+28)) = d - fK
	c = 0
	goto a
ah:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(l5)+36)) = bf
	jC = *(*int32)(unsafe.Add(a, uint32(l1)))
	fG = 2147483647
	fH = jC & fG
	if fH == fG {
		goto a7
	}
	fI = fH + -1
a8:
	*(*int32)(unsafe.Add(a, uint32(l5)+32)) = fI
	c = bf
	goto a
f:
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(l5)+36)) = fF
	c = fF
	goto a
ai:
	fw = 0
	jy = *(*int32)(unsafe.Add(a, uint32(l1)))
	fx = 2147483647
	fy = jy & fx
	if fy == fx {
		goto a9
	}
	bd = fy + -1
ba:
	if l2 < 2 {
		be = fw
		goto bb
	}
	jz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fz = 2147483647
	fA = jz & fz
	if fA == fz {
		goto bc
	}
	fB = fA + -1
bd:
	be = fB
bb:
	*(*int32)(unsafe.Add(a, uint32(l5)+32)) = be
	*(*int32)(unsafe.Add(a, uint32(l5)+28)) = bd
	fC = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+112)))
	if fC&1024 == 0 {
		goto f
	}
	jA = *(*int32)(unsafe.Add(a, uint32(l5)+40))
	*(*int32)(unsafe.Add(a, uint32(l5)+28)) = jA + bd
	fD = 0
	if fC&4096 == fD {
		fE = fD
		goto be
	}
	jB = *(*int32)(unsafe.Add(a, uint32(l5)+48))
	fE = jB
be:
	*(*int32)(unsafe.Add(a, uint32(l5)+32)) = fE + be
	goto f
aj:
	jr = *(*int32)(unsafe.Add(a, uint32(l1)))
	fo = jr & 2147483647
	if uint32(fo+-1) < 2147483646 {
		goto bf
	}
	fp = 1
bg:
	js = *(*int32)(unsafe.Add(a, uint32(l5)+32))
	fq = fp
	bb = js
bh:
	bc = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	fr = 2
	if fr < bc {
		goto bi
	}
	fs = fr
bj:
	ft = 1
	jt = *(*int32)(unsafe.Add(a, uint32(l5)+68))
	ju = *(*int32)(unsafe.Add(a, uint32(l5)+28))
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(jt+ju<<2))))
	if jv&ft != 0 {
		goto bk
	}
	fu = bc
bl:
	if bb < fu+-1 {
		goto bm
	}
bn:
	c = 0
	goto a
s:
	A = b2i32(k == 63)
	T = 0
	i6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	eY = i6 & 2147483647
	switch eY {
	case 0:
		goto bo
	case 1:
		goto bp
	case 2:
		goto bq
	case 3:
		goto br
	default:
	}
	if eY != 2147483647 {
		c = T
		goto a
	}
bo:
	eZ = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = eZ
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = d
	e0 = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = e0
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = e
	if eZ <= e {
		B = e0
		goto bs
	}
	kl = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = km
	fn55(m, l5, b+56, A)
	a = m.M
	i7 = *(*int32)(unsafe.Add(a, uint32(l5)+28))
	B = i7 + 1
bs:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l5)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = B
	if aZ <= B {
		c = aY
		goto a
	}
	a0 = B
	U = B << 2
bt:
	a1 = *(*int32)(unsafe.Add(a, uint32(l5)+68))
	e1 = a1 + U
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = e2
	i8 = e2 & 248
	*(*uint8)(unsafe.Add(a, uint32(b)+360)) = uint8(i8)
	e3 = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if e3 == 0 {
		a2 = a1
		goto y
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+40))
	if e4 == 0 {
		a2 = a1
		goto y
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	ja = m.t0[e4].(func(*Module, int32, int32, int32, int32) int32)(m, a0, b+360, e1, i9)
	a = m.M
	jb = *(*int32)(unsafe.Add(a, uint32(l5)+68))
	a2 = jb
y:
	jc = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(a2+U))) = jc
	e5 = a0 + 1
	if aZ != e5 {
		a0 = e5
		U = U + 4
		goto bt
	}
	kn = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ko
	fn55(m, l5, b+40, A)
	a = m.M
	c = aY
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = d + 1
	i1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	eM = i1 & 2147483647
	switch eM {
	case 0:
		goto z
	case 1:
		goto bu
	case 2:
		goto bv
	default:
	}
	if eM == 2147483647 {
		goto z
	}
	f = 0
	goto b
ak:
	iR = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = 0
	ez = *(*int32)(unsafe.Add(a, uint32(l5)+28))
	iS = *(*int32)(unsafe.Add(a, uint32(l5)+40))
	if ez < iS {
		z = aS
		goto g
	}
	eA = *(*int32)(unsafe.Add(a, uint32(l5)+44))
	if -1 < eA {
		eB = eA
		goto bw
	}
	iT = *(*int32)(unsafe.Add(a, uint32(l5)+20))
	eB = iT
bw:
	if eB <= ez {
		z = aS
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l5)+32))
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+113)))
	if iU&16 != 0 {
		goto bx
	}
	eC = 0
	if eC <= aT {
		goto A
	}
	z = eC
g:
	if z != 0 {
		goto by
	}
	c = 0
	goto a
al:
	iH = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = 0
	el = *(*int32)(unsafe.Add(a, uint32(l5)+28))
	iI = *(*int32)(unsafe.Add(a, uint32(l5)+40))
	if el < iI {
		y = aQ
		goto h
	}
	em = *(*int32)(unsafe.Add(a, uint32(l5)+44))
	if -1 < em {
		en = em
		goto bz
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(l5)+20))
	en = iJ
bz:
	if en <= el {
		y = aQ
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l5)+32))
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+113)))
	if iK&16 != 0 {
		goto bA
	}
	eo = 0
	if eo <= aR {
		goto B
	}
	y = eo
h:
	if y != 0 {
		goto bB
	}
	c = 0
	goto a
am:
	ix = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(l5)+28))
	iy = *(*int32)(unsafe.Add(a, uint32(l5)+40))
	if d7 < iy {
		x = aM
		goto i
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(l5)+44))
	if -1 < d8 {
		d9 = d8
		goto bC
	}
	iz = *(*int32)(unsafe.Add(a, uint32(l5)+20))
	d9 = iz
bC:
	if d9 <= d7 {
		x = aM
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l5)+32))
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+113)))
	if iA&16 != 0 {
		goto bD
	}
	ea = 0
	if ea <= aN {
		goto C
	}
	x = ea
i:
	if x != 0 {
		goto bE
	}
	c = 0
	goto a
an:
	ir = *(*int32)(unsafe.Add(a, uint32(l5)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(l1)))
	dZ = is & 2147483647
	d0 = -1
	d1 = *(*int32)(unsafe.Add(a, uint32(l5)+44))
	if d0 < d1 {
		d2 = d1
		goto bF
	}
	it = *(*int32)(unsafe.Add(a, uint32(l5)+20))
	d2 = it
bF:
	if uint32(dZ+d0) < 2147483646 {
		goto bG
	}
	d3 = 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = d2
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+113)))
	if iu&16 != 0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 0
bJ:
	iw = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	d5 = iw
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = d5
	kb = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = kc
	d6 = 0
	fn60(m, l5, b+184, d3, d6)
	a = m.M
	c = d6
	goto a
ao:
	il = *(*int32)(unsafe.Add(a, uint32(l5)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = il
	im = *(*int32)(unsafe.Add(a, uint32(l1)))
	dS = im & 2147483647
	dT = -1
	dU = *(*int32)(unsafe.Add(a, uint32(l5)+44))
	if dT < dU {
		dV = dU
		goto bL
	}
	in = *(*int32)(unsafe.Add(a, uint32(l5)+20))
	dV = in
bL:
	if uint32(dS+dT) < 2147483646 {
		goto bM
	}
	dW = 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = dV
	io = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+113)))
	if io&16 != 0 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 0
bP:
	iq = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	dY = iq
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = dY
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ka
	aL = 0
	fn60(m, l5, b+200, aL-dW, aL)
	a = m.M
	c = aL
	goto a
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = d
	dK = 1
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = d + dK
	ii = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = e
	dL = ii & 2147483647
	if uint32(dL+-1) < 2147483646 {
		goto bR
	}
	dM = dK
bS:
	aK = dM + e
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = aK
	R = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	ij = *(*int32)(unsafe.Add(a, uint32(l5)+68))
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(ij+d<<2))))
	if ik&1 != 0 {
		goto bT
	}
	if R < aK {
		dQ = R
		goto D
	}
E:
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j8
	dR = 0
	fn55(m, l5, b+216, dR)
	a = m.M
	c = dR
	goto a
aq:
	aI = 0
	if e < 1 {
		c = aI
		goto a
	}
	ie = *(*int32)(unsafe.Add(a, uint32(l1)))
	dG = ie & 2147483647
	if uint32(dG+-1) < 2147483646 {
		goto bU
	}
	dH = 1
bV:
	ig = *(*int32)(unsafe.Add(a, uint32(l5)+56))
	dI = dH
	aJ = e
bW:
	Q = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(l5)+32)) = Q
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(ig+int32(uint32(Q)>>3)))))
	dJ = dI - int32(uint32(ih)>>(uint(Q&7)%32))&1
	if dJ == 0 {
		c = aI
		goto a
	}
	if b2i32(aJ < 2) == 0 {
		dI = dJ
		aJ = Q
		goto bW
	}
	c = aI
	goto a
ar:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(l5)+36)) = aH
	id = *(*int32)(unsafe.Add(a, uint32(l1)))
	dD = 2147483647
	dE = id & dD
	if dE == dD {
		goto bX
	}
	dF = dE + -1
bY:
	*(*int32)(unsafe.Add(a, uint32(l5)+32)) = dF
	c = aH
	goto a
as:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(l5)+36)) = dA
	ic = *(*int32)(unsafe.Add(a, uint32(l1)))
	dB = ic & 2147483647
	if uint32(dB+-1) < 2147483646 {
		goto bZ
	}
	dC = 1
b0:
	*(*int32)(unsafe.Add(a, uint32(l5)+32)) = dC + e
	c = dA
	goto a
at:
	az = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	dm = 2
	if dm < az {
		goto b1
	}
	dn = dm
b2:
	do = 1
	hZ = *(*int32)(unsafe.Add(a, uint32(l5)+68))
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(hZ+d<<2))))
	if h0&do != 0 {
		goto b3
	}
	P = az
b4:
	aA = *(*int32)(unsafe.Add(a, uint32(l5)+100))
	if aA < 1 {
		aF = aA
		aG = e
		goto F
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dp = h1 & 2147483647
	if uint32(dp+-1) < 2147483646 {
		goto b5
	}
	dq = 1
b6:
	dr = dq + e
	if dr < P {
		goto b7
	}
	ds = P
b8:
	dt = b + 345
	w = aA
	aB = e
b9:
	if ds <= aB {
		aF = w
		aG = aB
		goto F
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(l5)+92))
	by = *(*int64)(unsafe.Add(a, uint32(l5)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(l5)+68))
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(h3+i32_wrap_i64(by)<<2))))
	aC = 0
	*(*uint16)(unsafe.Add(a, uint32(dt))) = uint16(aC)
	*(*uint8)(unsafe.Add(a, uint32(dt)+2)) = uint8(aC)
	du = 1
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+316)))
	h6 = h4<<(uint(du)%32)&14 | h5&du
	*(*uint8)(unsafe.Add(a, uint32(b)+344)) = uint8(h6)
	dv = i32_wrap_i64(int64(uint64(by) >> 32))
	dw = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if dw == aC {
		n = w
		aD = dv
		goto G
	}
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	if dx == 0 {
		n = w
		aD = dv
		goto G
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j6
	h8 = m.t0[dx].(func(*Module, int32, int32, int32) int32)(m, b+336, b+232, h7)
	a = m.M
	h9 = *(*int32)(unsafe.Add(a, uint32(l5)+32))
	ia = *(*int32)(unsafe.Add(a, uint32(l5)+100))
	n = ia
	aD = h9
G:
	aE = aD + n
	*(*int32)(unsafe.Add(a, uint32(l5)+32)) = aE
	if 0 < n {
		w = n
		aB = aE
		goto b9
	}
	aF = n
	aG = aE
F:
	dy = 0
	if aG+aF < P {
		c = dy
		goto a
	}
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+112)))
	if ib&4 == 0 {
		c = dy
		goto a
	}
	dz = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+36)) = dz
	c = dz
	goto a
au:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(ay+1) < 2 {
		goto n
	}
	if ay == 2147483647 {
		goto n
	}
	if ay == -2147483648 {
		goto n
	}
	c = 0
	goto a
aG:
	hX = *(*int32)(unsafe.Add(a, uint32(l5)))
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 429496729600
	fn86(m, hX, 155, 66763, b+240)
	a = m.M
	c = dk
	goto a
av:
	dh = 0
	hU = *(*int32)(unsafe.Add(a, uint32(l1)))
	di = 2147483647
	dj = hU & di
	if dj == di {
		goto ca
	}
	ax = dj + -1
cb:
	*(*int32)(unsafe.Add(a, uint32(l5)+28)) = ax
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+113)))
	if hV&4 == 0 {
		goto cc
	}
	hW = *(*int32)(unsafe.Add(a, uint32(l5)+40))
	*(*int32)(unsafe.Add(a, uint32(l5)+28)) = hW + ax
cc:
	*(*int32)(unsafe.Add(a, uint32(l5)+36)) = 0
	c = dh
	goto a
aw:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(l5)+36)) = de
	hT = *(*int32)(unsafe.Add(a, uint32(l1)))
	df = hT & 2147483647
	if uint32(df+-1) < 2147483646 {
		goto cd
	}
	dg = 1
ce:
	*(*int32)(unsafe.Add(a, uint32(l5)+28)) = dg + d
	c = de
	goto a
ax:
	c5 = 0
	hP = *(*int32)(unsafe.Add(a, uint32(l1)))
	c6 = 2147483647
	c7 = hP & c6
	if c7 == c6 {
		goto cf
	}
	av = c7 + -1
cg:
	if l2 < 2 {
		aw = c5
		goto ch
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c8 = 2147483647
	c9 = hQ & c8
	if c9 == c8 {
		goto ci
	}
	da = c9 + -1
cj:
	aw = da
ch:
	*(*int32)(unsafe.Add(a, uint32(l5)+32)) = aw
	*(*int32)(unsafe.Add(a, uint32(l5)+28)) = av
	db = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+112)))
	if db&1024 == 0 {
		goto f
	}
	hR = *(*int32)(unsafe.Add(a, uint32(l5)+40))
	*(*int32)(unsafe.Add(a, uint32(l5)+28)) = hR + av
	dc = 0
	if db&4096 == dc {
		dd = dc
		goto ck
	}
	hS = *(*int32)(unsafe.Add(a, uint32(l5)+48))
	dd = hS
ck:
	*(*int32)(unsafe.Add(a, uint32(l5)+32)) = dd + aw
	goto f
ay:
	N = 0
	hG = *(*int32)(unsafe.Add(a, uint32(l1)))
	cY = 2147483647
	cZ = hG & cY
	if cZ == cY {
		goto cl
	}
	au = cZ
cm:
	if uint32(au) <= 5 {
		goto cn
	}
	f = 0
	goto b
az:
	cT = 0
	hD = *(*int32)(unsafe.Add(a, uint32(l1)))
	cU = 2147483647
	cV = hD & cU
	if cV == cU {
		c = cT
		goto a
	}
	switch cV + -4 {
	case 0:
		cW = 65527
		cX = 3
		goto H
	default:
	case 16:
		goto co
	}
cp:
	c = cT
	goto a
aA:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(l5)+36)) = cQ
	hC = *(*int32)(unsafe.Add(a, uint32(l1)))
	cR = hC & 2147483647
	if uint32(cR+-1) < 2147483646 {
		goto cq
	}
	cS = 1
cr:
	*(*int32)(unsafe.Add(a, uint32(l5)+32)) = e - cS
	c = cQ
	goto a
aB:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(l5)+36)) = cN
	hB = *(*int32)(unsafe.Add(a, uint32(l1)))
	cO = hB & 2147483647
	if uint32(cO+-1) < 2147483646 {
		goto cs
	}
	cP = 1
ct:
	*(*int32)(unsafe.Add(a, uint32(l5)+28)) = d - cP
	c = cN
	goto a
aC:
	cI = 0
	hy = *(*int32)(unsafe.Add(a, uint32(l1)))
	cJ = 2147483647
	cK = hy & cJ
	if cK == cJ {
		c = cI
		goto a
	}
	switch cK + -4 {
	case 0:
		cL = 65527
		cM = 3
		goto I
	default:
	case 16:
		goto cu
	}
cv:
	c = cI
	goto a
aD:
	fn26(m, l5, l1, l2)
	a = m.M
	c = 0
	goto a
cw:
	j = 0
	hl = *(*int32)(unsafe.Add(a, uint32(l1)))
	cz = 2147483647
	cA = hl & cz
	if cA == cz {
		goto cx
	}
	cB = cA
cy:
	switch cB {
	case 0, 1:
		goto cz
	case 2:
		goto cA
	case 3:
		goto cB
	case 4:
		goto cC
	case 5:
		goto cD
	case 6:
		goto cE
	default:
		c = j
		goto a
	}
ab:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(l5)+36)) = cw
	hk = *(*int32)(unsafe.Add(a, uint32(l1)))
	cx = hk & 2147483647
	if uint32(cx+-1) < 2147483646 {
		goto cF
	}
	cy = 1
cG:
	*(*int32)(unsafe.Add(a, uint32(l5)+28)) = d - cy
	c = cw
	goto a
cH:
	if g == 2097265 {
		goto cw
	}
	goto c
cI:
	g8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = 0
	cg = *(*int32)(unsafe.Add(a, uint32(l5)+28))
	g9 = *(*int32)(unsafe.Add(a, uint32(l5)+40))
	if cg < g9 {
		v = as
		goto j
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l5)+44))
	if -1 < ch {
		ci = ch
		goto cJ
	}
	ha = *(*int32)(unsafe.Add(a, uint32(l5)+20))
	ci = ha
cJ:
	if ci <= cg {
		v = as
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(l5)+32))
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+113)))
	if hb&16 != 0 {
		goto cK
	}
	cj = 0
	if cj <= at {
		goto J
	}
	v = cj
j:
	if v != 0 {
		goto cL
	}
	c = 0
	goto a
cM:
	gX = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(l5)+28))
	gY = *(*int32)(unsafe.Add(a, uint32(l5)+40))
	if b3 < gY {
		u = ap
		goto k
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l5)+44))
	if -1 < b4 {
		b5 = b4
		goto cN
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(l5)+20))
	b5 = gZ
cN:
	if b5 <= b3 {
		u = ap
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l5)+32))
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+113)))
	if g1&16 != 0 {
		goto cO
	}
	b6 = 0
	if b6 <= aq {
		goto K
	}
	u = b6
k:
	if u != 0 {
		goto cP
	}
	c = 0
	goto a
aF:
	gU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bW = 2147483647
	bX = gU & bW
	if bX == bW {
		goto cQ
	}
	L = bX + -1
cR:
	*(*int32)(unsafe.Add(a, uint32(l5)+48)) = L
	if l2 < 2 {
		s = -1
		goto cS
	}
	gV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bY = 2147483647
	bZ = gV & bY
	if bZ == bY {
		goto cT
	}
	b0 = bZ
cU:
	s = b0
cS:
	*(*int32)(unsafe.Add(a, uint32(l5)+52)) = s
	if -1 < L {
		al = L
		goto cV
	}
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(l5)+48)) = b1
	al = b1
cV:
	i = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	if al <= i {
		t = al
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+48)) = i
	t = i
cW:
	if t != 0 {
		goto cX
	}
	if s == i {
		goto cY
	}
cX:
	if s <= i {
		am = s
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+52)) = i
	am = i
cZ:
	if am < 0 {
		an = t
		goto L
	}
	if t < am {
		an = t
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+48)) = 0
cY:
	*(*int32)(unsafe.Add(a, uint32(l5)+52)) = -1
	an = 0
L:
	*(*int64)(unsafe.Add(a, uint32(l5)+28)) = 0
	ao = 0
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+112)))
	if b2&1024 == ao {
		c = ao
		goto a
	}
	gW = *(*int32)(unsafe.Add(a, uint32(l5)+40))
	*(*int32)(unsafe.Add(a, uint32(l5)+28)) = gW
	*(*int32)(unsafe.Add(a, uint32(l5)+32)) = b2 << 19 >> 31 & an
	c = ao
	goto a
aE:
	gR = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = 2147483647
	bN = gR & bM
	if bN == bM {
		goto c0
	}
	J = bN + -1
c1:
	*(*int32)(unsafe.Add(a, uint32(l5)+40)) = J
	if l2 < 2 {
		r = -1
		goto c2
	}
	gS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bO = 2147483647
	bP = gS & bO
	if bP == bO {
		goto c3
	}
	bQ = bP
c4:
	r = bQ
c2:
	*(*int32)(unsafe.Add(a, uint32(l5)+44)) = r
	if -1 < J {
		ai = J
		goto c5
	}
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(l5)+40)) = bR
	ai = bR
c5:
	h = *(*int32)(unsafe.Add(a, uint32(l5)+20))
	if ai <= h {
		K = ai
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+40)) = h
	K = h
c6:
	if K != 0 {
		goto M
	}
	if r != h {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+44)) = -1
c7:
	bS = h
c8:
	if K < bS {
		bT = K
		goto c9
	}
	*(*int64)(unsafe.Add(a, uint32(l5)+40)) = -4294967296
	bT = 0
c9:
	*(*int64)(unsafe.Add(a, uint32(l5)+28)) = 0
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+112)))
	if bU&1024 != 0 {
		goto da
	}
	c = 0
	goto a
db:
	I = 0
	gM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bJ = 2147483647
	bK = gM & bJ
	if bK == bJ {
		goto dc
	}
	bL = bK
dd:
	switch bL {
	case 0, 2:
		goto de
	case 1:
		goto df
	default:
		c = I
		goto a
	}
aH:
	gL = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = 12884901888
	fn87(m, gL, 144, 1, 66826, b+288)
	a = m.M
	c = 0
	goto a
dg:
	bI = 0
	fn53(m, l5, bI)
	a = m.M
	c = bI
	goto a
u:
	if k == 63 {
		goto dh
	}
	ag = 66974
di:
	ah = 0
	gI = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch gI&2147483647 + -5 {
	case 0:
		goto dj
	case 1:
		goto dk
	default:
		c = ah
		goto a
	}
Z:
	if 2162799 < g {
		goto dl
	}
	switch g + -16202 {
	case 0:
		goto s
	case 1:
		goto t
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 31, 32, 33:
		goto c
	case 30:
		goto aR
	case 34:
		goto aP
	case 35:
	case 36:
		goto u
	default:
		goto cH
	}
	bE = 0
	if l2 < 1 {
		c = bE
		goto a
	}
	ae = l1
	bF = l2
dm:
	gH = *(*int32)(unsafe.Add(a, uint32(ae)))
	switch gH&2147483647 + -4 {
	case 0:
		af = 73
		goto o
	case 1:
		goto dn
	default:
	case 20:
		goto do
	}
dp:
	bG = bF + -1
	if bG != 0 {
		ae = ae + 4
		bF = bG
		goto dm
	}
	c = bE
	goto a
dl:
	if 2556028 < g {
		goto dq
	}
	if g == 2162800 {
		goto dg
	}
	if g == 2228337 {
		goto db
	}
	if g != 2375536 {
		goto c
	}
	gG = *(*int32)(unsafe.Add(a, uint32(l1)))
	fn65(m, l5, gG&2147483647)
	a = m.M
	c = 0
	goto a
dq:
	switch g + -2556029 {
	case 0:
		goto cM
	case 1:
		goto cI
	default:
		goto c
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = af
	fn26(m, l5, b+336, 1)
	a = m.M
	goto dp
do:
	af = 75
	goto o
dn:
	af = 74
	goto o
dh:
	ag = 66805
	goto di
dk:
	gK = *(*int32)(unsafe.Add(a, uint32(l5)))
	bH = 1
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = e + bH
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = d + bH
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ag
	fn86(m, gK, 155, 66788, b+256)
	a = m.M
	c = ah
	goto a
dj:
	gJ = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ag
	fn86(m, gJ, 155, 66750, b+272)
	a = m.M
	c = ah
	goto a
df:
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+316)))
	gQ = gP | 1
	*(*uint8)(unsafe.Add(a, uint32(l5)+316)) = uint8(gQ)
	c = I
	goto a
de:
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+316)))
	gO = gN & 254
	*(*uint8)(unsafe.Add(a, uint32(l5)+316)) = uint8(gO)
	c = I
	goto a
dc:
	bL = I
	goto dd
c0:
	J = 0
	goto c1
c3:
	bQ = -1
	goto c4
M:
	if r <= h {
		aj = r
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+44)) = h
	aj = h
dr:
	if -1 < aj {
		bS = aj
		goto c8
	}
	goto c7
da:
	*(*int32)(unsafe.Add(a, uint32(l))) = bT
	ak = 0
	if bU&4096 == ak {
		bV = ak
		goto ds
	}
	gT = *(*int32)(unsafe.Add(a, uint32(l5)+48))
	bV = gT
ds:
	*(*int32)(unsafe.Add(a, uint32(l5)+32)) = bV
	c = ak
	goto a
cQ:
	L = 0
	goto cR
cT:
	b0 = -1
	goto cU
cP:
	b9 = gX & 2147483647
	ca = -1
	g4 = *(*int32)(unsafe.Add(a, uint32(l5)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = g4
	cb = *(*int32)(unsafe.Add(a, uint32(l5)+44))
	if ca < cb {
		cc = cb
		goto dt
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(l5)+20))
	cc = g5
dt:
	if uint32(b9+ca) < 2147483646 {
		goto du
	}
	cd = 1
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = cc
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+113)))
	if g6&16 == 0 {
		goto dw
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l5)+52))
	if -1 < ce {
		cf = ce
		goto dx
	}
dw:
	g7 = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	cf = g7
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = cf
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j3
	ar = 0
	fn60(m, l5, b+304, ar, ar-cd)
	a = m.M
	c = ar
	goto a
N:
	u = b2i32(aq < b8)
	goto k
K:
	g3 = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	b8 = g3
	goto N
cO:
	g2 = *(*int32)(unsafe.Add(a, uint32(l5)+48))
	if aq < g2 {
		u = ap
		goto k
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l5)+52))
	if -1 < b7 {
		b8 = b7
		goto N
	}
	goto K
du:
	cd = b9
	goto dv
cL:
	cm = g8 & 2147483647
	cn = -1
	he = *(*int32)(unsafe.Add(a, uint32(l5)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = he
	co = *(*int32)(unsafe.Add(a, uint32(l5)+44))
	if cn < co {
		cp = co
		goto dy
	}
	hf = *(*int32)(unsafe.Add(a, uint32(l5)+20))
	cp = hf
dy:
	if uint32(cm+cn) < 2147483646 {
		goto dz
	}
	cq = 1
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = cp
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+113)))
	if hg&16 == 0 {
		goto dB
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l5)+52))
	if -1 < cr {
		cs = cr
		goto dC
	}
dB:
	hh = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	cs = hh
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = cs
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j5
	ct = 0
	fn60(m, l5, b+320, ct, cq)
	a = m.M
	c = ct
	goto a
O:
	v = b2i32(at < cl)
	goto j
J:
	hd = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	cl = hd
	goto O
cK:
	hc = *(*int32)(unsafe.Add(a, uint32(l5)+48))
	if at < hc {
		v = as
		goto j
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l5)+52))
	if -1 < ck {
		cl = ck
		goto O
	}
	goto J
dz:
	cq = cm
	goto dA
l:
	f = 0
	goto b
cF:
	cy = cx
	goto cG
cE:
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = 0
	cH = b + 336
	hw = fn57(m, l5, 2, cH)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = 3
	hx = fn57(m, l5, 7, cH)
	a = m.M
	c = j
	goto a
cD:
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = 1
	cG = b + 336
	hu = fn57(m, l5, 2, cG)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = 3
	hv = fn57(m, l5, 7, cG)
	a = m.M
	c = j
	goto a
cC:
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = 0
	cF = b + 336
	hs = fn57(m, l5, 2, cF)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = 2
	ht = fn57(m, l5, 7, cF)
	a = m.M
	c = j
	goto a
cB:
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = 1
	cE = b + 336
	hq = fn57(m, l5, 2, cE)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = 2
	hr = fn57(m, l5, 7, cE)
	a = m.M
	c = j
	goto a
cA:
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = 0
	cD = b + 336
	ho = fn57(m, l5, 2, cD)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = 1
	hp = fn57(m, l5, 7, cD)
	a = m.M
	c = j
	goto a
cz:
	gB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gB
	cC = b + 336
	hm = fn57(m, l5, 2, cC)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gB
	hn = fn57(m, l5, 7, cC)
	a = m.M
	c = j
	goto a
cx:
	cB = 1
	goto cy
I:
	hz = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+112)))
	hA = int32(int64(hz&cL) | int64(int32(0)<<(uint(cM)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l5)+112)) = uint16(hA)
	goto cv
cu:
	cL = 65519
	cM = 4
	goto I
cs:
	cP = cO
	goto ct
cq:
	cS = cR
	goto cr
H:
	hE = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+112)))
	hF = int32(int64(hE&cW) | int64(int32(1)<<(uint(cX)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l5)+112)) = uint16(hF)
	goto cp
co:
	cW = 65519
	cX = 4
	goto H
cn:
	c0 = int32(1) << (uint(au) % 32)
	if c0&22 != 0 {
		c = N
		goto a
	}
	if c0&40 != 0 {
		goto dD
	}
	hH = *(*int32)(unsafe.Add(a, uint32(l5)+56))
	c1 = hH + e>>3
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	hJ = hI & i32_rotl(int32(-2), e&7)
	*(*uint8)(unsafe.Add(a, uint32(c1))) = uint8(hJ)
	c = N
	goto a
cl:
	au = N
	goto cm
dD:
	hK = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	if hK < 1 {
		c = N
		goto a
	}
	c2 = 0
	O = c2
dE:
	hL = *(*int32)(unsafe.Add(a, uint32(l5)+56))
	c3 = hL + int32(uint32(O)>>3)
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	hN = hM & i32_rotl(int32(-2), O&7)
	*(*uint8)(unsafe.Add(a, uint32(c3))) = uint8(hN)
	c4 = O + 1
	hO = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	if c4 < hO {
		O = c4
		goto dE
	}
	c = c2
	goto a
cf:
	av = c5
	goto cg
ci:
	da = 0
	goto cj
cd:
	dg = df
	goto ce
ca:
	ax = dh
	goto cb
n:
	dl = 0
	hY = *(*int32)(unsafe.Add(a, uint32(l5)))
	fn86(m, hY, 155, 66774, dl)
	a = m.M
	c = dl
	goto a
b1:
	dn = az
	goto b2
b3:
	P = int32(uint32(dn) >> (uint(do) % 32))
	goto b4
b5:
	dq = dp
	goto b6
b7:
	ds = dr
	goto b8
bZ:
	dC = dB
	goto b0
bX:
	dF = aH
	goto bY
bU:
	dH = dG
	goto bV
bR:
	dM = dL
	goto bS
D:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = dQ
	goto E
bT:
	dN = 2
	if dN < R {
		goto dF
	}
	dO = dN
dG:
	dP = int32(uint32(dO) >> 1)
	if aK <= dP {
		goto E
	}
	dQ = dP
	goto D
dF:
	dO = R
	goto dG
bM:
	dW = dS
	goto bN
bO:
	ip = *(*int32)(unsafe.Add(a, uint32(l5)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = ip
	dX = *(*int32)(unsafe.Add(a, uint32(l5)+52))
	if -1 < dX {
		dY = dX
		goto bQ
	}
	goto bP
bG:
	d3 = dZ
	goto bH
bI:
	iv = *(*int32)(unsafe.Add(a, uint32(l5)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = iv
	d4 = *(*int32)(unsafe.Add(a, uint32(l5)+52))
	if -1 < d4 {
		d5 = d4
		goto bK
	}
	goto bJ
bE:
	ed = ix & 2147483647
	if uint32(ed+-1) < 2147483646 {
		goto dH
	}
	ee = 1
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = d + 1
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+113)))
	if iD&16 == 0 {
		goto dJ
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l5)+52))
	if -1 < ef {
		aP = ef
		goto P
	}
	iE = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	aP = iE
P:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = aP
	kd = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ke
	ek = 0
	fn60(m, l5, b+168, ek, ee)
	a = m.M
	c = ek
	goto a
Q:
	x = b2i32(aN < ec)
	goto i
C:
	iC = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	ec = iC
	goto Q
bD:
	iB = *(*int32)(unsafe.Add(a, uint32(l5)+48))
	if aN < iB {
		x = aM
		goto i
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l5)+52))
	if -1 < eb {
		ec = eb
		goto Q
	}
	goto C
dH:
	ee = ed
	goto dI
dJ:
	aO = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	eg = 2
	if eg < aO {
		goto dK
	}
	eh = eg
dL:
	ei = 1
	iF = *(*int32)(unsafe.Add(a, uint32(l5)+68))
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(iF+d<<2))))
	if iG&ei != 0 {
		goto dM
	}
	ej = aO
dN:
	aP = ej
	goto P
dK:
	eh = aO
	goto dL
dM:
	ej = int32(uint32(eh) >> (uint(ei) % 32))
	goto dN
bB:
	er = iH & 2147483647
	es = -1
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = d
	et = *(*int32)(unsafe.Add(a, uint32(l5)+44))
	if es < et {
		eu = et
		goto dO
	}
	iN = *(*int32)(unsafe.Add(a, uint32(l5)+20))
	eu = iN
dO:
	if uint32(er+es) < 2147483646 {
		goto dP
	}
	ev = 1
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = eu
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+113)))
	if iO&16 != 0 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 0
dS:
	iQ = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	ex = iQ
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = ex
	kf = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = kg
	ey = 0
	fn60(m, l5, b+152, ev, ey)
	a = m.M
	c = ey
	goto a
R:
	y = b2i32(aR < eq)
	goto h
B:
	iM = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	eq = iM
	goto R
bA:
	iL = *(*int32)(unsafe.Add(a, uint32(l5)+48))
	if aR < iL {
		y = aQ
		goto h
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l5)+52))
	if -1 < ep {
		eq = ep
		goto R
	}
	goto B
dP:
	ev = er
	goto dQ
dR:
	iP = *(*int32)(unsafe.Add(a, uint32(l5)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = iP
	ew = *(*int32)(unsafe.Add(a, uint32(l5)+52))
	if -1 < ew {
		ex = ew
		goto dT
	}
	goto dS
by:
	eF = iR & 2147483647
	eG = -1
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = d
	eH = *(*int32)(unsafe.Add(a, uint32(l5)+44))
	if eG < eH {
		eI = eH
		goto dU
	}
	iX = *(*int32)(unsafe.Add(a, uint32(l5)+20))
	eI = iX
dU:
	if uint32(eF+eG) < 2147483646 {
		goto dV
	}
	eJ = 1
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = eI
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+113)))
	if iY&16 != 0 {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 0
dY:
	i0 = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	eL = i0
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = eL
	kh = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ki
	aU = 0
	fn60(m, l5, b+136, aU-eJ, aU)
	a = m.M
	c = aU
	goto a
S:
	z = b2i32(aT < eE)
	goto g
A:
	iW = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	eE = iW
	goto S
bx:
	iV = *(*int32)(unsafe.Add(a, uint32(l5)+48))
	if aT < iV {
		z = aS
		goto g
	}
	eD = *(*int32)(unsafe.Add(a, uint32(l5)+52))
	if -1 < eD {
		eE = eD
		goto S
	}
	goto A
dV:
	eJ = eF
	goto dW
dX:
	iZ = *(*int32)(unsafe.Add(a, uint32(l5)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = iZ
	eK = *(*int32)(unsafe.Add(a, uint32(l5)+52))
	if -1 < eK {
		eL = eK
		goto dZ
	}
	goto dY
p:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = S
	eX = 0
	if S <= aX {
		c = eX
		goto a
	}
	kj = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kk
	fn55(m, l5, b+120, b2i32(k == 63))
	a = m.M
	c = eX
	goto a
bv:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = eS
	aW = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	eT = 2
	if eT < aW {
		goto d0
	}
	eU = eT
d1:
	eV = 1
	i4 = *(*int32)(unsafe.Add(a, uint32(l5)+68))
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(i4+d<<2))))
	if i5&eV != 0 {
		goto d2
	}
	eW = aW
d3:
	S = eW
	aX = eS
	goto p
bu:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = eR
	S = e + 1
	aX = eR
	goto p
z:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = e
	aV = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	eN = 2
	if eN < aV {
		goto d4
	}
	eO = eN
d5:
	eP = 1
	i2 = *(*int32)(unsafe.Add(a, uint32(l5)+68))
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(i2+d<<2))))
	if i3&eP != 0 {
		goto d6
	}
	eQ = aV
d7:
	S = eQ
	aX = e
	goto p
d4:
	eO = aV
	goto d5
d6:
	eQ = int32(uint32(eO) >> (uint(eP) % 32))
	goto d7
d0:
	eU = aW
	goto d1
d2:
	eW = int32(uint32(eU) >> (uint(eV) % 32))
	goto d3
br:
	fm = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if fm == 0 {
		c = T
		goto a
	}
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+44))
	if fn == 0 {
		c = T
		goto a
	}
	jp = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	jq = m.t0[fn].(func(*Module, int32) int32)(m, jp)
	a = m.M
	if jq == 0 {
		c = T
		goto a
	}
	f = 1
	goto b
bq:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(l5)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = a7
	jj = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = jj
	if a7 < 1 {
		goto d8
	}
	fg = 0
	a8 = fg
	W = fg
d9:
	a9 = *(*int32)(unsafe.Add(a, uint32(l5)+68))
	fh = a9 + W
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = fi
	jk = fi & 248
	*(*uint8)(unsafe.Add(a, uint32(b)+360)) = uint8(jk)
	fj = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if fj == 0 {
		ba = a9
		goto T
	}
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+40))
	if fk == 0 {
		ba = a9
		goto T
	}
	jl = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	jm = m.t0[fk].(func(*Module, int32, int32, int32, int32) int32)(m, a8, b+360, fh, jl)
	a = m.M
	jn = *(*int32)(unsafe.Add(a, uint32(l5)+68))
	ba = jn
T:
	jo = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(ba+W))) = jo
	fl = a8 + 1
	if a7 != fl {
		a8 = fl
		W = W + 4
		goto d9
	}
d8:
	kt = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ku
	fn55(m, l5, b+104, A)
	a = m.M
	c = a6
	goto a
bp:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = e6
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = e7
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = d
	if d < 1 {
		goto ea
	}
	e8 = 0
	a3 = e8
	V = e8
eb:
	a4 = *(*int32)(unsafe.Add(a, uint32(l5)+68))
	e9 = a4 + V
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = fa
	jd = fa & 248
	*(*uint8)(unsafe.Add(a, uint32(b)+360)) = uint8(jd)
	fb = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if fb == 0 {
		a5 = a4
		goto U
	}
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+40))
	if fc == 0 {
		a5 = a4
		goto U
	}
	je = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	jf = m.t0[fc].(func(*Module, int32, int32, int32, int32) int32)(m, a3, b+360, e9, je)
	a = m.M
	jg = *(*int32)(unsafe.Add(a, uint32(l5)+68))
	a5 = jg
U:
	jh = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(a5+V))) = jh
	fd = a3 + 1
	if d != fd {
		a3 = fd
		V = V + 4
		goto eb
	}
ea:
	if e7 <= 0 {
		goto ec
	}
	kp = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kq
	fn55(m, l5, b+88, A)
	a = m.M
ec:
	ji = *(*int32)(unsafe.Add(a, uint32(l5)+32))
	fe = 1
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = ji + fe
	ff = *(*int32)(unsafe.Add(a, uint32(l5)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ff
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = ff + fe
	kr = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ks
	fn55(m, l5, b+72, A)
	a = m.M
	c = 0
	goto a
bf:
	fp = fo
	goto bg
ed:
	jw = *(*int32)(unsafe.Add(a, uint32(l5)+56))
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(jw+X>>3))))
	fv = fq - int32(uint32(jx)>>(uint(X&7)%32))&1
	if fv != 0 {
		fq = fv
		bb = X
		goto bh
	}
	goto bn
bm:
	X = bb + 1
	*(*int32)(unsafe.Add(a, uint32(l5)+32)) = X
	goto ed
bi:
	fs = bc
	goto bj
bk:
	fu = int32(uint32(fs) >> (uint(ft) % 32))
	goto bl
a9:
	bd = fw
	goto ba
bc:
	fB = 0
	goto bd
a7:
	fI = bf
	goto a8
a5:
	fK = fJ
	goto a6
a3:
	fM = fL
	goto a4
a1:
	fP = fO
	goto a2
aZ:
	fS = fR
	goto a0
aX:
	fV = fU
	goto aY
aW:
	f2 = jI & 2147483647
	if uint32(f2+-1) < 2147483646 {
		goto ee
	}
	f3 = 1
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = d + 1
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+113)))
	if jO&16 == 0 {
		goto eg
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(l5)+52))
	if -1 < f4 {
		bj = f4
		goto V
	}
	jP = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	bj = jP
V:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = bj
	kv = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = kw
	bk = 0
	fn60(m, l5, b+24, bk, bk-f3)
	a = m.M
	c = bk
	goto a
W:
	C = b2i32(bh < f1)
	goto e
x:
	jN = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	f1 = jN
	goto W
aV:
	jM = *(*int32)(unsafe.Add(a, uint32(l5)+48))
	if bh < jM {
		C = bg
		goto e
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(l5)+52))
	if -1 < f0 {
		f1 = f0
		goto W
	}
	goto x
ee:
	f3 = f2
	goto ef
eg:
	bi = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	f5 = 2
	if f5 < bi {
		goto eh
	}
	f6 = f5
ei:
	f7 = 1
	jQ = *(*int32)(unsafe.Add(a, uint32(l5)+68))
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(jQ+d<<2))))
	if jR&f7 != 0 {
		goto ej
	}
	f8 = bi
ek:
	bj = f8
	goto V
eh:
	f6 = bi
	goto ei
ej:
	f8 = int32(uint32(f6) >> (uint(f7) % 32))
	goto ek
aQ:
	bm = l1
	ge = l2
el:
	jT = *(*int32)(unsafe.Add(a, uint32(bm)))
	gf = 2147483647
	gg = jT & gf
	if gg == gf {
		goto em
	}
	fn69(m, l5, gg, 0)
	a = m.M
em:
	gh = ge + -1
	if gh != 0 {
		bm = bm + 4
		ge = gh
		goto el
	}
	c = 0
	goto a
X:
	*(*int32)(unsafe.Add(a, uint32(l5)+32)) = bv
	p = bv
	q = gx
	goto d
aI:
	if -1 < Y {
		bu = Y
		goto en
	}
	gn = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = gn
	bu = gn
en:
	gp = *(*int32)(unsafe.Add(a, uint32(l5)+20))
	if bu < gp {
		F = bu
		goto eo
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gq
	F = gq
eo:
	gr = *(*int32)(unsafe.Add(a, uint32(l5)+32))
	if -1 < gr {
		G = gr
		goto ep
	}
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(l5)+32)) = gs
	G = gs
ep:
	aa = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	jW = *(*int32)(unsafe.Add(a, uint32(l5)+68))
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(jW+F<<2))))
	if jX&1 != 0 {
		goto eq
	}
	if aa <= G {
		gw = aa
		goto Y
	}
	p = G
	q = F
	goto d
v:
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gk
	o = gk
	goto w
aK:
	gi = *(*int32)(unsafe.Add(a, uint32(l5)+20))
	if D < gi {
		o = D
		goto w
	}
	gj = gi
	goto v
m:
	bv = bt + -1
	gx = o
	goto X
aL:
	br = *(*int32)(unsafe.Add(a, uint32(l5)+48))
	if br <= Z {
		E = Z
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+32)) = br
	E = br
er:
	bs = *(*int32)(unsafe.Add(a, uint32(l5)+52))
	if -1 < bs {
		goto es
	}
	jU = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	if E < jU {
		p = E
		q = o
		goto d
	}
	jV = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	bt = jV
	goto m
es:
	if E < bs {
		p = E
		q = o
		goto d
	}
	bt = bs
	goto m
Y:
	bv = gw + -1
	gx = F
	goto X
eq:
	gt = 2
	if gt < aa {
		goto et
	}
	gu = gt
eu:
	gv = int32(uint32(gu) >> 1)
	if uint32(G) < uint32(gv) {
		p = G
		q = F
		goto d
	}
	gw = gv
	goto Y
et:
	gu = aa
	goto eu
}
func fn65(m *Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, g, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, d, x, b, y, e int32
	f = m.g0
	c = f - 32
	m.g0 = c
	switch l1 + -1000 {
	case 0:
		goto c
	case 1, 7, 8, 9, 10, 11, 12, 13, 14, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46:
		goto b
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	case 6:
		goto h
	case 15:
		goto i
	case 47:
		goto j
	default:
	}
	switch l1 + -1 {
	case 0:
		goto k
	case 1, 2, 3, 7, 8, 9, 10, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67:
		goto b
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	case 11:
		goto o
	case 24:
		goto p
	case 68:
		goto q
	default:
	}
	if l1 == 2004 {
		goto r
	}
b:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	fn86(m, v, 155, 66657, c)
	a = m.M
s:
	m.g0 = c + 32
	return
a:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		goto t
	}
	e = 2
u:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	fn86(m, y, 155, 66657, c+16)
	a = m.M
	goto s
r:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+112)))
	b = int32(uint32(x)>>13) & 1
	goto a
k:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+112)))
	d = 1
	b = int32(uint32(w)>>(uint(d)%32)) & d
	goto a
j:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+112)))
	b = int32(uint32(u)>>9) & 1
	goto a
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	b = b2i32(t == 3)
	goto a
h:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	b = b2i32(s == 2)
	goto a
g:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	b = b2i32(r == 1)
	goto a
f:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+112)))
	b = int32(uint32(q)>>14) & 1
	goto a
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	b = b2i32(p == 5)
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	b = b2i32(o == 3)
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	b = b2i32(n == 1)
	goto a
q:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+112)))
	b = int32(uint32(l)>>12) & 1
	goto a
p:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+112)))
	b = int32(uint32(k)>>5) & 1
	goto a
o:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+112)))
	b = int32(uint32(j)>>6) & 1
	goto a
n:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+112)))
	b = int32(uint32(i)>>2) & 1
	goto a
m:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+112)))
	b = int32(uint32(h)>>10) & 1
	goto a
l:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+112)))
	b = int32(uint32(g)>>11) & 1
	goto a
t:
	e = 1
	goto u
}
func fn66(m *Module, l0 int32) int32 {
	a := m.M
	var c, e, k, f, l, g, d, n, h, o, i, p, j, b int32
	c = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e < k {
		b = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if -1 < f {
		g = f
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = l
d:
	if g <= e {
		b = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+113)))
	if n&16 != 0 {
		goto e
	}
	h = 0
	if h <= d {
		goto b
	}
	b = h
a:
	return b
c:
	b = b2i32(d < j)
	goto a
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = p
	goto c
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if d < o {
		b = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if -1 < i {
		j = i
		goto c
	}
	goto b
	goto b
}
func fn67(m *Module, l0 int32, l1 int32, l2 int32) {
	c := m.M
	var a, b, d, e int32
	switch l1 + -4 {
	case 0:
		a = 65527
		b = 3
		goto a
	default:
	case 16:
		goto b
	}
c:
	return
a:
	d = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+112)))
	e = int32(int64(d&a) | int64(l2<<(uint(b)%32)))
	*(*uint16)(unsafe.Add(c, uint32(l0)+112)) = uint16(e)
	goto c
b:
	a = 65519
	b = 4
	goto a
}
func fn68(m *Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, e, b, d, f, g, h, o, p, q, i, j, k, c, r, s int32
	var l int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	e = l1
	b = n
d:
	if l2 < 1 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	f = 2
	if f < d {
		goto f
	}
	g = f
g:
	h = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(o+p<<2))))
	if q&h != 0 {
		goto h
	}
	i = d
i:
	if b < i+-1 {
		j = 1
		goto a
	}
b:
	return
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r+c>>3))))
	l = e - int32(uint32(s)>>(uint(c&7)%32))&1
	if l != 0 {
		e = l
		b = c
		goto d
	}
	goto b
a:
	k = b + j
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = k
	c = k
	goto c
e:
	if -1 < l2 {
		c = b
		goto c
	}
	if b < 1 {
		goto b
	}
	j = -1
	goto a
f:
	g = d
	goto g
h:
	i = int32(uint32(g) >> (uint(h) % 32))
	goto i
}
func fn69(m *Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Z, b, aa, ab, s, t, u, ac, ad, ae, g, af, ag, h, ah, v int32
	var i, j, w, ai, e, k, x, y, z, aj, ak, al, am, A, B, C int32
	var an, ao, ap, l, aq, ar, D, E, F, as, at, au, n, av, aw, ax int32
	var ay, az, G, f, o, p, H, I, aA, J, K, aB, aC, aD, q, aE int32
	var L, aF, N, O, c, P, Q, R, aG, aH, aI, d, S, T, U, V int32
	var W, aJ, aK, aL, aM, X, Y, aN, aO, aP, aQ int32
	var r, aR, aS int64
	_, _, _, _, _ = ak, aC, aK, aN, aO
	Z = m.g0
	b = Z - 32
	m.g0 = b
	switch l1 + -1000 {
	case 0, 2, 3:
		goto k
	case 1, 7, 8, 9, 10, 11, 12, 13, 14, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46:
		goto a
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	case 15:
		goto o
	case 47:
		goto p
	case 48:
		goto q
	case 49:
		goto r
	default:
	}
	switch l1 + -1 {
	case 0:
		goto s
	case 1, 2, 3, 7, 8, 9, 10, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67:
		goto a
	case 4:
		goto t
	case 5:
		goto u
	case 6:
		goto v
	case 11:
		goto w
	case 24:
		goto x
	case 68:
		goto y
	default:
	}
	if l1 != 2004 {
		goto a
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+112)))
	aQ = aP&57343 | l2<<13
	*(*uint16)(unsafe.Add(a, uint32(l0)+112)) = uint16(aQ)
a:
	m.g0 = b + 32
	return
r:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	aO = fn57(m, l0, 3, b+24)
	a = m.M
	fn63(m, l0, l2)
	a = m.M
	goto a
q:
	fn63(m, l0, l2)
	a = m.M
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	aN = fn57(m, l0, 3, b+24)
	a = m.M
	goto a
o:
	if l2 != 0 {
		goto z
	}
	Y = 0
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = Y
	goto a
n:
	if l2 != 0 {
		goto B
	}
	X = 0
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = X
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l2
	goto a
l:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if V == U {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(V)+28))
	if W == 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aK = m.t0[W].(func(*Module, int32, int32, int32) int32)(m, 9, b+24, aJ)
	a = m.M
b:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+112)))
	aM = aL&49151 | l2<<14
	*(*uint16)(unsafe.Add(a, uint32(l0)+112)) = uint16(aM)
	goto a
k:
	N = 0
	if l2 == N {
		c = N
		goto c
	}
	if l1 == 1000 {
		c = 1
		goto c
	}
	if l1 == 1002 {
		goto D
	}
	O = 3
E:
	c = O
c:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if Q == P {
		d = c
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	if R == 0 {
		d = c
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aH = m.t0[R].(func(*Module, int32, int32, int32) int32)(m, 8, b+24, aG)
	a = m.M
	if aH == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d = aI
d:
	S = b2i32(d != 0)
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = S
	switch d + -2 {
	case 0:
		T = d
		goto e
	case 1:
		goto F
	default:
		goto a
	}
y:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+112)))
	ay = ax&61439 | l2<<12
	*(*uint16)(unsafe.Add(a, uint32(l0)+112)) = uint16(ay)
	if l2 == 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if az < 1 {
		goto a
	}
	G = 0
	f = G
	o = G
G:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	H = p + f
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	aA = I & 248
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(aA)
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if J == 0 {
		q = p
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)+40))
	if K == 0 {
		q = p
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aC = m.t0[K].(func(*Module, int32, int32, int32, int32) int32)(m, o, b+24, H, aB)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	q = aD
f:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(q+f))) = aE
	L = o + 1
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if L < aF {
		f = f + 4
		o = L
		goto G
	}
	goto a
x:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if E == D {
		n = l2
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+28))
	if F == 0 {
		n = l2
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	at = m.t0[F].(func(*Module, int32, int32, int32) int32)(m, 1, b+24, as)
	a = m.M
	if at == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+24))
	n = au
g:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+112)))
	aw = n<<5&32 | av&65503
	*(*uint16)(unsafe.Add(a, uint32(l0)+112)) = uint16(aw)
	goto a
w:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if B == A {
		l = l2
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)+28))
	if C == 0 {
		l = l2
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ao = m.t0[C].(func(*Module, int32, int32, int32) int32)(m, 2, b+24, an)
	a = m.M
	if ao == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+24))
	l = ap
h:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+112)))
	ar = l<<6&64 | aq&65471
	*(*uint16)(unsafe.Add(a, uint32(l0)+112)) = uint16(ar)
	goto a
v:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+112)))
	am = al&65531 | l2<<2
	*(*uint16)(unsafe.Add(a, uint32(l0)+112)) = uint16(am)
	goto a
u:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+112)))
	ah = h&64511 | l2<<10
	*(*uint16)(unsafe.Add(a, uint32(l0)+112)) = uint16(ah)
	r = *(*int64)(unsafe.Add(a, uint32(l0)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	v = l0 + 28
	if l2 != 0 {
		goto H
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = i
	e = i
	k = i
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	if e != i32_wrap_i64(int64(uint64(r)>>32)) {
		goto I
	}
	if k == i32_wrap_i64(r) {
		goto a
	}
I:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if y == x {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if z == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aR = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aS
	ak = m.t0[z].(func(*Module, int32, int32, int32, int32) int32)(m, b+16, b+8, int32(uint32(h)>>5)&1, aj)
	a = m.M
	goto a
t:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if t == s {
		g = l2
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+28))
	if u == 0 {
		g = l2
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ad = m.t0[u].(func(*Module, int32, int32, int32) int32)(m, 6, b+24, ac)
	a = m.M
	if ad == 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = ae
j:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+112)))
	ag = g<<11&2048 | af&63487
	*(*uint16)(unsafe.Add(a, uint32(l0)+112)) = uint16(ag)
	goto a
s:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+112)))
	ab = aa&65533 | l2<<1
	*(*uint16)(unsafe.Add(a, uint32(l0)+112)) = uint16(ab)
	goto a
H:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = j
	w = 0
	if h&4096 == w {
		e = w
		k = j
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	e = ai
	k = j
	goto i
D:
	O = 2
	goto E
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = T | S
	goto a
F:
	T = 4
	goto e
B:
	X = 2
	goto C
z:
	Y = 3
	goto A
}
func fn70(m *Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aP, b, I, V, aQ, aR, W, X, Y, aS, aT, Z, aa, aU, aV, ab int32
	var ac, aW, aX, ad, ae, aY, aZ, e, A, n, a0, J, B, K, af, r int32
	var C, a1, ag, a2, a3, a4, a5, ah, a6, a7, ai, aj, a8, s, ak, al int32
	var L, N, am, an, a9, ba, bb, ao, O, bc, bd, ap, be, bf, bg, bh int32
	var P, aq, bi, Q, ar, D, E, bj, bk, o, t, p, d, f, u, h int32
	var bl, as, R, bm, bn, v, w, F, G, H, bo, at, au, av, aw, bp int32
	var bq, ax, br, bs, bt, x, S, ay, az, aA, aB, aC, bu, bv, aD, aE int32
	var i, y, g, z, j, k, aF, aG, aH, aI, aJ, bw, aK, bx, by, bz int32
	var bA, bB, bC, bD, aL, bE, aM, T, aN, q, l, c int32
	var U, bF, bG, bH, bI, aO, bJ int64
	_, _, _, _, _, _, _, _ = aR, aT, aV, aX, bb, bg, bt, bB
	aP = m.g0
	b = aP - 48
	m.g0 = b
	switch l0 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	default:
	}
	if l0 == 52 {
		goto s
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if ad == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if ae == 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bH
	aZ = m.t0[ae].(func(*Module, int32, int32, int32) int32)(m, l0, b, aY)
	a = m.M
	if aZ != 0 {
		c = 1
		goto a
	}
g:
	c = 0
a:
	m.g0 = b + 48
	return c
r:
	bG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bG
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if ab == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	if ac == 0 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aX = m.t0[ac].(func(*Module, int32, int32, int32) int32)(m, 4, b+40, aW)
	a = m.M
h:
	c = 1
	goto a
q:
	bF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bF
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if Z == 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	if aa == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aV = m.t0[aa].(func(*Module, int32, int32, int32) int32)(m, 5, b+40, aU)
	a = m.M
i:
	c = 1
	goto a
p:
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	I = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if I == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(I)+28))
	if V != 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	X = I
u:
	Y = *(*int32)(unsafe.Add(a, uint32(X)+28))
	if Y == 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aT = m.t0[Y].(func(*Module, int32, int32, int32) int32)(m, 4, b+40, aS)
	a = m.M
f:
	c = 1
	goto a
t:
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aR = m.t0[V].(func(*Module, int32, int32, int32) int32)(m, 5, b+40, aQ)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	if W == 0 {
		goto f
	}
	X = W
	goto u
s:
	e = 1
	A = *(*int32)(unsafe.Add(a, uint32(l2)+356))
	if A == 0 {
		c = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if n&1073741824 != 0 {
		goto v
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+346)))
	B = a0
w:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = n & 1073741823
	if af == 0 {
		goto j
	}
	if B&255 != 0 {
		goto j
	}
	r = n
	C = K
x:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ag = a1 + -48
	switch ag {
	case 0, 1, 2, 3, 4, 5, 6, 7:
		goto y
	default:
	case 11:
		goto z
	case 51:
		goto A
	case 64:
		goto B
	case 65:
		goto C
	case 67:
		goto D
	}
E:
	ak = (r + -1) & 1073741823
	al = ak | r&-1073741824
	if ak != 0 {
		r = al
		C = C + 1
		goto x
	}
	L = al
	N = 0
k:
	if -1 < L {
		c = e
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(A)))
	if am == 0 {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if N&255 == 4 {
		goto F
	}
	an = -1073741824
G:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)+360))
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+344)))
	bI = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bI
	bb = m.t0[am].(func(*Module, int32, int32, int32) int32)(m, ba, b+8, a9)
	a = m.M
	c = e
	goto a
v:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+346)) = uint8(J)
	*(*uint16)(unsafe.Add(a, uint32(l2)+344)) = uint16(J)
	B = J
	goto w
l:
	bi = *(*int32)(unsafe.Add(a, uint32(A)))
	if bi == 0 {
		c = e
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+348))
	if Q != 0 {
		goto H
	}
	ar = 0
	D = ar
	E = ar
I:
	bj = *(*int32)(unsafe.Add(a, uint32(l2)+368))
	if uint32(bj) < 3 {
		q = D
		l = E
		goto b
	}
	if P&1073741823 == 0 {
		q = D
		l = E
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l2)+364))
	o = P
	t = aq
	p = 0
	d = bk
	f = D
	u = E
J:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if h != 61 {
		goto K
	}
	switch u + -2 {
	case 0:
		goto L
	case 1:
		goto M
	default:
		v = p
		w = d
	}
m:
	F = 0
	if o&1073741823 == F {
		i = o
		y = t
		g = v
		z = w
		j = f
		k = F
		goto d
	}
	G = o
	H = t
N:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bo != 61 {
		i = G
		y = H
		g = v
		z = w
		j = f
		k = F
		goto d
	}
	at = (G + -1) & 1073741823
	au = at | G&-1073741824
	av = H + 1
	if at != 0 {
		G = au
		H = av
		goto N
	}
	i = au
	y = av
	g = v
	z = w
	j = f
	k = F
d:
	aF = i & 1073741823
	if aF == 0 {
		goto O
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+368))
	if 2 < uint32(aG-g) {
		aM = aG
		T = g
		aN = z
		goto P
	}
O:
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+364))
	if g == 0 {
		aL = aH
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH
	aI = -2147483648
	if i&-1073741825 == aI {
		goto R
	}
	aJ = 0
S:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+346)))
	if bw == 3 {
		goto T
	}
	aK = 0
U:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g&1073741823 | aJ | aK
	bx = *(*int32)(unsafe.Add(a, uint32(l2)+360))
	by = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+344)))
	bz = *(*int32)(unsafe.Add(a, uint32(l2)+356))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bJ
	bB = m.t0[bA].(func(*Module, int32, int32, int32) int32)(m, by, b+16, bx)
	a = m.M
	bC = 4
	*(*uint8)(unsafe.Add(a, uint32(l2)+346)) = uint8(bC)
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+364))
	aL = bD
Q:
	bE = *(*int32)(unsafe.Add(a, uint32(l2)+368))
	aM = bE
	T = 0
	aN = aL
P:
	if aF == 0 {
		q = j
		l = k
		goto b
	}
	if 2 < uint32(aM-T) {
		o = i
		t = y
		p = T
		d = aN
		f = j
		u = k
		goto J
	}
	q = j
	l = k
b:
	if l == 0 {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+348)) = l<<24 | q
	c = e
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(l2)+348)) = 0
	bh = 3
	*(*uint8)(unsafe.Add(a, uint32(l2)+346)) = uint8(bh)
	P = ao
	aq = O
	goto l
n:
	ap = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if ap == 0 {
		c = e
		goto a
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+344)))
	bf = *(*int32)(unsafe.Add(a, uint32(l2)+360))
	bg = m.t0[ap].(func(*Module, int32, int32) int32)(m, be, bf)
	a = m.M
	c = e
	goto a
o:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bc != 63 {
		goto V
	}
	bd = 2
	*(*uint8)(unsafe.Add(a, uint32(l2)+346)) = uint8(bd)
	goto n
W:
	switch B&255 + -1 {
	case 0:
		ao = n
		O = K
		goto o
	case 1:
		goto n
	default:
		P = n
		aq = K
		goto l
	case 4:
		c = e
		goto a
	}
j:
	if af != 0 {
		goto W
	}
	L = n
	N = B
	goto k
c:
	*(*uint16)(unsafe.Add(a, uint32(l2)+344)) = uint16(s)
	goto E
A:
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+344)))
	s = a8 | 1
	goto c
z:
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+346)) = uint8(ah)
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+344)))
	if a6 != 0 {
		goto X
	}
	a7 = 24
	*(*uint16)(unsafe.Add(a, uint32(l2)+344)) = uint16(a7)
X:
	ai = (r + -1) & 1073741823
	aj = ai | r&-1073741824
	if ai == 0 {
		L = aj
		N = ah
		goto k
	}
	ao = aj
	O = C + 1
	goto o
y:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+344)))
	s = int32(int64(a5) | int64(int32(16)<<(uint(ag)%32)))
	goto c
D:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+344)))
	s = a4 | 8
	goto c
C:
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+344)))
	s = a3 | 4
	goto c
B:
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+344)))
	s = a2 | 2
	goto c
F:
	an = -2147483648
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(l2)+348)) = 0
	D = Q & 262143
	E = int32(uint32(Q) >> 24)
	goto I
K:
	aw = h + -65
	if uint32(aw&255) < 26 {
		x = aw
		goto e
	}
	if 25 < uint32((h+-97)&255) {
		goto Y
	}
	x = h + -71
e:
	S = f << 6
	ay = S | x&255
	az = (o+-1)&1073741823 | o&-1073741824
	aA = 1
	aB = t + aA
	aC = u + aA
	if aC != 4 {
		i = az
		y = aB
		g = p
		z = d
		j = ay
		k = aC
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(ay)
	bu = int32(uint32(S) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bu)
	bv = int32(uint32(S) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bv)
	aD = 3
	aE = 0
	i = az
	y = aB
	g = p + aD
	z = d + aD
	j = aE
	k = aE
	goto d
M:
	R = 2
	bm = int32(uint32(f) >> (uint(R) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bm)
	bn = int32(uint32(f) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bn)
	v = p + R
	w = d + R
	goto m
L:
	bl = int32(uint32(f) >> 4)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bl)
	as = 1
	v = p + as
	w = d + as
	goto m
Y:
	if !(9 < uint32((h+-48)&255)) {
		x = h + 4
		goto e
	}
	switch h + -43 {
	case 0:
		x = 62
		goto e
	default:
	case 4:
		goto Z
	}
	bp = 5
	*(*uint8)(unsafe.Add(a, uint32(l2)+346)) = uint8(bp)
	bq = *(*int32)(unsafe.Add(a, uint32(l2)+356))
	ax = *(*int32)(unsafe.Add(a, uint32(bq)))
	if ax == 0 {
		q = f
		l = u
		goto b
	}
	aO = -4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aO
	br = *(*int32)(unsafe.Add(a, uint32(l2)+360))
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+344)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aO
	bt = m.t0[ax].(func(*Module, int32, int32, int32) int32)(m, bs, b+24, br)
	a = m.M
	q = f
	l = u
	goto b
Z:
	x = 63
	goto e
R:
	aJ = aI
	goto S
T:
	aK = 1073741824
	goto U
}
func fn71(m *Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, b, a5, a6, k, F, i, ae, a7, a8, a9, j, af, G, ba, H int32
	var I, bb, J, K, ag, bc, l, n, ah, ai, d, bd, o, be, bf, aj int32
	var c, ak, al, am, bg, s, L, bh, t, N, bi, u, O, an, ao, bj int32
	var v, P, bk, w, Q, bl, x, R, bm, y, S, bn, z, T, ap, bo int32
	var A, aq, g, ar, p, as, B, bp, at, bq, br, e, au, q, av, C int32
	var bs, aw, bt, bu, h, ax, ay, r, bv, bw, bx, az, aA, by, aB, U int32
	var V, W, aC, X, Y, D, aD, bz, bA, aE, aF, aG, aH, bB, aI, Z int32
	var bC, aa, ab, aJ, E, aK, bD, bE, aL, aM, bF, aN, ac, bG, aO, bH int32
	var bI, aP, bJ, aQ, bK, aR, bL, bM, aS, aT, aU, bN, aV, aW, aX, aY int32
	var bO, aZ, ad, bP, a0, a1, a2, a3, bQ, bR, f int32
	var bS int64
	a4 = m.g0
	b = a4 - 160
	m.g0 = b
	if l1 != 2 {
		goto e
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if a5 != 36 {
		goto e
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if a6 != 113 {
		goto e
	}
	k = l3 + 344
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if i&1073741824 == 0 {
		goto j
	}
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	j = ae
f:
	af = 1073741823
	G = (i + -1) & af
	if i&af == 0 {
		l = j
		n = G
		goto b
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(k+j))) = uint8(ba)
	H = j + 1
	if H != 3 {
		goto k
	}
	l = 3
	n = G
b:
	ah = n | i&-1073741824
	ai = l
l:
	d = *(*int32)(unsafe.Add(a, uint32(l3)))
	bd = 0
	*(*uint8)(unsafe.Add(a, uint32(k+ai))) = uint8(bd)
	o = 1
	if -1 < ah {
		f = o
		goto a
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+344)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+346)))
	aj = be | bf<<16
	switch aj + -109 {
	case 0:
		goto m
	case 1, 2, 3, 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	default:
	}
	switch aj + -28960 {
	case 0:
		goto q
	default:
	case 2:
		goto r
	}
n:
	a1 = 1
	fn87(m, d, 144, a1, 66726, 0)
	a = m.M
	f = a1
a:
	m.g0 = b + 160
	return f
e:
	a2 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if a2 == 0 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	if a3 == 0 {
		goto g
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	bS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bS
	bR = m.t0[a3].(func(*Module, int32, int32, int32, int32) int32)(m, l0, l1, b+72, bQ)
	a = m.M
	if bR != 0 {
		f = 1
		goto a
	}
g:
	f = 0
	goto a
j:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if a7 == 0 {
		j = 0
		goto f
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+345)))
	if a8 == 0 {
		j = 1
		goto f
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+346)))
	if a9 != 0 {
		ah = i
		ai = 3
		goto l
	}
	j = 2
	goto f
k:
	I = (i + 1073741822) & 1073741823
	if G == 0 {
		l = H
		n = I
		goto b
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	*(*uint8)(unsafe.Add(a, uint32(k+H))) = uint8(bb)
	J = j + 2
	K = 3
	if J == K {
		l = K
		n = I
		goto b
	}
	ag = (i + 1073741821) & 1073741823
	if I == 0 {
		l = J
		n = ag
		goto b
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(F)+2)))
	*(*uint8)(unsafe.Add(a, uint32(k+J))) = uint8(bc)
	l = K
	n = ag
	goto b
r:
	ad = 1
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+316)))
	if bP&ad != 0 {
		goto s
	}
	a0 = 2
t:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a0
	fn87(m, d, 144, 1, 66730, b+64)
	a = m.M
	f = ad
	goto a
q:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+112)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aY)>>7)&3)+uint32(_consts[10]))))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bO + i32_extend16_s(aY<<9)>>15
	aZ = 1
	fn87(m, d, 144, aZ, 66738, b+48)
	a = m.M
	f = aZ
	goto a
p:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+113)))
	if bL&16 == 0 {
		aU = 1
		goto u
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	aS = bM + 1
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	if -1 < aT {
		aV = aS
		aW = aT
		goto v
	}
	aU = aS
u:
	bN = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	aV = aU
	aW = bN
v:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aV
	aX = 1
	fn87(m, d, 144, aX, 66695, b+32)
	a = m.M
	f = aX
	goto a
o:
	aP = 1
	bJ = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	if -1 < aQ {
		aR = aQ
		goto w
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	aR = bK
w:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bJ + aP
	fn87(m, d, 144, 1, 66705, b+16)
	a = m.M
	f = aP
	goto a
m:
	c = b + 80
	ak = 0
	al = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+236)))
	if al&1 == ak {
		s = ak
		L = al
		goto x
	}
	am = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+236)))
	s = am
	L = bg
x:
	if L&8 == 0 {
		t = s
		N = L
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c+s<<2))) = 3
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+236)))
	t = s + 1
	N = bh
y:
	if N&6 != 2 {
		u = t
		O = N
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c+t<<2))) = 4
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+236)))
	u = t + 1
	O = bi
z:
	an = 6
	if O&an != an {
		v = u
		P = O
		goto A
	}
	ao = 2
	*(*int64)(unsafe.Add(a, uint32(c+u<<(uint(ao)%32)))) = 15032385540
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+236)))
	v = u + ao
	P = bj
A:
	if P&16 == 0 {
		w = v
		Q = P
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c+v<<2))) = 5
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+236)))
	w = v + 1
	Q = bk
B:
	if Q&32 == 0 {
		x = w
		R = Q
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c+w<<2))) = 7
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+236)))
	x = w + 1
	R = bl
C:
	if R&64 == 0 {
		y = x
		S = R
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c+x<<2))) = 8
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+236)))
	y = x + 1
	S = bm
D:
	if S&128 == 0 {
		z = y
		T = S
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c+y<<2))) = 9
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+236)))
	z = y + 1
	T = bn
E:
	ap = int32(uint32(T)>>8) & 15
	if ap == 0 {
		A = z
		aq = T
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c+z<<2))) = ap + 10
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+236)))
	A = z + 1
	aq = bo
F:
	if aq&6 != 4 {
		g = A
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c+A<<2))) = 21
	g = A + 1
G:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+228)))
	if ar&2 != 0 {
		e = g
		goto c
	}
	if ar&1 == 0 {
		goto H
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+229)))
	if 7 < uint32(p) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c+g<<2))) = p + 30
	e = g + 1
c:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+232)))
	if au&4 != 0 {
		h = e
		goto d
	}
	if au&1 == 0 {
		goto J
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+233)))
	if 7 < uint32(q) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c+e<<2))) = q | 40
	h = e + 1
d:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+236)))
	if ax&4096 == 0 {
		r = h
		goto h
	}
	switch int32(uint32(ax)>>13)&3 + -1 {
	case 0:
		ay = 73
		goto i
	case 1:
		goto L
	default:
		r = h
	}
h:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+168))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+172))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if bx&2 != 0 {
		goto M
	}
	az = 66720
N:
	aA = 0
	by = m.g0
	aB = 16
	U = by - aB
	m.g0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aA
	V = fn134(m, bv, bw, az, aA)
	a = m.M
	m.g0 = U + aB
	W = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if uint32(W) <= uint32(V) {
		f = o
		goto a
	}
	if r < 1 {
		E = V
		aK = W
		goto O
	}
	aC = b + 80
	X = aC
	Y = r
	D = V
	aD = W
P:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+168))
	if Y != 1 {
		goto Q
	}
	bA = *(*int32)(unsafe.Add(a, uint32(r<<2+aC+-4)))
	aG = bA
	aH = 66759
R:
	*(*int32)(unsafe.Add(a, uint32(b))) = aG & 2147483647
	bB = m.g0
	aI = 16
	Z = bB - aI
	m.g0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = b
	bC = fn134(m, bz+D, aD-D, aH, b)
	a = m.M
	m.g0 = Z + aI
	aa = bC + D
	ab = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if uint32(ab) <= uint32(aa) {
		f = o
		goto a
	}
	aJ = Y + -1
	if aJ != 0 {
		X = X + 4
		Y = aJ
		D = aa
		aD = ab
		goto P
	}
	E = aa
	aK = ab
O:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+168))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if bE&2 != 0 {
		goto S
	}
	aL = 66784
T:
	aM = 0
	bF = m.g0
	aN = 16
	ac = bF - aN
	m.g0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aM
	bG = fn134(m, bD+E, aK-E, aL, aM)
	a = m.M
	m.g0 = ac + aN
	aO = bG + E
	bH = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if uint32(bH) <= uint32(aO) {
		f = o
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)+168))
	fn85(m, d, bI, aO)
	a = m.M
	f = o
	goto a
H:
	B = c + g<<2
	*(*int64)(unsafe.Add(a, uint32(B))) = -9223372026117357530
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+229)))
	at = -2147483648
	*(*int32)(unsafe.Add(a, uint32(B+8))) = bp | at
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+230)))
	*(*int32)(unsafe.Add(a, uint32(B+12))) = bq | at
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+231)))
	*(*int32)(unsafe.Add(a, uint32(B+16))) = br
	e = g + 5
	goto c
I:
	if !(15 < uint32(p)) {
		*(*int32)(unsafe.Add(a, uint32(c+g<<2))) = p + 82
		e = g + 1
		goto c
	}
	as = c + g<<2
	*(*int64)(unsafe.Add(a, uint32(as))) = -9223372013232455642
	*(*int32)(unsafe.Add(a, uint32(as+8))) = p
	e = g + 3
	goto c
J:
	C = c + e<<2
	*(*int64)(unsafe.Add(a, uint32(C))) = -9223372026117357520
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+233)))
	aw = -2147483648
	*(*int32)(unsafe.Add(a, uint32(C+8))) = bs | aw
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+234)))
	*(*int32)(unsafe.Add(a, uint32(C+12))) = bt | aw
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+235)))
	*(*int32)(unsafe.Add(a, uint32(C+16))) = bu
	h = e + 5
	goto d
K:
	if !(15 < uint32(q)) {
		*(*int32)(unsafe.Add(a, uint32(c+e<<2))) = q + 92
		h = e + 1
		goto d
	}
	av = c + e<<2
	*(*int64)(unsafe.Add(a, uint32(av))) = -9223372013232455632
	*(*int32)(unsafe.Add(a, uint32(av+8))) = q
	h = e + 3
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(c+h<<2))) = ay
	r = h + 1
	goto h
L:
	ay = 74
	goto i
M:
	az = 66715
	goto N
Q:
	aE = *(*int32)(unsafe.Add(a, uint32(X)))
	if -1 < aE {
		goto U
	}
	aF = 66812
V:
	aG = aE
	aH = aF
	goto R
U:
	aF = 66807
	goto V
S:
	aL = 66644
	goto T
s:
	a0 = ad
	goto t
}
func fn72(m *Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, c, d, g, h, e int32
	var i int64
	f = m.g0
	b = f - 16
	m.g0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if d == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	h = m.t0[d].(func(*Module, int32, int32) int32)(m, b+8, g)
	a = m.M
	if h != 0 {
		e = 1
		goto b
	}
a:
	e = 0
b:
	m.g0 = b + 16
	return e
}
func fn73(m *Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, c, d, g, h, e int32
	var i int64
	f = m.g0
	b = f - 16
	m.g0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if d == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	h = m.t0[d].(func(*Module, int32, int32) int32)(m, b+8, g)
	a = m.M
	if h != 0 {
		e = 1
		goto b
	}
a:
	e = 0
b:
	m.g0 = b + 16
	return e
}
func fn74(m *Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, c, d, g, h, e int32
	var i int64
	f = m.g0
	b = f - 16
	m.g0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if d == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	h = m.t0[d].(func(*Module, int32, int32) int32)(m, b+8, g)
	a = m.M
	if h != 0 {
		e = 1
		goto b
	}
a:
	e = 0
b:
	m.g0 = b + 16
	return e
}
func fn75(m *Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, b, Y, Z, aa, g, w, ab, h, x, y, z, A, B, ac, ad int32
	var C, c, ae, d, e, D, E, af, ag, F, ah, ai, G, aj, ak, i int32
	var j, k, l, al, H, am, I, J, K, an, ao, L, ap, n, r, aq int32
	var N, f, O, P, o, Q, s, R, p, S, t, T, U, V, ar, as int32
	var u, v, at, W, au, q, av, aw int64
	_, _ = ao, as
	X = m.g0
	b = X - 48
	m.g0 = b
	u = *(*int64)(unsafe.Add(a, uint32(l2)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if l1 == Y {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	aa = i32_div_s(l1+7, int32(8))
	g = fn79(m, Z, aa)
	a = m.M
	w = 0
	if l1 < 1 {
		d = w
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if ab < 1 {
		d = w
		goto a
	}
	h = 0
h:
	x = int32(uint32(h) >> 3)
	y = g + x
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	A = h & 7
	B = int32(1) << (uint(A) % 32)
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac+x))))
	if B&ad != 0 {
		goto i
	}
	C = z & i32_rotl(int32(-2), A)
j:
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(C)
	c = h + 1
	if l1 <= c {
		d = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if c < ae {
		h = c
		goto h
	}
	d = c
a:
	if l1 <= d {
		goto k
	}
	e = d
l:
	D = e & 7
	if D != 0 {
		goto m
	}
	E = g + int32(uint32(e)>>3)
	af = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ag = af | 1
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(ag)
n:
	G = e + 1
	if l1 != G {
		e = G
		goto l
	}
k:
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	fn80(m, aj, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2)+56)) = g
g:
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = l0
	i = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if i < 0 {
		j = i
		goto c
	}
	if i <= l0 {
		j = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+44)) = l0
	j = l0
c:
	k = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	if k < 0 {
		l = k
		goto d
	}
	if k <= l1 {
		l = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+52)) = l1
	l = l1
d:
	al = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if j < 0 {
		goto o
	}
	H = j
p:
	if al < H {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = -4294967296
q:
	am = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	if l < 0 {
		goto r
	}
	I = l
s:
	if am < I {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+48)) = -4294967296
t:
	v = *(*int64)(unsafe.Add(a, uint32(l2)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	at = *(*int64)(unsafe.Add(a, uint32(l2)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = at
	J = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if J == 0 {
		q = v
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)+36))
	if K == 0 {
		q = v
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ao = m.t0[K].(func(*Module, int32, int32, int32, int32) int32)(m, l0, l1, b+24, an)
	a = m.M
	W = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l2)+28)) = W
	au = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l2)+60)) = au
	q = W
e:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+112)))
	ap = *(*int32)(unsafe.Add(a, uint32(l2+60+int32(uint32(L)>>7)&4)))
	*(*int32)(unsafe.Add(a, uint32(l2)+68)) = ap
	n = i32_wrap_i64(int64(uint64(q) >> 32))
	r = i32_wrap_i64(q)
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if aq == 0 {
		f = n
		goto f
	}
	if l1+-1 <= n {
		f = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = 0
	N = n + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = N
	f = N
f:
	O = l2 + 28
	P = 0
	if P < r {
		goto u
	}
	o = P
v:
	Q = l0 + -1
	if o < Q {
		goto w
	}
	s = Q
x:
	if r < 0 {
		goto y
	}
	if o < l0 {
		goto z
	}
y:
	*(*int32)(unsafe.Add(a, uint32(O))) = s
z:
	R = 0
	if R < f {
		goto A
	}
	p = R
B:
	S = l1 + -1
	if p < S {
		goto C
	}
	t = S
D:
	if f < 0 {
		goto E
	}
	if p < l1 {
		goto F
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = t
F:
	if t != i32_wrap_i64(int64(uint64(u)>>32)) {
		goto G
	}
	if s == i32_wrap_i64(u) {
		goto b
	}
G:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if U == T {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if V == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	av = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	as = m.t0[V].(func(*Module, int32, int32, int32, int32) int32)(m, b+16, b+8, int32(uint32(L)>>5)&1, ar)
	a = m.M
b:
	m.g0 = b + 48
	return 1
i:
	C = int32(int64(z) | int64(B))
	goto j
m:
	F = g + int32(uint32(e)>>3)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ai = ah & i32_rotl(int32(-2), D)
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(ai)
	goto n
o:
	H = l0
	goto p
r:
	I = l1
	goto s
u:
	o = r
	goto v
w:
	s = o
	goto x
A:
	p = f
	goto B
C:
	t = p
	goto D
}
func fn76(m *Module, l0 int32) int32 {
	b := m.M
	var c, d, e, n, s, t, f, g, o, h, i, j, p, u, v, k int32
	var l, q, r, a int32
	if uint32(l0) < 4352 {
		goto b
	}
	if 129685 < uint32(l0) {
		goto c
	}
	c = 110
	d = 0
d:
	e = i32_div_s(c+d, int32(2))
	n = e << 3
	s = *(*int32)(unsafe.Add(b, uint32(n)+uint32(_consts[7])))
	if uint32(l0) <= uint32(s) {
		goto e
	}
	f = c
	g = e + 1
f:
	if g <= f {
		c = f
		d = g
		goto d
	}
b:
	if l0 == 0 {
		return 0
	}
c:
	o = -1
	if uint32(l0) < 32 {
		a = o
		goto a
	}
	if uint32(l0+-127) < 33 {
		a = o
		goto a
	}
	if 768 <= uint32(l0) {
		goto g
	}
	return 1
e:
	t = *(*int32)(unsafe.Add(b, uint32(n)+uint32(_consts[8])))
	if !(uint32(l0) < uint32(t)) {
		return 2
	}
	f = e + -1
	g = d
	goto f
a:
	return a
g:
	if 917999 < uint32(l0) {
		goto h
	}
	h = 141
	i = 0
i:
	j = i32_div_s(h+i, int32(2))
	p = j << 3
	u = *(*int32)(unsafe.Add(b, uint32(p)+uint32(_consts[5])))
	if uint32(l0) <= uint32(u) {
		goto j
	}
	k = h
	l = j + 1
k:
	if l <= k {
		h = k
		i = l
		goto i
	}
	if !(4352 <= uint32(l0)) {
		return 1
	}
h:
	q = 2
	if uint32(l0) < 4448 {
		a = q
		goto a
	}
	if uint32(l0+-9001) < 2 {
		a = q
		goto a
	}
	if 65534 <= uint32(l0+-131072) {
		goto l
	}
	return 2
j:
	v = *(*int32)(unsafe.Add(b, uint32(p)+uint32(_consts[6])))
	if !(uint32(l0) < uint32(v)) {
		return 0
	}
	k = j + -1
	l = i
	goto k
l:
	if !(7 <= uint32(l0+-65504)) {
		return 2
	}
	if !(97 <= uint32(l0+-65280)) {
		return 2
	}
	if !(64 <= uint32(l0+-65072)) {
		return 2
	}
	if !(10 <= uint32(l0+-65040)) {
		return 2
	}
	if !(512 <= uint32(l0+-63744)) {
		return 2
	}
	if !(11172 <= uint32(l0+-44032)) {
		return 2
	}
	if b2i32(l0 != 12351)&b2i32(uint32(l0+-11904) < 30288) != 0 {
		a = 2
		goto a
	}
	if uint32(l0+-196608) < 65534 {
		goto m
	}
	r = 1
n:
	a = r
	goto a
m:
	r = 2
	goto n
}
func fn77(m *Module, l0 int32) int32 {
	g := m.M
	var a, b, c, f, h, i, d, e int32
	if uint32(l0+-918000) < 4294050064 {
		goto a
	}
	a = 141
	b = 0
b:
	c = i32_div_s(a+b, int32(2))
	f = c << 3
	h = *(*int32)(unsafe.Add(g, uint32(f)+uint32(_consts[5])))
	if uint32(l0) <= uint32(h) {
		goto c
	}
	d = a
	e = c + 1
d:
	if e <= d {
		a = d
		b = e
		goto b
	}
a:
	return 0
c:
	i = *(*int32)(unsafe.Add(g, uint32(f)+uint32(_consts[6])))
	if !(uint32(l0) < uint32(i)) {
		return 1
	}
	d = c + -1
	e = b
	goto d
}
func fn78(m *Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, g, b, e, d, h, i, j, k, l, n int32
	var f int64
	if l2 != 0 {
		c = l2
	} else {
		c = 71576
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	b = m.t0[g].(func(*Module, int32, int32) int32)(m, 184, l3)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 4096
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = f
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+145)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	d = 4096
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	i = m.t0[h].(func(*Module, int32, int32) int32)(m, d, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = i
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = m.t0[l].(func(*Module, int32, int32) int32)(m, d, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = n
	return b
}
func fn79(m *Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = m.t0[d].(func(*Module, int32, int32) int32)(m, l1, b)
	a = m.M
	return e
}
func fn80(m *Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.t0[d].(func(*Module, int32, int32))(m, l1, b)
	a = m.M
	return
}
func fn81(m *Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c int32
	if l1 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
	}
	if l2 == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l2))) = c
	}
	return
}
func fn82(m *Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e int32
	_ = e
	if l1 < 1 {
	} else {
		if l2 < 1 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
			b = *(*int32)(unsafe.Add(a, uint32(l0)+136))
			if b == 0 {
			} else {
				c = *(*int32)(unsafe.Add(a, uint32(b)+36))
				if c == 0 {
				} else {
					d = *(*int32)(unsafe.Add(a, uint32(l0)+140))
					e = m.t0[c].(func(*Module, int32, int32, int32) int32)(m, l1, l2, d)
					a = m.M
				}
			}
		}
	}
	return
}
func fn83(m *Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	return a & 1
}
func fn84(m *Module, l0 int32, l1 int32) {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	c = b&254 | l1&1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(c)
	return
}
func fn85(m *Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, d, e, c, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if b == 0 {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+160))
		c = *(*int32)(unsafe.Add(a, uint32(l0)+164))
		if uint32(e-c) < uint32(l2) {
		} else {
			if l2 == 0 {
			} else {
				f = *(*int32)(unsafe.Add(a, uint32(l0)+156))
				memoryCopy(m, f+c, l1, l2)
			}
			g = *(*int32)(unsafe.Add(a, uint32(l0)+164))
			*(*int32)(unsafe.Add(a, uint32(l0)+164)) = g + l2
		}
		return
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	m.t0[b].(func(*Module, int32, int32, int32))(m, l1, l2, d)
	a = m.M
	return
}
func fn86(m *Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, c, s, t, u, v, l, f, w, x, y, g, n, z, h, A int32
	var e, B, C, D, i, E, b, j, k, F, d, G, o, p, H, I int32
	var q, J, K int32
	r = m.g0
	c = r - 32
	m.g0 = c
	if -1 < i32_extend8_s(l1) {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if s&2 != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	*(*int32)(unsafe.Add(a, uint32(c))) = l1 + -64
	v = m.g0
	l = 16
	f = v - l
	m.g0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	w = fn134(m, u, t, 66780, c)
	a = m.M
	m.g0 = f + l
	e = w
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if uint32(B) <= uint32(e) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l3
	C = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	i = D - e
	E = m.g0
	b = E - 144
	m.g0 = b
	if i != 0 {
		goto d
	}
	j = b + 142
e:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = j
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = i - b2i32(i != k)
	memoryFill(m, b, k, int32(128))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 41
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 132
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 143
	F = fn162(m, b, l2, l3)
	a = m.M
	m.g0 = b + 144
	d = F + e
	G = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if uint32(G) <= uint32(d) {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if p == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	m.t0[p].(func(*Module, int32, int32, int32))(m, o, d, H)
	a = m.M
a:
	m.g0 = c + 32
	return
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	g = 16
	n = c + g
	z = m.g0
	h = z - g
	m.g0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = n
	A = fn134(m, y, x, 66781, n)
	a = m.M
	m.g0 = h + g
	e = A
	goto c
d:
	j = C + e
	goto e
f:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if uint32(I-q) < uint32(d) {
		goto a
	}
	if d == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	memoryCopy(m, J+q, o, d)
g:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = K + d
	goto a
}
func fn87(m *Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var z, c, A, B, C, D, p, g, E, F, G, h, q, H, i, I int32
	var j, J, f, K, L, k, N, b, l, n, O, r, e, P, Q, s int32
	var t, R, u, o, S, v, T, d, w, x, U, V, y, W, X int32
	z = m.g0
	c = z - 32
	m.g0 = c
	if l1 != 0 {
		goto c
	}
	f = 0
d:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l4
	K = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	k = L - f
	N = m.g0
	b = N - 144
	m.g0 = b
	if k != 0 {
		goto e
	}
	l = b + 142
f:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = k - b2i32(k != n)
	memoryFill(m, b, n, int32(128))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 41
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 132
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 143
	O = fn162(m, b, l3, l4)
	a = m.M
	m.g0 = b + 144
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	e = O + f
	if uint32(r) <= uint32(e) {
		goto a
	}
	if l2 == 0 {
		d = e
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if Q&2 != 0 {
		goto h
	}
	s = 66785
i:
	t = 0
	R = m.g0
	u = 16
	o = R - u
	m.g0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = t
	S = fn134(m, P+e, r-e, s, t)
	a = m.M
	m.g0 = o + u
	v = S + e
	T = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if uint32(T) <= uint32(v) {
		goto a
	}
	d = v
g:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if x == 0 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	m.t0[x].(func(*Module, int32, int32, int32))(m, w, d, U)
	a = m.M
a:
	m.g0 = c + 32
	return
c:
	if -1 < i32_extend8_s(l1) {
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if A&2 != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	*(*int32)(unsafe.Add(a, uint32(c))) = l1 + -64
	D = m.g0
	p = 16
	g = D - p
	m.g0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	E = fn134(m, C, B, 66780, c)
	a = m.M
	m.g0 = g + p
	j = E
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if uint32(J) <= uint32(j) {
		goto a
	}
	f = j
	goto d
b:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	h = 16
	q = c + h
	H = m.g0
	i = H - h
	m.g0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = q
	I = fn134(m, G, F, 66781, q)
	a = m.M
	m.g0 = i + h
	j = I
	goto k
e:
	l = K + f
	goto f
h:
	s = 66645
	goto i
j:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if uint32(V-y) < uint32(d) {
		goto a
	}
	if d == 0 {
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	memoryCopy(m, W+y, w, d)
l:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = X + d
	goto a
}
func fn88(m *Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, a, h, c, e, f, i, g int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+164))
	if uint32(l2) < uint32(d) {
		a = l2
	} else {
		a = d
	}
	if a == 0 {
	} else {
		h = *(*int32)(unsafe.Add(b, uint32(l0)+156))
		memoryCopy(m, l1, h, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+164))
	if uint32(c) <= uint32(a) {
		g = c
	} else {
		e = c - a
		if e == 0 {
		} else {
			f = *(*int32)(unsafe.Add(b, uint32(l0)+156))
			memoryCopy(m, f, f+a, e)
		}
		i = *(*int32)(unsafe.Add(b, uint32(l0)+164))
		g = i
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+164)) = g - a
	return a
}
func fn89(m *Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, g, c, d, h, e, f, i, j, k, l, n, o, p, q int32
	var s, t int32
	var u, v, w, x, y, z int64
	_, _ = s, t
	r = m.g0
	b = r - 80
	m.g0 = b
	g = l1 >> 31
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c-d <= l1^g-g {
	} else {
		h = l2 >> 31
		e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if e-f <= l2^h-h {
		} else {
			if l2 < 0 {
				i = f
				j = e
				k = f - l2
				l = e + l2
			} else {
				i = f + l2
				j = e - l2
				k = f
				l = e
			}
			*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
			*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
			*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
			*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
			if l1 < 0 {
				n = d
				o = c
				p = d - l1
				q = c + l1
			} else {
				n = d + l1
				o = c - l1
				p = d
				q = c
			}
			*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
			*(*int32)(unsafe.Add(a, uint32(b)+48)) = p
			*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
			*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
			if l3 == 0 {
			} else {
				u = *(*int64)(unsafe.Add(a, uint32(b)+56))
				*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
				v = *(*int64)(unsafe.Add(a, uint32(b)+48))
				*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
				w = *(*int64)(unsafe.Add(a, uint32(b)+64))
				*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
				x = *(*int64)(unsafe.Add(a, uint32(b)+72))
				*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
				s = m.t0[l3].(func(*Module, int32, int32, int32) int32)(m, b+32, b+16, l5)
				a = m.M
			}
			if l1 < 1 {
				if -1 < l1 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d - l1
				}
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0))) = c - l1
			}
			if l2 < 1 {
				if -1 < l2 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f - l2
				}
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e - l2
			}
		}
	}
	y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	t = m.t0[l4].(func(*Module, int32, int32, int32) int32)(m, b, 0, l5)
	a = m.M
	m.g0 = b + 80
	return
}
func fn90(m *Module, l0 int32, l1 int32) int32 {
	g := m.M
	var c, d, e, a, b, h int32
	var f int64
	c = 1
	f = i64_extend_i32_u(c) * i64_extend_i32_u(l0)
	d = i32_wrap_i64(f)
	if uint32(l0|c) < 65536 {
		a = d
	} else {
		if i32_wrap_i64(int64(uint64(f)>>32)) != 0 {
			e = -1
		} else {
			e = d
		}
		a = e
	}
	b = fn168(m, a)
	g = m.M
	if b == 0 {
	} else {
		h = int32(*(*uint8)(unsafe.Add(g, uint32(b+-4))))
		if h&3 == 0 {
		} else {
			if a == 0 {
			} else {
				memoryFill(m, b, int32(0), a)
			}
		}
	}
	return b
}
func fn91(m *Module, l0 int32, l1 int32) {
	fn171(m, l0)
	return
}
func fn92(m *Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, e, f, g, d int32
	b = 0
	c = fn78(m, l0, l1, 71584, b)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[11])) = c
	e = fn35(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[12])) = e
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	g = fn52(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[13])) = g
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 69264
	return
}
func fn93(m *Module, l0 int32) int32 {
	g := m.M
	var c, d, e, b, a, h int32
	var f int64
	c = 1
	f = i64_extend_i32_u(c) * i64_extend_i32_u(l0)
	d = i32_wrap_i64(f)
	if uint32(l0|c) < 65536 {
		b = d
	} else {
		if i32_wrap_i64(int64(uint64(f)>>32)) != 0 {
			e = -1
		} else {
			e = d
		}
		b = e
	}
	a = fn168(m, b)
	g = m.M
	if a == 0 {
	} else {
		h = int32(*(*uint8)(unsafe.Add(g, uint32(a+-4))))
		if h&3 == 0 {
		} else {
			if b == 0 {
			} else {
				memoryFill(m, a, int32(0), b)
			}
		}
	}
	if a != 0 {
		return a
	}
	wasm_trap_unreachable()
	for {
	}
}
func fn94(m *Module, l0 int32, l1 int32) int32 {
	g := m.M
	var c, d, e, b, a, h int32
	var f int64
	c = 1
	f = i64_extend_i32_u(c) * i64_extend_i32_u(l0)
	d = i32_wrap_i64(f)
	if uint32(l0|c) < 65536 {
		b = d
	} else {
		if i32_wrap_i64(int64(uint64(f)>>32)) != 0 {
			e = -1
		} else {
			e = d
		}
		b = e
	}
	a = fn168(m, b)
	g = m.M
	if a == 0 {
	} else {
		h = int32(*(*uint8)(unsafe.Add(g, uint32(a+-4))))
		if h&3 == 0 {
		} else {
			if b == 0 {
			} else {
				memoryFill(m, a, int32(0), b)
			}
		}
	}
	if a != 0 {
		return a
	}
	wasm_trap_unreachable()
	for {
	}
}
func fn95(m *Module, l0 int32) {
	fn171(m, l0)
	return
}
func fn96(m *Module) int32 {
	a := m.M
	var f, g, b, c, d, e, h, i, j int32
	f = 0
	g = m.g0
	b = g - 16
	m.g0 = b
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = b + 12
	e = b + 8
	if d == f {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(c)+8))
		*(*int32)(unsafe.Add(a, uint32(d))) = h
	}
	if e == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(c)+12))
		*(*int32)(unsafe.Add(a, uint32(e))) = i
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.g0 = b + 16
	return j
}
func fn97(m *Module) int32 {
	a := m.M
	var f, g, b, c, d, e, h, i, j int32
	f = 0
	g = m.g0
	b = g - 16
	m.g0 = b
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = b + 12
	e = b + 8
	if d == f {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(c)+8))
		*(*int32)(unsafe.Add(a, uint32(d))) = h
	}
	if e == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(c)+12))
		*(*int32)(unsafe.Add(a, uint32(e))) = i
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.g0 = b + 16
	return j
}
func fn98(m *Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, _consts[11]))
	fn82(m, b, l0, l1)
	a = m.M
	return
}
func fn99(m *Module) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[11]))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	return c & 1
}
func fn100(m *Module, l0 int32) {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[11]))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	d = c&254 | l0&1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(d)
	return
}
func fn101(m *Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[11]))
	c = fn14(m, b, l0, l1)
	a = m.M
	return c
}
func fn102(m *Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, i, d, f, g, j, h int32
	c = *(*int32)(unsafe.Add(b, _consts[11]))
	e = *(*int32)(unsafe.Add(b, uint32(c)+164))
	if uint32(l1) < uint32(e) {
		a = l1
	} else {
		a = e
	}
	if a == 0 {
	} else {
		i = *(*int32)(unsafe.Add(b, uint32(c)+156))
		memoryCopy(m, l0, i, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+164))
	if uint32(d) <= uint32(a) {
		h = d
	} else {
		f = d - a
		if f == 0 {
		} else {
			g = *(*int32)(unsafe.Add(b, uint32(c)+156))
			memoryCopy(m, g, g+a, f)
		}
		j = *(*int32)(unsafe.Add(b, uint32(c)+164))
		h = j
	}
	*(*int32)(unsafe.Add(b, uint32(c)+164)) = h - a
	return a
}
func fn103(m *Module) {
	a := m.M
	var c, b, d, e int32
	c = 0
	b = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, uint32(b)+176))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+113)))
	if e&32 == c {
	} else {
		fn86(m, b, 155, 66652, 0)
		a = m.M
	}
	return
}
func fn104(m *Module) {
	a := m.M
	var c, b, d, e int32
	c = 0
	b = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, uint32(b)+176))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+113)))
	if e&32 == c {
	} else {
		fn86(m, b, 155, 66647, 0)
		a = m.M
	}
	return
}
func fn105(m *Module) {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, _consts[12]))
	fn31(m, b)
	a = m.M
	return
}
func fn106(m *Module, l0 int32) {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, _consts[12]))
	fn28(m, b, l0)
	a = m.M
	return
}
func fn107(m *Module, l0 int32) {
	a := m.M
	var v, f, w, d, x, y, z, i, e, n, c, o, g, p, b, q int32
	var h, A, B, C, D, j, r, k, s, l, E, t, u int32
	var F, G, H, I, J int64
	v = 0
	f = *(*int32)(unsafe.Add(a, _consts[12]))
	w = m.g0
	d = w - 16
	m.g0 = d
	if l0 == v {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+76))
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	fn81(m, y, d+12, d+8)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = fn79(m, z, i*e*36)
	a = m.M
	if i < 1 {
		goto b
	}
	if e < 1 {
		goto b
	}
	c = f + 88
	o = e & 3
	g = n
	p = 0
c:
	if uint32(e) < 4 {
		r = 0
		goto d
	}
	b = g
	q = 0
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	F = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b+24))) = F
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = A
	*(*int32)(unsafe.Add(a, uint32(b+36))) = h
	G = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b+60))) = G
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b+68))) = B
	*(*int32)(unsafe.Add(a, uint32(b+72))) = h
	H = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b+96))) = H
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b+104))) = C
	*(*int32)(unsafe.Add(a, uint32(b+108))) = h
	I = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b+132))) = I
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b+140))) = D
	j = q + 4
	if e&2147483644 != j {
		b = b + 144
		q = j
		goto e
	}
	if o == 0 {
		goto f
	}
	r = j
d:
	k = r * 36
	s = o
g:
	l = g + k
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	J = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l+24))) = J
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l+32))) = E
	t = s + -1
	if t != 0 {
		k = k + 36
		s = t
		goto g
	}
f:
	u = p + 1
	if u != i {
		g = g + e*36
		p = u
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = n
a:
	m.g0 = d + 16
	return
}
func fn108(m *Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, f, c, d, l, n, g, h, e, o, i, j int32
	var p int64
	k = m.g0
	b = k - 16
	m.g0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	p = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	f = *(*int32)(unsafe.Add(a, _consts[12]))
	c = *(*int32)(unsafe.Add(a, uint32(f)+64))
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c <= d {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+80))
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	g = 36
	h = c - d
	e = l + (c*n*g + d*g)
b:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if o == 0 {
		goto c
	}
	j = 0
d:
	m.g0 = b + 16
	return j
a:
	j = 1
	goto d
c:
	i = h + -1
	if i != 0 {
		h = i
		e = e + 36
		goto b
	}
	goto a
	goto a
}
func fn109(m *Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ac, ad, b, C, D, p, E, F, G, q, j, r, ae, h, e, s int32
	var af, H, i, I, J, k, K, t, l, L, u, N, v, O, f, P int32
	var w, g, Q, x, R, y, S, z, T, A, U, n, c, d, V, o int32
	var W, X, Y, B, Z, aa, ab int32
	var ag, ah int64
	ac = 0
	ad = m.g0
	b = ad - 32
	m.g0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	ag = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	C = *(*int32)(unsafe.Add(a, _consts[12]))
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if p <= D {
		ab = ac
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = 0
	q = G
	j = D
	r = G
l:
	if E <= F {
		o = q
		W = r
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(C)+80))
	h = q
	e = r
	s = F
n:
	af = *(*int32)(unsafe.Add(a, uint32(C)+64))
	H = 36
	i = ae + af*j*H + s*H
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	switch I + 1 {
	case 0:
		c = h
		d = e
		goto a
	case 1:
		goto o
	default:
	}
	if e == 0 {
		f = h
		P = I
		goto p
	}
	if e&1 != 0 {
		goto q
	}
	k = h
	K = e
r:
	if e == 1 {
		v = k
		goto s
	}
	t = k
	l = l0 + k<<2
	L = K
t:
	if l0 == 0 {
		goto b
	}
	if uint32(l1) < uint32(t+1) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 32
b:
	u = t + 2
	if l0 == 0 {
		goto c
	}
	if uint32(l1) < uint32(u) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l+4))) = 32
c:
	N = L + -2
	if N != 0 {
		t = u
		l = l + 8
		L = N
		goto t
	}
	v = u
s:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if O == 0 {
		goto u
	}
	f = v
	P = O
p:
	w = f + 1
	if l0 == 0 {
		goto d
	}
	if uint32(l1) < uint32(w) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+f<<2))) = P
d:
	g = 0
	Q = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if Q != 0 {
		goto v
	}
	c = w
	d = g
a:
	V = s + 1
	if V != E {
		h = c
		e = d
		s = V
		goto n
	}
	o = c
	W = d
m:
	if p+-1 <= j {
		B = o
		Z = W
		goto w
	}
	X = o + 1
	Y = 0
	if l0 == Y {
		goto e
	}
	if uint32(l1) < uint32(X) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+o<<2))) = 10
e:
	B = X
	Z = Y
w:
	aa = j + 1
	if aa != p {
		q = B
		j = aa
		r = Z
		goto l
	}
	ab = B
k:
	m.g0 = b + 32
	return ab
o:
	c = h
	d = e + 1
	goto a
v:
	x = f + 2
	if l0 == 0 {
		goto f
	}
	if uint32(l1) < uint32(x) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+w<<2))) = Q
f:
	R = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if R != 0 {
		goto x
	}
	c = x
	d = g
	goto a
u:
	c = v
	d = 0
	goto a
q:
	J = h + 1
	if l0 == 0 {
		goto g
	}
	if uint32(l1) < uint32(J) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+h<<2))) = 32
g:
	k = J
	K = e + -1
	goto r
x:
	y = f + 3
	if l0 == 0 {
		goto h
	}
	if uint32(l1) < uint32(y) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+x<<2))) = R
h:
	S = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if S == 0 {
		c = y
		d = g
		goto a
	}
	z = f + 4
	if l0 == 0 {
		goto i
	}
	if uint32(l1) < uint32(z) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+y<<2))) = S
i:
	T = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if T == 0 {
		c = z
		d = g
		goto a
	}
	A = f + 5
	if l0 == 0 {
		goto j
	}
	if uint32(l1) < uint32(A) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+z<<2))) = T
j:
	U = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if U == 0 {
		c = A
		d = g
		goto a
	}
	n = f + 6
	if l0 == 0 {
		c = n
		d = g
		goto a
	}
	if uint32(l1) < uint32(n) {
		c = n
		d = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+A<<2))) = U
	c = n
	d = g
	goto a
}
func fn110(m *Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, aC, b, i, c, q, k, l, aD, E, F, G, d, H, I, J int32
	var K, L, aE, t, aF, aG, N, aH, O, aI, P, aJ, Q, aK, aL, R int32
	var aM, S, aN, T, aO, U, aP, V, W, aQ, X, aR, Y, Z, aS, aT int32
	var aU, aa, u, aV, aW, v, j, aX, e, f, r, ab, ac, aY, ad, ae int32
	var aZ, a0, af, a1, ag, ah, a2, a3, ai, a4, a5, a6, g, aj, n, ak int32
	var al, am, an, a7, w, a8, x, ao, a9, ba, bb, y, z, bc, bd, ap int32
	var aq, be, bf, ar, bg, bh, bi, h, as, o, at, au, av, aw, bj, A int32
	var bk, B, ax, bl, bm, bn, C, D, bo, bp, ay, az, bq, br, aA, aB int32
	var p, bs, bt, bu, bv int64
	s = 0
	aC = m.g0
	b = aC - 64
	m.g0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	bs = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = bs
	i = *(*int32)(unsafe.Add(a, _consts[12]))
	c = b + 16
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q < s {
		j = s
	} else {
		k = 0
		l = *(*int32)(unsafe.Add(a, uint32(b)+4))
		if l < k {
			j = k
		} else {
			aD = *(*int32)(unsafe.Add(a, uint32(i)+60))
			if aD <= q {
				j = k
			} else {
				E = *(*int32)(unsafe.Add(a, uint32(i)+64))
				if E <= l {
					j = k
				} else {
					F = *(*int32)(unsafe.Add(a, uint32(i)+80))
					if F == 0 {
						j = k
					} else {
						G = 36
						d = F + E*q*G + l*G
						H = *(*int32)(unsafe.Add(a, uint32(d)))
						*(*int32)(unsafe.Add(a, uint32(c))) = H
						if H == 0 {
						} else {
							I = *(*int32)(unsafe.Add(a, uint32(d)+4))
							*(*int32)(unsafe.Add(a, uint32(c)+4)) = I
							if I == 0 {
							} else {
								J = *(*int32)(unsafe.Add(a, uint32(d)+8))
								*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
								if J == 0 {
								} else {
									K = *(*int32)(unsafe.Add(a, uint32(d)+12))
									*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
									if K == 0 {
									} else {
										L = *(*int32)(unsafe.Add(a, uint32(d)+16))
										*(*int32)(unsafe.Add(a, uint32(c)+16)) = L
										if L == 0 {
										} else {
											aE = *(*int32)(unsafe.Add(a, uint32(d)+20))
											*(*int32)(unsafe.Add(a, uint32(c)+20)) = aE
										}
									}
								}
							}
						}
						t = 1
						aF = *(*int32)(unsafe.Add(a, uint32(c)+28))
						aG = *(*int32)(unsafe.Add(a, uint32(d)+32))
						N = aF&-2 | aG&t
						*(*int32)(unsafe.Add(a, uint32(c)+28)) = N
						aH = *(*int32)(unsafe.Add(a, uint32(d)+32))
						O = N&-7 | aH&6
						*(*int32)(unsafe.Add(a, uint32(c)+28)) = O
						aI = *(*int32)(unsafe.Add(a, uint32(d)+32))
						P = O&-9 | aI&8
						*(*int32)(unsafe.Add(a, uint32(c)+28)) = P
						aJ = *(*int32)(unsafe.Add(a, uint32(d)+32))
						Q = P&-17 | aJ&16
						*(*int32)(unsafe.Add(a, uint32(c)+28)) = Q
						aK = *(*int32)(unsafe.Add(a, uint32(d)+32))
						aL = int32(*(*uint8)(unsafe.Add(a, uint32(i)+68)))
						R = (aK^aL<<5)&32 | Q&-33
						*(*int32)(unsafe.Add(a, uint32(c)+28)) = R
						aM = *(*int32)(unsafe.Add(a, uint32(d)+32))
						S = R&-65 | aM&64
						*(*int32)(unsafe.Add(a, uint32(c)+28)) = S
						aN = *(*int32)(unsafe.Add(a, uint32(d)+32))
						T = S&-129 | aN&128
						*(*int32)(unsafe.Add(a, uint32(c)+28)) = T
						aO = *(*int32)(unsafe.Add(a, uint32(d)+32))
						U = T&-3841 | aO&3840
						*(*int32)(unsafe.Add(a, uint32(c)+28)) = U
						aP = *(*int32)(unsafe.Add(a, uint32(d)+32))
						V = 3
						W = U&-32769 | aP<<(uint(V)%32)&32768
						*(*int32)(unsafe.Add(a, uint32(c)+28)) = W
						aQ = *(*int32)(unsafe.Add(a, uint32(d)+32))
						X = W&-196609 | aQ<<(uint(V)%32)&196608
						*(*int32)(unsafe.Add(a, uint32(c)+28)) = X
						aR = *(*int32)(unsafe.Add(a, uint32(d)+32))
						Y = 4
						Z = X&-4097 | int32(uint32(aR)>>(uint(Y)%32))&4096
						*(*int32)(unsafe.Add(a, uint32(c)+28)) = Z
						aS = *(*int32)(unsafe.Add(a, uint32(d)+32))
						*(*int32)(unsafe.Add(a, uint32(c)+28)) = Z&-24577 | int32(uint32(aS)>>(uint(Y)%32))&24576
						aT = *(*int32)(unsafe.Add(a, uint32(d)+24))
						*(*int32)(unsafe.Add(a, uint32(c)+32)) = aT
						aU = *(*int32)(unsafe.Add(a, uint32(d)+28))
						*(*int32)(unsafe.Add(a, uint32(c)+36)) = aU
						aa = *(*int32)(unsafe.Add(a, uint32(i)+64))
						if aa+-1 <= l {
							v = t
						} else {
							u = 36
							aV = *(*int32)(unsafe.Add(a, uint32(i)+80))
							aW = *(*int32)(unsafe.Add(a, uint32(l*u+(aV+aa*q*u)+u)))
							if aW != -1 {
								v = t
							} else {
								v = 2
							}
						}
						*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(v)
						j = 1
					}
				}
			}
		}
	}
	if j == 0 {
		aB = s
	} else {
		bt = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l2)+16)) = bt
		bu = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bu
		bv = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l2))) = bv
		aX = int32(*(*int8)(unsafe.Add(a, uint32(b)+40)))
		*(*int32)(unsafe.Add(a, uint32(l2+24))) = aX
		e = *(*int32)(unsafe.Add(a, uint32(b)+44))
		f = 1
		*(*int32)(unsafe.Add(a, uint32(l2+28))) = e & f
		r = 3
		*(*int32)(unsafe.Add(a, uint32(l2+72))) = int32(uint32(e)>>16) & r
		ab = 15
		*(*int32)(unsafe.Add(a, uint32(l2+68))) = int32(uint32(e)>>(uint(ab)%32)) & f
		*(*int32)(unsafe.Add(a, uint32(l2+64))) = int32(uint32(e)>>13) & r
		*(*int32)(unsafe.Add(a, uint32(l2+60))) = int32(uint32(e)>>12) & f
		ac = 8
		*(*int32)(unsafe.Add(a, uint32(l2+56))) = int32(uint32(e)>>(uint(ac)%32)) & ab
		*(*int32)(unsafe.Add(a, uint32(l2+52))) = int32(uint32(e)>>7) & f
		*(*int32)(unsafe.Add(a, uint32(l2+48))) = int32(uint32(e)>>6) & f
		*(*int32)(unsafe.Add(a, uint32(l2+44))) = int32(uint32(e)>>5) & f
		*(*int32)(unsafe.Add(a, uint32(l2+40))) = int32(uint32(e)>>4) & f
		*(*int32)(unsafe.Add(a, uint32(l2+36))) = int32(uint32(e)>>(uint(r)%32)) & f
		*(*int32)(unsafe.Add(a, uint32(l2+32))) = int32(uint32(e)>>(uint(f)%32)) & r
		aY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
		ad = aY << (uint(ac) % 32)
		ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
		if ae&f != 0 {
			af = ad
		} else {
			aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+50)))
			a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+51)))
			af = aZ<<16 | a0<<24 | ad
		}
		*(*int32)(unsafe.Add(a, uint32(l2+76))) = af | ae
		a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+53)))
		ag = a1 << 8
		ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
		if ah&1 != 0 {
			ai = ag
		} else {
			a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+54)))
			a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+55)))
			ai = a2<<16 | a3<<24 | ag
		}
		*(*int32)(unsafe.Add(a, uint32(l2+80))) = ai | ah
		a4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = a4
		a5 = 0
		a6 = *(*int32)(unsafe.Add(a, _consts[13]))
		g = b + 56
		aj = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
		if aj&1 == a5 {
			z = aj
		} else {
			n = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
			if 15 < uint32(n) {
				if 231 < uint32(n) {
					y = int32(*(*uint8)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[1]))))
					*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(y)
					*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(y)
					*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(y)
				} else {
					al = n + -16
					am = 255
					an = al & am
					a7 = i32_div_u_s(an, int32(36))
					w = 2
					a8 = *(*int32)(unsafe.Add(a, uint32(a7<<(uint(w)%32))+uint32(_consts[2])))
					*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(a8)
					x = 6
					ao = i32_div_u_s(an, x)
					a9 = i32_rem_u_s(ao, x)
					ba = *(*int32)(unsafe.Add(a, uint32(a9<<(uint(w)%32))+uint32(_consts[2])))
					*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(ba)
					bb = *(*int32)(unsafe.Add(a, uint32((al-ao*x)&am<<(uint(w)%32))+uint32(_consts[2])))
					*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(bb)
				}
				z = 0
			} else {
				ak = *(*int32)(unsafe.Add(a, uint32(a6+n<<2)+248))
				*(*int32)(unsafe.Add(a, uint32(g))) = ak
				z = ak
			}
		}
		bc = z & 1
		*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(bc)
		bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
		ap = bd << 8
		aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
		if aq&1 != 0 {
			ar = ap
		} else {
			be = int32(*(*uint8)(unsafe.Add(a, uint32(b)+58)))
			bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+59)))
			ar = be<<16 | bf<<24 | ap
		}
		*(*int32)(unsafe.Add(a, uint32(l2+84))) = ar | aq
		bg = *(*int32)(unsafe.Add(a, uint32(b)+52))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bg
		bh = 0
		bi = *(*int32)(unsafe.Add(a, _consts[13]))
		h = b + 56
		as = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
		if as&1 == bh {
			D = as
		} else {
			o = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
			if 15 < uint32(o) {
				if 231 < uint32(o) {
					C = int32(*(*uint8)(unsafe.Add(a, uint32(o<<2)+uint32(_consts[1]))))
					*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(C)
					*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(C)
					*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(C)
				} else {
					au = o + -16
					av = 255
					aw = au & av
					bj = i32_div_u_s(aw, int32(36))
					A = 2
					bk = *(*int32)(unsafe.Add(a, uint32(bj<<(uint(A)%32))+uint32(_consts[2])))
					*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(bk)
					B = 6
					ax = i32_div_u_s(aw, B)
					bl = i32_rem_u_s(ax, B)
					bm = *(*int32)(unsafe.Add(a, uint32(bl<<(uint(A)%32))+uint32(_consts[2])))
					*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(bm)
					bn = *(*int32)(unsafe.Add(a, uint32((au-ax*B)&av<<(uint(A)%32))+uint32(_consts[2])))
					*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(bn)
				}
				D = 0
			} else {
				at = *(*int32)(unsafe.Add(a, uint32(bi+o<<2)+248))
				*(*int32)(unsafe.Add(a, uint32(h))) = at
				D = at
			}
		}
		bo = D & 1
		*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bo)
		bp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
		ay = bp << 8
		az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
		if az&1 != 0 {
			aA = ay
		} else {
			bq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+58)))
			br = int32(*(*uint8)(unsafe.Add(a, uint32(b)+59)))
			aA = bq<<16 | br<<24 | ay
		}
		*(*int32)(unsafe.Add(a, uint32(l2+88))) = aA | az
		aB = 1
	}
	m.g0 = b + 64
	return aB
}
func fn111(m *Module, l0 int32) int32 {
	a := m.M
	var d, w, b, x, j, k, l, y, z, c, n, e, o, p, q, r int32
	var A, f, B, g, s, C, D, E, h, i, F, G, t, u, H, I int32
	var v int32
	d = l0
	w = m.g0
	b = w - 16
	m.g0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(d)
	x = int32(uint32(d) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(x)
	j = d & 1
	if j != 0 {
		k = 0
	} else {
		k = int32(uint32(d) >> 24)
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(k)
	if j != 0 {
		l = 0
	} else {
		l = int32(uint32(d) >> 16)
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(l)
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[13]))
	c = b + 8
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if n&1 == y {
		i = n
	} else {
		e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
		if 15 < uint32(e) {
			if 231 < uint32(e) {
				h = int32(*(*uint8)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[1]))))
				*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(h)
				*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(h)
				*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(h)
			} else {
				p = e + -16
				q = 255
				r = p & q
				A = i32_div_u_s(r, int32(36))
				f = 2
				B = *(*int32)(unsafe.Add(a, uint32(A<<(uint(f)%32))+uint32(_consts[2])))
				*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(B)
				g = 6
				s = i32_div_u_s(r, g)
				C = i32_rem_u_s(s, g)
				D = *(*int32)(unsafe.Add(a, uint32(C<<(uint(f)%32))+uint32(_consts[2])))
				*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(D)
				E = *(*int32)(unsafe.Add(a, uint32((p-s*g)&q<<(uint(f)%32))+uint32(_consts[2])))
				*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(E)
			}
			i = 0
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(z+e<<2)+248))
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			i = o
		}
	}
	F = i & 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	t = G << 8
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if u&1 != 0 {
		v = t
	} else {
		H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
		I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
		v = H<<16 | I<<24 | t
	}
	m.g0 = b + 16
	return v | u
}
func fn112(m *Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, j, b, k, l, n, o, p, e, f, g, h, q, i, r int32
	c = l0
	d = l1
	j = m.g0
	b = j - 16
	m.g0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if c&1 != 0 {
	} else {
		k = int32(uint32(c) >> 24)
		*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(k)
		l = int32(uint32(c) >> 16)
		*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(l)
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	if d&1 != 0 {
	} else {
		n = int32(uint32(d) >> 24)
		*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(n)
		o = int32(uint32(d) >> 16)
		*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(o)
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(d)
	p = 0
	e = *(*int32)(unsafe.Add(a, _consts[13]))
	f = b + 12
	g = b + 8
	if f == p {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(e)+240)) = h
		q = h&249 | 2
		*(*uint8)(unsafe.Add(a, uint32(e)+240)) = uint8(q)
	}
	if g == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(e)+244)) = i
		r = i&249 | 4
		*(*uint8)(unsafe.Add(a, uint32(e)+244)) = uint8(r)
	}
	m.g0 = b + 16
	return
}
func fn113(m *Module, l0 int32) int32 {
	a := m.M
	var h, b, d, i, j, c, k, e, f, l, n, g int32
	h = m.g0
	b = h - 16
	m.g0 = b
	d = *(*int32)(unsafe.Add(a, _consts[13]))
	i = *(*int32)(unsafe.Add(a, uint32(d)+240))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = i
	j = *(*int32)(unsafe.Add(a, uint32(d)+244))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = j
	if l0 != 0 {
		c = b + 8
	} else {
		c = b + 12
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	e = k << 8
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if f&1 != 0 {
		g = e
	} else {
		l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
		n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
		g = l<<16 | n<<24 | e
	}
	m.g0 = b + 16
	return g | f
}
func fn114(m *Module, l0 int32, l1 int32) {
	b := m.M
	var c, d, a, e, f, g, h int32
	c = l1
	d = m.g0
	a = d - 16
	m.g0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 0
	if c&1 != 0 {
	} else {
		e = int32(uint32(c) >> 24)
		*(*uint8)(unsafe.Add(b, uint32(a)+15)) = uint8(e)
		f = int32(uint32(c) >> 16)
		*(*uint8)(unsafe.Add(b, uint32(a)+14)) = uint8(f)
	}
	*(*uint16)(unsafe.Add(b, uint32(a)+12)) = uint16(c)
	g = *(*int32)(unsafe.Add(b, _consts[13]))
	if 15 < uint32(l0) {
	} else {
		h = *(*int32)(unsafe.Add(b, uint32(a+12)))
		*(*int32)(unsafe.Add(b, uint32(g+l0<<2)+248)) = h
	}
	m.g0 = a + 16
	return
}
func fn115(m *Module, l0 int32) int32 {
	a := m.M
	var o, p, c, q, b, r, d, s, h, i, t, e, u, f, j, v int32
	var w, x, y, g, z, k, l, A, B, n int32
	o = 0
	p = m.g0
	c = p - 16
	m.g0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	q = *(*int32)(unsafe.Add(a, _consts[13]))
	b = c + 12
	if 15 < uint32(l0) {
		d = l0 + -16
		if 215 < uint32(d) {
			if 23 < uint32(l0+-232) {
			} else {
				y = 0
				*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(y)
				g = int32(*(*uint8)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[1]))))
				*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(g)
				*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(g)
				*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(g)
			}
		} else {
			s = 0
			*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(s)
			h = 255
			i = d & h
			t = i32_div_u_s(i, int32(36))
			e = 2
			u = *(*int32)(unsafe.Add(a, uint32(t<<(uint(e)%32))+uint32(_consts[2])))
			*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(u)
			f = 6
			j = i32_div_u_s(i, f)
			v = i32_rem_u_s(j, f)
			w = *(*int32)(unsafe.Add(a, uint32(v<<(uint(e)%32))+uint32(_consts[2])))
			*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(w)
			x = *(*int32)(unsafe.Add(a, uint32((d-j*f)&h<<(uint(e)%32))+uint32(_consts[2])))
			*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(x)
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(q+l0<<2)+248))
		*(*int32)(unsafe.Add(a, uint32(b))) = r
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	k = z << 8
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if l&1 != 0 {
		n = k
	} else {
		A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
		B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
		n = A<<16 | B<<24 | k
	}
	m.g0 = c + 16
	return n | l
}
func fn116(m *Module, l0 int32, l1 int64, l2 int32) int32 {
	return 52
}
func fn117(m *Module, l0 int32) int32 {
	return 52
}
func fn118(m *Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	return 52
}
func fn119(m *Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	return 52
}
func fn120(m *Module, l0 int32, l1 int32) {
	fn171(m, l0)
	return
}
func fn121(m *Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = m.env.On_damage(m, b, c, d, e)
	a = m.M
	return f
}
func fn122(m *Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = m.env.On_moverect(m, b, c, d, e, f, g, h, i)
	a = m.M
	return j
}
func fn123(m *Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = m.env.On_movecursor(m, b, c, d, e, l2)
	a = m.M
	return f
}
func fn124(m *Module, l0 int32) int32 {
	var a int32
	a = m.env.On_bell(m)
	return a
}
func fn125(m *Module, l0 int32, l1 int32, l2 int32) int32 {
	var a int32
	a = m.env.On_resize(m, l0, l1)
	return a
}
func fn126(m *Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var f, c, g, a, d, e, h int32
	f = m.g0
	c = f - 16
	m.g0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l3
	g = m.g0
	a = g - 144
	m.g0 = a
	if l1 != 0 {
		d = l0
	} else {
		d = a + 142
	}
	*(*int32)(unsafe.Add(b, uint32(a)+132)) = d
	e = 0
	*(*int32)(unsafe.Add(b, uint32(a)+136)) = l1 - b2i32(l1 != e)
	memoryFill(m, a, e, int32(128))
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(e)
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = -1
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 41
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = a + 132
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = a + 143
	h = fn162(m, a, l2, l3)
	b = m.M
	m.g0 = a + 144
	m.g0 = c + 16
	return h
}
func fn127(m *Module) {
	return
}
func fn128(m *Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[14])) = 52
	return -1
}
func fn129(m *Module, l0 int32) int32 {
	a := m.M
	var d, b, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	fn127(m)
	a = m.M
	b = fn117(m, d)
	a = m.M
	if b != 0 {
		*(*int32)(unsafe.Add(a, _consts[14])) = b
		c = -1
	} else {
		c = 0
	}
	return c
}
func fn130(m *Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var e, a, c, d int32
	e = m.g0
	a = e - 16
	m.g0 = a
	c = -1
	if c < l2 {
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = 0
		*(*int32)(unsafe.Add(b, _consts[14])) = 52
		d = -1
	} else {
		*(*int32)(unsafe.Add(b, _consts[14])) = 28
		d = c
	}
	m.g0 = a + 16
	return d
}
func fn131(m *Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, b, d, i, t, K, L, o, j, N, e, u, v, w, O, k int32
	var x, c, f, p, y, z, P, Q, g, R, A, l, S, B, C, D int32
	var E, T, F, U, q, V, h, G, H, I, W, n, r, X, s int32
	_ = L
	J = m.g0
	b = J - 16
	m.g0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = i - d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	K = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	L = b2i32(i == d)
	if i == d {
		goto e
	}
	o = b
f:
	if i == d {
		goto g
	}
	j = 2
h:
	N = m.g0
	e = N - 16
	m.g0 = e
	u = -1
	if u < j {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 28
	k = u
a:
	m.g0 = e + 16
	x = t + l2
	if k == x {
		goto b
	}
	c = k
	f = o
	p = j
	y = x
j:
	if -1 < c {
		goto k
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = P | 32
	if p == 2 {
		s = z
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	s = l2 - Q
c:
	m.g0 = b + 16
	return s
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r
	X = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r + X
	s = l2
	goto c
e:
	o = b | 8
	goto f
g:
	j = 1
	goto h
i:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	w = fn119(m, K, o, j, e+12)
	a = m.M
	if w != v {
		*(*int32)(unsafe.Add(a, _consts[14])) = w
		k = -1
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	k = O
	goto a
k:
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = b2i32(uint32(g) < uint32(c))
	if uint32(g) < uint32(c) {
		goto l
	}
	A = 0
m:
	l = f + A
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(g) < uint32(c) {
		goto n
	}
	B = 0
o:
	C = c - B
	*(*int32)(unsafe.Add(a, uint32(l))) = S + C
	if uint32(g) < uint32(c) {
		goto p
	}
	D = 4
q:
	E = f + D
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = T - C
	F = y - c
	U = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	q = p - R
	V = m.g0
	h = V - 16
	m.g0 = h
	G = -1
	if G < q {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 28
	n = G
d:
	m.g0 = h + 16
	if F != n {
		c = n
		f = l
		p = q
		y = F
		goto j
	}
	goto b
l:
	A = 8
	goto m
n:
	B = g
	goto o
p:
	D = 12
	goto q
r:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = H
	I = fn119(m, U, l, q, h+12)
	a = m.M
	if I != H {
		*(*int32)(unsafe.Add(a, _consts[14])) = I
		n = -1
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)+12))
	n = W
	goto d
}
func fn132(m *Module, l0 int32, l1 int64, l2 int32) int64 {
	c := m.M
	var b, a int32
	b = m.g0
	a = b - 16
	m.g0 = a
	*(*int32)(unsafe.Add(c, _consts[14])) = 52
	m.g0 = a + 16
	return -1
}
func fn133(m *Module, l0 int32, l1 int64, l2 int32) int64 {
	b := m.M
	var f, g, a, c, d int32
	var h, e int64
	f = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	g = m.g0
	a = g - 16
	m.g0 = a
	c = fn118(m, f, l1, l2&255, a+8)
	b = m.M
	if c == 0 {
		h = *(*int64)(unsafe.Add(b, uint32(a)+8))
		e = h
	} else {
		if c == 76 {
			d = 70
		} else {
			d = c
		}
		*(*int32)(unsafe.Add(b, _consts[14])) = d
		e = -1
	}
	m.g0 = a + 16
	return e
}
func fn134(m *Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var e, a, c, d, f int32
	e = m.g0
	a = e - 144
	m.g0 = a
	if l1 != 0 {
		c = l0
	} else {
		c = a + 142
	}
	*(*int32)(unsafe.Add(b, uint32(a)+132)) = c
	d = 0
	*(*int32)(unsafe.Add(b, uint32(a)+136)) = l1 - b2i32(l1 != d)
	memoryFill(m, a, d, int32(128))
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(d)
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = -1
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 41
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = a + 132
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = a + 143
	f = fn162(m, a, l2, l3)
	b = m.M
	m.g0 = a + 144
	return f
}
func fn135(m *Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, h, e, q, i, j, c, r, k, s, l, f, g, d, t, n int32
	var u, o, v, p int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = q - i
	if uint32(e) < uint32(j) {
		c = e
	} else {
		c = j
	}
	if c == 0 {
		f = h
		g = e
	} else {
		if c == 0 {
		} else {
			memoryCopy(m, h, i, c)
		}
		r = *(*int32)(unsafe.Add(a, uint32(b)))
		k = r + c
		*(*int32)(unsafe.Add(a, uint32(b))) = k
		s = *(*int32)(unsafe.Add(a, uint32(b)+4))
		l = s - c
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
		f = k
		g = l
	}
	if uint32(g) < uint32(l2) {
		d = g
	} else {
		d = l2
	}
	if d == 0 {
		o = f
	} else {
		if d == 0 {
		} else {
			memoryCopy(m, f, l1, d)
		}
		t = *(*int32)(unsafe.Add(a, uint32(b)))
		n = t + d
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		u = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = u - d
		o = n
	}
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(v)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p
	return l2
}
func fn136(m *Module, l0 int32) int32 {
	b := m.M
	var u, d, v, e, w, j, f, x, g, a, k, l, n, o, h, p int32
	var q, r, i, s, t, y, c int32
	if l0&3 == 0 {
		a = l0
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if u != 0 {
		goto c
	}
	return l0 - l0
b:
	return c - l0
a:
	k = a + -5
	l = a + -4
d:
	n = 4
	o = k + n
	h = l + n
	p = *(*int32)(unsafe.Add(b, uint32(h)))
	q = -2139062144
	if (16843008-p|p)&q == q {
		k = o
		l = h
		goto d
	}
	r = o
	i = h
e:
	s = 1
	t = r + s
	y = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if y != 0 {
		r = t
		i = i + s
		goto e
	}
	c = t
	goto b
c:
	d = l0 + 1
	if d&3 == 0 {
		a = d
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if v == 0 {
		c = d
		goto b
	}
	e = l0 + 2
	if e&3 == 0 {
		a = e
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if w == 0 {
		c = e
		goto b
	}
	j = 3
	f = l0 + j
	if f&j == 0 {
		a = f
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if x == 0 {
		c = f
		goto b
	}
	g = l0 + 4
	if g&3 != 0 {
		c = g
		goto b
	}
	a = g
	goto a
}
func fn137(m *Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, F, G, q, h, H, r, I, J, s, i, K, t, L, u, v int32
	var j, N, w, O, P, Q, d, b, c, g, ac, k, x, l, y, R int32
	var S, T, U, z, A, n, o, V, W, X, B, C, p, Y, Z, aa int32
	var ab, D, e, f int32
	if (l1^l0)&3 == 0 {
		goto i
	}
	A = l1
	n = l2
	o = l0
d:
	if n == 0 {
		D = o
		goto c
	}
	V = A
	W = n
	X = o
j:
	B = V
	C = W
	p = X
k:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(Y)
	if Y != 0 {
		goto l
	}
	e = p
	f = C
a:
	if f == 0 {
		goto m
	}
	memoryFill(m, e, int32(0), f)
m:
	return e
c:
	e = D
	f = 0
	goto a
i:
	E = b2i32(l2 != 0)
	if l1&3 != 0 {
		goto n
	}
	d = l1
	b = l2
	c = l0
	g = E
b:
	if g == 0 {
		D = c
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ac != 0 {
		goto o
	}
	e = c
	f = b
	goto a
n:
	if l2 == 0 {
		d = l1
		b = l2
		c = l0
		g = E
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(F)
	if F == 0 {
		e = l0
		f = l2
		goto a
	}
	G = 1
	q = l0 + G
	h = l2 + -1
	H = 0
	r = l1 + G
	if r&3 == H {
		goto e
	}
	if h == 0 {
		goto e
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(I)
	if I == 0 {
		e = q
		f = h
		goto a
	}
	J = 2
	s = l0 + J
	i = l2 + -2
	K = 0
	t = l1 + J
	if t&3 == K {
		goto f
	}
	if i == 0 {
		goto f
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(L)
	if L == 0 {
		e = s
		f = i
		goto a
	}
	u = 3
	v = l0 + u
	j = l2 + -3
	N = 0
	w = l1 + u
	if w&u == N {
		goto g
	}
	if j == 0 {
		goto g
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(O)
	if O == 0 {
		e = v
		f = j
		goto a
	}
	P = 4
	Q = l2 + -4
	d = l1 + P
	b = Q
	c = l0 + P
	g = b2i32(Q != 0)
	goto b
e:
	d = r
	b = h
	c = q
	g = b2i32(h != H)
	goto b
f:
	d = t
	b = i
	c = s
	g = b2i32(i != K)
	goto b
g:
	d = w
	b = j
	c = v
	g = b2i32(j != N)
	goto b
o:
	if uint32(b) < 4 {
		A = d
		n = b
		o = c
		goto d
	}
	k = d
	x = b
	l = c
p:
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	R = -2139062144
	if (16843008-y|y)&R != R {
		V = k
		W = x
		X = l
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = y
	S = 4
	T = l + S
	U = k + S
	z = x + -4
	if 3 < uint32(z) {
		k = U
		x = z
		l = T
		goto p
	}
	A = U
	n = z
	o = T
	goto d
h:
	D = aa
	goto c
l:
	Z = 1
	aa = p + Z
	ab = C + -1
	if ab != 0 {
		B = B + Z
		C = ab
		p = aa
		goto k
	}
	goto h
	goto h
}
func fn138(m *Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, F, G, q, h, H, r, I, J, s, i, K, t, L, u, v int32
	var j, N, w, O, P, Q, d, b, c, g, ac, k, x, l, y, R int32
	var S, T, U, z, A, n, o, V, W, X, B, C, p, Y, Z, aa int32
	var ab, D, f, e int32
	if (l1^l0)&3 == 0 {
		goto i
	}
	A = l1
	n = l2
	o = l0
d:
	if n == 0 {
		D = o
		goto c
	}
	V = A
	W = n
	X = o
j:
	B = V
	C = W
	p = X
k:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(Y)
	if Y != 0 {
		goto l
	}
	f = p
	e = C
a:
	if e == 0 {
		goto m
	}
	memoryFill(m, f, int32(0), e)
m:
	return l0
c:
	f = D
	e = 0
	goto a
i:
	E = b2i32(l2 != 0)
	if l1&3 != 0 {
		goto n
	}
	d = l1
	b = l2
	c = l0
	g = E
b:
	if g == 0 {
		D = c
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ac != 0 {
		goto o
	}
	f = c
	e = b
	goto a
n:
	if l2 == 0 {
		d = l1
		b = l2
		c = l0
		g = E
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(F)
	if F == 0 {
		f = l0
		e = l2
		goto a
	}
	G = 1
	q = l0 + G
	h = l2 + -1
	H = 0
	r = l1 + G
	if r&3 == H {
		goto e
	}
	if h == 0 {
		goto e
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(I)
	if I == 0 {
		f = q
		e = h
		goto a
	}
	J = 2
	s = l0 + J
	i = l2 + -2
	K = 0
	t = l1 + J
	if t&3 == K {
		goto f
	}
	if i == 0 {
		goto f
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(L)
	if L == 0 {
		f = s
		e = i
		goto a
	}
	u = 3
	v = l0 + u
	j = l2 + -3
	N = 0
	w = l1 + u
	if w&u == N {
		goto g
	}
	if j == 0 {
		goto g
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(O)
	if O == 0 {
		f = v
		e = j
		goto a
	}
	P = 4
	Q = l2 + -4
	d = l1 + P
	b = Q
	c = l0 + P
	g = b2i32(Q != 0)
	goto b
e:
	d = r
	b = h
	c = q
	g = b2i32(h != H)
	goto b
f:
	d = t
	b = i
	c = s
	g = b2i32(i != K)
	goto b
g:
	d = w
	b = j
	c = v
	g = b2i32(j != N)
	goto b
o:
	if uint32(b) < 4 {
		A = d
		n = b
		o = c
		goto d
	}
	k = d
	x = b
	l = c
p:
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	R = -2139062144
	if (16843008-y|y)&R != R {
		V = k
		W = x
		X = l
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = y
	S = 4
	T = l + S
	U = k + S
	z = x + -4
	if 3 < uint32(z) {
		k = U
		x = z
		l = T
		goto p
	}
	A = U
	n = z
	o = T
	goto d
h:
	D = aa
	goto c
l:
	Z = 1
	aa = p + Z
	ab = C + -1
	if ab != 0 {
		B = B + Z
		C = ab
		p = aa
		goto k
	}
	goto h
	goto h
}
func fn139(m *Module, l0 int32) int32 {
	c := m.M
	var a, b int32
	a = 0
	for {
		b = *(*int32)(unsafe.Add(c, uint32(l0+a)))
		if b != 0 {
			a = a + 4
			continue
		}
		break
		break
	}
	return (a + 0) >> 2
}
func fn140(m *Module, l0 int32) int32 {
	a := m.M
	var b, c, d int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l0
	b = 65536
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 65536
	d = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int32)(unsafe.Add(a, _consts[16])) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l0
	return 0
}
func fn141(m *Module, l0 int32, l1 int32) int32 {
	c := m.M
	var b, a int32
	b = m.g0
	a = b - 16
	m.g0 = a
	*(*int32)(unsafe.Add(c, _consts[14])) = 52
	m.g0 = a + 16
	return -1
}
func fn142(m *Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, b, d, n, o, p, e, q, f, g, h, r, s, c int32
	var i, j, k, t, u, v, w int64
	l = m.g0
	b = l - 16
	m.g0 = b
	d = -28
	if l4&-3|l0&3 != 0 {
		c = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == l1 {
		goto c
	}
	c = -6
a:
	m.g0 = b + 16
	return c
c:
	if l3 == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 999999999 < uint32(o) {
		c = d
		goto a
	}
	if l4 == 0 {
		goto d
	}
	p = m.g0
	e = p - 16
	m.g0 = e
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = fn116(m, q, 1, e+8)
	a = m.M
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = f
	h = -1
f:
	m.g0 = e + 16
	if h != 0 {
		c = d
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	v = *(*int64)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if !(-1 < u-v-i64_extend_i32_u(b2i32(r < s))) {
		c = -73
		goto a
	}
b:
	wasm_trap_unreachable()
	for {
	}
d:
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	if w < 0 {
		c = d
		goto a
	}
	goto b
e:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	i = *(*int64)(unsafe.Add(a, uint32(e)+8))
	j = 1000000000
	k = i64_div_u_s(i, j)
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	t = i - k*j
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(t)
	h = g
	goto f
}
func fn143(m *Module, l0 int32, l1 int32, l2 int32) int32 {
	var a int32
	if 1 < uint32(l2) {
		a = -28
	} else {
		a = 0
	}
	return a
}
func fn144(m *Module, l0 int32, l1 int32, l2 int32) {
	return
}
func fn145(m *Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, c, g, h, i, j, d, k, l, e, n, o int32
	f = m.g0
	b = f - 16
	m.g0 = b
	c = -100
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != l1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h != l1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i != l1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j != l1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	d = c + 4
	if d != 0 {
		c = d
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k != l1 {
		goto a
	}
c:
	l = m.g0
	e = l - 16
	m.g0 = e
	if 0|l0&3 != 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == l1 {
		goto e
	}
d:
	m.g0 = e + 16
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == l1 {
		goto c
	}
a:
	m.g0 = b + 16
	return
e:
	wasm_trap_unreachable()
	for {
	}
}
func fn146(m *Module, l0 int32) int32 {
	a := m.M
	var y, z, A, i, o, B, C, j, b, k, p, q, f, r, s, d int32
	var t, l, u, c, D, e, v, E, F, G, H, w, I, n, J, K int32
	var g, x, h int32
	_ = J
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[17]))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if z == 71756 {
		goto c
	}
	i = 71756
	*(*int32)(unsafe.Add(a, _consts[17])) = i
	o = 65536
	B = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = B
	*(*int32)(unsafe.Add(a, _consts[19])) = o
	*(*int32)(unsafe.Add(a, _consts[20])) = 65536
	C = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[21])) = C
	*(*int32)(unsafe.Add(a, _consts[16])) = o
	*(*int32)(unsafe.Add(a, _consts[22])) = i
	*(*int32)(unsafe.Add(a, _consts[23])) = i
c:
	j = *(*int32)(unsafe.Add(a, _consts[24]))
	if A&-1073741825 == j {
		h = y
		goto b
	}
	b = l0 + 68
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k != 0 {
		goto d
	}
	p = j
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	q = 1
	if k == 0 {
		h = q
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	r = j | 1073741824
	if f != 0 {
		goto f
	}
	s = r
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if f == 0 {
		h = q
		goto b
	}
	d = f
h:
	if d&1073741824 != 0 {
		c = d
		goto i
	}
	t = d | 1073741824
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l == d {
		goto j
	}
	u = l
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if l != d {
		goto l
	}
	c = t
i:
	D = m.g0
	e = D - 16
	m.g0 = e
	v = -100
m:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if E != c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if F != c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if G != c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H != c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	w = v + 4
	if w != 0 {
		v = w
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I != c {
		goto a
	}
n:
	n = 0
	J = fn142(m, b, c, n, n, n)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if K == c {
		goto n
	}
a:
	m.g0 = e + 16
l:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g != 0 {
		goto o
	}
	x = r
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if g != 0 {
		d = g
		goto h
	}
	h = 1
b:
	return h
d:
	p = k
	goto e
f:
	s = f
	goto g
j:
	u = t
	goto k
o:
	x = g
	goto p
}
func fn147(m *Module, l0 int32) {
	c := m.M
	var b, a, d, e int32
	_ = e
	b = l0 + 68
	for {
		a = *(*int32)(unsafe.Add(c, uint32(b)))
		if a == a {
			d = 0
		} else {
			d = a
		}
		*(*int32)(unsafe.Add(c, uint32(b))) = d
		if a != a {
			continue
		}
		break
		break
	}
	if a&1073741824 == 0 {
	} else {
		e = fn143(m, b, 1, 0)
		c = m.M
	}
	return
}
func fn148(m *Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = c + -1 | c
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d&8 == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
		b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
		e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b + e
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d | 32
	return -1
}
func fn149(m *Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, o, p, i, u, q, v, r, d, w, x, j, y, c, z int32
	var s, e, A, t, B, f, b, g, h, C, k int32
	l = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if l != 0 {
		r = l
		goto c
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	*(*int32)(unsafe.Add(a, uint32(l2)+64)) = o + -1 | o
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if p&8 == n {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = p | 32
	q = -1
e:
	if q != 0 {
		k = n
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	r = v
c:
	d = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(l1) <= uint32(r-d) {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	x = m.t0[w].(func(*Module, int32, int32, int32) int32)(m, l2, l0, l1)
	a = m.M
	return x
a:
	return k
d:
	*(*int64)(unsafe.Add(a, uint32(l2)+4)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = i
	u = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = i + u
	q = 0
	goto e
f:
	j = 0
	y = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if y < j {
		f = l0
		b = l1
		g = d
		h = j
		goto b
	}
	if l1 == 0 {
		f = l0
		b = l1
		g = d
		h = j
		goto b
	}
	c = 0
g:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0+l1+c+-1))))
	if z == 10 {
		goto h
	}
	s = c + -1
	if l1+s != 0 {
		c = s
		goto g
	}
	f = l0
	b = l1
	g = d
	h = 0
b:
	if b == 0 {
		goto i
	}
	memoryCopy(m, g, f, b)
i:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = C + b
	k = h + b
	goto a
h:
	e = l1 + c
	A = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	t = m.t0[A].(func(*Module, int32, int32, int32) int32)(m, l2, l0, e)
	a = m.M
	if uint32(t) < uint32(e) {
		k = t
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	f = e + l0
	b = 0 - c
	g = B
	h = e
	goto b
}
func fn150(m *Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, U, V, W, X, r, c, s, w, x, i, y, z, e, A, t int32
	var B, C, j, D, k, E, b, F, G, H, I, u, Y, J, Z, K int32
	var l, aa, ab, L, N, ac, g, ad, O, n, ae, P, af, o, d, p int32
	var q, ag, h, v, f, Q, R, S, ah int32
	_ = X
	T = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	if 0 <= T {
		goto e
	}
	E = 1
f:
	b = l2 * l1
	F = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if F != 0 {
		K = F
		goto g
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = H + -1 | H
	I = *(*int32)(unsafe.Add(a, uint32(l3)))
	if I&8 == G {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = I | 32
	J = -1
i:
	if J != 0 {
		h = G
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	K = Z
g:
	l = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(b) <= uint32(K-l) {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	ab = m.t0[aa].(func(*Module, int32, int32, int32) int32)(m, l3, l0, b)
	a = m.M
	h = ab
a:
	if E != 0 {
		goto d
	}
	v = l3 + 68
k:
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	if f == f {
		goto l
	}
	Q = f
m:
	*(*int32)(unsafe.Add(a, uint32(v))) = Q
	if f != f {
		goto k
	}
	if f&1073741824 == 0 {
		goto d
	}
	R = 1
	fn144(m, v, R, R)
	a = m.M
d:
	if h != b {
		goto n
	}
	if l1 != 0 {
		goto o
	}
	S = 0
p:
	return S
e:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[17]))
	W = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	if V == 71756 {
		goto q
	}
	X = fn140(m, 71756)
	a = m.M
q:
	r = *(*int32)(unsafe.Add(a, _consts[24]))
	if W&-1073741825 == r {
		k = U
		goto b
	}
	c = l3 + 68
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s != 0 {
		goto r
	}
	w = r
s:
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	x = 1
	if s == 0 {
		k = x
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	y = r | 1073741824
	if i != 0 {
		goto t
	}
	z = y
u:
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if i == 0 {
		k = x
		goto b
	}
	e = i
v:
	if e&1073741824 != 0 {
		C = e
		goto w
	}
	A = e | 1073741824
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if t == e {
		goto x
	}
	B = t
y:
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if t != e {
		goto z
	}
	C = A
w:
	fn145(m, c, C, 1)
	a = m.M
z:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j != 0 {
		goto A
	}
	D = y
B:
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if j != 0 {
		e = j
		goto v
	}
	k = 1
b:
	E = b2i32(k == 0)
	goto f
r:
	w = s
	goto s
t:
	z = i
	goto u
x:
	B = A
	goto y
A:
	D = j
	goto B
h:
	*(*int64)(unsafe.Add(a, uint32(l3)+4)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = u
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = u + Y
	J = 0
	goto i
j:
	L = 0
	if b != 0 {
		goto C
	}
	o = l0
	d = b
	p = l
	q = L
c:
	if d == 0 {
		goto D
	}
	memoryCopy(m, p, o, d)
D:
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = ag + d
	h = q + d
	goto a
C:
	N = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+72))
	if !(N <= ac) {
		o = l0
		d = b
		p = l
		q = L
		goto c
	}
	g = N
E:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0+b+g+-1))))
	if ad == 10 {
		goto F
	}
	O = g + -1
	if b+O != 0 {
		g = O
		goto E
	}
	o = l0
	d = b
	p = l
	q = 0
	goto c
F:
	n = b + g
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	P = m.t0[ae].(func(*Module, int32, int32, int32) int32)(m, l3, l0, n)
	a = m.M
	if uint32(P) < uint32(n) {
		h = P
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	o = n + l0
	d = 0 - g
	p = af
	q = n
	goto c
l:
	Q = 0
	goto m
n:
	ah = i32_div_u_s(h, l1)
	return ah
o:
	S = l2
	goto p
}
func fn151(m *Module, l0 int32, l1 int32) int32 {
	return l0
}
func fn152(m *Module, l0 int32, l1 int32) int32 {
	return l0
}
func fn153(m *Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h int32
	b = *(*int32)(unsafe.Add(a, _consts[25]))
	if b != 0 {
		d = b
	} else {
		c = 71868
		*(*int32)(unsafe.Add(a, _consts[25])) = c
		d = c
	}
	if 76 < uint32(l0) {
		e = 0
	} else {
		e = l0
	}
	f = int32(*(*uint16)(unsafe.Add(a, uint32(e<<1)+uint32(_consts[26]))))
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	h = fn151(m, f+69300, g)
	a = m.M
	return h
}
func fn154(m *Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var t, H, g, u, v, h, I, i, w, x, j, J, k, y, z, A int32
	var l, K, B, c, a, b, L, n, q, N, C, D, E, r, s, o int32
	var e, f, p, F, O, G int32
	t = 0
	if l0&3 == t {
		goto d
	}
	if l2 == 0 {
		goto d
	}
	H = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
	if H != l1&255 {
		goto f
	}
	e = l0
	f = l2
b:
	p = e
	F = f
g:
	O = int32(*(*uint8)(unsafe.Add(d, uint32(p))))
	if O != l1&255 {
		goto h
	}
	return p
c:
	return 0
a:
	if c == 0 {
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(d, uint32(a))))
	if L == l1&255 {
		s = a
		o = b
		goto e
	}
	if uint32(b) < 4 {
		s = a
		o = b
		goto e
	}
	n = a
	q = b
i:
	N = *(*int32)(unsafe.Add(d, uint32(n)))
	C = N ^ l1&255*16843009
	D = -2139062144
	if (16843008-C|C)&D != D {
		e = n
		f = q
		goto b
	}
	E = n + 4
	r = q + -4
	if 3 < uint32(r) {
		n = E
		q = r
		goto i
	}
	s = E
	o = r
e:
	if o == 0 {
		goto c
	}
	e = s
	f = o
	goto b
d:
	c = b2i32(l2 != t)
	a = l0
	b = l2
	goto a
f:
	g = l2 + -1
	u = 0
	v = b2i32(g != u)
	h = l0 + 1
	if h&3 == u {
		c = v
		a = h
		b = g
		goto a
	}
	if g == 0 {
		c = v
		a = h
		b = g
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(d, uint32(h))))
	if I == l1&255 {
		e = h
		f = g
		goto b
	}
	i = l2 + -2
	w = 0
	x = b2i32(i != w)
	j = l0 + 2
	if j&3 == w {
		c = x
		a = j
		b = i
		goto a
	}
	if i == 0 {
		c = x
		a = j
		b = i
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(d, uint32(j))))
	if J == l1&255 {
		e = j
		f = i
		goto b
	}
	k = l2 + -3
	y = 0
	z = b2i32(k != y)
	A = 3
	l = l0 + A
	if l&A == y {
		c = z
		a = l
		b = k
		goto a
	}
	if k == 0 {
		c = z
		a = l
		b = k
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(d, uint32(l))))
	if K == l1&255 {
		e = l
		f = k
		goto b
	}
	B = l2 + -4
	c = b2i32(B != 0)
	a = l0 + 4
	b = B
	goto a
h:
	G = F + -1
	if G != 0 {
		p = p + 1
		F = G
		goto g
	}
	goto c
	goto c
}
func fn155(m *Module, l0 int32, l1 int32) int32 {
	d := m.M
	var u, J, g, v, w, h, K, i, x, y, j, L, k, z, A, B int32
	var l, N, C, c, a, b, O, n, q, P, D, E, F, r, s, o int32
	var e, f, p, G, Q, H, t, I int32
	u = 0
	if l0&3 == u {
		goto d
	}
	if l1 == 0 {
		goto d
	}
	J = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
	if J != 0 {
		goto f
	}
	e = l0
	f = l1
b:
	p = e
	G = f
g:
	Q = int32(*(*uint8)(unsafe.Add(d, uint32(p))))
	if Q != 0 {
		goto h
	}
	t = p
i:
	if t != 0 {
		goto j
	}
	I = l1
k:
	return I
c:
	t = 0
	goto i
a:
	if c == 0 {
		goto c
	}
	O = int32(*(*uint8)(unsafe.Add(d, uint32(a))))
	if O == 0 {
		s = a
		o = b
		goto e
	}
	if uint32(b) < 4 {
		s = a
		o = b
		goto e
	}
	n = a
	q = b
l:
	P = *(*int32)(unsafe.Add(d, uint32(n)))
	D = P ^ 0
	E = -2139062144
	if (16843008-D|D)&E != E {
		e = n
		f = q
		goto b
	}
	F = n + 4
	r = q + -4
	if 3 < uint32(r) {
		n = F
		q = r
		goto l
	}
	s = F
	o = r
e:
	if o == 0 {
		goto c
	}
	e = s
	f = o
	goto b
d:
	c = b2i32(l1 != u)
	a = l0
	b = l1
	goto a
f:
	g = l1 + -1
	v = 0
	w = b2i32(g != v)
	h = l0 + 1
	if h&3 == v {
		c = w
		a = h
		b = g
		goto a
	}
	if g == 0 {
		c = w
		a = h
		b = g
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(d, uint32(h))))
	if K == 0 {
		e = h
		f = g
		goto b
	}
	i = l1 + -2
	x = 0
	y = b2i32(i != x)
	j = l0 + 2
	if j&3 == x {
		c = y
		a = j
		b = i
		goto a
	}
	if i == 0 {
		c = y
		a = j
		b = i
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(d, uint32(j))))
	if L == 0 {
		e = j
		f = i
		goto b
	}
	k = l1 + -3
	z = 0
	A = b2i32(k != z)
	B = 3
	l = l0 + B
	if l&B == z {
		c = A
		a = l
		b = k
		goto a
	}
	if k == 0 {
		c = A
		a = l
		b = k
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(d, uint32(l))))
	if N == 0 {
		e = l
		f = k
		goto b
	}
	C = l1 + -4
	c = b2i32(C != 0)
	a = l0 + 4
	b = C
	goto a
h:
	H = G + -1
	if H != 0 {
		p = p + 1
		G = H
		goto g
	}
	goto c
j:
	I = t - l0
	goto k
}
func fn156(m *Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, f, g, k, l, n, h, i, o, p, q, c, d, r, s int32
	var t, u, j int32
	a = l1
	if l0 == 0 {
		j = 1
		goto a
	}
	if 127 < uint32(a) {
		goto b
	}
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	return 1
a:
	return j
b:
	e = *(*int32)(unsafe.Add(b, _consts[25]))
	if e != 0 {
		g = e
		goto c
	}
	f = 71868
	*(*int32)(unsafe.Add(b, _consts[25])) = f
	g = f
c:
	k = *(*int32)(unsafe.Add(b, uint32(g)))
	if k != 0 {
		goto d
	}
	if a&-128 == 57216 {
		goto e
	}
	*(*int32)(unsafe.Add(b, _consts[14])) = 25
f:
	j = -1
	goto a
d:
	if 2047 < uint32(a) {
		goto g
	}
	l = a&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(l)
	n = int32(uint32(a)>>6) | 192
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(n)
	return 2
e:
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	return 1
g:
	if uint32(a) < 55296 {
		goto h
	}
	if a&-8192 != 57344 {
		goto i
	}
h:
	h = 63
	i = 128
	o = a&h | i
	*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(o)
	p = int32(uint32(a)>>12) | 224
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(p)
	q = int32(uint32(a)>>6)&h | i
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(q)
	return 3
i:
	if !(1048575 < uint32(a+-65536)) {
		c = 63
		d = 128
		r = a&c | d
		*(*uint8)(unsafe.Add(b, uint32(l0)+3)) = uint8(r)
		s = int32(uint32(a)>>18) | 240
		*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(s)
		t = int32(uint32(a)>>6)&c | d
		*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(t)
		u = int32(uint32(a)>>12)&c | d
		*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(u)
		return 4
	}
	*(*int32)(unsafe.Add(b, _consts[14])) = 25
	goto f
}
func fn157(m *Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, f, g, h, l, n, o, i, j, p, q, r, d, e, s, t int32
	var u, v, k, c int32
	a = l1
	if l0 == 0 {
		return 0
	}
	if l0 == 0 {
		k = 1
		goto b
	}
	if 127 < uint32(a) {
		goto c
	}
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	c = 1
a:
	return c
b:
	c = k
	goto a
c:
	f = *(*int32)(unsafe.Add(b, _consts[25]))
	if f != 0 {
		h = f
		goto d
	}
	g = 71868
	*(*int32)(unsafe.Add(b, _consts[25])) = g
	h = g
d:
	l = *(*int32)(unsafe.Add(b, uint32(h)))
	if l != 0 {
		goto e
	}
	if a&-128 == 57216 {
		goto f
	}
	*(*int32)(unsafe.Add(b, _consts[14])) = 25
g:
	k = -1
	goto b
e:
	if 2047 < uint32(a) {
		goto h
	}
	n = a&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(n)
	o = int32(uint32(a)>>6) | 192
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(o)
	c = 2
	goto a
f:
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	c = 1
	goto a
h:
	if uint32(a) < 55296 {
		goto i
	}
	if a&-8192 != 57344 {
		goto j
	}
i:
	i = 63
	j = 128
	p = a&i | j
	*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(p)
	q = int32(uint32(a)>>12) | 224
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(q)
	r = int32(uint32(a)>>6)&i | j
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(r)
	c = 3
	goto a
j:
	if !(1048575 < uint32(a+-65536)) {
		d = 63
		e = 128
		s = a&d | e
		*(*uint8)(unsafe.Add(b, uint32(l0)+3)) = uint8(s)
		t = int32(uint32(a)>>18) | 240
		*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(t)
		u = int32(uint32(a)>>6)&d | e
		*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(u)
		v = int32(uint32(a)>>12)&d | e
		*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(v)
		c = 4
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[14])) = 25
	goto g
}
func fn158(m *Module, l0 float64, l1 int32) float64 {
	a := m.M
	var f, g int64
	var h, c, i, d, l, n int32
	var b, o, j, e, k float64
	f = i64_reinterpret_f64(l0)
	h = 2047
	c = i32_wrap_i64(int64(uint64(f)>>52)) & h
	if c == h {
		k = l0
		goto a
	}
	if c != 0 {
		goto d
	}
	if f64_ne(l0, float64(0)) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	return l0
a:
	return k
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + -1022
	k = f64_reinterpret_i64(f&-9218868437227405313 | 4602678819172646912)
	goto a
e:
	b = f64_mul(l0, float64(1.8446744073709552e+19))
	g = i64_reinterpret_f64(b)
	i = 2047
	d = i32_wrap_i64(int64(uint64(g)>>52)) & i
	if d == i {
		j = b
		goto b
	}
	if d != 0 {
		goto f
	}
	if f64_ne(b, float64(0)) != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	e = b
c:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = n + -64
	return e
b:
	e = j
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + -1022
	j = f64_reinterpret_i64(g&-9218868437227405313 | 4602678819172646912)
	goto b
g:
	o = fn158(m, f64_mul(b, float64(1.8446744073709552e+19)), l1)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + -64
	e = o
	goto c
}
func fn159(m *Module, l0 float64, l1 int32) float64 {
	var c, d, a float64
	var e, f, g, h, b int32
	if l1 < 1024 {
		if -1023 < l1 {
			a = l0
			b = l1
		} else {
			d = f64_mul(l0, float64(2.004168360008973e-292))
			if uint32(l1) <= 4294965304 {
				g = -2960
				if uint32(g) < uint32(l1) {
					h = l1
				} else {
					h = g
				}
				a = f64_mul(d, float64(2.004168360008973e-292))
				b = h + 1938
			} else {
				a = d
				b = l1 + 969
			}
		}
	} else {
		c = f64_mul(l0, float64(8.98846567431158e+307))
		if 2047 <= uint32(l1) {
			e = 3069
			if uint32(l1) < uint32(e) {
				f = l1
			} else {
				f = e
			}
			a = f64_mul(c, float64(8.98846567431158e+307))
			b = f + -2046
		} else {
			a = c
			b = l1 + -1023
		}
	}
	return f64_mul(a, f64_reinterpret_i64(i64_extend_i32_u(b+1023)<<52))
}
func fn160(m *Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, d, x, e, y, k, f, z, g, b, l, n, o, p, h, q int32
	var r, s, i, t, u, A, c, j, B, v int32
	if l0&3 == 0 {
		b = l0
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if w != 0 {
		goto c
	}
	j = l0 - l0
d:
	B = fn150(m, l0, 1, j, l1)
	a = m.M
	if j != B {
		goto e
	}
	v = 0
f:
	return v
b:
	j = c - l0
	goto d
a:
	l = b + -5
	n = b + -4
g:
	o = 4
	p = l + o
	h = n + o
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	r = -2139062144
	if (16843008-q|q)&r == r {
		l = p
		n = h
		goto g
	}
	s = p
	i = h
h:
	t = 1
	u = s + t
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if A != 0 {
		s = u
		i = i + t
		goto h
	}
	c = u
	goto b
c:
	d = l0 + 1
	if d&3 == 0 {
		b = d
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if x == 0 {
		c = d
		goto b
	}
	e = l0 + 2
	if e&3 == 0 {
		b = e
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if y == 0 {
		c = e
		goto b
	}
	k = 3
	f = l0 + k
	if f&k == 0 {
		b = f
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if z == 0 {
		c = f
		goto b
	}
	g = l0 + 4
	if g&3 != 0 {
		c = g
		goto b
	}
	b = g
	goto a
e:
	v = -1
	goto f
}
func fn161(m *Module) {
	wasm_trap_unreachable()
	for {
	}
}
func fn162(m *Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, S, b, T, U, V, W, X, Y, k, c, l, w, x, g, y int32
	var z, d, A, n, B, C, h, D, i, E, F, Z, aa, G, ab, o int32
	var H, I, J, p, ac, K, L, ad, q, r, j, ae, af, ag, N, O int32
	var P, s, t, e, Q, R, u int32
	var f int64
	_, _ = Y, af
	v = 0
	S = m.g0
	b = S - 208
	m.g0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l2
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l2
	T = fn163(m, v, l1, b+200, b+80, b+160)
	a = m.M
	if v <= T {
		goto c
	}
	u = -1
b:
	m.g0 = b + 208
	return u
c:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if 0 <= U {
		goto d
	}
	E = 1
e:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = F & -33
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if Z != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 80
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	o = aa
g:
	H = -1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = I + H | I
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if J&8 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = J | 32
	K = -1
i:
	if K != 0 {
		q = H
		r = o
		goto j
	}
	L = o
k:
	ad = fn163(m, l0, l1, b+200, b+80, b+160)
	a = m.M
	q = ad
	r = L
j:
	if r == 0 {
		O = q
		goto l
	}
	j = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	af = m.t0[ae].(func(*Module, int32, int32, int32) int32)(m, l0, j, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	if ag != 0 {
		goto m
	}
	N = -1
n:
	O = N
l:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = P | F&32
	if P&32 != 0 {
		goto o
	}
	s = O
p:
	if E != 0 {
		u = s
		goto b
	}
	t = l0 + 68
q:
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	if e == e {
		goto r
	}
	Q = e
s:
	*(*int32)(unsafe.Add(a, uint32(t))) = Q
	if e != e {
		goto q
	}
	if e&1073741824 == 0 {
		goto t
	}
	R = 1
	fn144(m, t, R, R)
	a = m.M
t:
	u = s
	goto b
d:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[17]))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if W == 71756 {
		goto u
	}
	Y = fn140(m, 71756)
	a = m.M
u:
	k = *(*int32)(unsafe.Add(a, _consts[24]))
	if X&-1073741825 == k {
		i = V
		goto a
	}
	c = l0 + 68
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l != 0 {
		goto v
	}
	w = k
w:
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	x = 1
	if l == 0 {
		i = x
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	y = k | 1073741824
	if g != 0 {
		goto x
	}
	z = y
y:
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if g == 0 {
		i = x
		goto a
	}
	d = g
z:
	if d&1073741824 != 0 {
		C = d
		goto A
	}
	A = d | 1073741824
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n == d {
		goto B
	}
	B = n
C:
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if n != d {
		goto D
	}
	C = A
A:
	fn145(m, c, C, 1)
	a = m.M
D:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h != 0 {
		goto E
	}
	D = y
F:
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if h != 0 {
		d = h
		goto z
	}
	i = 1
a:
	E = b2i32(i == 0)
	goto e
v:
	w = l
	goto w
x:
	z = g
	goto y
B:
	B = A
	goto C
E:
	D = h
	goto F
f:
	G = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ab != 0 {
		L = G
		goto k
	}
	o = G
	goto g
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p + ac
	K = 0
	goto i
m:
	N = q
	goto n
o:
	s = -1
	goto p
r:
	Q = 0
	goto s
}
func fn163(m *Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var cu, j1, b, V, bp, fh, p, fi, fj, fk, fl, f, i, j, k, cv int32
	var e, fm, ag, fn, fo, bq, cw, j2, fp, cx, j3, G, cy, br, fq, j4 int32
	var j5, fr, fs, cz, ft, j6, j7, aU, aV, ah, aW, fu, fv, fw, fx, aX int32
	var fy, cA, cB, fz, fA, fB, A, aY, H, j8, cC, j9, ka, fC, fD, fE int32
	var fF, kb, cD, cE, bs, fG, fH, ai, aj, bt, bu, kc, cF, kd, fI, fJ int32
	var ke, fK, fL, kf, fM, fN, fO, fP, fQ, fR, fS, fT, fU, B, cG, kg int32
	var fV, n, g, W, c, kh, fW, ki, cH, kj, fX, fY, fZ, f0, f1, f2 int32
	var f3, cI, cJ, f4, f5, cK, f6, cL, kk, f7, X, d, C, bv, bw, f8 int32
	var l, ak, f9, bx, by, h, ga, cM, gb, q, I, kl, km, kn, ko, kp int32
	var kq, kr, gc, gd, bz, aZ, cN, cO, ge, gf, bA, ks, kt, gg, cP, ku int32
	var bB, cQ, gh, gi, gj, gk, gl, a0, a1, gm, cR, kv, cS, gn, gp, bC int32
	var cT, gq, cU, kw, cV, cW, gr, kx, J, K, v, L, N, cX, gs, gt int32
	var ky, kz, gu, gv, gw, gx, gy, kA, kB, kC, gz, gA, al, gB, cY, gC int32
	var bD, cZ, gD, gE, kD, kE, c0, kF, a2, am, bE, kG, c1, gF, kH, kI int32
	var c2, gG, kJ, kK, gH, c3, c4, a3, c5, gI, gJ, kL, bF, c6, r, kM int32
	var a4, an, bG, kN, c7, gK, kO, kP, c8, gL, kQ, kR, gM, c9, gN, gO int32
	var kS, da, db, kT, kU, O, kV, a5, ao, bH, kW, dc, gP, kX, kY, dd int32
	var gQ, kZ, k0, gR, k1, de, gS, D, df, ap, aq, ar, bI, k2, dg, gT int32
	var k3, k4, dh, k5, gU, di, k6, k7, a6, k8, k9, gV, gW, gX, gY, gZ int32
	var la, as, bJ, lb, dj, g1, lc, ld, dk, g2, le, lf, g3, a7, g4, dl int32
	var lg, g5, g6, g7, g8, lh, g9, ha, Y, Z, at, bK, li, hb, s, dm int32
	var hc, dn, do, au, dp, hd, dq, he, bL, hf, hg, a8, a9, hh, lj, lk int32
	var bM, dr, ds, dt, ll, hi, lm, aa, av, hj, hk, hl, ba, ln, hm, hn int32
	var bN, ho, hp, du, hq, lo, dv, bO, dw, lp, dx, dy, dz, hr, dA, P int32
	var w, hs, ht, hu, hv, hw, hx, hy, aw, hz, lq, hA, dB, hB, hC, hD int32
	var hE, E, dC, hF, hG, hH, hI, hJ, dD, hK, hL, hM, hN, hO, hP, ab int32
	var hQ, dE, dF, bP, lr, hR, ls, hS, hT, ac, bQ, hU, dG, lt, hV, bb int32
	var dH, hW, hX, hY, hZ, h0, h1, bR, bS, bT, h2, h3, dI, x, t, h4 int32
	var y, dJ, lu, h5, h6, lv, h7, dK, h8, h9, bc, ia, bU, ib, ic, dL int32
	var lw, id, ie, ig, ih, lx, bd, ii, dM, ij, dN, ik, dO, il, dP, im int32
	var o, be, ad, dQ, in, dR, ly, io, ip, iq, dS, ir, bV, dT, is, dU int32
	var lz, dV, dW, it, lA, bW, iu, dX, dY, iv, iw, ix, bX, iy, Q, dZ int32
	var ax, bY, lB, d0, iz, lC, lD, d1, iA, lE, lF, lG, lH, ay, bZ, lI int32
	var d2, iB, lJ, lK, d3, iC, lL, lM, d4, b0, d5, iD, b1, d6, iE, d7 int32
	var lN, d8, d9, iF, lO, az, ea, eb, iG, bf, iH, iI, lP, aA, lQ, lR int32
	var b2, lS, lT, ec, bg, ed, iJ, b3, ee, iK, ef, lU, eg, eh, iL, lV int32
	var b4, iM, iN, lW, iO, iP, lX, ei, iQ, b5, ej, iR, lY, bh, aB, b6 int32
	var lZ, ek, iS, l5, l6, el, iT, l7, l8, iU, bi, b7, em, iV, b8, en int32
	var iW, eo, l9, ep, eq, iX, ma, er, iY, iZ, mb, aC, i0, mc, md, es int32
	var me, mf, aD, et, mg, i1, mh, b9, i2, eu, ev, i3, mi, bj, aE, ca int32
	var mj, ew, i4, mk, ml, ex, i5, mm, mn, mo, mp, aF, cb, mq, ey, i6 int32
	var mr, ms, ez, i7, mt, mu, i8, i9, u, ja, jb, jc, jd, bk, mv, eA int32
	var je, eB, jf, cc, eC, jg, eD, mw, eE, eF, jh, mx, eG, ji, jj, my int32
	var eH, jk, eI, mz, jl, bl, jm, mA, mB, jn, eJ, mC, cd, eK, bm, jo int32
	var eL, R, eM, aG, ce, mD, eN, jp, mE, mF, eO, jq, mG, mH, mI, mJ int32
	var aH, cf, mK, eP, jr, mL, mM, eQ, js, mN, mO, mP, mQ, ae, cg, mR int32
	var eR, jt, mS, mT, eS, ju, mU, mV, mW, mX, aI, ch, mY, eT, jv, mZ int32
	var m0, eU, jw, m1, m2, jx, jy, aJ, af, S, T, aK, aL, bn, ci, U int32
	var F, eV, aM, cj, m3, eW, jz, m4, m5, eX, jA, m6, m7, m8, m9, aN int32
	var ck, na, eY, jB, jC, nb, nc, eZ, jD, nd, ne, aO, cl, nf, e0, jE int32
	var jF, ng, nh, e1, jG, ni, nj, nk, nl, aP, cm, nm, e2, jH, nn, no int32
	var e3, jI, np, nq, aQ int32
	var nr, ns, jJ, e4, jK, jL, e5, jM, cn, jN, aR, co, jO, e6, e7, jP int64
	var jQ, jR, jS, nt, e8, jT, e9, nu int64
	var cp, z, nv, jU, cq, aS, jV, fa, jW, fb, aT, jX, jY, cr, cs, fc float64
	var fd, jZ, j0, bo, ct, fe, ff, fg float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = j5, kc, kz, kG, kI, kK, kN, kP, kR, kU, kW, kY, k0, k2, k4, k6
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = k8, la, lb, ld, lf, li, lu, ly, lB, lD, lF, lH, lI, lK, lM, lR
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lT, lX, lZ, l6, l8, md, mf, mh, mj, ml, mn, mp, mq, ms, mu, mD
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mF, mH, mJ, mK, mM, mO, mQ, mR, mT, mV, mX, mY, m0, m2, m3, m5
	_, _, _, _, _, _, _, _, _, _, _, _ = m7, m9, na, nc, ne, nf, nh, nj, nl, nm, no, nq
	cu = 0
	j1 = m.g0
	b = j1 - 864
	m.g0 = b
	V = b + 576
	bp = V | 9
	fh = b + 574
	p = b + 40
	fi = l1
	fj = cu
	fk = cu
	fl = cu
ao:
	f = fi
	i = fj
	j = fk
	k = 0
	cv = fl
a:
	if j^2147483647 < k {
		goto b
	}
	e = k + j
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if fm == 0 {
		goto ap
	}
	ag = f
	fn = fm
aq:
	fo = fn & 255
	if fo == 0 {
		goto ar
	}
	if fo != 37 {
		goto as
	}
	bq = ag
	cw = ag
at:
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(bq+1))))
	if j2 != 37 {
		G = bq
		cy = cw
		goto J
	}
	fp = cw + 1
	cx = bq + 2
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	if j3 == 37 {
		bq = cx
		cw = fp
		goto at
	}
	G = cx
	cy = fp
J:
	br = cy - f
	fq = e ^ 2147483647
	if fq < br {
		goto b
	}
	if l0 == 0 {
		goto K
	}
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if j4&32 != 0 {
		goto K
	}
	j5 = fn149(m, f, br, l0)
	a = m.M
K:
	if br != 0 {
		f = G
		j = e
		k = br
		goto a
	}
	fr = G + 1
	fs = -1
	cz = int32(*(*int8)(unsafe.Add(a, uint32(G)+1)))
	ft = cz + -48
	if 9 < uint32(ft) {
		aU = i
		aV = fr
		ah = fs
		aW = cz
		goto L
	}
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	if j6 != 36 {
		aU = i
		aV = fr
		ah = fs
		aW = cz
		goto L
	}
	j7 = int32(*(*int8)(unsafe.Add(a, uint32(G)+3)))
	aU = 1
	aV = G + 3
	ah = ft
	aW = j7
L:
	fu = 0
	fv = aW + -32
	if uint32(fv) <= 31 {
		goto au
	}
	A = aV
	aY = aW
	H = fu
p:
	if aY != 42 {
		goto av
	}
	j8 = int32(*(*int8)(unsafe.Add(a, uint32(A)+1)))
	cC = j8 + -48
	if 9 < uint32(cC) {
		goto M
	}
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	if j9 != 36 {
		goto M
	}
	if l0 != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(l4+cC<<2))) = 10
	fC = 0
ax:
	cD = A + 3
	cE = 1
	bs = fC
ay:
	if -1 < bs {
		n = cD
		g = cE
		W = H
		c = bs
		goto j
	}
	n = cD
	g = cE
	W = H | 8192
	c = 0 - bs
j:
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if kh == 46 {
		goto az
	}
	X = n
	d = -1
	C = 0
e:
	bv = X
	bw = 0
aA:
	f8 = int32(*(*int8)(unsafe.Add(a, uint32(bv))))
	if uint32(f8+-123) < 4294967238 {
		goto f
	}
	l = bv + 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(bw*58+f8)+uint32(_consts[27]))))
	if uint32((ak+-1)&255) < 8 {
		bv = l
		bw = ak
		goto aA
	}
	if ak == 27 {
		goto aB
	}
	if ak == 0 {
		goto f
	}
	if ah < 0 {
		goto aC
	}
	if l0 != 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(l4+ah<<2))) = ak
	fi = l
	fj = g
	fk = e
	fl = cv
	goto ao
g:
	m.g0 = b + 864
	return aQ
k:
	aQ = -1
	goto g
aE:
	*(*int32)(unsafe.Add(a, _consts[14])) = 61
	goto k
b:
	goto aE
h:
	bn = aJ - af
	if bn < T {
		goto aF
	}
	ci = bn
aG:
	if S^2147483647 < ci {
		goto b
	}
	U = S + ci
	if U < c {
		goto aH
	}
	F = U
aI:
	if uint32(fq) < uint32(F) {
		goto b
	}
	eV = aK & 73728
	if eV != 0 {
		goto q
	}
	if c <= U {
		goto q
	}
	aM = F - U
	cj = 256
	m3 = b2i32(uint32(aM) < uint32(cj))
	if uint32(aM) < uint32(cj) {
		goto aJ
	}
	eW = cj
aK:
	if eW == 0 {
		goto aL
	}
	memoryFill(m, b+48, int32(32), eW)
aL:
	if uint32(aM) < uint32(cj) {
		jA = aM
		goto aM
	}
	jz = aM
aN:
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if m4&32 != 0 {
		goto aO
	}
	m5 = fn149(m, b+48, 256, l0)
	a = m.M
aO:
	eX = jz + -256
	if 255 < uint32(eX) {
		jz = eX
		goto aN
	}
	jA = eX
aM:
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if m6&32 != 0 {
		goto q
	}
	m7 = fn149(m, b+48, jA, l0)
	a = m.M
q:
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if m8&32 != 0 {
		goto aP
	}
	m9 = fn149(m, aL, S, l0)
	a = m.M
aP:
	if eV != 65536 {
		goto r
	}
	if c <= U {
		goto r
	}
	aN = F - U
	ck = 256
	na = b2i32(uint32(aN) < uint32(ck))
	if uint32(aN) < uint32(ck) {
		goto aQ
	}
	eY = ck
aR:
	if eY == 0 {
		goto aS
	}
	jB = 48
	memoryFill(m, b+jB, jB, eY)
aS:
	if uint32(aN) < uint32(ck) {
		jD = aN
		goto aT
	}
	jC = aN
aU:
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nb&32 != 0 {
		goto aV
	}
	nc = fn149(m, b+48, 256, l0)
	a = m.M
aV:
	eZ = jC + -256
	if 255 < uint32(eZ) {
		jC = eZ
		goto aU
	}
	jD = eZ
aT:
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nd&32 != 0 {
		goto r
	}
	ne = fn149(m, b+48, jD, l0)
	a = m.M
r:
	if T <= bn {
		goto N
	}
	aO = ci - bn
	cl = 256
	nf = b2i32(uint32(aO) < uint32(cl))
	if uint32(aO) < uint32(cl) {
		goto aW
	}
	e0 = cl
aX:
	if e0 == 0 {
		goto aY
	}
	jE = 48
	memoryFill(m, b+jE, jE, e0)
aY:
	if uint32(aO) < uint32(cl) {
		jG = aO
		goto aZ
	}
	jF = aO
a0:
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ng&32 != 0 {
		goto a1
	}
	nh = fn149(m, b+48, 256, l0)
	a = m.M
a1:
	e1 = jF + -256
	if 255 < uint32(e1) {
		jF = e1
		goto a0
	}
	jG = e1
aZ:
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ni&32 != 0 {
		goto N
	}
	nj = fn149(m, b+48, jG, l0)
	a = m.M
N:
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nk&32 != 0 {
		goto a2
	}
	nl = fn149(m, af, bn, l0)
	a = m.M
a2:
	if eV != 8192 {
		f = l
		i = g
		j = e
		k = F
		goto a
	}
	if c <= U {
		f = l
		i = g
		j = e
		k = F
		goto a
	}
	aP = F - U
	cm = 256
	nm = b2i32(uint32(aP) < uint32(cm))
	if uint32(aP) < uint32(cm) {
		goto a3
	}
	e2 = cm
a4:
	if e2 == 0 {
		goto a5
	}
	memoryFill(m, b+48, int32(32), e2)
a5:
	if uint32(aP) < uint32(cm) {
		jI = aP
		goto a6
	}
	jH = aP
a7:
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nn&32 != 0 {
		goto a8
	}
	no = fn149(m, b+48, 256, l0)
	a = m.M
a8:
	e3 = jH + -256
	if 255 < uint32(e3) {
		jH = e3
		goto a7
	}
	jI = e3
a6:
	np = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if np&32 != 0 {
		f = l
		i = g
		j = e
		k = F
		goto a
	}
	nq = fn149(m, b+48, jI, l0)
	a = m.M
	f = l
	i = g
	j = e
	k = F
	goto a
O:
	*(*uint8)(unsafe.Add(a, uint32(b)+39)) = uint8(jy)
	aJ = p
	af = b + 39
	S = 0
	T = 1
	aK = by
	aL = 66666
	goto h
P:
	i9 = ap + q<<26>>31&9
	if 12 < uint32(d) {
		fe = aS
		goto Q
	}
	fd = float64(1)
	u = 52 - d<<2
	if u < 1024 {
		goto a9
	}
	jZ = f64_mul(fd, float64(8.98846567431158e+307))
	if 2047 <= uint32(u) {
		goto ba
	}
	bo = jZ
	bk = u + -1023
l:
	ct = f64_mul(bo, f64_reinterpret_i64(i64_extend_i32_u(bk+1023)<<52))
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(i9))))
	if mv != 45 {
		goto bb
	}
	fe = f64_neg(f64_add(ct, f64_sub(f64_neg(aS), ct)))
Q:
	eA = *(*int32)(unsafe.Add(a, uint32(b)+604))
	je = eA >> 31
	eB = eA ^ je - je
	if uint32(eB) < 10 {
		eE = 12
		eF = eB
		goto bc
	}
	jf = 12
	cc = eB
bd:
	eC = jf + -1
	jg = 10
	eD = i32_div_u_s(cc, jg)
	mw = cc - eD*jg | 48
	*(*uint8)(unsafe.Add(a, uint32(eC+(b+564)))) = uint8(mw)
	if 99 < uint32(cc) {
		jf = eC
		cc = eD
		goto bd
	}
	eE = eC
	eF = eD
bc:
	if eF == 0 {
		eG = eE
		goto be
	}
	jh = eE + -1
	mx = eF | 48
	*(*uint8)(unsafe.Add(a, uint32(b+564+jh))) = uint8(mx)
	eG = jh
be:
	ji = b + 564 + eG
	if eG != 12 {
		eH = ji
		goto bf
	}
	jj = ji + -1
	my = 48
	*(*uint8)(unsafe.Add(a, uint32(jj))) = uint8(my)
	eH = jj
bf:
	jk = D | 2
	eI = eH + -2
	mz = q + 15
	*(*uint8)(unsafe.Add(a, uint32(eI))) = uint8(mz)
	if eA < 0 {
		goto bg
	}
	jl = 43
bh:
	*(*uint8)(unsafe.Add(a, uint32(eH+-1))) = uint8(jl)
	bl = b + 576
	ff = fe
bi:
	jm = i32_trunc_sat_f64_s(ff)
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(jm)+uint32(_consts[28]))))
	mB = mA | q&32
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(mB)
	fg = f64_mul(f64_sub(ff, f64_convert_i32_s(jm)), float64(16))
	jn = 1
	eJ = bl + jn
	if eJ-(b+576) != jn {
		cd = eJ
		goto R
	}
	if b2i32(h&8 == 0)&b2i32(d < 1)&f64_eq(fg, float64(0)) != 0 {
		cd = eJ
		goto R
	}
	mC = 46
	*(*uint8)(unsafe.Add(a, uint32(bl)+1)) = uint8(mC)
	cd = bl + 2
R:
	if f64_ne(fg, float64(0)) != 0 {
		bl = cd
		ff = fg
		goto bi
	}
	eK = V - eI
	if 2147483643-(D+eK) < d {
		goto b
	}
	bm = cd - (b + 576)
	if bm+-2 < d {
		goto bj
	}
	jo = bm
bk:
	if d != 0 {
		goto bl
	}
	eL = bm
bm:
	R = eK + jk + eL
	eM = h & 73728
	if eM != 0 {
		goto s
	}
	if c <= R {
		goto s
	}
	aG = c - R
	ce = 256
	mD = b2i32(uint32(aG) < uint32(ce))
	if uint32(aG) < uint32(ce) {
		goto bn
	}
	eN = ce
bo:
	if eN == 0 {
		goto bp
	}
	memoryFill(m, b+608, int32(32), eN)
bp:
	if uint32(aG) < uint32(ce) {
		jq = aG
		goto bq
	}
	jp = aG
br:
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mE&32 != 0 {
		goto bs
	}
	mF = fn149(m, b+608, 256, l0)
	a = m.M
bs:
	eO = jp + -256
	if 255 < uint32(eO) {
		jp = eO
		goto br
	}
	jq = eO
bq:
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mG&32 != 0 {
		goto s
	}
	mH = fn149(m, b+608, jq, l0)
	a = m.M
s:
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mI&32 != 0 {
		goto bt
	}
	mJ = fn149(m, i9, jk, l0)
	a = m.M
bt:
	if eM != 65536 {
		goto t
	}
	if c <= R {
		goto t
	}
	aH = c - R
	cf = 256
	mK = b2i32(uint32(aH) < uint32(cf))
	if uint32(aH) < uint32(cf) {
		goto bu
	}
	eP = cf
bv:
	if eP == 0 {
		goto bw
	}
	memoryFill(m, b+608, int32(48), eP)
bw:
	if uint32(aH) < uint32(cf) {
		js = aH
		goto bx
	}
	jr = aH
by:
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mL&32 != 0 {
		goto bz
	}
	mM = fn149(m, b+608, 256, l0)
	a = m.M
bz:
	eQ = jr + -256
	if 255 < uint32(eQ) {
		jr = eQ
		goto by
	}
	js = eQ
bx:
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mN&32 != 0 {
		goto t
	}
	mO = fn149(m, b+608, js, l0)
	a = m.M
t:
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mP&32 != 0 {
		goto bA
	}
	mQ = fn149(m, b+576, bm, l0)
	a = m.M
bA:
	ae = eL - bm
	if ae < 1 {
		goto S
	}
	cg = 256
	mR = b2i32(uint32(ae) < uint32(cg))
	if uint32(ae) < uint32(cg) {
		goto bB
	}
	eR = cg
bC:
	if eR == 0 {
		goto bD
	}
	memoryFill(m, b+608, int32(48), eR)
bD:
	if uint32(ae) < uint32(cg) {
		ju = ae
		goto bE
	}
	jt = ae
bF:
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mS&32 != 0 {
		goto bG
	}
	mT = fn149(m, b+608, 256, l0)
	a = m.M
bG:
	eS = jt + -256
	if 255 < uint32(eS) {
		jt = eS
		goto bF
	}
	ju = eS
bE:
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mU&32 != 0 {
		goto S
	}
	mV = fn149(m, b+608, ju, l0)
	a = m.M
S:
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mW&32 != 0 {
		goto bH
	}
	mX = fn149(m, eI, eK, l0)
	a = m.M
bH:
	if eM != 8192 {
		goto u
	}
	if c <= R {
		goto u
	}
	aI = c - R
	ch = 256
	mY = b2i32(uint32(aI) < uint32(ch))
	if uint32(aI) < uint32(ch) {
		goto bI
	}
	eT = ch
bJ:
	if eT == 0 {
		goto bK
	}
	memoryFill(m, b+608, int32(32), eT)
bK:
	if uint32(aI) < uint32(ch) {
		jw = aI
		goto bL
	}
	jv = aI
bM:
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mZ&32 != 0 {
		goto bN
	}
	m0 = fn149(m, b+608, 256, l0)
	a = m.M
bN:
	eU = jv + -256
	if 255 < uint32(eU) {
		jv = eU
		goto bM
	}
	jw = eU
bL:
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if m1&32 != 0 {
		goto u
	}
	m2 = fn149(m, b+608, jw, l0)
	a = m.M
u:
	if R < c {
		goto bO
	}
	jx = R
bP:
	f = l
	i = g
	j = e
	k = jx
	goto a
f:
	*(*int32)(unsafe.Add(a, _consts[14])) = 28
	goto k
ap:
	if l0 != 0 {
		aQ = e
		goto g
	}
	if i != 0 {
		goto bQ
	}
	aQ = 0
	goto g
as:
	fL = ag + 1
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(fL))))
	ag = fL
	fn = kf
	goto aq
ar:
	G = ag
	cy = ag
	goto J
au:
	fw = int32(1) << (uint(fv) % 32)
	if fw&75913 == 0 {
		A = aV
		aY = aW
		H = fu
		goto p
	}
	fx = fw
	aX = aV + 1
	fy = 0
bR:
	cA = fx | fy
	cB = int32(*(*int8)(unsafe.Add(a, uint32(aX))))
	fz = cB + -32
	if 32 <= uint32(fz) {
		A = aX
		aY = cB
		H = cA
		goto p
	}
	fA = 1
	fB = fA << (uint(fz) % 32)
	if fB&75913 != 0 {
		fx = fB
		aX = aX + fA
		fy = cA
		goto bR
	}
	A = aX
	aY = cB
	H = cA
	goto p
av:
	fG = 0
	fH = aY + -48
	if 9 < uint32(fH) {
		n = A
		g = aU
		W = H
		c = fG
		goto j
	}
	ai = A
	aj = fH
	bt = fG
T:
	if 214748364 < uint32(bt) {
		goto bS
	}
	bu = bt * 10
	kc = b2i32(uint32(bu^2147483647) < uint32(aj))
	if uint32(bu^2147483647) < uint32(aj) {
		goto bT
	}
	cF = bu + aj
bU:
	kd = int32(*(*int8)(unsafe.Add(a, uint32(ai)+1)))
	fI = ai + 1
	fJ = kd + -48
	if uint32(fJ) < 10 {
		ai = fI
		aj = fJ
		bt = cF
		goto T
	}
	if uint32(bu^2147483647) < uint32(aj) {
		goto b
	}
	n = fI
	g = aU
	W = H
	c = cF
	goto j
M:
	if aU != 0 {
		goto f
	}
	fD = A + 1
	if l0 != 0 {
		goto bV
	}
	fE = 0
	n = fD
	g = fE
	W = H
	c = fE
	goto j
aw:
	ka = *(*int32)(unsafe.Add(a, uint32(l3+cC<<3)))
	fC = ka
	goto ax
bV:
	fF = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = fF + 4
	kb = *(*int32)(unsafe.Add(a, uint32(fF)))
	cD = fD
	cE = 0
	bs = kb
	goto ay
bS:
	ke = int32(*(*int8)(unsafe.Add(a, uint32(ai)+1)))
	fK = ke + -48
	if uint32(fK) < 10 {
		ai = ai + 1
		aj = fK
		bt = -1
		goto T
	}
	goto b
bT:
	cF = -1
	goto bU
bQ:
	fM = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if fM != 0 {
		goto bW
	}
	B = 1
c:
	cG = B << 2
bX:
	kg = *(*int32)(unsafe.Add(a, uint32(l4+cG)))
	if kg != 0 {
		goto f
	}
	fV = cG + 4
	if fV != 40 {
		cG = fV
		goto bX
	}
	aQ = 1
	goto g
bW:
	fn164(m, l3+8, fM, l2)
	a = m.M
	fN = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if fN == 0 {
		B = 2
		goto c
	}
	fn164(m, l3+16, fN, l2)
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if fO == 0 {
		B = 3
		goto c
	}
	fn164(m, l3+24, fO, l2)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if fP == 0 {
		B = 4
		goto c
	}
	fn164(m, l3+32, fP, l2)
	a = m.M
	fQ = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	if fQ == 0 {
		B = 5
		goto c
	}
	fn164(m, l3+40, fQ, l2)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if fR == 0 {
		B = 6
		goto c
	}
	fn164(m, l3+48, fR, l2)
	a = m.M
	fS = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	if fS == 0 {
		B = 7
		goto c
	}
	fn164(m, l3+56, fS, l2)
	a = m.M
	fT = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	if fT == 0 {
		B = 8
		goto c
	}
	fn164(m, l3+64, fT, l2)
	a = m.M
	fU = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if fU == 0 {
		B = 9
		goto c
	}
	fn164(m, l3+72, fU, l2)
	a = m.M
	aQ = 1
	goto g
az:
	fW = int32(*(*int8)(unsafe.Add(a, uint32(n)+1)))
	if fW != 42 {
		goto bY
	}
	ki = int32(*(*int8)(unsafe.Add(a, uint32(n)+2)))
	cH = ki + -48
	if 9 < uint32(cH) {
		goto U
	}
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(n)+3)))
	if kj != 36 {
		goto U
	}
	if l0 != 0 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(l4+cH<<2))) = 10
	X = n + 4
	d = 0
	C = 1
	goto e
bY:
	f1 = n + 1
	f2 = fW + -48
	if uint32(f2) <= 9 {
		goto b0
	}
	X = f1
	d = 0
	C = 1
	goto e
U:
	if g != 0 {
		goto f
	}
	fY = n + 2
	if l0 != 0 {
		goto b1
	}
	X = fY
	d = 0
	C = 1
	goto e
bZ:
	fX = *(*int32)(unsafe.Add(a, uint32(l3+cH<<3)))
	X = n + 4
	d = fX
	C = b2i32(-1 < fX)
	goto e
b1:
	fZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = fZ + 4
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	X = fY
	d = f0
	C = b2i32(-1 < f0)
	goto e
b0:
	f3 = f1
	cI = 0
	cJ = f2
b2:
	if 214748364 < uint32(cI) {
		cK = -1
		goto b3
	}
	f4 = cI * 10
	if uint32(f4^2147483647) < uint32(cJ) {
		goto b4
	}
	f5 = f4 + cJ
b5:
	cK = f5
b3:
	f6 = 1
	cL = f3 + f6
	kk = int32(*(*int8)(unsafe.Add(a, uint32(cL))))
	f7 = kk + -48
	if uint32(f7) < 10 {
		f3 = cL
		cI = cK
		cJ = f7
		goto b2
	}
	X = cL
	d = cK
	C = f6
	goto e
b4:
	f5 = -1
	goto b5
v:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bx&32 != 0 {
		goto k
	}
	by = W & -65537
	if W&8192 != 0 {
		goto b6
	}
	h = W
b7:
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(bv+0))))
	cM = i32_extend8_s(ga)
	if ga&15 == 3 {
		goto b8
	}
	gb = cM
b9:
	if bw != 0 {
		goto ca
	}
	q = cM
cb:
	switch q + -65 {
	case 0, 4, 5, 6, 32, 36, 37, 38:
		goto cc
	default:
	case 2:
		goto cd
	case 18:
		goto ce
	case 23, 55:
		bz = d
		aZ = h
		cN = q
		goto V
	case 34:
		goto cf
	case 35, 40:
		goto cg
	case 44:
		goto ch
	case 45:
		goto ci
	case 46:
		goto cj
	case 47:
		goto ck
	case 50:
		goto cl
	case 52:
		goto cm
	}
	aJ = p
	af = f
	S = 0
	T = d
	aK = h
	aL = 66666
	goto h
aB:
	if -1 < ah {
		goto f
	}
	f9 = 0
	if l0 == f9 {
		f = l
		i = g
		j = e
		k = f9
		goto a
	}
	goto v
aC:
	if l0 != 0 {
		goto cn
	}
	aQ = 0
	goto g
aD:
	nr = *(*int64)(unsafe.Add(a, uint32(l3+ah<<3)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = nr
	goto v
cn:
	fn164(m, b+40, ak, l2)
	a = m.M
	goto v
b6:
	h = by
	goto b7
cc:
	k1 = b2i32(d < 0)
	if C&k1 != 0 {
		goto b
	}
	cp = *(*float64)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = 0
	if -1 < i64_reinterpret_f64(cp) {
		goto co
	}
	z = f64_neg(cp)
	D = 1
	df = 0
	ap = 66676
W:
	if f64_lt(z, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto cp
	}
	aq = D + 3
	if h&8192 != 0 {
		a6 = bx
		goto w
	}
	if uint32(c) <= uint32(aq) {
		a6 = bx
		goto w
	}
	ar = c - aq
	bI = 256
	k2 = b2i32(uint32(ar) < uint32(bI))
	if uint32(ar) < uint32(bI) {
		goto cq
	}
	dg = bI
cr:
	if dg == 0 {
		goto cs
	}
	memoryFill(m, b+608, int32(32), dg)
cs:
	if uint32(ar) < uint32(bI) {
		gU = ar
		di = bx
		goto ct
	}
	gT = ar
cu:
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if k3&32 != 0 {
		goto cv
	}
	k4 = fn149(m, b+608, 256, l0)
	a = m.M
cv:
	dh = gT + -256
	if 255 < uint32(dh) {
		gT = dh
		goto cu
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	gU = dh
	di = k5
ct:
	if di&32 != 0 {
		a6 = di
		goto w
	}
	k6 = fn149(m, b+608, gU, l0)
	a = m.M
	k7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a6 = k7
w:
	if a6&32 != 0 {
		gV = a6
		goto cw
	}
	k8 = fn149(m, ap, D, l0)
	a = m.M
	k9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	gV = k9
cw:
	if gV&32 != 0 {
		goto cx
	}
	gW = q & 32
	if gW != 0 {
		goto cy
	}
	gX = 66797
cz:
	if gW != 0 {
		goto cA
	}
	gY = 66801
cB:
	if f64_ne(z, z) != 0 {
		goto cC
	}
	gZ = gY
cD:
	la = fn149(m, gZ, 3, l0)
	a = m.M
cx:
	if h&73728 != 8192 {
		goto x
	}
	if uint32(c) <= uint32(aq) {
		goto x
	}
	as = c - aq
	bJ = 256
	lb = b2i32(uint32(as) < uint32(bJ))
	if uint32(as) < uint32(bJ) {
		goto cE
	}
	dj = bJ
cF:
	if dj == 0 {
		goto cG
	}
	memoryFill(m, b+608, int32(32), dj)
cG:
	if uint32(as) < uint32(bJ) {
		g2 = as
		goto cH
	}
	g1 = as
cI:
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if lc&32 != 0 {
		goto cJ
	}
	ld = fn149(m, b+608, 256, l0)
	a = m.M
cJ:
	dk = g1 + -256
	if 255 < uint32(dk) {
		g1 = dk
		goto cI
	}
	g2 = dk
cH:
	le = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if le&32 != 0 {
		goto x
	}
	lf = fn149(m, b+608, g2, l0)
	a = m.M
x:
	if uint32(aq) < uint32(c) {
		goto cK
	}
	g3 = aq
cL:
	f = l
	i = g
	j = e
	k = g3
	goto a
i:
	kV = m.g0
	a5 = kV - 256
	m.g0 = a5
	if c <= O {
		goto y
	}
	if (h^8192)&73728 != 0 {
		goto y
	}
	ao = c - O
	bH = 256
	kW = b2i32(uint32(ao) < uint32(bH))
	if uint32(ao) < uint32(bH) {
		goto cM
	}
	dc = bH
cN:
	if dc == 0 {
		goto cO
	}
	memoryFill(m, a5, int32(32), dc)
cO:
	if uint32(ao) < uint32(bH) {
		gQ = ao
		goto cP
	}
	gP = ao
cQ:
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if kX&32 != 0 {
		goto cR
	}
	kY = fn149(m, a5, 256, l0)
	a = m.M
cR:
	dd = gP + -256
	if 255 < uint32(dd) {
		gP = dd
		goto cQ
	}
	gQ = dd
cP:
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if kZ&32 != 0 {
		goto y
	}
	k0 = fn149(m, a5, gQ, l0)
	a = m.M
y:
	m.g0 = a5 + 256
	if O < c {
		goto cS
	}
	gR = O
cT:
	f = l
	i = g
	j = e
	k = gR
	goto a
X:
	a3 = 0
	c5 = c3
cU:
	gI = *(*int32)(unsafe.Add(a, uint32(c5)))
	if gI == 0 {
		r = a3
		goto Y
	}
	gJ = b + 4
	if gJ != 0 {
		goto cV
	}
	bF = 0
cW:
	if bF < 0 {
		goto k
	}
	if uint32(c4-a3) < uint32(bF) {
		r = a3
		goto Y
	}
	c6 = bF + a3
	if uint32(c6) < uint32(c4) {
		a3 = c6
		c5 = c5 + 4
		goto cU
	}
	r = c6
Y:
	if r < 0 {
		goto b
	}
	kM = m.g0
	a4 = kM - 256
	m.g0 = a4
	if c <= r {
		goto z
	}
	if h&73728 != 0 {
		goto z
	}
	an = c - r
	bG = 256
	kN = b2i32(uint32(an) < uint32(bG))
	if uint32(an) < uint32(bG) {
		goto cX
	}
	c7 = bG
cY:
	if c7 == 0 {
		goto cZ
	}
	memoryFill(m, a4, int32(32), c7)
cZ:
	if uint32(an) < uint32(bG) {
		gL = an
		goto c0
	}
	gK = an
c1:
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if kO&32 != 0 {
		goto c2
	}
	kP = fn149(m, a4, 256, l0)
	a = m.M
c2:
	c8 = gK + -256
	if 255 < uint32(c8) {
		gK = c8
		goto c1
	}
	gL = c8
c0:
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if kQ&32 != 0 {
		goto z
	}
	kR = fn149(m, a4, gL, l0)
	a = m.M
z:
	m.g0 = a4 + 256
	if r != 0 {
		goto c3
	}
	O = 0
	goto i
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(jQ)
	gH = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gH
	c3 = gH
	c4 = -1
	goto X
ce:
	if d == 0 {
		goto c5
	}
	kE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c3 = kE
	c4 = d
	goto X
cd:
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if b2i32(jQ == 0) == 0 {
		goto c4
	}
	jy = 0
	goto O
Z:
	gB = 2147483647
	if uint32(d) < uint32(gB) {
		goto c6
	}
	cY = gB
c7:
	gC = fn154(m, al, 0, cY)
	a = m.M
	if gC != 0 {
		goto c8
	}
	bD = cY
c9:
	cZ = al + bD
	gD = 0
	gE = 66666
	if -1 < d {
		aJ = cZ
		af = al
		S = gD
		T = bD
		aK = by
		aL = gE
		goto h
	}
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	if kD == 0 {
		aJ = cZ
		af = al
		S = gD
		T = bD
		aK = by
		aL = gE
		goto h
	}
	goto b
cl:
	gz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if gz != 0 {
		goto da
	}
	gA = 66819
db:
	al = gA
	goto Z
ch:
	kz = 0
	gu = *(*int32)(unsafe.Add(a, _consts[14]))
	gv = *(*int32)(unsafe.Add(a, _consts[25]))
	if gv != 0 {
		gx = gv
		goto dc
	}
	gw = 71868
	*(*int32)(unsafe.Add(a, _consts[25])) = gw
	gx = gw
dc:
	if 76 < uint32(gu) {
		goto dd
	}
	gy = gu
de:
	kA = int32(*(*uint16)(unsafe.Add(a, uint32(gy<<1)+uint32(_consts[26]))))
	kB = *(*int32)(unsafe.Add(a, uint32(gx)+20))
	kC = fn152(m, kA+69300, kB)
	a = m.M
	al = kC
	goto Z
cf:
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	jy = ky
	goto O
d:
	if C&b2i32(v < 0) != 0 {
		goto b
	}
	if C != 0 {
		goto df
	}
	cX = L
dg:
	jP = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if jP != 0 {
		goto aa
	}
	if v != 0 {
		goto aa
	}
	aJ = p
	af = p
	S = K
	T = 0
	aK = cX
	aL = N
	goto h
m:
	if 4294967296 <= uint64(aR) {
		goto dh
	}
	cS = p
	e7 = aR
di:
	gn = i32_wrap_i64(e7)
	if uint64(e7) < 10 {
		cV = cS
		cW = gn
		goto dj
	}
	gp = cS
	bC = gn
dk:
	cT = gp + -1
	gq = 10
	cU = i32_div_u_s(bC, gq)
	kw = bC - cU*gq | 48
	*(*uint8)(unsafe.Add(a, uint32(cT))) = uint8(kw)
	if 99 < uint32(bC) {
		gp = cT
		bC = cU
		goto dk
	}
	cV = cT
	cW = cU
dj:
	if cW == 0 {
		J = cV
		K = a0
		v = d
		L = h
		N = a1
		goto d
	}
	gr = cV + -1
	kx = cW | 48
	*(*uint8)(unsafe.Add(a, uint32(gr))) = uint8(kx)
	J = gr
	K = a0
	v = d
	L = h
	N = a1
	goto d
cg:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if -1 < cn {
		goto dl
	}
	jN = 0 - cn
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jN
	a0 = 1
	a1 = 66666
	aR = jN
	goto m
cj:
	jL = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if jL == 0 {
		bB = p
		goto dm
	}
	gg = p
	e5 = jL
dn:
	cP = gg + -1
	ku = i32_wrap_i64(e5)&7 | 48
	*(*uint8)(unsafe.Add(a, uint32(cP))) = uint8(ku)
	jM = int64(uint64(e5) >> 3)
	if jM != 0 {
		gg = cP
		e5 = jM
		goto dn
	}
	bB = cP
dm:
	cQ = 0
	gh = 66666
	if h&8 == cQ {
		J = bB
		K = cQ
		v = d
		L = h
		N = gh
		goto d
	}
	gi = b + 41 - bB
	if gi < d {
		goto do
	}
	gj = gi
dp:
	J = bB
	K = cQ
	v = gj
	L = h
	N = gh
	goto d
V:
	cO = 0
	ge = 66666
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if b2i32(jJ == 0) == cO {
		goto dq
	}
	J = p
	K = cO
	v = bz
	L = aZ
	N = ge
	goto d
ck:
	gc = 8
	if uint32(gc) < uint32(d) {
		goto dr
	}
	gd = gc
ds:
	bz = gd
	aZ = h | 8
	cN = 120
	goto V
ci:
	I = 0
	switch bw {
	case 0:
		goto dt
	case 1:
		goto du
	case 2:
		goto dv
	case 3:
		goto dw
	case 4:
		goto dx
	default:
		f = l
		i = g
		j = e
		k = I
		goto a
	case 6:
		goto dy
	case 7:
		goto dz
	}
cm:
	ns = *(*int64)(unsafe.Add(a, uint32(b)+40))
	a0 = 0
	a1 = 66666
	aR = ns
	goto m
b8:
	gb = cM & -45
	goto b9
ca:
	q = gb
	goto cb
dz:
	kr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(kr))) = i64_extend_i32_s(e)
	f = l
	i = g
	j = e
	k = I
	goto a
dy:
	kq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(kq))) = e
	f = l
	i = g
	j = e
	k = I
	goto a
dx:
	kp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*uint8)(unsafe.Add(a, uint32(kp))) = uint8(e)
	f = l
	i = g
	j = e
	k = I
	goto a
dw:
	ko = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*uint16)(unsafe.Add(a, uint32(ko))) = uint16(e)
	f = l
	i = g
	j = e
	k = I
	goto a
dv:
	kn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(kn))) = i64_extend_i32_s(e)
	f = l
	i = g
	j = e
	k = I
	goto a
du:
	km = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(km))) = e
	f = l
	i = g
	j = e
	k = I
	goto a
dt:
	kl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(kl))) = e
	f = l
	i = g
	j = e
	k = I
	goto a
dr:
	gd = d
	goto ds
dq:
	gf = p
	e4 = jJ
dA:
	bA = gf + -1
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(i32_wrap_i64(e4)&15)+uint32(_consts[28]))))
	kt = ks | cN&32
	*(*uint8)(unsafe.Add(a, uint32(bA))) = uint8(kt)
	jK = int64(uint64(e4) >> 4)
	if jK != 0 {
		gf = bA
		e4 = jK
		goto dA
	}
	if aZ&8 == 0 {
		J = bA
		K = cO
		v = bz
		L = aZ
		N = ge
		goto d
	}
	J = bA
	K = 2
	v = bz
	L = aZ
	N = int32(uint32(cN)>>4) + 66666
	goto d
do:
	gj = d
	goto dp
dl:
	if h&2048 != 0 {
		a0 = 1
		a1 = 66667
		aR = cn
		goto m
	}
	gk = h & 1
	if gk != 0 {
		goto dB
	}
	gl = 66666
dC:
	a0 = gk
	a1 = gl
	aR = cn
	goto m
dB:
	gl = 66668
	goto dC
dh:
	gm = p
	co = aR
dD:
	cR = gm + -1
	jO = 10
	e6 = i64_div_u_s(co, jO)
	kv = i32_wrap_i64(co-e6*jO) | 48
	*(*uint8)(unsafe.Add(a, uint32(cR))) = uint8(kv)
	if 42949672959 < uint64(co) {
		gm = cR
		co = e6
		goto dD
	}
	cS = cR
	e7 = e6
	goto di
df:
	cX = L & -65537
	goto dg
aa:
	gs = p - J + b2i32(jP == 0)
	if gs < v {
		goto dE
	}
	gt = gs
dF:
	aJ = p
	af = J
	S = K
	T = gt
	aK = cX
	aL = N
	goto h
dE:
	gt = v
	goto dF
dd:
	gy = 0
	goto de
da:
	gA = gz
	goto db
c6:
	cY = d
	goto c7
c8:
	bD = gC - al
	goto c9
c5:
	c0 = 0
	kF = m.g0
	a2 = kF - 256
	m.g0 = a2
	if c <= c0 {
		goto A
	}
	if h&73728 != 0 {
		goto A
	}
	am = c - c0
	bE = 256
	kG = b2i32(uint32(am) < uint32(bE))
	if uint32(am) < uint32(bE) {
		goto dG
	}
	c1 = bE
dH:
	if c1 == 0 {
		goto dI
	}
	memoryFill(m, a2, int32(32), c1)
dI:
	if uint32(am) < uint32(bE) {
		gG = am
		goto dJ
	}
	gF = am
dK:
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if kH&32 != 0 {
		goto dL
	}
	kI = fn149(m, a2, 256, l0)
	a = m.M
dL:
	c2 = gF + -256
	if 255 < uint32(c2) {
		gF = c2
		goto dK
	}
	gG = c2
dJ:
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if kJ&32 != 0 {
		goto A
	}
	kK = fn149(m, a2, gG, l0)
	a = m.M
A:
	m.g0 = a2 + 256
	O = c0
	goto i
dG:
	c1 = am
	goto dH
cV:
	kL = fn156(m, gJ, gI, 0)
	a = m.M
	bF = kL
	goto cW
cX:
	c7 = an
	goto cY
c3:
	gM = 0
	c9 = c3
dM:
	gN = *(*int32)(unsafe.Add(a, uint32(c9)))
	if gN == 0 {
		O = r
		goto i
	}
	gO = b + 4
	if gO != 0 {
		goto dN
	}
	da = 0
dO:
	db = da + gM
	if uint32(r) < uint32(db) {
		O = r
		goto i
	}
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if kT&32 != 0 {
		goto dP
	}
	kU = fn149(m, b+4, da, l0)
	a = m.M
dP:
	if uint32(db) < uint32(r) {
		gM = db
		c9 = c9 + 4
		goto dM
	}
	O = r
	goto i
dN:
	kS = fn156(m, gO, gN, 0)
	a = m.M
	da = kS
	goto dO
cM:
	dc = ao
	goto cN
cS:
	gR = c
	goto cT
co:
	if h&2048 != 0 {
		z = cp
		D = 1
		df = 0
		ap = 66679
		goto W
	}
	de = h & 1
	if de != 0 {
		goto dQ
	}
	gS = 66677
dR:
	z = cp
	D = de
	df = b2i32(de == 0)
	ap = gS
	goto W
dQ:
	gS = 66682
	goto dR
cp:
	a7 = b + 604
	jR = i64_reinterpret_f64(z)
	g4 = 2047
	dl = i32_wrap_i64(int64(uint64(jR)>>52)) & g4
	if dl == g4 {
		jU = z
		goto ab
	}
	if dl != 0 {
		goto dS
	}
	if f64_ne(z, float64(0)) != 0 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	cq = z
ac:
	aS = f64_add(cq, cq)
	if f64_eq(aS, float64(0)) != 0 {
		goto dU
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+604))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = g5 + -1
	g6 = q | 32
	if g6 != 97 {
		goto dV
	}
	goto P
cq:
	dg = ar
	goto cr
cy:
	gX = 66746
	goto cz
cA:
	gY = 66755
	goto cB
cC:
	gZ = gX
	goto cD
cE:
	dj = as
	goto cF
cK:
	g3 = c
	goto cL
ad:
	bK = 0
	li = b2i32(Y < bK)
	if Y < bK {
		goto dW
	}
	hb = 488
dX:
	s = b + 48 + hb
	dm = s
	fa = jV
dY:
	hc = i32_trunc_sat_f64_u(fa)
	*(*int32)(unsafe.Add(a, uint32(dm))) = hc
	dn = dm + 4
	jW = f64_mul(f64_sub(fa, f64_convert_i32_u(hc)), float64(1e+09))
	if f64_ne(jW, float64(0)) != 0 {
		dm = dn
		fa = jW
		goto dY
	}
	if 1 <= Y {
		goto dZ
	}
	dr = dn
	ds = s
	dt = Y
d0:
	if -1 < dt {
		P = dr
		w = ds
		hs = cv
		goto d1
	}
	ll = i32_div_u_s(Z+25, int32(9))
	hi = ll + 1
	lm = b2i32(at == 102)
	aa = dr
	av = ds
	hj = dt
d2:
	hk = 0 - hj
	hl = 9
	if uint32(hk) < uint32(hl) {
		goto d3
	}
	ba = hl
d4:
	if uint32(av) < uint32(aa) {
		goto d5
	}
	ln = *(*int32)(unsafe.Add(a, uint32(av)))
	if ln != 0 {
		goto d6
	}
	hm = 4
d7:
	bO = aa
	dw = hm
ae:
	lp = *(*int32)(unsafe.Add(a, uint32(b)+604))
	dx = lp + ba
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = dx
	dy = av + dw
	if at == 102 {
		goto d8
	}
	dz = dy
d9:
	hr = 2
	if hi < (bO-dz)>>(uint(hr)%32) {
		goto ea
	}
	dA = bO
eb:
	if dx < 0 {
		aa = dA
		av = dy
		hj = dx
		goto d2
	}
	P = dA
	w = dy
	hs = lm
d1:
	if uint32(P) <= uint32(w) {
		aw = 0
		goto af
	}
	ht = (s - w) >> 2 * 9
	hu = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(hu) < 10 {
		aw = ht
		goto af
	}
	hv = 10
	hw = ht
ec:
	hx = hw + 1
	hy = hv * 10
	if uint32(hy) <= uint32(hu) {
		hv = hy
		hw = hx
		goto ec
	}
	aw = hx
af:
	if at == 102 {
		goto ed
	}
	hz = aw
ee:
	lq = b2i32(at == 103)
	hA = Z - hz - b2i32(Z != 0)&lq
	if (P-s)>>2*9+-9 <= hA {
		dI = P
		x = w
		t = aw
		h4 = hs
		goto ef
	}
	if Y < bK {
		goto eg
	}
	dB = -3604
eh:
	hB = hA + 9216
	hC = 9
	hD = i32_div_s(hB, hC)
	hE = hD << 2
	E = b + 48 + dB + hE
	dC = hB - hD*hC
	if 7 < dC {
		ab = 10
		goto ag
	}
	hF = 8 - dC
	hG = 7
	hH = hF & hG
	if uint32(dC+-1) < uint32(hG) {
		hL = 10
		goto ei
	}
	hI = 10
	hJ = hF & -8
ej:
	dD = hI * 100000000
	hK = hJ + -8
	if hK != 0 {
		hI = dD
		hJ = hK
		goto ej
	}
	if hH == 0 {
		ab = dD
		goto ag
	}
	hL = dD
ei:
	hM = hL
	hN = hH
ek:
	hO = hM * 10
	hP = hN + -1
	if hP != 0 {
		hM = hO
		hN = hP
		goto ek
	}
	ab = hO
ag:
	hQ = E + 4
	dE = *(*int32)(unsafe.Add(a, uint32(E)))
	dF = i32_div_u_s(dE, ab)
	bP = dE - dF*ab
	if bP != 0 {
		goto el
	}
	if hQ == P {
		bR = w
		bS = aw
		bT = E
		goto B
	}
el:
	if dF&1 != 0 {
		goto em
	}
	fb = float64(9.007199254740992e+15)
	if ab != 1000000000 {
		aT = fb
		goto C
	}
	if uint32(E) <= uint32(w) {
		aT = fb
		goto C
	}
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(E+-4))))
	if lr&1 == 0 {
		aT = fb
		goto C
	}
em:
	aT = float64(9.007199254740994e+15)
C:
	if hQ == P {
		goto en
	}
	jX = float64(1.5)
eo:
	hR = int32(uint32(ab) >> 1)
	if bP == hR {
		goto ep
	}
	jY = float64(1.5)
eq:
	if uint32(bP) < uint32(hR) {
		goto er
	}
	cr = jY
es:
	if df != 0 {
		cs = aT
		fc = cr
		goto ah
	}
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if ls != 45 {
		cs = aT
		fc = cr
		goto ah
	}
	cs = f64_neg(aT)
	fc = f64_neg(cr)
ah:
	hS = dE - bP
	*(*int32)(unsafe.Add(a, uint32(E))) = hS
	if f64_eq(f64_add(cs, fc), cs) != 0 {
		bR = w
		bS = aw
		bT = E
		goto B
	}
	hT = hS + ab
	*(*int32)(unsafe.Add(a, uint32(E))) = hT
	if uint32(hT) < 1000000000 {
		bb = w
		dH = E
		goto et
	}
	ac = b + 44 + (dB + hE)
	bQ = w
eu:
	*(*int32)(unsafe.Add(a, uint32(ac+4))) = 0
	if uint32(bQ) <= uint32(ac) {
		dG = bQ
		goto ev
	}
	hU = bQ + -4
	*(*int32)(unsafe.Add(a, uint32(hU))) = 0
	dG = hU
ev:
	lt = *(*int32)(unsafe.Add(a, uint32(ac)))
	hV = lt + 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hV
	if 999999999 < uint32(hV) {
		ac = ac + -4
		bQ = dG
		goto eu
	}
	bb = dG
	dH = ac + 0
et:
	hW = (s - bb) >> 2 * 9
	hX = *(*int32)(unsafe.Add(a, uint32(bb)))
	if uint32(hX) < 10 {
		bR = bb
		bS = hW
		bT = dH
		goto B
	}
	hY = 10
	hZ = hW
ew:
	h0 = hZ + 1
	h1 = hY * 10
	if uint32(h1) <= uint32(hX) {
		hY = h1
		hZ = h0
		goto ew
	}
	bR = bb
	bS = h0
	bT = dH
B:
	h2 = bT + 4
	if uint32(h2) < uint32(P) {
		goto ex
	}
	h3 = P
ey:
	dI = h3
	x = bR
	t = bS
	h4 = dF
ef:
	y = dI
	dJ = dI - s
ez:
	lu = b2i32(uint32(y) <= uint32(x))
	if uint32(y) <= uint32(x) {
		goto eA
	}
	h5 = -4
	h6 = y + h5
	lv = *(*int32)(unsafe.Add(a, uint32(h6)))
	if lv == 0 {
		y = h6
		dJ = dJ + h5
		goto ez
	}
eA:
	if at == 103 {
		goto eB
	}
	o = Z
	be = h & 8
	ad = q
D:
	dQ = o | be
	if dQ != 0 {
		goto eC
	}
	in = 2147483646
eD:
	if in < o {
		goto b
	}
	dR = o + b2i32(dQ != 0) + 1
	ly = b2i32(ad&-33 != 70)
	if ad&-33 != 70 {
		goto eE
	}
	if dR^2147483647 < t {
		goto b
	}
	io = 0
	if io < t {
		goto eF
	}
	ip = io
eG:
	ix = ip
	bX = h4
eH:
	iy = ix + dR
	if D^2147483647 < iy {
		goto b
	}
	Q = iy + D
	dZ = h & 73728
	if dZ != 0 {
		goto E
	}
	if c <= Q {
		goto E
	}
	ax = c - Q
	bY = 256
	lB = b2i32(uint32(ax) < uint32(bY))
	if uint32(ax) < uint32(bY) {
		goto eI
	}
	d0 = bY
eJ:
	if d0 == 0 {
		goto eK
	}
	memoryFill(m, b+608, int32(32), d0)
eK:
	if uint32(ax) < uint32(bY) {
		iA = ax
		goto eL
	}
	iz = ax
eM:
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if lC&32 != 0 {
		goto eN
	}
	lD = fn149(m, b+608, 256, l0)
	a = m.M
eN:
	d1 = iz + -256
	if 255 < uint32(d1) {
		iz = d1
		goto eM
	}
	iA = d1
eL:
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if lE&32 != 0 {
		goto E
	}
	lF = fn149(m, b+608, iA, l0)
	a = m.M
E:
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if lG&32 != 0 {
		goto eO
	}
	lH = fn149(m, ap, D, l0)
	a = m.M
eO:
	if dZ != 65536 {
		goto F
	}
	if c <= Q {
		goto F
	}
	ay = c - Q
	bZ = 256
	lI = b2i32(uint32(ay) < uint32(bZ))
	if uint32(ay) < uint32(bZ) {
		goto eP
	}
	d2 = bZ
eQ:
	if d2 == 0 {
		goto eR
	}
	memoryFill(m, b+608, int32(48), d2)
eR:
	if uint32(ay) < uint32(bZ) {
		iC = ay
		goto eS
	}
	iB = ay
eT:
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if lJ&32 != 0 {
		goto eU
	}
	lK = fn149(m, b+608, 256, l0)
	a = m.M
eU:
	d3 = iB + -256
	if 255 < uint32(d3) {
		iB = d3
		goto eT
	}
	iC = d3
eS:
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if lL&32 != 0 {
		goto F
	}
	lM = fn149(m, b+608, iC, l0)
	a = m.M
F:
	if ad&-33 != 70 {
		goto eV
	}
	if uint32(s) < uint32(x) {
		goto eW
	}
	d4 = x
eX:
	b0 = d4
eY:
	d5 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if uint32(d5) < 10 {
		d8 = 9
		d9 = d5
		goto eZ
	}
	iD = 9
	b1 = d5
e0:
	d6 = iD + -1
	iE = 10
	d7 = i32_div_u_s(b1, iE)
	lN = b1 - d7*iE | 48
	*(*uint8)(unsafe.Add(a, uint32(d6+(b+576)))) = uint8(lN)
	if 99 < uint32(b1) {
		iD = d6
		b1 = d7
		goto e0
	}
	d8 = d6
	d9 = d7
eZ:
	if d9 == 0 {
		az = d8
		goto e1
	}
	iF = d8 + -1
	lO = d9 | 48
	*(*uint8)(unsafe.Add(a, uint32(b+576+iF))) = uint8(lO)
	az = iF
e1:
	ea = b + 576 + az
	if b0 == d4 {
		goto e2
	}
	if az < 1 {
		aA = ea
		goto n
	}
	eb = b + 576
	iG = b + 575 + az
	if uint32(eb) < uint32(iG) {
		goto e3
	}
	bf = iG
e4:
	iH = az + eb - bf
	if iH == 0 {
		aA = bf
		goto n
	}
	memoryFill(m, bf, int32(48), iH)
	aA = bf
n:
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if lQ&32 != 0 {
		goto e5
	}
	lR = fn149(m, aA, bp-aA, l0)
	a = m.M
e5:
	b2 = b0 + 4
	if uint32(b2) <= uint32(s) {
		b0 = b2
		goto eY
	}
	if dQ == 0 {
		goto ai
	}
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if lS&32 != 0 {
		goto ai
	}
	lT = fn149(m, 66817, 1, l0)
	a = m.M
ai:
	if 1 <= o {
		goto e6
	}
	b5 = o
G:
	ej = 9
	iR = b5 + ej
	lY = m.g0
	bh = lY - 256
	m.g0 = bh
	if iR <= ej {
		goto aj
	}
	aB = iR - ej
	b6 = 256
	lZ = b2i32(uint32(aB) < uint32(b6))
	if uint32(aB) < uint32(b6) {
		goto e7
	}
	ek = b6
e8:
	if ek == 0 {
		goto e9
	}
	memoryFill(m, bh, int32(48), ek)
e9:
	if uint32(aB) < uint32(b6) {
		iT = aB
		goto fa
	}
	iS = aB
fb:
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l5&32 != 0 {
		goto fc
	}
	l6 = fn149(m, bh, 256, l0)
	a = m.M
fc:
	el = iS + -256
	if 255 < uint32(el) {
		iS = el
		goto fb
	}
	iT = el
fa:
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l7&32 != 0 {
		goto aj
	}
	l8 = fn149(m, bh, iT, l0)
	a = m.M
aj:
	m.g0 = bh + 256
ak:
	if dZ != 8192 {
		goto H
	}
	if c <= Q {
		goto H
	}
	aF = c - Q
	cb = 256
	mq = b2i32(uint32(aF) < uint32(cb))
	if uint32(aF) < uint32(cb) {
		goto fd
	}
	ey = cb
fe:
	if ey == 0 {
		goto ff
	}
	memoryFill(m, b+608, int32(32), ey)
ff:
	if uint32(aF) < uint32(cb) {
		i7 = aF
		goto fg
	}
	i6 = aF
fh:
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mr&32 != 0 {
		goto fi
	}
	ms = fn149(m, b+608, 256, l0)
	a = m.M
fi:
	ez = i6 + -256
	if 255 < uint32(ez) {
		i6 = ez
		goto fh
	}
	i7 = ez
fg:
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mt&32 != 0 {
		goto H
	}
	mu = fn149(m, b+608, i7, l0)
	a = m.M
H:
	if Q < c {
		goto fj
	}
	i8 = Q
fk:
	f = l
	i = g
	j = e
	k = i8
	cv = bX
	goto a
dV:
	g9 = g5 + -29
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = g9
	if d < 0 {
		goto fl
	}
	ha = d
fm:
	Y = g9
	Z = ha
	jV = f64_mul(aS, float64(2.68435456e+08))
	at = g6
	goto ad
dU:
	g7 = q | 32
	if g7 == 97 {
		goto P
	}
	if d < 0 {
		goto fn
	}
	g8 = d
fo:
	lh = *(*int32)(unsafe.Add(a, uint32(b)+604))
	Y = lh
	Z = g8
	jV = aS
	at = g7
	goto ad
ab:
	cq = jU
	goto ac
dS:
	*(*int32)(unsafe.Add(a, uint32(a7))) = dl + -1022
	jU = f64_reinterpret_i64(jR&-9218868437227405313 | 4602678819172646912)
	goto ab
dT:
	nv = fn158(m, f64_mul(z, float64(1.8446744073709552e+19)), a7)
	a = m.M
	lg = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = lg + -64
	cq = nv
	goto ac
fn:
	g8 = 6
	goto fo
fl:
	ha = 6
	goto fm
dW:
	hb = bK
	goto dX
dZ:
	do = dn
	au = s
	dp = Y
fp:
	hd = 29
	if uint32(dp) < uint32(hd) {
		goto fq
	}
	dq = hd
fr:
	he = do + -4
	if uint32(he) < uint32(au) {
		a8 = au
		goto al
	}
	bL = he
	jS = 0
fs:
	nt = int64(*(*uint32)(unsafe.Add(a, uint32(bL))))
	e8 = nt<<(uint(i64_extend_i32_u(dq))%64) + jS
	jT = 1000000000
	e9 = i64_div_u_s(e8, jT)
	nu = e8 - e9*jT
	*(*uint32)(unsafe.Add(a, uint32(bL))) = uint32(nu)
	hf = bL + -4
	if uint32(au) <= uint32(hf) {
		bL = hf
		jS = e9
		goto fs
	}
	if uint64(e8) < 1000000000 {
		a8 = au
		goto al
	}
	hg = au + -4
	*(*uint32)(unsafe.Add(a, uint32(hg))) = uint32(e9)
	a8 = hg
al:
	a9 = do
ft:
	if uint32(a9) <= uint32(a8) {
		goto fu
	}
	hh = a9 + -4
	lj = *(*int32)(unsafe.Add(a, uint32(hh)))
	if lj == 0 {
		a9 = hh
		goto ft
	}
fu:
	lk = *(*int32)(unsafe.Add(a, uint32(b)+604))
	bM = lk - dq
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = bM
	if 0 < bM {
		do = a9
		au = a8
		dp = bM
		goto fp
	}
	dr = a9
	ds = a8
	dt = bM
	goto d0
fq:
	dq = dp
	goto fr
d3:
	ba = hk
	goto d4
d5:
	hn = -1
	bN = av
	ho = 0
fv:
	hp = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = int32(uint32(hp)>>(uint(ba)%32)) + ho
	du = hp & int32(int64(hn<<(uint(ba)%32))^int64(hn)) * int32(ui32(int32(1000000000))>>(uint(ba)%32))
	hq = bN + 4
	if uint32(hq) < uint32(aa) {
		bN = hq
		ho = du
		goto fv
	}
	lo = *(*int32)(unsafe.Add(a, uint32(av)))
	if lo != 0 {
		goto fw
	}
	dv = 4
fx:
	if du == 0 {
		bO = aa
		dw = dv
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = du
	bO = aa + 4
	dw = dv
	goto ae
d6:
	hm = 0
	goto d7
fw:
	dv = 0
	goto fx
d8:
	dz = s
	goto d9
ea:
	dA = dz + hi<<(uint(hr)%32)
	goto eb
ed:
	hz = 0
	goto ee
eg:
	dB = -4092
	goto eh
en:
	jX = float64(1)
	goto eo
ep:
	jY = jX
	goto eq
er:
	cr = float64(0.5)
	goto es
ex:
	h3 = h2
	goto ey
eB:
	h7 = -1
	if Z != 0 {
		goto fy
	}
	dK = 1
fz:
	h8 = b2i32(t < dK) & b2i32(-5 < t)
	if h8 != 0 {
		goto fA
	}
	h9 = h7
fB:
	bc = h9 + dK
	if h8 != 0 {
		goto fC
	}
	ia = -2
fD:
	bU = ia + q
	ib = h & 8
	if ib != 0 {
		o = bc
		be = ib
		ad = bU
		goto D
	}
	ic = -9
	if uint32(y) <= uint32(x) {
		bd = ic
		goto I
	}
	dL = *(*int32)(unsafe.Add(a, uint32(y+-4)))
	if dL == 0 {
		bd = ic
		goto I
	}
	lw = i32_rem_u_s(dL, int32(10))
	if lw != 0 {
		bd = 0
		goto I
	}
	id = 0
	ie = 10
fE:
	ig = id + -1
	ih = ie * 10
	lx = i32_rem_u_s(dL, ih)
	if lx == 0 {
		id = ig
		ie = ih
		goto fE
	}
	bd = ig
I:
	ii = dJ >> 2 * 9
	if bU&-33 != 70 {
		goto fF
	}
	dM = 0
	ij = ii + bd + -9
	if dM < ij {
		goto fG
	}
	dN = dM
fH:
	if bc < dN {
		goto fI
	}
	ik = dN
fJ:
	o = ik
	be = dM
	ad = bU
	goto D
fy:
	dK = Z
	goto fz
fA:
	h9 = t ^ h7
	goto fB
fC:
	ia = -1
	goto fD
fF:
	dO = 0
	il = t + ii + bd + -9
	if dO < il {
		goto fK
	}
	dP = dO
fL:
	if bc < dP {
		goto fM
	}
	im = dP
fN:
	o = im
	be = dO
	ad = bU
	goto D
fG:
	dN = ij
	goto fH
fI:
	ik = bc
	goto fJ
fK:
	dP = il
	goto fL
fM:
	im = bc
	goto fN
eC:
	in = 2147483645
	goto eD
eE:
	iq = t >> 31
	dS = t ^ iq - iq
	if 10 <= uint32(dS) {
		goto fO
	}
	dV = V
	dW = dS
fP:
	if dW == 0 {
		bW = dV
		goto fQ
	}
	it = dV + -1
	lA = dW | 48
	*(*uint8)(unsafe.Add(a, uint32(it))) = uint8(lA)
	bW = it
fQ:
	if 1 < V-bW {
		dX = bW
		goto fR
	}
	iu = bW + (-10 - (b + 564))
	if iu == 0 {
		goto fS
	}
	memoryFill(m, fh, int32(48), iu)
fS:
	dX = fh
fR:
	dY = dX + -2
	*(*uint8)(unsafe.Add(a, uint32(dY))) = uint8(ad)
	if t < 0 {
		goto fT
	}
	iv = 43
fU:
	*(*uint8)(unsafe.Add(a, uint32(dX+-1))) = uint8(iv)
	iw = V - dY
	if dR^2147483647 < iw {
		goto b
	}
	ix = iw
	bX = dY
	goto eH
eF:
	ip = t
	goto eG
fO:
	ir = V
	bV = dS
fV:
	dT = ir + -1
	is = 10
	dU = i32_div_u_s(bV, is)
	lz = bV - dU*is | 48
	*(*uint8)(unsafe.Add(a, uint32(dT))) = uint8(lz)
	if 99 < uint32(bV) {
		ir = dT
		bV = dU
		goto fV
	}
	dV = dT
	dW = dU
	goto fP
fT:
	iv = 45
	goto fU
eI:
	d0 = ax
	goto eJ
eP:
	d2 = ay
	goto eQ
eV:
	if o < 0 {
		eu = o
		goto am
	}
	if uint32(x) < uint32(y) {
		goto fW
	}
	iU = x + 4
fX:
	bi = o
	b7 = x
fY:
	em = *(*int32)(unsafe.Add(a, uint32(b7)))
	if uint32(em) < 10 {
		ep = 9
		eq = em
		goto fZ
	}
	iV = 9
	b8 = em
f0:
	en = iV + -1
	iW = 10
	eo = i32_div_u_s(b8, iW)
	l9 = b8 - eo*iW | 48
	*(*uint8)(unsafe.Add(a, uint32(en+(b+576)))) = uint8(l9)
	if 99 < uint32(b8) {
		iV = en
		b8 = eo
		goto f0
	}
	ep = en
	eq = eo
fZ:
	if eq == 0 {
		er = ep
		goto f1
	}
	iX = ep + -1
	ma = eq | 48
	*(*uint8)(unsafe.Add(a, uint32(b+576+iX))) = uint8(ma)
	er = iX
f1:
	iY = b + 576 + er
	if er != 9 {
		aC = iY
		goto f2
	}
	iZ = iY + -1
	mb = 48
	*(*uint8)(unsafe.Add(a, uint32(iZ))) = uint8(mb)
	aC = iZ
f2:
	if b7 == x {
		goto f3
	}
	if uint32(aC) <= uint32(b+576) {
		aD = aC
		goto o
	}
	i0 = aC - (b + 576)
	if i0 == 0 {
		goto f4
	}
	memoryFill(m, b+576, int32(48), i0)
f4:
	aD = b + 576
o:
	et = bp - aD
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mg&32 != 0 {
		goto f5
	}
	if et < bi {
		goto f6
	}
	i1 = bi
f7:
	mh = fn149(m, aD, i1, l0)
	a = m.M
f5:
	b9 = bi - et
	i2 = b7 + 4
	if uint32(iU) <= uint32(i2) {
		eu = b9
		goto am
	}
	if -1 < b9 {
		bi = b9
		b7 = i2
		goto fY
	}
	eu = b9
am:
	ev = 18
	i3 = eu + ev
	mi = m.g0
	bj = mi - 256
	m.g0 = bj
	if i3 <= ev {
		goto an
	}
	aE = i3 - ev
	ca = 256
	mj = b2i32(uint32(aE) < uint32(ca))
	if uint32(aE) < uint32(ca) {
		goto f8
	}
	ew = ca
f9:
	if ew == 0 {
		goto ga
	}
	memoryFill(m, bj, int32(48), ew)
ga:
	if uint32(aE) < uint32(ca) {
		i5 = aE
		goto gb
	}
	i4 = aE
gc:
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mk&32 != 0 {
		goto gd
	}
	ml = fn149(m, bj, 256, l0)
	a = m.M
gd:
	ex = i4 + -256
	if 255 < uint32(ex) {
		i4 = ex
		goto gc
	}
	i5 = ex
gb:
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mm&32 != 0 {
		goto an
	}
	mn = fn149(m, bj, i5, l0)
	a = m.M
an:
	m.g0 = bj + 256
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mo&32 != 0 {
		goto ak
	}
	mp = fn149(m, bX, V-bX, l0)
	a = m.M
	goto ak
eW:
	d4 = s
	goto eX
e2:
	if az != 9 {
		aA = ea
		goto n
	}
	iI = ea + -1
	lP = 48
	*(*uint8)(unsafe.Add(a, uint32(iI))) = uint8(lP)
	aA = iI
	goto n
e3:
	bf = eb
	goto e4
e6:
	if !(uint32(b2) < uint32(y)) {
		b5 = o
		goto G
	}
	ec = b2
	bg = o
ge:
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 10 <= uint32(ed) {
		goto gf
	}
	eg = bp
	eh = ed
gg:
	if eh == 0 {
		b4 = eg
		goto gh
	}
	iL = eg + -1
	lV = eh | 48
	*(*uint8)(unsafe.Add(a, uint32(iL))) = uint8(lV)
	b4 = iL
gh:
	if uint32(b4) <= uint32(b+576) {
		iN = b4
		goto gi
	}
	iM = b4 - (b + 576)
	if iM == 0 {
		goto gj
	}
	memoryFill(m, b+576, int32(48), iM)
gj:
	iN = b + 576
gi:
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if lW&32 != 0 {
		goto gk
	}
	iO = 9
	if uint32(bg) < uint32(iO) {
		goto gl
	}
	iP = iO
gm:
	lX = fn149(m, iN, iP, l0)
	a = m.M
gk:
	ei = bg + -9
	iQ = ec + 4
	if uint32(y) <= uint32(iQ) {
		b5 = ei
		goto G
	}
	if 9 < bg {
		ec = iQ
		bg = ei
		goto ge
	}
	b5 = ei
	goto G
gf:
	iJ = bp
	b3 = ed
gn:
	ee = iJ + -1
	iK = 10
	ef = i32_div_u_s(b3, iK)
	lU = b3 - ef*iK | 48
	*(*uint8)(unsafe.Add(a, uint32(ee))) = uint8(lU)
	if 99 < uint32(b3) {
		iJ = ee
		b3 = ef
		goto gn
	}
	eg = ee
	eh = ef
	goto gg
gl:
	iP = bg
	goto gm
e7:
	ek = aB
	goto e8
fW:
	iU = y
	goto fX
f3:
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mc&32 != 0 {
		goto gp
	}
	md = fn149(m, aC, 1, l0)
	a = m.M
gp:
	es = aC + 1
	if bi|be == 0 {
		aD = es
		goto o
	}
	me = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if me&32 != 0 {
		aD = es
		goto o
	}
	mf = fn149(m, 66817, 1, l0)
	a = m.M
	aD = es
	goto o
f6:
	i1 = et
	goto f7
f8:
	ew = aE
	goto f9
fd:
	ey = aF
	goto fe
fj:
	i8 = c
	goto fk
a9:
	if -1023 < u {
		bo = fd
		bk = u
		goto l
	}
	j0 = f64_mul(fd, float64(2.004168360008973e-292))
	if uint32(u) <= 4294965304 {
		goto gq
	}
	bo = j0
	bk = u + 969
	goto l
ba:
	ja = 3069
	if uint32(u) < uint32(ja) {
		goto gr
	}
	jb = ja
gs:
	bo = f64_mul(jZ, float64(8.98846567431158e+307))
	bk = jb + -2046
	goto l
gr:
	jb = u
	goto gs
gq:
	jc = -2960
	if uint32(jc) < uint32(u) {
		goto gt
	}
	jd = jc
gu:
	bo = f64_mul(j0, float64(2.004168360008973e-292))
	bk = jd + 1938
	goto l
gt:
	jd = u
	goto gu
bb:
	fe = f64_sub(f64_add(aS, ct), ct)
	goto Q
bg:
	jl = 45
	goto bh
bj:
	jo = d + 2
	goto bk
bl:
	eL = jo
	goto bm
bn:
	eN = aG
	goto bo
bu:
	eP = aH
	goto bv
bB:
	eR = ae
	goto bC
bI:
	eT = aI
	goto bJ
bO:
	jx = c
	goto bP
aF:
	ci = T
	goto aG
aH:
	F = c
	goto aI
aJ:
	eW = aM
	goto aK
aQ:
	eY = aN
	goto aR
aW:
	e0 = aO
	goto aX
a3:
	e2 = aP
	goto a4
}
func fn164(m *Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, t, f, g, h, i, j, u, k, l, v, n, w int32
	var o, p, q, x, r, y, s, z int32
	var A, B, C, D, E, F, G, H, I, J, K, L, N, O, P int64
	var Q float64
	_ = y
	switch l1 + -9 {
	case 0:
		goto a
	case 1:
		goto b
	case 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	case 5:
		goto f
	case 6:
		goto g
	case 7:
		goto h
	case 8:
		goto i
	case 9:
		goto j
	case 10:
		goto k
	case 11:
		goto l
	case 12:
		goto m
	case 13:
		goto n
	case 14:
		goto o
	case 15:
		goto p
	case 16:
		goto q
	case 17:
		goto r
	default:
	}
s:
	return
a:
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = s + 4
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	goto s
r:
	y = fn160(m, 66844, 71592)
	a = m.M
	fn161(m)
	a = m.M
	wasm_trap_unreachable()
	for {
	}
q:
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = (x + 7) & -8
	*(*int32)(unsafe.Add(a, uint32(l2))) = r + 8
	Q = *(*float64)(unsafe.Add(a, uint32(r)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = Q
	return
p:
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = q + 4
	P = int64(*(*uint32)(unsafe.Add(a, uint32(q))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	return
o:
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = p + 4
	O = int64(*(*int32)(unsafe.Add(a, uint32(p))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	return
n:
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = (w + 7) & -8
	*(*int32)(unsafe.Add(a, uint32(l2))) = o + 8
	N = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	return
m:
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = (v + 7) & -8
	*(*int32)(unsafe.Add(a, uint32(l2))) = n + 8
	L = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	return
l:
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = l + 4
	K = int64(*(*uint32)(unsafe.Add(a, uint32(l))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	return
k:
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = (u + 7) & -8
	*(*int32)(unsafe.Add(a, uint32(l2))) = k + 8
	J = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	return
j:
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = j + 4
	I = int64(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	return
i:
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = i + 4
	H = int64(*(*int8)(unsafe.Add(a, uint32(i))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	return
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + 4
	G = int64(*(*uint16)(unsafe.Add(a, uint32(h))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	return
g:
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 4
	F = int64(*(*int16)(unsafe.Add(a, uint32(g))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	return
d:
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = (t + 7) & -8
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 8
	E = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	return
f:
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = e + 4
	D = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	return
e:
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = d + 4
	C = int64(*(*int32)(unsafe.Add(a, uint32(d))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = c + 4
	B = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = b + 4
	A = int64(*(*int32)(unsafe.Add(a, uint32(b))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	return
}
func fn165(m *Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	d := m.M
	var i, b, a, c, j, e, g, k, l, f, h, n, o int32
	_, _, _ = j, l, o
	i = m.g0
	b = i - 256
	m.g0 = b
	if l2 <= l3 {
	} else {
		if l4&73728 != 0 {
		} else {
			a = l2 - l3
			c = 256
			j = b2i32(uint32(a) < uint32(c))
			if uint32(a) < uint32(c) {
				e = a
			} else {
				e = c
			}
			if e == 0 {
			} else {
				memoryFill(m, b, l1, e)
			}
			if uint32(a) < uint32(c) {
				h = a
			} else {
				g = a
				for {
					k = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
					if k&32 != 0 {
					} else {
						l = fn149(m, b, 256, l0)
						d = m.M
					}
					f = g + -256
					if 255 < uint32(f) {
						g = f
						continue
					}
					break
					break
				}
				h = f
			}
			n = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
			if n&32 != 0 {
			} else {
				o = fn149(m, b, h, l0)
				d = m.M
			}
		}
	}
	m.g0 = b + 256
	return
}
func fn166(m *Module) {
	var a, b, c int32
	_ = c
	a = 66844
	b = fn136(m, a)
	c = fn150(m, a, 1, b, 71592)
	wasm_trap_unreachable()
	for {
	}
}
func fn167(m *Module, l0 int32) int32 {
	d := m.M
	var a, b, c int32
	if l0 == 0 {
		return memorySize(m) * 65536
	}
	a = 65536
	b = i32_div_u_s(l0, a)
	if l0-b*a != 0 {
		goto a
	}
	if l0 <= -1 {
		goto a
	}
	c = memoryGrow(m, b)
	d = m.M
	if c != -1 {
		goto b
	}
	*(*int32)(unsafe.Add(d, _consts[14])) = 48
	return -1
a:
	wasm_trap_unreachable()
	for {
	}
b:
	return c * 65536
}
func fn168(m *Module, l0 int32) int32 {
	a := m.M
	var eQ, at, bQ, bR, bS, bT, bU, bV, eR, bW, aL, k, bX, bY, bZ, b0 int32
	var b1, eS, eT, b2, A, P, o, b3, au, av, b4, b5, ac, b6, aw, aM int32
	var b7, eU, B, b8, b9, ad, ca, ae, aN, cb, aO, aP, cc, aQ, cd, ax int32
	var ce, eV, aR, eW, eX, aS, aT, eY, aU, u, g, cf, cg, ay, eZ, az int32
	var e0, ch, ci, af, aA, cj, ck, cl, cm, cn, C, ag, aV, ah, co, cp int32
	var cq, p, e1, D, cr, cs, ai, ct, cu, cv, cw, cx, E, aW, aX, aY int32
	var cy, e2, aZ, a0, a1, a2, a3, cz, a4, a5, a6, a7, a8, cA, cB, e3 int32
	var a9, ba, cC, cD, cE, aj, ak, cF, e4, aB, e5, cG, e6, bb, bc, bd int32
	var j, h, e7, al, aC, cH, cI, cJ, cK, cL, F, am, be, an, cM, cN int32
	var d, ao, Q, aD, cO, cP, e8, cQ, cR, cS, e9, bf, cT, cU, fa, fb int32
	var fc, fd, bg, cV, bh, cW, cX, cY, cZ, z, fe, c0, c1, c2, ff, fg int32
	var R, c3, fh, c4, S, fi, c5, c6, x, fj, c7, c8, c9, da, db, dc int32
	var aE, G, dd, de, df, T, fk, fl, U, H, fm, dg, V, dh, di, dj int32
	var bi, aF, dk, dl, fn, fo, fp, dm, dn, do, W, bj, dp, l, f, fq int32
	var fr, bk, fs, ft, c, X, dq, dr, ds, fu, dt, fv, fw, n, du, dv int32
	var dw, dx, dy, dz, dA, dB, dC, fx, fy, fz, dD, dE, fA, fB, dF, dG int32
	var fC, fD, I, bl, dH, fE, aG, dI, fF, aH, fG, dJ, dK, dL, dM, dN int32
	var dO, v, fH, fI, bm, dP, fJ, y, bn, dQ, dR, dS, fK, bo, dT, dU int32
	var Y, bp, dV, dW, dX, fL, bq, J, fM, dY, dZ, d0, br, bs, bt, bu int32
	var d1, fN, bv, d2, d3, fO, fP, d4, d5, bw, i, b, aI, fQ, fR, fS int32
	var d6, fT, fU, fV, aJ, ap, d7, K, bx, fW, fX, aq, d8, d9, ea, eb int32
	var ec, L, ar, by, as, ed, ee, q, ef, eg, fY, fZ, f0, f1, bz, bA int32
	var eh, f2, r, ei, ej, bB, ek, el, em, f3, bC, en, eo, Z, bD, ep int32
	var eq, er, f4, bE, N, f5, es, et, eu, s, ev, ew, f6, ex, f7, bF int32
	var bG, aa, ey, ez, f8, e, bH, eA, eB, eC, f9, bI, eD, eE, ab, bJ int32
	var eF, eG, ga, O, bK, gb, eH, eI, eJ, t, eK, eL, gc, gd, bL, bM int32
	var eM, eN, ge, bN, bO, eO, aK, eP, gf, bP, gg, w int32
	var gh, gi int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eR, eS, eW, e0, e5, e9, fa, fo, fq, fx, fA, fN, fR, fU, fW, fZ
	_ = gg
	eQ = m.g0
	at = eQ - 16
	m.g0 = at
	bQ = *(*int32)(unsafe.Add(a, _consts[29]))
	if bQ != 0 {
		A = bQ
		goto L
	}
	bR = *(*int32)(unsafe.Add(a, _consts[30]))
	if bR != 0 {
		bV = bR
		goto M
	}
	bS = 0
	bT = 65536
	*(*int32)(unsafe.Add(a, _consts[31])) = bT
	*(*int64)(unsafe.Add(a, _consts[32])) = -1
	*(*int32)(unsafe.Add(a, _consts[33])) = bT
	bU = (at+8)&-16 ^ 1431655768
	*(*int32)(unsafe.Add(a, _consts[30])) = bU
	*(*int32)(unsafe.Add(a, _consts[34])) = bS
	*(*int32)(unsafe.Add(a, _consts[35])) = bS
	bV = bU
M:
	eR = 0
	bW = 72400
	*(*int32)(unsafe.Add(a, _consts[36])) = bW
	*(*int32)(unsafe.Add(a, _consts[37])) = bW
	*(*int32)(unsafe.Add(a, _consts[38])) = bV
	*(*int32)(unsafe.Add(a, _consts[39])) = -1
	aL = 58672
	*(*int32)(unsafe.Add(a, _consts[40])) = aL
	*(*int32)(unsafe.Add(a, _consts[41])) = aL
	*(*int32)(unsafe.Add(a, _consts[42])) = aL
	k = -256
N:
	bX = k + 72200
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[43]))) = bX
	bY = k + 72192
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[44]))) = bY
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[45]))) = bY
	bZ = k + 72208
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[46]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[47]))) = bX
	b0 = k + 72216
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[48]))) = b0
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[49]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[50]))) = b0
	b1 = k + 32
	if b1 != 0 {
		k = b1
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = 56
	eS = 0
	eT = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[53])) = eT
	b2 = 72408
	*(*int32)(unsafe.Add(a, _consts[29])) = b2
	*(*int32)(unsafe.Add(a, _consts[54])) = 58608
	*(*int32)(unsafe.Add(a, _consts[55])) = 58609
	A = b2
L:
	if 236 < uint32(l0) {
		goto O
	}
	P = *(*int32)(unsafe.Add(a, _consts[56]))
	if uint32(l0) < 11 {
		goto P
	}
	o = (l0 + 19) & 496
Q:
	b3 = 3
	au = int32(uint32(o) >> (uint(b3) % 32))
	av = int32(uint32(P) >> (uint(au) % 32))
	if av&b3 == 0 {
		goto R
	}
	b4 = 1
	b5 = av&b4 | au ^ b4
	ac = b5 << 3
	b6 = ac + 71936
	aw = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[57])))
	aM = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if b6 != aM {
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = P & i32_rotl(int32(-2), b5)
T:
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = ac | 3
	b7 = aw + ac
	eU = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = eU | 1
	w = aw + 8
a:
	m.g0 = at + 16
	return w
l:
	if af == 0 {
		goto h
	}
	eK = *(*int32)(unsafe.Add(a, uint32(g)+28))
	eL = eK << 2
	gc = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[44])))
	if g != gc {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[44]))) = t
	if t != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = aS & i32_rotl(int32(-2), eK)
h:
	if 15 < uint32(u) {
		goto V
	}
	eM = u | o
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = eM | 3
	eN = g + eM
	ge = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	*(*int32)(unsafe.Add(a, uint32(eN)+4)) = ge | 1
W:
	w = g + 8
	goto a
m:
	if al == 0 {
		aa = D
		goto i
	}
	ev = *(*int32)(unsafe.Add(a, uint32(h)+28))
	ew = ev << 2
	f6 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[44])))
	if h != f6 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[44]))) = s
	if s != 0 {
		goto p
	}
	ex = D & i32_rotl(int32(-2), ev)
	*(*int32)(unsafe.Add(a, _consts[58])) = ex
	aa = ex
i:
	if 15 < uint32(j) {
		goto Y
	}
	ey = j | p
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ey | 3
	ez = h + ey
	f8 = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	*(*int32)(unsafe.Add(a, uint32(ez)+4)) = f8 | 1
j:
	w = h + 8
	goto a
Z:
	*(*int32)(unsafe.Add(a, uint32(I))) = f
	fP = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = fP + l
	d4 = -8
	d5 = 15
	bw = f + (d4-f)&d5
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = d | 3
	i = bl + (d4-bl)&d5
	b = bw + d
	aI = i - b
	fQ = *(*int32)(unsafe.Add(a, _consts[29]))
	if i != fQ {
		goto aa
	}
	fR = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = b
	fS = *(*int32)(unsafe.Add(a, _consts[54]))
	d6 = fS + aI
	*(*int32)(unsafe.Add(a, _consts[54])) = d6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d6 | 1
g:
	w = bw + 8
	goto a
d:
	fO = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = 48
	w = fO
	goto a
e:
	fq = 0
	fr = *(*int32)(unsafe.Add(a, _consts[42]))
	bk = fr + l
	*(*int32)(unsafe.Add(a, _consts[42])) = bk
	fs = *(*int32)(unsafe.Add(a, _consts[41]))
	if uint32(bk) <= uint32(fs) {
		goto ab
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = bk
ab:
	ft = 0
	c = *(*int32)(unsafe.Add(a, _consts[29]))
	if c == ft {
		goto ac
	}
	X = 72344
ad:
	dq = *(*int32)(unsafe.Add(a, uint32(X)))
	dr = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if f == dq+dr {
		goto ae
	}
	ds = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if ds != 0 {
		X = ds
		goto ad
	}
n:
	fD = *(*int32)(unsafe.Add(a, _consts[37]))
	if uint32(fD) <= uint32(f) {
		goto af
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = f
af:
	I = 72344
ag:
	bl = *(*int32)(unsafe.Add(a, uint32(I)))
	if bl == f+l {
		goto ah
	}
	dH = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if dH != 0 {
		I = dH
		goto ag
	}
ai:
	aG = 72344
aj:
	dI = *(*int32)(unsafe.Add(a, uint32(aG)))
	if uint32(c) < uint32(dI) {
		goto ak
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	aH = dI + fF
	if uint32(c) < uint32(aH) {
		goto al
	}
ak:
	fG = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	aG = fG
	goto aj
q:
	if 2147483646 < uint32(z) {
		goto d
	}
	if z != 0 {
		goto am
	}
	W = memorySize(m) * 65536
r:
	bj = memorySize(m) * 65536
	if W == -1 {
		goto d
	}
	if bj == -1 {
		goto d
	}
	if uint32(bj) <= uint32(W) {
		goto d
	}
	dp = bj - W
	if uint32(dp) <= uint32(d+56) {
		goto d
	}
	l = dp
	f = W
	goto e
b:
	fo = 0
	fp = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = fp | 4
	goto q
an:
	if T != -1 {
		l = G
		f = T
		goto e
	}
	goto b
ao:
	s = 0
	goto m
ap:
	t = 0
	goto l
c:
	ao = *(*int32)(unsafe.Add(a, _consts[59]))
	if uint32(ao) < uint32(d) {
		goto aq
	}
	Q = *(*int32)(unsafe.Add(a, _consts[60]))
	aD = ao - d
	if uint32(aD) < 16 {
		goto ar
	}
	cO = Q + d
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = aD | 1
	*(*int32)(unsafe.Add(a, uint32(Q+ao))) = aD
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = d | 3
	cR = aD
	cS = cO
as:
	e9 = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = cR
	*(*int32)(unsafe.Add(a, _consts[60])) = cS
	w = Q + 8
	goto a
O:
	if 4294967231 < uint32(l0) {
		d = -1
		goto c
	}
	cq = l0 + 19
	p = cq & -16
	e1 = 0
	D = *(*int32)(unsafe.Add(a, _consts[58]))
	if D == e1 {
		d = p
		goto c
	}
	if 16777196 < uint32(l0) {
		ai = 31
		goto at
	}
	cr = i32_clz(int32(uint32(cq) >> 8))
	cs = 1
	ai = int32(uint32(p)>>(uint(38-cr)%32))&cs - cr<<(uint(cs)%32) + 62
at:
	ct = 0 - p
	cu = *(*int32)(unsafe.Add(a, uint32(ai<<2)+uint32(_consts[44])))
	if cu != 0 {
		goto au
	}
	cv = 0
	a5 = cv
	a6 = ct
	a7 = cv
av:
	if a5|a7 != 0 {
		a9 = a5
		ba = a7
		goto aw
	}
	a8 = 0
	cA = int32(2) << (uint(ai) % 32)
	cB = int32(int64(cA)|int64(a8-cA)) & D
	if cB == a8 {
		d = p
		goto c
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(i32_ctz(cB)<<2)+uint32(_consts[44])))
	a9 = e3
	ba = a8
aw:
	if a9 == 0 {
		j = a6
		h = ba
		goto ax
	}
	cC = a9
	cD = a6
	cE = ba
ay:
	aj = cC
	ak = cD
	cF = cE
az:
	e4 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	aB = e4&-8 - p
	e5 = b2i32(uint32(aB) < uint32(ak))
	cG = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if cG != 0 {
		bb = cG
		goto aA
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	bb = e6
aA:
	if uint32(aB) < uint32(ak) {
		goto aB
	}
	bc = ak
aC:
	if uint32(aB) < uint32(ak) {
		goto aD
	}
	bd = cF
aE:
	if bb != 0 {
		aj = bb
		ak = bc
		cF = bd
		goto az
	}
	j = bc
	h = bd
ax:
	if h == 0 {
		d = p
		goto c
	}
	e7 = *(*int32)(unsafe.Add(a, _consts[59]))
	if uint32(e7-p) <= uint32(j) {
		d = p
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aC == h {
		goto aF
	}
	cH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(cH)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = cH
	s = aC
	goto m
R:
	B = *(*int32)(unsafe.Add(a, _consts[59]))
	if uint32(o) <= uint32(B) {
		d = o
		goto c
	}
	if av == 0 {
		goto aG
	}
	b8 = int32(2) << (uint(au) % 32)
	b9 = i32_ctz(av << (uint(au) % 32) & int32(int64(b8)|int64(0-b8)))
	ad = b9 << 3
	ca = ad + 71936
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[57])))
	aN = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if ca != aN {
		goto aH
	}
	cb = P & i32_rotl(int32(-2), b9)
	*(*int32)(unsafe.Add(a, _consts[56])) = cb
	aO = cb
aI:
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = o | 3
	aP = ad - o
	*(*int32)(unsafe.Add(a, uint32(ae+ad))) = aP
	cc = ae + o
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = aP | 1
	if B == 0 {
		goto aJ
	}
	aQ = B & -8
	cd = aQ + 71936
	ax = *(*int32)(unsafe.Add(a, _consts[60]))
	ce = int32(1) << (uint(int32(uint32(B)>>3)) % 32)
	if aO&ce != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = int32(int64(aO) | int64(ce))
	aR = cd
aL:
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[57]))) = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = cd
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = aR
aJ:
	eW = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = cc
	*(*int32)(unsafe.Add(a, _consts[59])) = aP
	w = ae + 8
	goto a
P:
	o = 16
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[57]))) = aM
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = b6
	goto T
aG:
	eX = 0
	aS = *(*int32)(unsafe.Add(a, _consts[58]))
	if aS == eX {
		d = o
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i32_ctz(aS)<<2)+uint32(_consts[44])))
	eY = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	aU = aT
	u = eY&-8 - o
	g = aT
aM:
	cf = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	if cf != 0 {
		ay = cf
		goto aN
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	if cg == 0 {
		goto aO
	}
	ay = cg
aN:
	eZ = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	az = eZ&-8 - o
	e0 = b2i32(uint32(az) < uint32(u))
	if uint32(az) < uint32(u) {
		goto aP
	}
	ch = u
aQ:
	if uint32(az) < uint32(u) {
		goto aR
	}
	ci = g
aS:
	aU = ay
	u = ch
	g = ci
	goto aM
aH:
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[57]))) = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = ca
	aO = P
	goto aI
aK:
	eV = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[57])))
	aR = eV
	goto aL
aO:
	af = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aA == g {
		goto aT
	}
	cj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(cj)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = cj
	t = aA
	goto l
aP:
	ch = az
	goto aQ
aR:
	ci = ay
	goto aS
aT:
	ck = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if ck == 0 {
		goto aU
	}
	cm = ck
	cn = g + 20
aV:
	ag = cm
	ah = cn
	C = ag
	aV = ah
s:
	co = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if co != 0 {
		ag = co
		ah = C + 20
		C = ag
		aV = ah
		goto s
	}
	cp = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if cp != 0 {
		ag = cp
		ah = C + 16
		C = ag
		aV = ah
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	t = C
	goto l
aU:
	cl = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if cl == 0 {
		goto ap
	}
	cm = cl
	cn = g + 16
	goto aV
au:
	cw = 0
	if ai == 31 {
		goto aW
	}
	cx = 25 - int32(uint32(ai)>>1)
aX:
	E = cu
	aW = cw
	aX = ct
	aY = p << (uint(cx) % 32)
	cy = 0
aY:
	e2 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aZ = e2&-8 - p
	if uint32(aX) <= uint32(aZ) {
		a0 = aX
		a1 = cy
		goto t
	}
	if aZ != 0 {
		a0 = aZ
		a1 = E
		goto t
	}
	cC = E
	cD = 0
	cE = E
	goto ay
aW:
	cx = cw
	goto aX
aZ:
	a5 = a4
	a6 = a0
	a7 = a1
	goto av
t:
	a2 = *(*int32)(unsafe.Add(a, uint32(E)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(E+int32(uint32(aY)>>29)&4)+16))
	if a2 == a3 {
		goto a0
	}
	cz = a2
a1:
	if a2 != 0 {
		goto a2
	}
	a4 = aW
a3:
	if a3 != 0 {
		E = a3
		aW = a4
		aX = a0
		aY = aY << 1
		cy = a1
		goto aY
	}
	goto aZ
a0:
	cz = aW
	goto a1
a2:
	a4 = cz
	goto a3
aB:
	bc = aB
	goto aC
aD:
	bd = aj
	goto aE
aF:
	cI = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if cI == 0 {
		goto a4
	}
	cK = cI
	cL = h + 20
a5:
	am = cK
	an = cL
	F = am
	be = an
u:
	cM = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if cM != 0 {
		am = cM
		an = F + 20
		F = am
		be = an
		goto u
	}
	cN = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if cN != 0 {
		am = cN
		an = F + 16
		F = am
		be = an
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	s = F
	goto m
a4:
	cJ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if cJ == 0 {
		goto ao
	}
	cK = cJ
	cL = h + 16
	goto a5
aq:
	bf = *(*int32)(unsafe.Add(a, _consts[54]))
	if uint32(bf) <= uint32(d) {
		goto a6
	}
	cT = A + d
	cU = bf - d
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = cU | 1
	fa = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = cT
	*(*int32)(unsafe.Add(a, _consts[54])) = cU
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = d | 3
	w = A + 8
	goto a
ar:
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = ao | 3
	cP = Q + ao
	e8 = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = e8 | 1
	cQ = 0
	cR = cQ
	cS = cQ
	goto as
a6:
	fb = 0
	fc = *(*int32)(unsafe.Add(a, _consts[30]))
	if fc == fb {
		goto a7
	}
	fd = *(*int32)(unsafe.Add(a, _consts[31]))
	bh = fd
a8:
	cW = 0
	cX = d + 71
	cY = bh + cX
	cZ = cW - bh
	z = cY & cZ
	if uint32(d) < uint32(z) {
		goto a9
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 48
	w = cW
	goto a
a7:
	bg = 65536
	cV = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = bg
	*(*int64)(unsafe.Add(a, _consts[32])) = -1
	*(*int32)(unsafe.Add(a, _consts[33])) = bg
	*(*int32)(unsafe.Add(a, _consts[30])) = (at+12)&-16 ^ 1431655768
	*(*int32)(unsafe.Add(a, _consts[34])) = cV
	*(*int32)(unsafe.Add(a, _consts[35])) = cV
	bh = bg
	goto a8
a9:
	fe = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[61]))
	if c0 == fe {
		goto v
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[42]))
	c2 = c1 + z
	if uint32(c2) <= uint32(c1) {
		goto ba
	}
	if uint32(c2) <= uint32(c0) {
		goto v
	}
ba:
	ff = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = 48
	w = ff
	goto a
v:
	fg = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if fg&4 != 0 {
		goto q
	}
	if A == 0 {
		goto bb
	}
	R = 72344
bc:
	c3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(A) < uint32(c3) {
		goto bd
	}
	fh = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if uint32(A) < uint32(c3+fh) {
		goto be
	}
bd:
	c4 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if c4 != 0 {
		R = c4
		goto bc
	}
bb:
	S = memorySize(m) * 65536
	if S == -1 {
		goto b
	}
	fi = 0
	c5 = *(*int32)(unsafe.Add(a, _consts[33]))
	c6 = c5 + -1
	if c6&S == fi {
		x = z
		goto bf
	}
	x = z - S + (c6+S)&(0-c5)
bf:
	if uint32(x) <= uint32(d) {
		goto b
	}
	if 2147483646 < uint32(x) {
		goto b
	}
	fj = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[61]))
	if c7 == fj {
		goto bg
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[42]))
	c9 = c8 + x
	if uint32(c9) <= uint32(c8) {
		goto b
	}
	if uint32(c7) < uint32(c9) {
		goto b
	}
bg:
	if x != 0 {
		goto bh
	}
	aE = memorySize(m) * 65536
w:
	if aE != S {
		U = aE
		H = x
		goto x
	}
	l = x
	f = S
	goto e
x:
	if uint32(d+72) <= uint32(H) {
		goto y
	}
	if U == -1 {
		goto y
	}
	fm = 0
	dg = *(*int32)(unsafe.Add(a, _consts[31]))
	V = (cX - H + dg) & (fm - dg)
	if uint32(V) <= 2147483646 {
		goto bi
	}
	l = H
	f = U
	goto e
be:
	G = (cY - bf) & cZ
	if 2147483646 < uint32(G) {
		goto b
	}
	if G != 0 {
		goto bj
	}
	T = memorySize(m) * 65536
z:
	fk = *(*int32)(unsafe.Add(a, uint32(R)))
	fl = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if T == fk+fl {
		goto an
	}
	U = T
	H = G
	goto x
bh:
	da = 65536
	db = i32_div_u_s(x, da)
	if x-db*da != 0 {
		goto A
	}
	if x <= -1 {
		goto A
	}
	dc = memoryGrow(m, db)
	a = m.M
	if dc != -1 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 48
	aE = -1
	goto w
A:
	fn161(m)
	a = m.M
	wasm_trap_unreachable()
	for {
	}
bk:
	aE = dc * 65536
	goto w
bj:
	dd = 65536
	de = i32_div_u_s(G, dd)
	if G-de*dd != 0 {
		goto B
	}
	if G <= -1 {
		goto B
	}
	df = memoryGrow(m, de)
	a = m.M
	if df != -1 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 48
	T = -1
	goto z
B:
	fn161(m)
	a = m.M
	wasm_trap_unreachable()
	for {
	}
bl:
	T = df * 65536
	goto z
y:
	if U != -1 {
		l = H
		f = U
		goto e
	}
	goto b
bi:
	if V != 0 {
		goto bm
	}
	bi = memorySize(m) * 65536
C:
	if bi != -1 {
		l = V + H
		f = U
		goto e
	}
	aF = 0 - H
	if aF != 0 {
		goto bn
	}
D:
	goto b
bm:
	dh = 65536
	di = i32_div_u_s(V, dh)
	if V-di*dh != 0 {
		goto E
	}
	if V <= -1 {
		goto E
	}
	dj = memoryGrow(m, di)
	a = m.M
	if dj != -1 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 48
	bi = -1
	goto C
E:
	fn161(m)
	a = m.M
	wasm_trap_unreachable()
	for {
	}
bo:
	bi = dj * 65536
	goto C
bn:
	dk = 65536
	dl = i32_div_u_s(aF, dk)
	if aF-dl*dk != 0 {
		goto F
	}
	if aF <= -1 {
		goto F
	}
	fn = memoryGrow(m, dl)
	a = m.M
	if fn != -1 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 48
	goto D
F:
	fn161(m)
	a = m.M
	wasm_trap_unreachable()
	for {
	}
bp:
	goto D
am:
	dm = 65536
	dn = i32_div_u_s(z, dm)
	if z-dn*dm != 0 {
		goto G
	}
	if z <= -1 {
		goto G
	}
	do = memoryGrow(m, dn)
	a = m.M
	if do != -1 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 48
	W = -1
	goto r
G:
	fn161(m)
	a = m.M
	wasm_trap_unreachable()
	for {
	}
bq:
	W = do * 65536
	goto r
k:
	d1 = *(*int32)(unsafe.Add(a, _consts[54]))
	if uint32(d1) <= uint32(d) {
		goto d
	}
	fN = 0
	bv = *(*int32)(unsafe.Add(a, _consts[29]))
	d2 = bv + d
	d3 = d1 - d
	*(*int32)(unsafe.Add(a, uint32(d2)+4)) = d3 | 1
	*(*int32)(unsafe.Add(a, _consts[54])) = d3
	*(*int32)(unsafe.Add(a, _consts[29])) = d2
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = d | 3
	w = bv + 8
	goto a
ae:
	if uint32(f) <= uint32(c) {
		goto n
	}
	if uint32(c) < uint32(dq) {
		goto n
	}
	fz = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if fz&8 != 0 {
		goto n
	}
	dD = (-8 - c) & 15
	dE = c + dD
	fA = 0
	fB = *(*int32)(unsafe.Add(a, _consts[54]))
	dF = fB + l
	dG = dF - dD
	*(*int32)(unsafe.Add(a, uint32(dE)+4)) = dG | 1
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = dr + l
	fC = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[53])) = fC
	*(*int32)(unsafe.Add(a, _consts[54])) = dG
	*(*int32)(unsafe.Add(a, _consts[29])) = dE
	*(*int32)(unsafe.Add(a, uint32(c+dF)+4)) = 56
	goto k
ac:
	fu = 0
	dt = *(*int32)(unsafe.Add(a, _consts[37]))
	if dt == fu {
		goto br
	}
	if uint32(dt) <= uint32(f) {
		goto bs
	}
br:
	*(*int32)(unsafe.Add(a, _consts[37])) = f
bs:
	fv = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = l
	*(*int32)(unsafe.Add(a, _consts[36])) = f
	*(*int32)(unsafe.Add(a, _consts[39])) = -1
	fw = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[38])) = fw
	*(*int32)(unsafe.Add(a, _consts[62])) = fv
	n = -256
bt:
	du = n + 72200
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[43]))) = du
	dv = n + 72192
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[44]))) = dv
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[45]))) = dv
	dw = n + 72208
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[46]))) = dw
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[47]))) = du
	dx = n + 72216
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[48]))) = dx
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[49]))) = dw
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[50]))) = dx
	dy = n + 32
	if dy != 0 {
		n = dy
		goto bt
	}
	dz = (-8 - f) & 15
	dA = f + dz
	dB = l + -56
	dC = dB - dz
	*(*int32)(unsafe.Add(a, uint32(dA)+4)) = dC | 1
	fx = 0
	fy = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[53])) = fy
	*(*int32)(unsafe.Add(a, _consts[54])) = dC
	*(*int32)(unsafe.Add(a, _consts[29])) = dA
	*(*int32)(unsafe.Add(a, uint32(f+dB)+4)) = 56
	goto k
ah:
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(I)+12)))
	if fE&8 == 0 {
		goto Z
	}
	goto ai
al:
	dJ = 15
	dK = (-8 - f) & dJ
	dL = f + dK
	dM = l + -56
	dN = dM - dK
	*(*int32)(unsafe.Add(a, uint32(dL)+4)) = dN | 1
	*(*int32)(unsafe.Add(a, uint32(f+dM)+4)) = 56
	dO = aH + (55-aH)&dJ + -63
	if uint32(dO) < uint32(c+16) {
		goto bu
	}
	v = dO
bv:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 35
	fH = 0
	fI = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[53])) = fI
	*(*int32)(unsafe.Add(a, _consts[54])) = dN
	*(*int32)(unsafe.Add(a, _consts[29])) = dL
	gh = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = gh
	gi = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = gi
	*(*int32)(unsafe.Add(a, _consts[63])) = v + 8
	*(*int32)(unsafe.Add(a, _consts[40])) = l
	*(*int32)(unsafe.Add(a, _consts[36])) = f
	*(*int32)(unsafe.Add(a, _consts[62])) = fH
	bm = v + 36
bw:
	*(*int32)(unsafe.Add(a, uint32(bm))) = 7
	dP = bm + 4
	if uint32(dP) < uint32(aH) {
		bm = dP
		goto bw
	}
	if v == c {
		goto k
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = fJ & -2
	y = v - c
	*(*int32)(unsafe.Add(a, uint32(v))) = y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y | 1
	if 255 < uint32(y) {
		goto bx
	}
	bn = y & 248
	dQ = bn + 71936
	dR = *(*int32)(unsafe.Add(a, _consts[56]))
	dS = int32(1) << (uint(int32(uint32(y)>>3)) % 32)
	if dR&dS != 0 {
		goto by
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = int32(int64(dR) | int64(dS))
	bo = dQ
bz:
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[57]))) = c
	br = bo
	bs = dQ
	bt = 12
	bu = 8
H:
	*(*int32)(unsafe.Add(a, uint32(c+bu))) = br
	*(*int32)(unsafe.Add(a, uint32(c+bt))) = bs
	goto k
bu:
	v = c
	goto bv
bx:
	if 16777215 < uint32(y) {
		Y = 31
		goto bA
	}
	dT = i32_clz(int32(uint32(y) >> 8))
	dU = 1
	Y = int32(uint32(y)>>(uint(38-dT)%32))&dU | dT<<(uint(dU)%32) ^ 62
bA:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Y
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	bp = Y << 2
	dV = *(*int32)(unsafe.Add(a, _consts[58]))
	dW = int32(1) << (uint(Y) % 32)
	if dV&dW != 0 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[44]))) = c
	*(*int32)(unsafe.Add(a, _consts[58])) = int32(int64(dV) | int64(dW))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bp + 72200
bC:
	br = c
	bs = c
	bt = 8
	bu = 12
	goto H
by:
	fK = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[57])))
	bo = fK
	goto bz
bD:
	d0 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(d0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d0
	br = J
	bs = 0
	bt = 24
	bu = 12
	goto H
bB:
	if Y == 31 {
		goto bE
	}
	dX = 25 - int32(uint32(Y)>>1)
bF:
	fL = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[44])))
	bq = y << (uint(dX) % 32)
	J = fL
bG:
	fM = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if fM&-8 == y {
		goto bD
	}
	dY = J + int32(uint32(bq)>>29)&4
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+16))
	if dZ != 0 {
		bq = bq << 1
		J = dZ
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(dY+16))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = J
	goto bC
bE:
	dX = 0
	goto bF
aa:
	fT = *(*int32)(unsafe.Add(a, _consts[60]))
	if i == fT {
		fU = 0
		*(*int32)(unsafe.Add(a, _consts[60])) = b
		fV = *(*int32)(unsafe.Add(a, _consts[59]))
		aJ = fV + aI
		*(*int32)(unsafe.Add(a, _consts[59])) = aJ
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ | 1
		*(*int32)(unsafe.Add(a, uint32(b+aJ))) = aJ
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ap&3 != 1 {
		r = aI
		ei = ap
		ej = i
		goto bH
	}
	d7 = ap & -8
	K = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if 255 < uint32(ap) {
		goto bI
	}
	bx = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if K != bx {
		goto bJ
	}
	fW = 0
	fX = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = fX & i32_rotl(int32(-2), int32(uint32(ap)>>3))
f:
	eh = i + d7
	f2 = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	r = d7 + aI
	ei = f2
	ej = eh
bH:
	*(*int32)(unsafe.Add(a, uint32(ej)+4)) = ei & -2
	*(*int32)(unsafe.Add(a, uint32(b+r))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r | 1
	if 255 < uint32(r) {
		goto bK
	}
	bB = r & 248
	ek = bB + 71936
	el = *(*int32)(unsafe.Add(a, _consts[56]))
	em = int32(1) << (uint(int32(uint32(r)>>3)) % 32)
	if el&em != 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = int32(int64(el) | int64(em))
	bC = ek
bM:
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[57]))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bC
	goto g
bI:
	aq = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if K == i {
		goto bN
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(d8)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = d8
	q = K
I:
	if aq == 0 {
		goto f
	}
	ef = *(*int32)(unsafe.Add(a, uint32(i)+28))
	eg = ef << 2
	fY = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[44])))
	if i != fY {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[44]))) = q
	if q != 0 {
		goto J
	}
	fZ = 0
	f0 = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = f0 & i32_rotl(int32(-2), ef)
	goto f
bJ:
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = K
	goto f
bN:
	d9 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if d9 == 0 {
		goto bP
	}
	eb = d9
	ec = i + 20
bQ:
	ar = eb
	as = ec
	L = ar
	by = as
K:
	ed = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if ed != 0 {
		ar = ed
		as = L + 20
		L = ar
		by = as
		goto K
	}
	ee = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if ee != 0 {
		ar = ee
		as = L + 16
		L = ar
		by = as
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = 0
	q = L
	goto I
bR:
	q = 0
	goto I
bP:
	ea = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ea == 0 {
		goto bR
	}
	eb = ea
	ec = i + 16
	goto bQ
J:
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = aq
	bz = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if bz == 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = bz
	*(*int32)(unsafe.Add(a, uint32(bz)+24)) = q
bS:
	bA = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if bA == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = bA
	*(*int32)(unsafe.Add(a, uint32(bA)+24)) = q
	goto f
bO:
	f1 = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	if f1 != i {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = q
bU:
	if q == 0 {
		goto f
	}
	goto J
bT:
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = q
	goto bU
bK:
	if 16777215 < uint32(r) {
		Z = 31
		goto bV
	}
	en = i32_clz(int32(uint32(r) >> 8))
	eo = 1
	Z = int32(uint32(r)>>(uint(38-en)%32))&eo | en<<(uint(eo)%32) ^ 62
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	bD = Z << 2
	ep = *(*int32)(unsafe.Add(a, _consts[58]))
	eq = int32(1) << (uint(Z) % 32)
	if ep&eq != 0 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[44]))) = b
	*(*int32)(unsafe.Add(a, _consts[58])) = int32(int64(ep) | int64(eq))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bD + 72200
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	goto g
bL:
	f3 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[57])))
	bC = f3
	goto bM
bW:
	if Z == 31 {
		goto bX
	}
	er = 25 - int32(uint32(Z)>>1)
bY:
	f4 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[44])))
	bE = r << (uint(er) % 32)
	N = f4
bZ:
	f5 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if f5&-8 == r {
		goto b0
	}
	es = N + int32(uint32(bE)>>29)&4
	et = *(*int32)(unsafe.Add(a, uint32(es)+16))
	if et != 0 {
		bE = bE << 1
		N = et
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(es+16))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	goto g
bX:
	er = 0
	goto bY
b0:
	eu = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(eu)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eu
	goto g
p:
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = al
	bF = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bF == 0 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = bF
	*(*int32)(unsafe.Add(a, uint32(bF)+24)) = s
b1:
	bG = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if bG == 0 {
		aa = D
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = bG
	*(*int32)(unsafe.Add(a, uint32(bG)+24)) = s
	aa = D
	goto i
X:
	f7 = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if f7 != h {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = s
b3:
	if s == 0 {
		aa = D
		goto i
	}
	goto p
b2:
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = s
	goto b3
Y:
	e = h + p
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j | 1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p | 3
	*(*int32)(unsafe.Add(a, uint32(e+j))) = j
	if 255 < uint32(j) {
		goto b4
	}
	bH = j & 248
	eA = bH + 71936
	eB = *(*int32)(unsafe.Add(a, _consts[56]))
	eC = int32(1) << (uint(int32(uint32(j)>>3)) % 32)
	if eB&eC != 0 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = int32(int64(eB) | int64(eC))
	bI = eA
b6:
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[57]))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = eA
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bI
	goto j
b4:
	if 16777215 < uint32(j) {
		ab = 31
		goto b7
	}
	eD = i32_clz(int32(uint32(j) >> 8))
	eE = 1
	ab = int32(uint32(j)>>(uint(38-eD)%32))&eE | eD<<(uint(eE)%32) ^ 62
b7:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ab
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	bJ = ab << 2
	eF = int32(1) << (uint(ab) % 32)
	if aa&eF != 0 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[44]))) = e
	*(*int32)(unsafe.Add(a, _consts[58])) = int32(int64(aa) | int64(eF))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bJ + 72200
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = e
	goto j
b5:
	f9 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[57])))
	bI = f9
	goto b6
b8:
	if ab == 31 {
		goto b9
	}
	eG = 25 - int32(uint32(ab)>>1)
ca:
	ga = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[44])))
	O = ga
	bK = j << (uint(eG) % 32)
cb:
	gb = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if gb&-8 == j {
		goto cc
	}
	eH = O + int32(uint32(bK)>>29)&4
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+16))
	if eI != 0 {
		O = eI
		bK = bK << 1
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(eH+16))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e
	goto j
b9:
	eG = 0
	goto ca
cc:
	eJ = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(eJ)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = eJ
	goto j
o:
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = af
	bL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bL == 0 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = bL
	*(*int32)(unsafe.Add(a, uint32(bL)+24)) = t
cd:
	bM = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if bM == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = bM
	*(*int32)(unsafe.Add(a, uint32(bM)+24)) = t
	goto h
U:
	gd = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if gd != g {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = t
cf:
	if t == 0 {
		goto h
	}
	goto o
ce:
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = t
	goto cf
V:
	bN = g + o
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = u | 1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o | 3
	*(*int32)(unsafe.Add(a, uint32(bN+u))) = u
	if B == 0 {
		goto cg
	}
	bO = B & -8
	eO = bO + 71936
	aK = *(*int32)(unsafe.Add(a, _consts[60]))
	eP = int32(1) << (uint(int32(uint32(B)>>3)) % 32)
	if eP&P != 0 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = int32(int64(eP) | int64(P))
	bP = eO
ci:
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[57]))) = aK
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = eO
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = bP
cg:
	gg = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = bN
	*(*int32)(unsafe.Add(a, _consts[59])) = u
	goto W
ch:
	gf = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[57])))
	bP = gf
	goto ci
}
func fn169(m *Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, A, q, c, b, o, ab, ac, ad, B, ae, af, ag, p, j, C int32
	var f, r, ah, ai, k, D, E, F, G, H, g, l, s, n, I, J int32
	var d, K, L, aj, ak, al, am, t, u, N, an, e, O, P, v, Q int32
	var R, S, ao, w, T, U, i, x, V, W, X, ap, y, h, aq, Y int32
	var Z, aa int32
	_, _, _, _ = ac, af, ah, ak
	z = -8
	A = 15
	q = l0 + (z-l0)&A
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l2 | 3
	c = l1 + (z-l1)&A
	b = q + l2
	o = c - b
	ab = *(*int32)(unsafe.Add(a, _consts[29]))
	if c != ab {
		goto f
	}
	ac = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = b
	ad = *(*int32)(unsafe.Add(a, _consts[54]))
	B = ad + o
	*(*int32)(unsafe.Add(a, _consts[54])) = B
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B | 1
b:
	return q + 8
f:
	ae = *(*int32)(unsafe.Add(a, _consts[60]))
	if c == ae {
		af = 0
		*(*int32)(unsafe.Add(a, _consts[60])) = b
		ag = *(*int32)(unsafe.Add(a, _consts[59]))
		p = ag + o
		*(*int32)(unsafe.Add(a, _consts[59])) = p
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = p | 1
		*(*int32)(unsafe.Add(a, uint32(b+p))) = p
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j&3 != 1 {
		e = o
		O = j
		P = c
		goto g
	}
	C = j & -8
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 255 < uint32(j) {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f != r {
		goto i
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = ai & i32_rotl(int32(-2), int32(uint32(j)>>3))
a:
	N = c + C
	an = *(*int32)(unsafe.Add(a, uint32(N)+4))
	e = C + o
	O = an
	P = N
g:
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = O & -2
	*(*int32)(unsafe.Add(a, uint32(b+e))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e | 1
	if 255 < uint32(e) {
		goto j
	}
	v = e & 248
	Q = v + 71936
	R = *(*int32)(unsafe.Add(a, _consts[56]))
	S = int32(1) << (uint(int32(uint32(e)>>3)) % 32)
	if R&S != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = int32(int64(R) | int64(S))
	w = Q
l:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[57]))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	goto b
h:
	k = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if f == c {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = D
	d = f
c:
	if k == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	L = K << 2
	aj = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[44])))
	if c != aj {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[44]))) = d
	if d != 0 {
		goto d
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = al & i32_rotl(int32(-2), K)
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = f
	goto a
m:
	E = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if E == 0 {
		goto o
	}
	G = E
	H = c + 20
p:
	l = G
	n = H
	g = l
	s = n
e:
	I = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if I != 0 {
		l = I
		n = g + 20
		g = l
		s = n
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if J != 0 {
		l = J
		n = g + 16
		g = l
		s = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	d = g
	goto c
q:
	d = 0
	goto c
o:
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if F == 0 {
		goto q
	}
	G = F
	H = c + 16
	goto p
d:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if t == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = d
r:
	u = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if u == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = d
	goto a
n:
	am = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if am != c {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = d
t:
	if d == 0 {
		goto a
	}
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = d
	goto t
j:
	if 16777215 < uint32(e) {
		i = 31
		goto u
	}
	T = i32_clz(int32(uint32(e) >> 8))
	U = 1
	i = int32(uint32(e)>>(uint(38-T)%32))&U | T<<(uint(U)%32) ^ 62
u:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	x = i << 2
	V = *(*int32)(unsafe.Add(a, _consts[58]))
	W = int32(1) << (uint(i) % 32)
	if V&W != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[44]))) = b
	*(*int32)(unsafe.Add(a, _consts[58])) = int32(int64(V) | int64(W))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x + 72200
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	goto b
k:
	ao = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[57])))
	w = ao
	goto l
v:
	if i == 31 {
		goto w
	}
	X = 25 - int32(uint32(i)>>1)
x:
	ap = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[44])))
	y = e << (uint(X) % 32)
	h = ap
y:
	aq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aq&-8 == e {
		goto z
	}
	Y = h + int32(uint32(y)>>29)&4
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if Z != 0 {
		y = y << 1
		h = Z
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(Y+16))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	goto b
w:
	X = 0
	goto x
z:
	aa = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	goto b
}
func fn170(m *Module, l0 int32) {
	a := m.M
	var Q, y, B, C, d, z, c, aK, h, aL, j, D, aM, aN, r, R int32
	var S, T, U, V, k, s, E, t, W, X, Y, Z, f, aa, ab, aO int32
	var aP, aQ, aR, F, G, e, b, p, aS, aT, aU, ac, aV, ad, ae, aW int32
	var aX, A, u, l, H, aY, aZ, v, af, ag, ah, ai, aj, n, w, I int32
	var x, ak, al, g, am, an, a0, a1, a2, a3, J, K, i, L, ao, ap int32
	var aq, a4, N, ar, as, q, O, at, au, av, a5, P, o, a6, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, a7, a8, aH, aI, aJ int32
	_, _, _, _, _, _, _ = aM, aP, aT, aW, aY, a1, a7
	if l0 == 0 {
		goto b
	}
	Q = -8
	y = l0 + Q
	B = *(*int32)(unsafe.Add(a, uint32(l0+-4)))
	C = B & Q
	d = y + C
	if B&1 != 0 {
		e = C
		b = y
		goto a
	}
	if B&2 == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	c = y - z
	aK = *(*int32)(unsafe.Add(a, _consts[37]))
	if uint32(c) < uint32(aK) {
		goto b
	}
	h = z + C
	aL = *(*int32)(unsafe.Add(a, _consts[60]))
	if c == aL {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 255 < uint32(z) {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j != D {
		goto n
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = aN & i32_rotl(int32(-2), int32(uint32(z)>>3))
	e = h
	b = c
a:
	if uint32(d) <= uint32(b) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if p&1 == 0 {
		goto b
	}
	if p&2 != 0 {
		goto o
	}
	aS = *(*int32)(unsafe.Add(a, _consts[29]))
	if d != aS {
		goto p
	}
	aT = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = b
	aU = *(*int32)(unsafe.Add(a, _consts[54]))
	ac = aU + e
	*(*int32)(unsafe.Add(a, _consts[54])) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac | 1
	aV = *(*int32)(unsafe.Add(a, _consts[60]))
	if b != aV {
		goto b
	}
	ad = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = ad
	*(*int32)(unsafe.Add(a, _consts[60])) = ad
d:
	return
b:
	goto d
e:
	if r == 0 {
		e = h
		b = c
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ab = aa << 2
	aO = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[44])))
	if c != aO {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[44]))) = f
	if f != 0 {
		goto g
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = aQ & i32_rotl(int32(-2), aa)
	e = h
	b = c
	goto a
r:
	f = 0
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = j
	e = h
	b = c
	goto a
l:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = 3
	if Y&Z != Z {
		e = h
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Y & -2
	*(*int32)(unsafe.Add(a, _consts[59])) = h
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h | 1
	goto d
m:
	r = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if j != c {
		R = *(*int32)(unsafe.Add(a, uint32(c)+8))
		*(*int32)(unsafe.Add(a, uint32(R)+12)) = j
		*(*int32)(unsafe.Add(a, uint32(j)+8)) = R
		f = j
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if S == 0 {
		goto s
	}
	U = S
	V = c + 20
t:
	s = U
	t = V
	k = s
	E = t
h:
	W = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if W != 0 {
		s = W
		t = k + 20
		k = s
		E = t
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if X != 0 {
		s = X
		t = k + 16
		k = s
		E = t
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	f = k
	goto e
s:
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if T == 0 {
		goto r
	}
	U = T
	V = c + 16
	goto t
g:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = r
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if F == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = f
u:
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if G == 0 {
		e = h
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = f
	e = h
	b = c
	goto a
q:
	aR = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if aR != c {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = f
w:
	if f == 0 {
		e = h
		b = c
		goto a
	}
	goto g
v:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = f
	goto w
i:
	if 255 < uint32(i) {
		goto x
	}
	L = i & 248
	ao = L + 71936
	ap = *(*int32)(unsafe.Add(a, _consts[56]))
	aq = int32(1) << (uint(int32(uint32(i)>>3)) % 32)
	if ap&aq != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = int32(int64(ap) | int64(aq))
	N = ao
z:
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[57]))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(b+u))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u | 1
	if b != ae {
		i = u
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = u
	goto d
f:
	if v == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+28))
	an = am << 2
	a0 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[44])))
	if d != a0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[44]))) = g
	if g != 0 {
		goto j
	}
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = a2 & i32_rotl(int32(-2), am)
	goto c
B:
	g = 0
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p & -2
	*(*int32)(unsafe.Add(a, uint32(b+e))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e | 1
	i = e
	goto i
p:
	ae = *(*int32)(unsafe.Add(a, _consts[60]))
	if d == ae {
		aW = 0
		*(*int32)(unsafe.Add(a, _consts[60])) = b
		aX = *(*int32)(unsafe.Add(a, _consts[59]))
		A = aX + e
		*(*int32)(unsafe.Add(a, _consts[59])) = A
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = A | 1
		*(*int32)(unsafe.Add(a, uint32(b+A))) = A
		goto d
	}
	u = p&-8 + e
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 255 < uint32(p) {
		goto C
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l != H {
		goto D
	}
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = aZ & i32_rotl(int32(-2), int32(uint32(p)>>3))
	goto c
C:
	v = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if l == d {
		goto E
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = af
	g = l
	goto f
D:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = l
	goto c
E:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ag == 0 {
		goto F
	}
	ai = ag
	aj = d + 20
G:
	w = ai
	x = aj
	n = w
	I = x
k:
	ak = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if ak != 0 {
		w = ak
		x = n + 20
		n = w
		I = x
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if al != 0 {
		w = al
		x = n + 16
		n = w
		I = x
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	g = n
	goto f
F:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ah == 0 {
		goto B
	}
	ai = ah
	aj = d + 16
	goto G
j:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = v
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if J == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = g
H:
	K = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if K == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = g
	goto c
A:
	a3 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if a3 != d {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = g
J:
	if g == 0 {
		goto c
	}
	goto j
I:
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = g
	goto J
x:
	if 16777215 < uint32(i) {
		q = 31
		goto K
	}
	ar = i32_clz(int32(uint32(i) >> 8))
	as = 1
	q = int32(uint32(i)>>(uint(38-ar)%32))&as | ar<<(uint(as)%32) ^ 62
K:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	O = q << 2
	at = *(*int32)(unsafe.Add(a, _consts[58]))
	au = int32(1) << (uint(q) % 32)
	if at&au != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[44]))) = b
	*(*int32)(unsafe.Add(a, _consts[58])) = int32(int64(at) | int64(au))
	ay = 8
	az = 24
	aA = O + 72200
M:
	aC = ay
	aD = az
	aE = b
	aF = b
	aG = aA
N:
	*(*int32)(unsafe.Add(a, uint32(b+aD))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(b+aC))) = aE
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[39]))
	aH = -1
	aI = a8 + aH
	if aI != 0 {
		goto O
	}
	aJ = aH
P:
	*(*int32)(unsafe.Add(a, _consts[39])) = aJ
	goto b
y:
	a4 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[57])))
	N = a4
	goto z
Q:
	aB = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = b
	aC = 24
	aD = 8
	aE = 0
	aF = o
	aG = aB
	goto N
L:
	if q == 31 {
		goto R
	}
	av = 25 - int32(uint32(q)>>1)
S:
	a5 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[44])))
	P = i << (uint(av) % 32)
	o = a5
T:
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if a6&-8 == i {
		goto Q
	}
	aw = o + int32(uint32(P)>>29)&4
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	if ax != 0 {
		P = P << 1
		o = ax
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aw+16))) = b
	ay = 8
	az = 24
	aA = o
	goto M
R:
	av = 0
	goto S
O:
	aJ = aI
	goto P
}
func fn171(m *Module, l0 int32) {
	a := m.M
	var Q, y, B, C, d, z, c, aK, h, aL, j, D, aM, aN, r, R int32
	var S, T, U, V, k, s, E, t, W, X, Y, Z, f, aa, ab, aO int32
	var aP, aQ, aR, F, G, e, b, p, aS, aT, aU, ac, aV, ad, ae, aW int32
	var aX, A, u, l, H, aY, aZ, v, af, ag, ah, ai, aj, n, w, I int32
	var x, ak, al, g, am, an, a0, a1, a2, a3, J, K, i, L, ao, ap int32
	var aq, a4, N, ar, as, q, O, at, au, av, a5, P, o, a6, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, a7, a8, aH, aI, aJ int32
	_, _, _, _, _, _, _ = aM, aP, aT, aW, aY, a1, a7
	if l0 == 0 {
		goto c
	}
	Q = -8
	y = l0 + Q
	B = *(*int32)(unsafe.Add(a, uint32(l0+-4)))
	C = B & Q
	d = y + C
	if B&1 != 0 {
		e = C
		b = y
		goto a
	}
	if B&2 == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	c = y - z
	aK = *(*int32)(unsafe.Add(a, _consts[37]))
	if uint32(c) < uint32(aK) {
		goto c
	}
	h = z + C
	aL = *(*int32)(unsafe.Add(a, _consts[60]))
	if c == aL {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 255 < uint32(z) {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j != D {
		goto m
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = aN & i32_rotl(int32(-2), int32(uint32(z)>>3))
	e = h
	b = c
a:
	if uint32(d) <= uint32(b) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if p&1 == 0 {
		goto c
	}
	if p&2 != 0 {
		goto n
	}
	aS = *(*int32)(unsafe.Add(a, _consts[29]))
	if d != aS {
		goto o
	}
	aT = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = b
	aU = *(*int32)(unsafe.Add(a, _consts[54]))
	ac = aU + e
	*(*int32)(unsafe.Add(a, _consts[54])) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac | 1
	aV = *(*int32)(unsafe.Add(a, _consts[60]))
	if b == aV {
		ad = 0
		*(*int32)(unsafe.Add(a, _consts[59])) = ad
		*(*int32)(unsafe.Add(a, _consts[60])) = ad
		return
	}
c:
	return
d:
	if r == 0 {
		e = h
		b = c
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ab = aa << 2
	aO = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[44])))
	if c != aO {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[44]))) = f
	if f != 0 {
		goto f
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = aQ & i32_rotl(int32(-2), aa)
	e = h
	b = c
	goto a
q:
	f = 0
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = j
	e = h
	b = c
	goto a
k:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = 3
	if Y&Z != Z {
		e = h
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Y & -2
	*(*int32)(unsafe.Add(a, _consts[59])) = h
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h | 1
	return
l:
	r = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if j != c {
		R = *(*int32)(unsafe.Add(a, uint32(c)+8))
		*(*int32)(unsafe.Add(a, uint32(R)+12)) = j
		*(*int32)(unsafe.Add(a, uint32(j)+8)) = R
		f = j
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if S == 0 {
		goto r
	}
	U = S
	V = c + 20
s:
	s = U
	t = V
	k = s
	E = t
g:
	W = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if W != 0 {
		s = W
		t = k + 20
		k = s
		E = t
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if X != 0 {
		s = X
		t = k + 16
		k = s
		E = t
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	f = k
	goto d
r:
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if T == 0 {
		goto q
	}
	U = T
	V = c + 16
	goto s
f:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = r
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if F == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = f
t:
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if G == 0 {
		e = h
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = f
	e = h
	b = c
	goto a
p:
	aR = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if aR != c {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = f
v:
	if f == 0 {
		e = h
		b = c
		goto a
	}
	goto f
u:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = f
	goto v
h:
	if 255 < uint32(i) {
		goto w
	}
	L = i & 248
	ao = L + 71936
	ap = *(*int32)(unsafe.Add(a, _consts[56]))
	aq = int32(1) << (uint(int32(uint32(i)>>3)) % 32)
	if ap&aq != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = int32(int64(ap) | int64(aq))
	N = ao
y:
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[57]))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b+u))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u | 1
	if b != ae {
		i = u
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = u
	return
e:
	if v == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+28))
	an = am << 2
	a0 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[44])))
	if d != a0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[44]))) = g
	if g != 0 {
		goto i
	}
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = a2 & i32_rotl(int32(-2), am)
	goto b
A:
	g = 0
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p & -2
	*(*int32)(unsafe.Add(a, uint32(b+e))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e | 1
	i = e
	goto h
o:
	ae = *(*int32)(unsafe.Add(a, _consts[60]))
	if d == ae {
		aW = 0
		*(*int32)(unsafe.Add(a, _consts[60])) = b
		aX = *(*int32)(unsafe.Add(a, _consts[59]))
		A = aX + e
		*(*int32)(unsafe.Add(a, _consts[59])) = A
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = A | 1
		*(*int32)(unsafe.Add(a, uint32(b+A))) = A
		return
	}
	u = p&-8 + e
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 255 < uint32(p) {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l != H {
		goto C
	}
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = aZ & i32_rotl(int32(-2), int32(uint32(p)>>3))
	goto b
B:
	v = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if l == d {
		goto D
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = af
	g = l
	goto e
C:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = l
	goto b
D:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ag == 0 {
		goto E
	}
	ai = ag
	aj = d + 20
F:
	w = ai
	x = aj
	n = w
	I = x
j:
	ak = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if ak != 0 {
		w = ak
		x = n + 20
		n = w
		I = x
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if al != 0 {
		w = al
		x = n + 16
		n = w
		I = x
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	g = n
	goto e
E:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ah == 0 {
		goto A
	}
	ai = ah
	aj = d + 16
	goto F
i:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = v
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if J == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = g
G:
	K = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if K == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = g
	goto b
z:
	a3 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if a3 != d {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = g
I:
	if g == 0 {
		goto b
	}
	goto i
H:
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = g
	goto I
w:
	if 16777215 < uint32(i) {
		q = 31
		goto J
	}
	ar = i32_clz(int32(uint32(i) >> 8))
	as = 1
	q = int32(uint32(i)>>(uint(38-ar)%32))&as | ar<<(uint(as)%32) ^ 62
J:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	O = q << 2
	at = *(*int32)(unsafe.Add(a, _consts[58]))
	au = int32(1) << (uint(q) % 32)
	if at&au != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[44]))) = b
	*(*int32)(unsafe.Add(a, _consts[58])) = int32(int64(at) | int64(au))
	ay = 8
	az = 24
	aA = O + 72200
L:
	aC = ay
	aD = az
	aE = b
	aF = b
	aG = aA
M:
	*(*int32)(unsafe.Add(a, uint32(b+aD))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(b+aC))) = aE
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[39]))
	aH = -1
	aI = a8 + aH
	if aI != 0 {
		goto N
	}
	aJ = aH
O:
	*(*int32)(unsafe.Add(a, _consts[39])) = aJ
	goto c
x:
	a4 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[57])))
	N = a4
	goto y
P:
	aB = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = b
	aC = 24
	aD = 8
	aE = 0
	aF = o
	aG = aB
	goto M
K:
	if q == 31 {
		goto Q
	}
	av = 25 - int32(uint32(q)>>1)
R:
	a5 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[44])))
	P = i << (uint(av) % 32)
	o = a5
S:
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if a6&-8 == i {
		goto P
	}
	aw = o + int32(uint32(P)>>29)&4
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	if ax != 0 {
		P = P << 1
		o = ax
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aw+16))) = b
	ay = 8
	az = 24
	aA = o
	goto L
Q:
	av = 0
	goto R
N:
	aJ = aI
	goto O
}
func fn172(m *Module, l0 int32, l1 int32) int32 {
	f := m.M
	var c int64
	var d, e, a, b, g int32
	if l0 != 0 {
		c = i64_extend_i32_u(l0) * i64_extend_i32_u(l1)
		d = i32_wrap_i64(c)
		if uint32(l1|l0) < 65536 {
			a = d
		} else {
			if i32_wrap_i64(int64(uint64(c)>>32)) != 0 {
				e = -1
			} else {
				e = d
			}
			a = e
		}
	} else {
		a = 0
	}
	b = fn168(m, a)
	f = m.M
	if b == 0 {
	} else {
		g = int32(*(*uint8)(unsafe.Add(f, uint32(b+-4))))
		if g&3 == 0 {
		} else {
			if a == 0 {
			} else {
				memoryFill(m, b, int32(0), a)
			}
		}
	}
	return b
}
