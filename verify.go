//go:build js && wasm

package main

import "syscall/js"

type box struct {
	start, end int
	view       js.Value
}

func (b box) read(i int) int {
	if i < 0 || i > b.end-b.start-4 {
		panic("invalid MP4 offset")
	}
	return b.view.Call("getUint32", b.start+i).Int()
}
func (b box) child(kind string) box {
	for i := 0; i <= b.end-b.start-8; {
		n, tag := b.read(i), b.read(i+4)
		header := 8
		if n == 1 {
			if b.read(i+8) != 0 {
				panic("oversized box")
			}
			n = b.read(i + 12)
			header = 16
		}
		if n < header || n > b.end-b.start-i {
			panic("bad size")
		}
		c := box{b.start + i + header, b.start + i + n, b.view}
		if tag == int(kind[0])<<24|int(kind[1])<<16|int(kind[2])<<8|int(kind[3]) {
			if kind != "trak" || c.child("mdia").child("hdlr").read(8) == 0x76696465 {
				return c
			}
		}
		i += n
	}
	panic("missing box")
}
func verify(_ js.Value, a []js.Value) (out any) {
	defer func() {
		if recover() != nil {
			out = nil
		}
	}()
	root := box{0, a[0].Get("byteLength").Int(), js.Global().Get("DataView").New(a[0])}
	media := root.child("moov").child("trak").child("mdia")
	md := media.child("mdhd")
	offset := 12
	if md.read(0)>>24 == 1 {
		offset = 20
	}
	scale := md.read(offset)
	table := media.child("minf").child("stbl")
	entry := table.child("stsd")
	dims := entry.read(40)
	times := table.child("stts")
	runs := times.read(4)
	if runs < 1 || runs > 100000 {
		return nil
	}
	var frames, ticks float64
	for i := 0; i < runs; i++ {
		count := float64(times.read(8 + i*8))
		frames += count
		ticks += count * float64(times.read(12+i*8))
	}
	if ticks <= 0 || scale <= 0 {
		return nil
	}
	return map[string]any{"width": dims >> 16, "height": dims & 65535, "fps": frames * float64(scale) / ticks, "frames": frames}
}
func main() { js.Global().Set("inspectMP4", js.FuncOf(verify)); select {} }
