package gpu

import "testing"

// TestVTBitRate checks the rule of thumb behind the average bit rate that
// VideoToolbox falls back to: its anchor, the halving every 6 QP, HEVC
// below H.264, and the limits.
func TestVTBitRate(t *testing.T) {
	hd := Config{Codec: H264, Width: 1920, Height: 1080, FPSNum: 24, FPSDen: 1, QP: 23}
	if got := VTBitRate(hd); got != 4976640 {
		t.Errorf("H.264 1080p24 at QP 23: %d bit/s, want 4976640", got)
	}
	coarser := hd
	coarser.QP = 29
	if got, want := VTBitRate(coarser), VTBitRate(hd)/2; got < want-1 || got > want+1 {
		t.Errorf("QP 29: %d bit/s, want half of QP 23's, %d", got, want)
	}
	hevc := hd
	hevc.Codec = HEVC
	if VTBitRate(hevc) >= VTBitRate(hd) {
		t.Errorf("HEVC gets %d bit/s, no less than H.264's %d", VTBitRate(hevc), VTBitRate(hd))
	}
	if got := VTBitRate(Config{Codec: H264, Width: 16, Height: 16, QP: 51}); got != 100e3 {
		t.Errorf("a tiny picture gets %d bit/s, want the floor of 100000", got)
	}
	if got := VTBitRate(Config{Codec: H264, Width: 7680, Height: 4320, FPSNum: 120, FPSDen: 1}); got != 200e6 {
		t.Errorf("8K at QP 0 gets %d bit/s, want the ceiling of 200000000", got)
	}
}
