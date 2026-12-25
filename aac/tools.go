package aac

import (
	"errors"
	"fmt"
	"math"
	"sync"
)

// The decoding tools between the bitstream and the filterbank: inverse
// quantization, noise substitution (PNS), mid/side and intensity stereo,
// and temporal noise shaping (TNS), in the order the standard applies
// them.

var (
	iq43Once sync.Once
	iq43     [8192]float64 // x^(4/3), the inverse quantizer
)

// dequantize scales a channel's quantized values by its bands' scale
// factors: sign(q) |q|^(4/3) 2^((sf - 100)/4).
func (c *ics) dequantize() {
	iq43Once.Do(func() {
		for i := range iq43 {
			iq43[i] = math.Pow(float64(i), 4.0/3)
		}
	})
	in := &c.info
	for g, w0 := 0, 0; g < in.groups; g++ {
		for b := range in.maxSfb {
			cb := c.cb[g][b]
			if cb == zeroHCB || cb >= noiseHCB {
				continue
			}
			gain := math.Exp2(0.25 * float64(c.sf[g][b]-100))
			for w := w0; w < w0+in.groupLen[g]; w++ {
				for k := in.swb[b]; k < in.swb[b+1]; k++ {
					q := c.quant[w*128+int(k)]
					v := iq43[min(abs(int(q)), len(iq43)-1)] * gain
					if q < 0 {
						v = -v
					}
					c.coef[w*128+int(k)] = v
				}
			}
		}
		w0 += in.groupLen[g]
	}
}

// random is the noise generator: a 32-bit linear congruential one.
func (d *Decoder) random() float64 {
	d.rng = d.rng*1664525 + 1013904223
	return float64(int32(d.rng))
}

// noise fills a channel's noise bands with random values of the band's
// energy, 2^(nrg/4) in each window. like, when set, is the pair's other
// channel whose noise this one's takes, scaled to its own energy (a
// pair's noise in a band both code with mid/side is the same).
func (d *Decoder) noise(c *ics, like *ics, ms *msData) {
	in := &c.info
	for g, w0 := 0, 0; g < in.groups; g++ {
		for b := range in.maxSfb {
			if c.cb[g][b] != noiseHCB {
				continue
			}
			d.used.pns++
			same := like != nil && ms != nil && like.cb[g][b] == noiseHCB && (ms.present == 2 || ms.used[g][b])
			lo, hi := int(in.swb[b]), int(in.swb[b+1])
			gain := math.Exp2(0.25 * float64(c.sf[g][b]))
			for w := w0; w < w0+in.groupLen[g]; w++ {
				band := c.coef[w*128+lo : w*128+hi]
				if same {
					copy(band, like.coef[w*128+lo:w*128+hi])
				} else {
					for i := range band {
						band[i] = d.random()
					}
				}
				var e float64
				for _, v := range band {
					e += v * v
				}
				if e == 0 {
					continue
				}
				s := gain / math.Sqrt(e)
				for i := range band {
					band[i] *= s
				}
			}
		}
		w0 += in.groupLen[g]
	}
}

// tools applies the tools to an element's channels (one, or a pair with
// its mid/side mask), before their filterbanks.
func (d *Decoder) tools(cs []*ics, ms *msData) {
	for _, c := range cs {
		c.dequantize()
	}
	d.noise(cs[0], nil, nil)
	if len(cs) == 2 {
		d.noise(cs[1], cs[0], ms)
		if ms != nil {
			m, i := stereo(cs[0], cs[1], ms)
			d.used.ms += m
			d.used.is += i
		}
	}
	for _, c := range cs {
		if c.tns.present {
			d.used.tns++
		}
		c.tns.apply(c, d.cfg.RateIndex)
	}
}

// stereo applies a pair's mid/side and intensity stereo: mid/side where
// the mask says and neither channel's band is noise or intensity, and the
// right channel's intensity bands from the left's. It gives how many
// bands each took.
func stereo(l, r *ics, ms *msData) (msBands, isBands int) {
	in := &l.info
	for g, w0 := 0, 0; g < in.groups; g++ {
		for b := range in.maxSfb {
			used := ms.present == 2 || ms.present == 1 && ms.used[g][b]
			lo, hi := int(in.swb[b]), int(in.swb[b+1])
			switch rcb := r.cb[g][b]; {
			case rcb == intensityHCB || rcb == intensityHCB2:
				s := math.Exp2(-0.25 * float64(r.sf[g][b]))
				if rcb == intensityHCB2 {
					s = -s
				}
				if ms.present == 1 && ms.used[g][b] {
					s = -s
				}
				isBands++
				for w := w0; w < w0+in.groupLen[g]; w++ {
					for k := lo; k < hi; k++ {
						r.coef[w*128+k] = l.coef[w*128+k] * s
					}
				}
			case used && rcb != noiseHCB && l.cb[g][b] != noiseHCB:
				msBands++
				for w := w0; w < w0+in.groupLen[g]; w++ {
					for k := lo; k < hi; k++ {
						m, s := l.coef[w*128+k], r.coef[w*128+k]
						l.coef[w*128+k], r.coef[w*128+k] = m+s, m-s
					}
				}
			}
		}
		w0 += in.groupLen[g]
	}
	return msBands, isBands
}

// The TNS limits for AAC-LC: the highest band a filter reaches, by
// sampling frequency index, for long and short windows, and the filters'
// highest orders.
var (
	tnsMaxBandsLong  = [12]int{31, 31, 34, 40, 42, 51, 46, 46, 42, 42, 42, 39}
	tnsMaxBandsShort = [12]int{9, 9, 10, 14, 14, 14, 14, 14, 14, 14, 14, 14}
)

const (
	tnsMaxOrderLong  = 12
	tnsMaxOrderShort = 7
)

// tnsFilter is a TNS filter of a window: the bands it covers (from the
// top, the one before's bottom, down), its direction and its all-pole
// coefficients.
type tnsFilter struct {
	length, order int
	down          bool
	lpc           [tnsMaxOrderLong + 1]float64
}

// tnsData is a channel's TNS filters, by window.
type tnsData struct {
	present bool
	filters [8][]tnsFilter
}

func (t *tnsData) read(r *bitReader, in *icsInfo) error {
	t.present = true
	nBits, lenBits, ordBits := 2, 6, 5
	if in.seq == eightShort {
		nBits, lenBits, ordBits = 1, 4, 3
	}
	for w := range in.windows {
		n := int(r.u(nBits))
		t.filters[w] = nil
		if n == 0 {
			continue
		}
		res := int(r.u(1)) + 3
		for range n {
			f := tnsFilter{length: int(r.u(lenBits)), order: int(r.u(ordBits))}
			if f.order > tnsMaxOrderLong {
				return fmt.Errorf("aac: a TNS filter of order %d", f.order)
			}
			if f.order > 0 {
				f.down = r.bit()
				compress := int(r.u(1))
				bits := res - compress
				// the reflection coefficients, each a signed index into
				// the sine of a quantization step, then the filter's
				// coefficients from them
				iq := (float64(int(1)<<(res-1)) - 0.5) / (math.Pi / 2)
				iqm := (float64(int(1)<<(res-1)) + 0.5) / (math.Pi / 2)
				var k [tnsMaxOrderLong + 1]float64
				for i := range f.order {
					v := int(r.u(bits))
					if v >= 1<<(bits-1) {
						v -= 1 << bits
					}
					if v >= 0 {
						k[i] = math.Sin(float64(v) / iq)
					} else {
						k[i] = math.Sin(float64(v) / iqm)
					}
				}
				f.lpc[0] = 1
				var b [tnsMaxOrderLong + 1]float64
				for m := 1; m <= f.order; m++ {
					for i := 1; i < m; i++ {
						b[i] = f.lpc[i] + k[m-1]*f.lpc[m-i]
					}
					for i := 1; i < m; i++ {
						f.lpc[i] = b[i]
					}
					f.lpc[m] = k[m-1]
				}
			}
			t.filters[w] = append(t.filters[w], f)
		}
	}
	if r.err != nil {
		return errors.New("aac: TNS data cut short")
	}
	return nil
}

// apply filters a channel's spectrum, each window's filters from its
// highest band down.
func (t *tnsData) apply(c *ics, rateIndex int) {
	if !t.present {
		return
	}
	in := &c.info
	maxBands, maxOrder := tnsMaxBandsLong[rateIndex], tnsMaxOrderLong
	if in.seq == eightShort {
		maxBands, maxOrder = tnsMaxBandsShort[rateIndex], tnsMaxOrderShort
	}
	limit := func(b int) int { return int(in.swb[min(b, maxBands, in.maxSfb)]) }
	var state [tnsMaxOrderLong]float64
	for w := range in.windows {
		bottom := in.numSwb
		for _, f := range t.filters[w] {
			top := bottom
			bottom = max(top-f.length, 0)
			order := min(f.order, maxOrder)
			if order == 0 {
				continue
			}
			start, end := limit(bottom), limit(top)
			if end <= start {
				continue
			}
			spec := c.coef[w*128:]
			i, inc := start, 1
			if f.down {
				i, inc = end-1, -1
			}
			state = [tnsMaxOrderLong]float64{}
			for range end - start {
				y := spec[i]
				for j := range order {
					y -= f.lpc[j+1] * state[j]
				}
				copy(state[1:order], state[:order-1])
				state[0] = y
				spec[i] = y
				i += inc
			}
		}
	}
}
