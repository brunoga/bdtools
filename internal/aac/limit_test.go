package aac

import (
	"math/rand"
	"testing"
)

// TestFrameLimit codes a long silence and then loud noise, and checks
// that no frame goes over 6144 bits a channel.
func TestFrameLimit(t *testing.T) {
	for _, chans := range []int{1, 2, 6} {
		e, err := NewEncoder(chans, chans == 6, 48000, 64*chans)
		if err != nil {
			t.Fatal(err)
		}
		rng := rand.New(rand.NewSource(1))
		pcm := make([][]float64, chans)
		for ch := range pcm {
			pcm[ch] = make([]float64, FrameSamples)
		}
		worst := 0
		for f := range 600 {
			for ch := range pcm {
				for i := range pcm[ch] {
					pcm[ch][i] = 0
					if f >= 500 {
						pcm[ch][i] = (rng.Float64()*2 - 1) * 0.9
					}
				}
			}
			b, err := e.EncodeFrame(pcm)
			if err != nil {
				t.Fatal(err)
			}
			worst = max(worst, 8*(len(b)-7))
		}
		t.Logf("%d channels: the largest frame has %d bits, the limit is %d", chans, worst, 6144*chans)
		if worst > 6144*chans {
			t.Errorf("%d channels: a frame of %d bits, over the limit of %d", chans, worst, 6144*chans)
		}
	}
}

// TestFrameLimitLowRate codes full-scale noise at a rate far too low for
// it, after silence, and checks that every frame still fits.
func TestFrameLimitLowRate(t *testing.T) {
	e, err := NewEncoder(2, false, 48000, 16)
	if err != nil {
		t.Fatal(err)
	}
	rng := rand.New(rand.NewSource(2))
	pcm := [][]float64{make([]float64, FrameSamples), make([]float64, FrameSamples)}
	for f := range 200 {
		for ch := range pcm {
			for i := range pcm[ch] {
				pcm[ch][i] = 0
				if f >= 100 {
					pcm[ch][i] = rng.Float64()*2 - 1
				}
			}
		}
		b, err := e.EncodeFrame(pcm)
		if err != nil {
			t.Fatalf("frame %d: %v", f, err)
		}
		if bits := 8 * (len(b) - 7); bits > 2*6144 {
			t.Fatalf("frame %d has %d bits, over the limit", f, bits)
		}
	}
}
