package mpeg2_test

import (
	"fmt"
	"os"

	"github.com/brunoga/bdtools/mpeg2"
)

// This example decodes an MPEG-2 elementary stream, such as one that
// ffmpeg writes with "-f mpeg2video", and prints the size of each
// picture. It is not run as a test, because it needs a file.
func Example() {
	b, err := os.ReadFile("film.m2v")
	if err != nil {
		panic(err)
	}
	d := mpeg2.New()
	show := func(p *mpeg2.Picture) error {
		fmt.Println(p.Width, "x", p.Height, "progressive:", p.Progressive)
		return nil
	}
	if err := d.Decode(b, 0, show); err != nil {
		panic(err)
	}
	if err := d.Flush(show); err != nil {
		panic(err)
	}
}
