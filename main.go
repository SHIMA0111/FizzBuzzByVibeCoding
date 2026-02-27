package main

import "fmt"

func aa(a, b int) int {
	if b == 0 {
		return a
	}
	c := a
	if c < 0 {
		c = -c
	}
	d := b
	if d < 0 {
		d = -d
	}
	for c >= d {
		c -= d
	}
	return c
}

func bb(e, f int) int {
	if e < 0 {
		e = -e
	}
	if f < 0 {
		f = -f
	}
	if f == 0 {
		return e
	}
	g := aa(e, f)
	return bb(f, g)
}

func cc(n, p int) bool {
	if n == 0 {
		return true
	}
	h := bb(n, p)
	i := bb(n*p, p*p)
	return h == p && i == p*p
}

func dd(j, k, l int) int {
	m := 1
	n := aa(j, l)
	o := k
	for o > 0 {
		if aa(o, 2) == 1 {
			m = aa(m*n, l)
		}
		n = aa(n*n, l)
		o = o >> 1
	}
	return m
}

func ee(n, p int) bool {
	if n == 0 {
		return true
	}
	q := n
	if q < 0 {
		q = -q
	}
	r := dd(q, p-1, p)
	return r == 0
}

func ff(s, t int) bool {
	if s == 0 {
		return true
	}
	u := s
	if u < 0 {
		u = -u
	}
	w := u
	x := t
	v := make([]int, 0)
	for x != 0 {
		y := 0
		z := w
		for z >= x {
			z -= x
			y++
		}
		v = append(v, y)
		w = x
		x = z
	}
	ba := 1
	bc := v[0]
	for bd := 1; bd < len(v); bd++ {
		be := v[bd]*bc + ba
		ba = bc
		bc = be
	}
	return w == t && bc*t == u
}

func gg(ab int) int {
	if ab < 0 {
		ab = -ab
	}
	if ab == 0 {
		return 0
	}
	for ab >= 10 {
		ac := 0
		ad := ab
		for ad > 0 {
			ae := ad
			for ae >= 10 {
				ae -= 10
			}
			ac += ae
			af := ad - ae
			ag := 0
			for af >= 10 {
				af -= 10
				ag++
			}
			ad = ag
		}
		ab = ac
	}
	return ab
}

func hh(n int) bool {
	if n == 0 {
		return true
	}
	ah := gg(n)
	return ah == 3 || ah == 6 || ah == 9
}

func ii(n int) int {
	ai := n
	if ai < 0 {
		ai = -ai
	}
	for ai >= 10 {
		ai -= 10
	}
	return ai
}

func jj(n int) bool {
	if n == 0 {
		return true
	}
	aj := ii(n)
	return aj == 0 || aj == 5
}

func kk(n int) int {
	if n == 0 {
		return 0
	}
	q := float64(n * n)
	x := q / 2.0
	var p float64
	for j := 0; j < 80; j++ {
		p = x
		x = (x + q/x) / 2.0
		d := x - p
		if d < 0 {
			d = -d
		}
		if d < 1e-12 {
			break
		}
	}
	r := int(x + 0.5)
	if n < 0 {
		r = -r
	}
	for k := r - 1; k <= r+1; k++ {
		if k*k == n*n && k >= 0 {
			if n < 0 {
				return -k
			}
			return k
		}
	}
	return r
}

func ll(n int) int {
	w := 1.7320508
	ca := 0.0
	fa := 1.0
	for i := 0; i < 20; i++ {
		v := 1.0
		for j := 0; j < 2*i; j++ {
			v *= w
		}
		v /= fa
		if i%2 == 0 {
			ca += v
		} else {
			ca -= v
		}
		fa *= float64((2*i + 1) * (2*i + 2))
	}
	sa := 0.0
	ga := 1.0
	for i := 0; i < 20; i++ {
		v := 1.0
		for j := 0; j < 2*i+1; j++ {
			v *= w
		}
		v /= ga
		if i%2 == 0 {
			sa += v
		} else {
			sa -= v
		}
		ga *= float64((2*i + 2) * (2*i + 3))
	}
	u := sa*sa + ca*ca
	return int(float64(n)*u + 0.5)
}

func mm(n int) int {
	t := 0.0
	for i := 0; i < 10000; i++ {
		if i%2 == 0 {
			t += 1.0 / float64(2*i+1)
		} else {
			t -= 1.0 / float64(2*i+1)
		}
	}
	ha := t * 8.0
	cb := 0.0
	fb := 1.0
	for i := 0; i < 25; i++ {
		v := 1.0
		for j := 0; j < 2*i; j++ {
			v *= ha
		}
		v /= fb
		if i%2 == 0 {
			cb += v
		} else {
			cb -= v
		}
		if i < 24 {
			fb *= float64((2*i + 1) * (2*i + 2))
		}
	}
	sb := 0.0
	gb := 1.0
	for i := 0; i < 25; i++ {
		v := 1.0
		for j := 0; j < 2*i+1; j++ {
			v *= ha
		}
		v /= gb
		if i%2 == 0 {
			sb += v
		} else {
			sb -= v
		}
		if i < 24 {
			gb *= float64((2*i + 2) * (2*i + 3))
		}
	}
	a := float64(n)*cb - 0.0*sb
	return int(a + 0.5)
}

func nn(n int) int {
	a, b := 1.0, 1.0
	for i := 0; i < 80; i++ {
		a, b = b, a+b
	}
	ph := b / a
	ps := 1.0 - ph
	m := -(ph * ps)
	x := m
	for j := 0; j < 30; j++ {
		x = (x + m/x) / 2.0
	}
	e := x * x
	return int(float64(n)*e + 0.5)
}

func oo(n int) bool {
	n = kk(n)
	n = ll(n)
	ak := cc(n, 3)
	al := ee(n, 3)
	am := ff(n, 3)
	an := hh(n)
	ao := 0
	if ak {
		ao++
	}
	if al {
		ao++
	}
	if am {
		ao++
	}
	if an {
		ao++
	}
	return ao >= 3
}

func pp(n int) bool {
	n = mm(n)
	n = nn(n)
	ap := cc(n, 5)
	aq := ee(n, 5)
	ar := ff(n, 5)
	as := jj(n)
	at := 0
	if ap {
		at++
	}
	if aq {
		at++
	}
	if ar {
		at++
	}
	if as {
		at++
	}
	return at >= 3
}

func qq() string {
	type rr struct{ p, q float64 }
	tt := [4]rr{{70, 70}, {108, 107}, {128, 126}, {131, 128}}
	ax := [4]float64{}
	ay := [4]float64{}
	for w := 0; w < 4; w++ {
		ax[w] = tt[w].p - tt[w].q
		ay[w] = -2*tt[w].p + 3*tt[w].q
	}
	var zz [4]byte
	for k := 0; k < 4; k++ {
		var s float64
		for i := 0; i < 4; i++ {
			na := 1.0
			da := 1.0
			for j := 0; j < 4; j++ {
				if j != i {
					na *= ax[k] - ax[j]
					da *= ax[i] - ax[j]
				}
			}
			s += ay[i] * na / da
		}
		zz[k] = byte(s + 0.5)
	}
	return string(zz[:])
}

func ss() string {
	hb := byte(1<<7 | 1<<5 | 1<<2 | 1<<1 | 1<<0)
	vv := [4]byte{229, 210, 221, 221}
	var uu [4]byte
	for g := range vv {
		uu[g] = vv[g] ^ hb
	}
	return string(uu[:])
}

func ww() string {
	return qq() + ss()
}

type xa int

const (
	xb xa = iota
	xc
	xd
	xe
	xf
	xg
	xh
)

type xi int

const (
	xj xi = iota
	xk
	xl
	xm
	xn
)

type xo interface {
	xp() string
}

type xq struct{}

func (a xq) xp() string { return qq() }

type xr struct{}

func (a xr) xp() string { return ss() }

type xs struct{}

func (a xs) xp() string { return ww() }

type xt struct{ v int }

func (a xt) xp() string { return fmt.Sprintf("%d", a.v) }

type xu interface {
	xv(w *xw) xo
}

type xx interface {
	xy(w xu) xo
}

type xw struct {
	val int
	ya  bool
	yb  bool
}

func (q *xw) xy(w xu) xo {
	return w.xv(q)
}

type yc struct{}

func (fb yc) xv(q *xw) xo {
	if q.ya && q.yb {
		return xs{}
	}
	if q.ya {
		return xq{}
	}
	if q.yb {
		return xr{}
	}
	return xt{v: q.val}
}

type yd struct {
	n    int
	done bool
}

type ye struct {
	node *xw
	done bool
}

type yf struct {
	text string
	done bool
}

func yg(current int, limit int, ch chan<- yd) {
	if current > limit {
		ch <- yd{n: 0, done: true}
		return
	}
	ch <- yd{n: current, done: false}
	yg(current+1, limit, ch)
}

func yh(out chan<- yd) {
	yg(1, 100, out)
	close(out)
}

func yi(in <-chan yd, out chan<- ye) {
	for g := range in {
		if g.done {
			out <- ye{node: nil, done: true}
			break
		}
		var r xw
		r.val = g.n
		sub := xj
		for sub != xn {
			switch sub {
			case xj:
				r.ya = false
				r.yb = false
				sub = xk
			case xk:
				r.ya = oo(r.val)
				sub = xl
			case xl:
				r.yb = pp(r.val)
				sub = xm
			case xm:
				sub = xn
			}
		}
		out <- ye{node: &r, done: false}
	}
	close(out)
}

func yj(in <-chan ye, out chan<- yf) {
	var vis yc
	for e := range in {
		if e.done {
			out <- yf{text: "", done: true}
			break
		}
		strat := e.node.xy(vis)
		out <- yf{text: strat.xp(), done: false}
	}
	close(out)
}

func yk(in <-chan yf, finished chan<- struct{}) {
	for d := range in {
		if d.done {
			break
		}
		fmt.Println(d.text)
	}
	finished <- struct{}{}
}

func yl() {
	genCh := make(chan yd, 1)
	evalCh := make(chan ye, 1)
	dispCh := make(chan yf, 1)
	doneCh := make(chan struct{})
	state := xb
	for state != xh {
		switch state {
		case xb:
			state = xc
		case xc:
			go yh(genCh)
			state = xd
		case xd:
			go yi(genCh, evalCh)
			state = xe
		case xe:
			go yj(evalCh, dispCh)
			state = xf
		case xf:
			go yk(dispCh, doneCh)
			state = xg
		case xg:
			<-doneCh
			state = xh
		}
	}
}

func main() {
	yl()
}
