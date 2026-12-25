package dovi_test

import (
	"fmt"

	"github.com/brunoga/bdtools/dovi"
)

// This example makes the configuration record of a UHD Blu-ray's
// profile 7 stream, and of the profile 8.1 stream that the same film
// becomes without its enhancement layer. A muxer stores the record in an
// MP4 box of the type that FourCC gives, or in Matroska's
// BlockAddIDExtraData.
func Example() {
	c := dovi.UHDBluRay(3840, 2160, 24000, 1001)
	fmt.Println("profile", c.Profile, "level", c.Level, "box", c.FourCC(), "bytes", len(c.Bytes()))

	p := dovi.Profile81()
	p.Level = dovi.Level(3840, 2160, 24000, 1001)
	fmt.Println("profile", p.Profile, "level", p.Level, "box", p.FourCC(), "base layer compatibility", p.Compatibility)
	// Output:
	// profile 7 level 6 box dvcC bytes 24
	// profile 8 level 6 box dvvC base layer compatibility 1
}
