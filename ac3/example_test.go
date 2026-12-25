package ac3_test

import (
	"bytes"
	"fmt"
	"math"

	"github.com/brunoga/bdtools/ac3"
)

// This example codes one second of a 1 kHz tone in stereo at 192 kb/s.
// The encoder takes ac3.FrameSamples samples of each channel at a time,
// and the coded audio starts ac3.Delay samples late.
func Example() {
	enc, err := ac3.NewEncoder(2, false, 192)
	if err != nil {
		panic(err)
	}
	pcm := [][]float64{make([]float64, ac3.FrameSamples), make([]float64, ac3.FrameSamples)}
	var out bytes.Buffer
	frames := 0
	for n := 0; n < 48000; n += ac3.FrameSamples {
		for i := range ac3.FrameSamples {
			v := 0.5 * math.Sin(2*math.Pi*1000*float64(n+i)/48000)
			pcm[0][i], pcm[1][i] = v, v
		}
		frame, err := enc.EncodeFrame(pcm)
		if err != nil {
			panic(err)
		}
		out.Write(frame)
		frames++
	}
	fmt.Println(frames, "frames of", enc.FrameSize(), "bytes,", out.Len(), "bytes in all")
	// Output: 32 frames of 768 bytes, 24576 bytes in all
}
