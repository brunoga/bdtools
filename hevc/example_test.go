package hevc_test

import (
	"bytes"
	"fmt"

	"github.com/brunoga/bdtools/hevc"
)

// This example encodes ten 8-bit pictures of a moving gradient, then
// decodes the stream again and prints what came out.
func Example() {
	const w, h = 128, 64
	enc, err := hevc.NewEncoder(hevc.EncoderOptions{Width: w, Height: h, BitDepth: 8, QP: 24, FPSNum: 24, FPSDen: 1})
	if err != nil {
		panic(err)
	}
	var stream bytes.Buffer
	src := &hevc.Source{
		Y: make([]uint16, w*h), Cb: make([]uint16, w*h/4), Cr: make([]uint16, w*h/4),
		StrideY: w, StrideC: w / 2,
	}
	for i := range 10 {
		for y := range h {
			for x := range w {
				src.Y[y*w+x] = uint16((x + y + 4*i) % 256)
			}
		}
		for j := range src.Cb {
			src.Cb[j], src.Cr[j] = 128, 128
		}
		aus, err := enc.Encode(src)
		if err != nil {
			panic(err)
		}
		for _, au := range aus {
			stream.Write(au)
		}
	}
	aus, err := enc.Flush()
	if err != nil {
		panic(err)
	}
	for _, au := range aus {
		stream.Write(au)
	}

	dec := hevc.New()
	n := 0
	count := func(p *hevc.Picture) error {
		n++
		if n == 1 {
			fmt.Println("the first picture is", p.Width, "x", p.Height, "at", p.BitDepth, "bits")
		}
		return nil
	}
	if err := dec.Decode(stream.Bytes(), 0, count); err != nil {
		panic(err)
	}
	if err := dec.Flush(count); err != nil {
		panic(err)
	}
	fmt.Println(n, "pictures decoded")
	// Output:
	// the first picture is 128 x 64 at 8 bits
	// 10 pictures decoded
}
