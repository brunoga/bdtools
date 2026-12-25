package aac

import "math"

// The synthesis filterbank: each window's coefficients through an inverse
// MDCT, windowed, and overlapped with the frame before's second half
// (ISO/IEC 14496-3, 4.6.11). A long window has 1024 coefficients and
// gives 2048 samples; an eight-short sequence has eight of 128, each
// giving 256, laid 128 apart in the middle of the frame. A window's left
// half takes the frame before's shape, its right half the frame's own.

type filterbank struct {
	long, short *mdctN
	// the windows' rising halves, by shape (0 sine, 1 Kaiser-Bessel
	// derived)
	longWin  [2][1024]float64
	shortWin [2][128]float64
	buf      [2048]float64
}

func newFilterbank() *filterbank {
	f := &filterbank{long: newMDCT(1024), short: newMDCT(128)}
	sine := func(w []float64) {
		n := 2 * len(w)
		for i := range w {
			w[i] = math.Sin(math.Pi / float64(n) * (float64(i) + 0.5))
		}
	}
	sine(f.longWin[0][:])
	sine(f.shortWin[0][:])
	kbd(f.longWin[1][:], 4)
	kbd(f.shortWin[1][:], 6)
	return f
}

// kbd fills w (half a window of 2 len(w)) with the Kaiser-Bessel derived
// window of alpha.
func kbd(w []float64, alpha float64) {
	n := len(w)
	k := make([]float64, n+1)
	for p := range k {
		t := (float64(p) - float64(n)/2) / (float64(n) / 2)
		k[p] = bessel0(math.Pi * alpha * math.Sqrt(max(1-t*t, 0)))
	}
	var total float64
	for _, v := range k {
		total += v
	}
	var sum float64
	for i := range w {
		sum += k[i]
		w[i] = math.Sqrt(sum / total)
	}
}

// bessel0 is the zeroth-order modified Bessel function of the first kind.
func bessel0(x float64) float64 {
	sum, term := 1.0, 1.0
	for k := 1; k < 50; k++ {
		term *= (x / 2) / float64(k)
		sum += term * term
		if term*term < sum*1e-17 {
			break
		}
	}
	return sum
}

// imdct is the inverse MDCT of n coefficients x into 2n samples y, as the
// standard has it with its 2/N (N = 2n) and n0 = (N/2 + 1)/2:
// y[i] = 2/N sum x[k] cos(2 pi/N (i + n0)(k + 1/2)).
func imdct(m *mdctN, x, y []float64) {
	n := m.n
	u := m.dct4(x)
	s := 1 / float64(n)
	// y[i] is the DCT-IV at i + n/2, extended oddly: -u at 2n-1-j past n,
	// -u at j past 2n
	for i := range 2 * n {
		j := i + n/2
		var v float64
		switch {
		case j < n:
			v = u[j]
		case j < 2*n:
			v = -u[2*n-1-j]
		default:
			v = -u[j-2*n]
		}
		y[i] = v * s
	}
}

// synthesize turns a channel's frame into its 1024 samples (in [-1, 1],
// the standard's 16-bit scale divided by 32768) and keeps the overlap
// for the next frame.
func (f *filterbank) synthesize(c *ics, ch *channel, out []float32) {
	in := &c.info
	prev, cur := ch.shape, in.shape
	buf := f.buf[:]
	lw, sw := &f.longWin, &f.shortWin
	switch in.seq {
	case eightShort:
		clear(buf)
		var y [256]float64
		for w := range 8 {
			imdct(f.short, c.coef[w*128:w*128+128], y[:])
			left := cur
			if w == 0 {
				left = prev
			}
			at := 448 + 128*w
			for i := range 128 {
				buf[at+i] += y[i] * sw[left][i]
				buf[at+128+i] += y[128+i] * sw[cur][127-i]
			}
		}
	default:
		imdct(f.long, c.coef[:], buf)
		switch in.seq {
		case onlyLong:
			for i := range 1024 {
				buf[i] *= lw[prev][i]
				buf[1024+i] *= lw[cur][1023-i]
			}
		case longStart:
			for i := range 1024 {
				buf[i] *= lw[prev][i]
			}
			for i := range 128 {
				buf[1472+i] *= sw[cur][127-i]
			}
			clear(buf[1600:])
		case longStop:
			clear(buf[:448])
			for i := range 128 {
				buf[448+i] *= sw[prev][i]
			}
			for i := range 1024 {
				buf[1024+i] *= lw[cur][1023-i]
			}
		}
	}
	const scale = 1.0 / 32768
	for i := range 1024 {
		out[i] = float32((buf[i] + ch.overlap[i]) * scale)
	}
	copy(ch.overlap[:], buf[1024:])
	ch.shape = cur
}
