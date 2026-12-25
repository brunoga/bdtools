package av1_test

import (
	"fmt"

	"github.com/brunoga/bdtools/av1"
)

// This example encodes ten 8-bit pictures of a moving gradient. Each
// temporal unit that comes back starts with a temporal delimiter OBU,
// which is the two bytes 0x12 0x00.
func Example() {
	const w, h = 128, 64
	enc, err := av1.NewEncoder(av1.EncoderOptions{Width: w, Height: h, BitDepth: 8, QIndex: 100, FPSNum: 24, FPSDen: 1})
	if err != nil {
		panic(err)
	}
	src := &av1.Source{
		Y: make([]uint16, w*h), Cb: make([]uint16, w*h/4), Cr: make([]uint16, w*h/4),
		StrideY: w, StrideC: w / 2,
	}
	var units [][]byte
	for i := range 10 {
		for y := range h {
			for x := range w {
				src.Y[y*w+x] = uint16((x + y + 4*i) % 256)
			}
		}
		for j := range src.Cb {
			src.Cb[j], src.Cr[j] = 128, 128
		}
		u, err := enc.Encode(src)
		if err != nil {
			panic(err)
		}
		units = append(units, u...)
	}
	u, err := enc.Flush()
	if err != nil {
		panic(err)
	}
	units = append(units, u...)
	fmt.Println(len(units), "temporal units")
	fmt.Printf("the first starts with %#x 0x%x\n", units[0][0], units[0][1])
	// Output:
	// 10 temporal units
	// the first starts with 0x12 0x0
}
