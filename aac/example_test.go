package aac_test

import (
	"fmt"
	"math"

	"github.com/brunoga/bdtools/aac"
)

// This example encodes one second of a 1 kHz tone in stereo at 128 kb/s,
// then decodes the ADTS frames again.
func Example() {
	enc, err := aac.NewEncoder(2, false, 48000, 128)
	if err != nil {
		panic(err)
	}
	pcm := [][]float64{make([]float64, aac.FrameSamples), make([]float64, aac.FrameSamples)}
	var frames [][]byte
	for n := 0; n < 48000; n += aac.FrameSamples {
		for i := range aac.FrameSamples {
			v := 0.5 * math.Sin(2*math.Pi*1000*float64(n+i)/48000)
			pcm[0][i], pcm[1][i] = v, v
		}
		f, err := enc.EncodeFrame(pcm)
		if err != nil {
			panic(err)
		}
		frames = append(frames, f)
	}

	h, err := aac.ParseADTS(frames[0])
	if err != nil {
		panic(err)
	}
	dec, err := aac.NewDecoder(h.Config)
	if err != nil {
		panic(err)
	}
	samples := 0
	for _, f := range frames {
		out, err := dec.DecodeADTS(f)
		if err != nil {
			panic(err)
		}
		samples += len(out[0])
	}
	fmt.Println(len(frames), "frames,", samples, "samples of each channel at", dec.Rate(), "Hz")
	fmt.Println("speakers:", dec.Speakers())
	// Output:
	// 47 frames, 48128 samples of each channel at 48000 Hz
	// speakers: [L R]
}
