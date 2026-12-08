package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
)

var le = binary.LittleEndian

func must(ok bool, msg string) {
	if !ok {
		panic(msg)
	}
}
func chk(e error) {
	if e != nil {
		panic(e)
	}
}
func sha(b []byte) string             { return fmt.Sprintf("%x", sha256.Sum256(b)) }
func read(p string) []byte            { b, e := os.ReadFile(p); chk(e); return b }
func append16(b []byte, v int) []byte { return le.AppendUint16(b, uint16(v)) }
func append32(b []byte, v int) []byte { return le.AppendUint32(b, uint32(v)) }
func u32(b []byte, p int) int         { return int(le.Uint32(b[p : p+4])) }
func u16(b []byte, p int) int         { return int(le.Uint16(b[p : p+2])) }

type Entry struct{ pos, v, a int }
type FST struct {
	b, pix, pal             []byte
	n, fps, rate, bits, max int
	e                       []Entry
}

func newFST(b []byte) *FST {
	must(len(b) >= 32 && string(b[:4]) == "2TSF", "FST magic")
	f := &FST{b: b, pix: make([]byte, 64000), pal: make([]byte, 768), n: u32(b, 16), fps: u32(b, 20), rate: u32(b, 24), bits: u32(b, 28), max: u32(b, 12)}
	must(u32(b, 4) == 320 && u32(b, 8) == 200 && f.n > 0 && f.n <= 20000 && f.fps > 0 && 32+6*f.n <= len(b), "FST header")
	p := 32 + 6*f.n
	for i := 0; i < f.n; i++ {
		v, a := u32(b, 32+6*i), u16(b, 36+6*i)
		must(v >= 3 && p+v+a <= len(b), "FST extent")
		f.e = append(f.e, Entry{p, v, a})
		p += v + a
	}
	must(p == len(b), "FST trailing bytes")
	return f
}
func (f *FST) pcm(i int) []byte { e := f.e[i]; return f.b[e.pos+e.v : e.pos+e.v+e.a] }
func (f *FST) audioSHA() string {
	h := sha256.New()
	for i := 0; i < f.n; i++ {
		h.Write(f.pcm(i))
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}
func (f *FST) decode(i int) {
	e := f.e[i]
	p := e.pos
	end := p + e.v
	bc := u16(f.b, p)
	base := p + 2
	q := base + bc/8 + 1
	bi := 0
	must(q <= end, "FST bits length")
	bit := func() bool {
		must(bi < bc, "FST control bits")
		r := f.b[base+bi/8]&(0x80>>uint(bi%8)) != 0
		bi++
		return r
	}
	if bit() {
		must(q+768 <= end, "FST palette")
		for j := 0; j < 768; j++ {
			v := int(f.b[q+j]) * 4
			if v > 255 {
				v = 255
			}
			f.pal[j] = byte(v)
		}
		q += 768
	}
	for k := 0; k < 4000; k++ {
		if bi >= bc && 4000-k <= 32 {
			break
		}
		if !bit() {
			continue
		}
		if bi >= bc && 4000-k <= 32 {
			break
		}
		y, x := k/80*4, k%80*4
		if bit() {
			if q+4 > end {
				if 4000-k <= 32 {
					break
				}
				panic("FST BTC")
			}
			c0, c1, m := f.b[q], f.b[q+1], u16(f.b, q+2)
			q += 4
			for j := 0; j < 16; j++ {
				v := c0
				if m&(0x8000>>uint(j)) != 0 {
					v = c1
				}
				f.pix[(y+j/4)*320+x+j%4] = v
			}
		} else {
			if q+16 > end {
				if 4000-k <= 32 {
					break
				}
				panic("FST raw")
			}
			for j := 0; j < 4; j++ {
				t := (y+j)*320 + x
				copy(f.pix[t:t+4], f.b[q+j*4:q+j*4+4])
			}
			q += 16
		}
	}
	must(q <= end && end-q <= 32, "FST leftover")
}

type Mask struct {
	b     []byte
	n, nc int
}

func newMask(b []byte, n int) *Mask {
	must(len(b) >= 8, "mask header")
	m := &Mask{b: b, n: u32(b, 0), nc: u32(b, 4)}
	must(m.n == n && m.nc >= 1 && m.nc <= 2000 && len(b) == 8+4*n+64000*m.nc, "mask size")
	return m
}
func (m *Mask) get(i int) []byte {
	id := u32(m.b, 8+4*i)
	must(id <= m.nc, "mask ID")
	if id == 0 {
		return nil
	}
	p := 8 + 4*m.n + 64000*(id-1)
	return m.b[p : p+64000]
}
func encode(prev, target, pal, ppal []byte, forcePalette bool) []byte {
	ctrl := make([]byte, 0, 8001)
	data := make([]byte, 0, 65536)
	if bytes.Equal(pal, ppal) && !forcePalette {
		ctrl = append(ctrl, 0)
	} else {
		ctrl = append(ctrl, 1)
		for _, v := range pal {
			data = append(data, v/4)
		}
	}
	for y := 0; y < 200; y += 4 {
		for x := 0; x < 320; x += 4 {
			dirty := false
			var t [16]byte
			for i := 0; i < 4; i++ {
				p := (y+i)*320 + x
				copy(t[4*i:4*i+4], target[p:p+4])
				if !bytes.Equal(prev[p:p+4], target[p:p+4]) {
					dirty = true
				}
			}
			if !dirty {
				ctrl = append(ctrl, 0)
				continue
			}
			ctrl = append(ctrl, 1)
			c0, c1, many := t[0], t[0], false
			for i := 1; i < 16; i++ {
				if t[i] != c0 {
					if c1 == c0 {
						c1 = t[i]
					} else if t[i] != c1 {
						many = true
						break
					}
				}
			}
			if many {
				ctrl = append(ctrl, 0)
				data = append(data, t[:]...)
			} else {
				ctrl = append(ctrl, 1)
				data = append(data, c0, c1)
				m := 0
				if c0 != c1 {
					for i, v := range t {
						if v == c1 {
							m |= 0x8000 >> uint(i)
						}
					}
				}
				data = append16(data, m)
			}
		}
	}
	out := make([]byte, 2+len(ctrl)/8+1)
	le.PutUint16(out, uint16(len(ctrl)))
	for i, b := range ctrl {
		if b != 0 {
			out[2+i/8] |= 0x80 >> uint(i%8)
		}
	}
	return append(out, data...)
}

// A plan has a uint32 frame count followed by three uint8 white slots per
// frame. Slot 0 is the sentinel, and original black index 0 is never changed.
// First slot is the glyph index; other slots guard the neighboring frame.
func render(src, mask, plan []byte) []byte {
	f := newFST(src)
	m := newMask(mask, f.n)
	must(len(plan) == 4+3*f.n && u32(plan, 0) == f.n, "palette plan size")
	prev, ppal := make([]byte, 64000), make([]byte, 768)
	priorChanged := false
	index, body := make([]byte, 0, 6*f.n), make([]byte, 0, len(src))
	mx := f.max
	for i := 0; i < f.n; i++ {
		f.decode(i)
		mk := m.get(i)
		slots := plan[4+3*i : 4+3*i+3]
		target, pal := bytes.Clone(f.pix), bytes.Clone(f.pal)
		must(f.pal[0] == 0 && f.pal[1] == 0 && f.pal[2] == 0, "black index 0 is not original black")
		var used [256]bool
		for _, c := range f.pix {
			used[c] = true
		}
		for _, slot := range slots {
			if slot == 0 {
				continue
			}
			k := int(slot) * 3
			must(!used[slot] || (pal[k] == 252 && pal[k+1] == 252 && pal[k+2] == 252), "unsafe white reservation")
			pal[k], pal[k+1], pal[k+2] = 252, 252, 252
		}
		if mk != nil {
			must(slots[0] != 0, "missing primary white slot")
			for k, v := range mk {
				switch v {
				case 0:
				case 1:
					target[k] = 0
				case 2:
					target[k] = slots[0]
				default:
					panic("bad mask pixel")
				}
			}
		}
		changed := mk != nil || !bytes.Equal(pal, f.pal)
		e := f.e[i]
		var v []byte
		// Retain original palette update commands when re-encoding, even if a
		// redundant palette update has the same effective colors.
		if changed || priorChanged {
			v = encode(prev, target, pal, ppal, src[e.pos+2]&0x80 != 0)
		} else {
			v = src[e.pos : e.pos+e.v]
		}
		if len(v) > mx {
			mx = len(v)
		}
		index = append32(index, len(v))
		index = append16(index, e.a)
		body = append(body, v...)
		body = append(body, f.pcm(i)...)
		prev, ppal = target, pal
		priorChanged = changed
	}
	out := bytes.Clone(src[:32])
	le.PutUint32(out[12:16], uint32(mx))
	out = append(out, index...)
	return append(out, body...)
}
