package hdr_test

import (
	"fmt"

	"github.com/brunoga/bdtools/hdr"
)

// This example writes the static metadata of a typical HDR10 film as an
// HEVC SEI NAL unit, then reads it back from an access unit that holds
// that NAL unit.
func Example() {
	s := hdr.Static{
		Mastering: &hdr.Mastering{
			// The primaries and white point of Display P3, in steps of
			// 0.00002, in the order green, blue, red.
			Primaries:  [3][2]uint16{{13250, 34500}, {7500, 3000}, {34000, 16000}},
			WhitePoint: [2]uint16{15635, 16450},
			// 1000 and 0.0001 cd/m², in steps of 0.0001 cd/m².
			MaxLuma: 10000000,
			MinLuma: 1,
		},
		Light: &hdr.LightLevel{MaxCLL: 1000, MaxFALL: 400},
	}
	nal := hdr.HEVCStaticSEI(s)
	au := append([]byte{0, 0, 0, 1}, nal...)
	md := hdr.ParseHEVC(au)
	fmt.Println("MaxCLL", md.Static.Light.MaxCLL, "MaxFALL", md.Static.Light.MaxFALL)
	fmt.Println("peak", md.Static.Mastering.MaxLuma/10000, "cd/m²")
	// Output:
	// MaxCLL 1000 MaxFALL 400
	// peak 1000 cd/m²
}
