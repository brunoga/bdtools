package gpu_test

import (
	"errors"
	"fmt"
	"os"

	"github.com/brunoga/bdtools/gpu"
)

// This example encodes two seconds of grey 1080p pictures as HEVC with
// the first hardware encoder that is there. It is not run as a test,
// because it needs a GPU.
func Example() {
	out, err := os.Create("grey.hevc")
	if err != nil {
		panic(err)
	}
	defer out.Close()
	cfg := gpu.Config{Codec: gpu.HEVC, Width: 1920, Height: 1080, FPSNum: 24, FPSDen: 1, QP: 24}
	var enc gpu.Encoder
	for _, k := range []gpu.Kind{gpu.NVENC, gpu.VAAPI, gpu.VideoToolbox, gpu.MediaFoundation} {
		enc, err = gpu.Open(k, cfg, out)
		if err == nil {
			fmt.Println("encoding with", k)
			break
		}
		if !errors.Is(err, gpu.ErrUnavailable) {
			panic(err)
		}
	}
	if enc == nil {
		fmt.Println("no hardware encoder")
		return
	}
	for range 48 {
		err := enc.Encode(func(p *gpu.Picture) {
			// NV12: a luma plane, then Cb and Cr interleaved at half
			// the height. 128 is grey in both.
			for i := range p.Y[:p.Pitch*cfg.Height] {
				p.Y[i] = 128
			}
			for i := range p.UV[:p.Pitch*cfg.Height/2] {
				p.UV[i] = 128
			}
		})
		if err != nil {
			panic(err)
		}
	}
	if err := enc.Close(); err != nil {
		panic(err)
	}
}
