package dts_test

import (
	"fmt"
	"os"

	"github.com/brunoga/bdtools/dts"
)

// This example decodes a raw DTS stream, such as one that ffmpeg writes
// with "-f dts", and counts the samples of its left channel. It is not
// run as a test, because it needs a file.
func Example() {
	b, err := os.ReadFile("film.dts")
	if err != nil {
		panic(err)
	}
	var d dts.Decoder
	samples, rate := 0, 0
	for len(b) > 0 {
		n := dts.FrameSize(b)
		if n == 0 || n > len(b) {
			break
		}
		f, err := d.Decode(b[:n])
		if err != nil {
			panic(err)
		}
		samples += len(f.Samples[dts.SpeakerL])
		rate = f.SampleRate
		b = b[n:]
	}
	fmt.Printf("%d samples at %d Hz\n", samples, rate)
}
