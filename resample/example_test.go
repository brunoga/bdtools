package resample_test

import (
	"fmt"
	"math"

	"github.com/brunoga/bdtools/resample"
)

// This example converts one second of a 1 kHz tone from 44.1 kHz to
// 48 kHz, in blocks of 1000 samples. It drops the filter's delay from the
// start, so the output lines up with the input and has exactly one
// second of samples.
func Example() {
	r, err := resample.New(44100, 48000)
	if err != nil {
		panic(err)
	}
	in := make([]float64, 44100)
	for i := range in {
		in[i] = math.Sin(2 * math.Pi * 1000 * float64(i) / 44100)
	}
	var out []float64
	for len(in) > 0 {
		n := min(1000, len(in))
		out = append(out, r.Process(in[:n])...)
		in = in[n:]
	}
	out = append(out, r.Flush()...)
	out = out[r.Delay():]
	fmt.Println(len(out), "samples")
	// Output: 48000 samples
}
