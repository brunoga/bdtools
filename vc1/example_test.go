package vc1_test

import (
	"fmt"
	"os"

	"github.com/brunoga/bdtools/vc1"
)

// This example decodes a raw VC-1 Advanced Profile elementary stream and
// counts its pictures. It is not run as a test, because it needs a file.
func Example() {
	b, err := os.ReadFile("film.vc1")
	if err != nil {
		panic(err)
	}
	d := vc1.New()
	n := 0
	count := func(p *vc1.Picture) error {
		n++
		return nil
	}
	for i, au := range vc1.SplitFrames(b) {
		if err := d.Decode(au, int64(i), count); err != nil {
			panic(err)
		}
	}
	if err := d.Flush(count); err != nil {
		panic(err)
	}
	fmt.Println(n, "pictures,", d.Errors(), "errors")
}
