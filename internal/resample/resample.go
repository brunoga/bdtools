// Package resample changes audio's sampling rate, between any two whole
// rates, with a polyphase filter.
//
// The rates' ratio, reduced, is L/M: the signal is in effect raised to
// L times its rate, filtered, and every M-th sample kept. The filter is a
// windowed sinc (a Kaiser window), so it is flat to 90% of the lower
// rate's Nyquist frequency and keeps at least 100 dB under what lies past
// it. Only the samples kept are computed, each from N input samples by
// one of the filter's L phases.
package resample

import "math"

const (
	passband    = 0.90  // of the lower Nyquist frequency, flat to here
	attenuation = 100.0 // dB, from the lower Nyquist frequency up
)

// Resampler changes one channel's rate, in a stream of blocks.
type Resampler struct {
	l, m   int
	taps   int         // per phase
	phases [][]float64 // the filter's phases, each taps long, the newest input first
	buf    []float64   // the input kept: the samples from base on
	base   int64       // the index of buf[0] in the input
	in     int64       // input samples taken
	out    int64       // output samples given
	delay  int         // output samples the output lags the input
}

// New makes a resampler from one rate to another, in Hz.
func New(from, to int) *Resampler {
	g := gcd(from, to)
	r := &Resampler{l: to / g, m: from / g}
	if r.l == 1 && r.m == 1 {
		return r
	}
	// The prototype filter at L times the input rate: its cutoff halfway
	// through the transition band, which runs from the passband edge to
	// the lower Nyquist frequency, and its length what the Kaiser window
	// needs for the attenuation over that width.
	up := float64(from) * float64(r.l)
	nyq := float64(min(from, to)) / 2
	tw := (1 - passband) * nyq
	fc := (passband*nyq + nyq) / 2 / up
	dw := 2 * math.Pi * tw / up
	need := int(math.Ceil((attenuation - 8) / (2.285 * dw)))
	// The filter's middle at a whole number of output samples, D M in the
	// raised signal, so that the output lags the input by exactly D: the
	// filter spans 2 D M + 1 samples, and its phases are padded with zeros
	// to whole taps.
	r.delay = (need/2 + r.m - 1) / r.m
	mid := r.delay * r.m
	span := 2*mid + 1
	r.taps = (span + r.l - 1) / r.l
	beta := 0.1102 * (attenuation - 8.7)
	i0b := bessel0(beta)
	proto := make([]float64, r.taps*r.l)
	for i := range span {
		x := float64(i - mid)
		s := 2 * fc
		if x != 0 {
			s = math.Sin(2*math.Pi*fc*x) / (math.Pi * x)
		}
		t := x / float64(mid)
		proto[i] = float64(r.l) * s * bessel0(beta*math.Sqrt(max(1-t*t, 0))) / i0b
	}
	// Output sample k sits at k M in the raised signal, which is input
	// sample n = floor(k M / L) and phase p = k M mod L: it is the sum
	// over j of proto[p + j L] x[n - j].
	r.phases = make([][]float64, r.l)
	for p := range r.l {
		r.phases[p] = make([]float64, r.taps)
		for j := range r.taps {
			r.phases[p][j] = proto[p+j*r.l]
		}
	}
	// The input starts with taps - 1 zeros, so the first output needs none
	// of it to come before.
	r.buf = make([]float64, r.taps-1)
	r.base = -int64(r.taps - 1)
	return r
}

// Delay is how many output samples the output lags the input by.
func (r *Resampler) Delay() int { return r.delay }

// Process takes input samples and gives the output samples they complete.
func (r *Resampler) Process(in []float64) []float64 {
	if r.phases == nil {
		return append([]float64(nil), in...)
	}
	r.buf = append(r.buf, in...)
	r.in += int64(len(in))
	var out []float64
	for {
		t := r.out * int64(r.m)
		n := t / int64(r.l)
		if n >= r.in {
			break
		}
		out = append(out, r.sample(n, r.phases[t%int64(r.l)]))
		r.out++
	}
	// keep only what later outputs need: from the next output's input
	// sample back taps - 1
	next := r.out * int64(r.m) / int64(r.l)
	if drop := next - int64(r.taps-1) - r.base; drop > 0 {
		r.buf = append(r.buf[:0], r.buf[drop:]...)
		r.base += drop
	}
	return out
}

// sample is the output at input sample n by phase ph.
func (r *Resampler) sample(n int64, ph []float64) float64 {
	i := int(n - r.base)
	var y float64
	for j, h := range ph {
		y += h * r.buf[i-j]
	}
	return y
}

// Flush gives the output still held back by the filter: what follows the
// last input, which is taken to be followed by silence.
func (r *Resampler) Flush() []float64 {
	if r.phases == nil {
		return nil
	}
	want := (r.in*int64(r.l)+int64(r.m)-1)/int64(r.m) + int64(r.delay)
	var out []float64
	for r.out < want {
		out = append(out, r.Process(make([]float64, r.taps))...)
	}
	return out[:max(len(out)-int(r.out-want), 0)]
}

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// bessel0 is the zeroth-order modified Bessel function of the first kind.
func bessel0(x float64) float64 {
	sum, term := 1.0, 1.0
	for k := 1; k < 100; k++ {
		term *= (x / 2) / float64(k)
		sum += term * term
		if term*term < sum*1e-17 {
			break
		}
	}
	return sum
}
