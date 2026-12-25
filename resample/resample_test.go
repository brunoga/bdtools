package resample

import (
	"math"
	"math/rand/v2"
	"testing"
)

func tone(rate int, f, amp float64, n int) []float64 {
	x := make([]float64, n)
	for i := range x {
		x[i] = amp * math.Sin(2*math.Pi*f*float64(i)/float64(rate))
	}
	return x
}

func run(r *Resampler, x []float64) []float64 {
	return append(r.Process(x), r.Flush()...)
}

// fit is the amplitude and the error of y against a tone of f at rate,
// delayed by d samples, over y's middle (away from the edges): the tone's
// sine and cosine parts by least squares.
func fit(y []float64, rate, d int, f float64) (amp, snr float64) {
	lo, hi := len(y)/4, 3*len(y)/4
	var sss, scc, ssc, sy, cy float64
	for k := lo; k < hi; k++ {
		ph := 2 * math.Pi * f * float64(k-d) / float64(rate)
		s, c := math.Sin(ph), math.Cos(ph)
		sss, scc, ssc = sss+s*s, scc+c*c, ssc+s*c
		sy, cy = sy+s*y[k], cy+c*y[k]
	}
	det := sss*scc - ssc*ssc
	a, b := (sy*scc-cy*ssc)/det, (cy*sss-sy*ssc)/det
	var e, s float64
	for k := lo; k < hi; k++ {
		ph := 2 * math.Pi * f * float64(k-d) / float64(rate)
		want := a*math.Sin(ph) + b*math.Cos(ph)
		e += (y[k] - want) * (y[k] - want)
		s += want * want
	}
	return math.Hypot(a, b), 10 * math.Log10(s/e)
}

// A tone comes out as the same tone, delayed by Delay, its phase intact.
func TestTone(t *testing.T) {
	for _, tc := range []struct{ from, to int }{{44100, 48000}, {32000, 48000}, {96000, 48000}, {88200, 48000}, {48000, 44100}} {
		r := mustNew(t, tc.from, tc.to)
		y := run(r, tone(tc.from, 1000, 0.5, 2*tc.from))
		amp, snr := fit(y, tc.to, r.Delay(), 1000)
		// against the exact tone, its phase taken as the delay gives it
		var e, s float64
		for k := len(y) / 4; k < 3*len(y)/4; k++ {
			want := 0.5 * math.Sin(2*math.Pi*1000*float64(k-r.Delay())/float64(tc.to))
			e += (y[k] - want) * (y[k] - want)
			s += want * want
		}
		exact := 10 * math.Log10(s/e)
		t.Logf("%d to %d: %d taps a phase, delay %d, amplitude %.6f, SNR %.1f dB, against the exact tone %.1f dB",
			tc.from, tc.to, r.taps, r.Delay(), amp, snr, exact)
		if math.Abs(amp-0.5) > 1e-4 || snr < 95 || exact < 95 {
			t.Errorf("amplitude %.6f, SNR %.1f dB, against the exact tone %.1f dB", amp, snr, exact)
		}
	}
}

// The passband is flat to 90% of the lower Nyquist frequency.
func TestPassband(t *testing.T) {
	for _, f := range []float64{100, 10000, 19500} {
		r := mustNew(t, 44100, 48000)
		y := run(r, tone(44100, f, 0.5, 44100))
		amp, _ := fit(y, 48000, r.Delay(), f)
		if db := 20 * math.Log10(amp/0.5); math.Abs(db) > 0.01 {
			t.Errorf("%.0f Hz: %+.4f dB", f, db)
		}
	}
}

// What lies past the lower Nyquist frequency is gone: a 30 kHz tone does
// not fold into a 48 kHz output.
func TestStopband(t *testing.T) {
	r := mustNew(t, 88200, 48000)
	y := run(r, tone(88200, 30000, 0.5, 88200))
	var s float64
	for _, v := range y[len(y)/4 : 3*len(y)/4] {
		s += v * v
	}
	rms := math.Sqrt(s / float64(len(y)/2))
	if db := 20 * math.Log10(rms/(0.5/math.Sqrt2)); db > -95 {
		t.Errorf("a 30 kHz tone comes through at %.1f dB", db)
	}
}

// The output does not depend on how the input is cut into blocks, and its
// length is the input's at the new rate, plus the delay.
func TestBlocks(t *testing.T) {
	x := tone(44100, 440, 0.3, 10000)
	whole := run(mustNew(t, 44100, 48000), x)
	r := mustNew(t, 44100, 48000)
	rng := rand.New(rand.NewPCG(1, 2))
	var parts []float64
	for i := 0; i < len(x); {
		n := min(1+rng.IntN(900), len(x)-i)
		parts = append(parts, r.Process(x[i:i+n])...)
		i += n
	}
	parts = append(parts, r.Flush()...)
	if len(parts) != len(whole) {
		t.Fatalf("%d samples in blocks, %d at once", len(parts), len(whole))
	}
	for i := range whole {
		if parts[i] != whole[i] {
			t.Fatalf("sample %d differs", i)
		}
	}
	want := (len(x)*160+146)/147 + r.Delay()
	if len(whole) != want {
		t.Errorf("%d samples out, want %d", len(whole), want)
	}
	if got := run(mustNew(t, 48000, 48000), x); len(got) != len(x) || got[100] != x[100] {
		t.Error("the same rate in and out changes the samples")
	}
}

func mustNew(t *testing.T, from, to int) *Resampler {
	t.Helper()
	r, err := New(from, to)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// TestBadRates checks that New refuses rates it cannot handle.
func TestBadRates(t *testing.T) {
	for _, tc := range [][2]int{{0, 48000}, {44100, -1}, {7919, 48000}} {
		if _, err := New(tc[0], tc[1]); err == nil {
			t.Errorf("New(%d, %d) gave no error", tc[0], tc[1])
		}
	}
}
