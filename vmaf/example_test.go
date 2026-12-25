package vmaf_test

import (
	"fmt"

	"github.com/brunoga/bdtools/vmaf"
)

// This example measures an 8-bit picture against itself, and against a
// copy whose samples are each 2 higher. Identical pictures get the
// highest PSNR there is, 6 dB for each bit plus 12, and an SSIM of 1. A
// shift of the whole picture changes SSIM very little.
func Example() {
	const w, h = 64, 64
	ref := vmaf.Frame{W: w, H: h, BPC: 8, Y: make([]uint16, w*h)}
	dis := vmaf.Frame{W: w, H: h, BPC: 8, Y: make([]uint16, w*h)}
	for i := range ref.Y {
		ref.Y[i] = uint16((i%w + i/w) * 2)
		dis.Y[i] = ref.Y[i] + 2
	}
	fmt.Printf("the same: PSNR %.1f dB, SSIM %.3f\n", vmaf.PSNR(ref, ref), vmaf.SSIM(ref, ref))
	fmt.Printf("2 higher: PSNR %.1f dB, SSIM %.3f\n", vmaf.PSNR(ref, dis), vmaf.SSIM(ref, dis))
	// Output:
	// the same: PSNR 60.0 dB, SSIM 1.000
	// 2 higher: PSNR 42.1 dB, SSIM 1.000
}
