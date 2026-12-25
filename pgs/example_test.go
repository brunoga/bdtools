package pgs_test

import (
	"fmt"
	"os"

	"github.com/brunoga/bdtools/pgs"
)

// This example reads a .sup file and prints when each subtitle shows,
// and how large its picture is. It is not run as a test, because it needs
// a file.
func Example() {
	f, err := os.Open("film.sup")
	if err != nil {
		panic(err)
	}
	defer f.Close()
	d := pgs.NewDecoder()
	err = pgs.ReadSup(f, func(pts int64, seg []byte) error {
		c, ok := d.Segment(pts, seg)
		if !ok {
			return nil
		}
		if c.Empty() {
			fmt.Printf("%.3fs: clear\n", float64(c.PTS)/90000)
			return nil
		}
		p := c.Draw()
		fmt.Printf("%.3fs: a %dx%d picture at %d,%d, forced %v\n", float64(c.PTS)/90000, p.W, p.H, p.X, p.Y, c.Forced())
		return nil
	})
	if err != nil {
		panic(err)
	}
}
