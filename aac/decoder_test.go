package aac

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// The inverse MDCT is the standard's formula, at both sizes.
func TestIMDCT(t *testing.T) {
	for _, n := range []int{128, 1024} {
		m := newMDCT(n)
		x := make([]float64, n)
		for k := range x {
			x[k] = math.Sin(float64(k)*0.37) + float64(k%7)/7
		}
		y := make([]float64, 2*n)
		imdct(m, x, y)
		N := float64(2 * n)
		n0 := (N/2 + 1) / 2
		var worst float64
		for i := range 2 * n {
			var want float64
			for k := range n {
				want += x[k] * math.Cos(2*math.Pi/N*(float64(i)+n0)*(float64(k)+0.5))
			}
			want *= 2 / N
			worst = max(worst, math.Abs(y[i]-want))
		}
		if worst > 1e-9 {
			t.Errorf("n %d: off by %g", n, worst)
		}
	}
}

// The windows rise from near 0 to near 1 and meet the Princen-Bradley
// condition, w[i]^2 + w[i+N/2]^2 = 1, which their halves as kept here
// write as w[i]^2 + w[n-1-i]^2 = 1.
func TestWindows(t *testing.T) {
	f := newFilterbank()
	for _, w := range [][]float64{f.longWin[0][:], f.longWin[1][:], f.shortWin[0][:], f.shortWin[1][:]} {
		n := len(w)
		for i := range n {
			if s := w[i]*w[i] + w[n-1-i]*w[n-1-i]; math.Abs(s-1) > 1e-12 {
				t.Fatalf("a window of %d: %g at %d", 2*n, s, i)
			}
		}
	}
}

// music is seconds of test audio at rate: tones, a little noise, and
// sharp clicks every quarter second, which make an encoder switch to short
// windows.
func music(channels, rate int, seconds float64) [][]float64 {
	n := int(seconds*float64(rate)) / FrameSamples * FrameSamples
	in := make([][]float64, channels)
	seed := uint32(7)
	for c := range channels {
		in[c] = make([]float64, n)
		for i := range n {
			seed = seed*1664525 + 1013904223
			x := float64(i) / float64(rate)
			v := 0.25*math.Sin(2*math.Pi*(196*float64(c+1))*x) + 0.1*math.Sin(2*math.Pi*3100*x+float64(c)) +
				(float64(seed>>8)/(1<<24)-0.5)*0.03
			if p := i % (rate / 4); p < 200 {
				v += 0.5 * math.Exp(-float64(p)/40) * math.Sin(2*math.Pi*1800*x*float64(c+1))
			}
			in[c][i] = v
		}
	}
	return in
}

// ffEncode codes PCM with ffmpeg's AAC encoder as ADTS, with its options.
func ffEncode(t *testing.T, ff string, in [][]float64, rate, kbps int, opts ...string) []byte {
	t.Helper()
	nch := len(in)
	var pcm bytes.Buffer
	for i := range in[0] {
		for c := range nch {
			_ = binary.Write(&pcm, binary.LittleEndian, float32(in[c][i]))
		}
	}
	layout := map[int]string{1: "mono", 2: "stereo", 4: "quad", 6: "5.1"}[nch]
	args := []string{"-v", "error", "-f", "f32le", "-ar", fmt.Sprint(rate), "-ch_layout", layout, "-i", "-",
		"-c:a", "aac", "-b:a", fmt.Sprintf("%dk", kbps)}
	args = append(args, opts...)
	args = append(args, "-f", "adts", "-")
	cmd := exec.CommandContext(t.Context(), ff, args...) //nolint:gosec // test
	cmd.Stdin = &pcm
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("ffmpeg encoding: %v", err)
	}
	return out
}

// ffDecode decodes an ADTS stream with ffmpeg: each channel, in ffmpeg's
// order.
func ffDecode(t *testing.T, ff string, stream []byte, nch int) [][]float64 {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), ff, "-v", "error", "-f", "aac", "-i", "-", "-f", "f64le", "-c:a", "pcm_f64le", "-") //nolint:gosec // test
	cmd.Stdin = bytes.NewReader(stream)
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("ffmpeg decoding: %v", err)
	}
	n := len(out) / 8 / nch
	res := make([][]float64, nch)
	for c := range nch {
		res[c] = make([]float64, n)
		for i := range n {
			res[c][i] = math.Float64frombits(binary.LittleEndian.Uint64(out[8*(i*nch+c):]))
		}
	}
	return res
}

// decodeADTS decodes an ADTS stream here: each channel, in ffmpeg's order
// (ours mapped: L R C LFE Ls Rs for 5.1).
func decodeADTS(t *testing.T, stream []byte) ([][]float64, *Decoder) {
	t.Helper()
	h, err := ParseADTS(stream)
	if err != nil {
		t.Fatal(err)
	}
	d, err := NewDecoder(h.Config)
	if err != nil {
		t.Fatal(err)
	}
	ffOrder := map[Speaker]int{SpeakerL: 0, SpeakerR: 1, SpeakerC: 2, SpeakerLFE: 3, SpeakerLs: 4, SpeakerRs: 5}
	var res [][]float64
	for len(stream) > 0 {
		h, err := ParseADTS(stream)
		if err != nil {
			t.Fatal(err)
		}
		pcm, err := d.DecodeADTS(stream[:h.FrameLen])
		if err != nil {
			t.Fatalf("frame at %d: %v", len(res), err)
		}
		if res == nil {
			res = make([][]float64, len(pcm))
		}
		for i, spk := range d.Speakers() {
			o := i
			if len(pcm) == 6 {
				o = ffOrder[spk]
			} else if len(pcm) == 1 {
				o = 0
			}
			for _, v := range pcm[i] {
				res[o] = append(res[o], float64(v))
			}
		}
		stream = stream[h.FrameLen:]
	}
	return res, d
}

// match is how closely ours follows ffmpeg's decoding: the worst
// channel's SNR in dB, the two taken sample for sample.
func match(t *testing.T, ours, theirs [][]float64) float64 {
	t.Helper()
	if len(ours) != len(theirs) {
		t.Fatalf("%d channels, ffmpeg %d", len(ours), len(theirs))
	}
	worst := math.Inf(1)
	for c := range ours {
		n := min(len(ours[c]), len(theirs[c]))
		if n < len(theirs[c])-FrameSamples {
			t.Fatalf("channel %d: %d samples, ffmpeg %d", c, len(ours[c]), len(theirs[c]))
		}
		var s, e float64
		for i := range n {
			s += theirs[c][i] * theirs[c][i]
			e += (ours[c][i] - theirs[c][i]) * (ours[c][i] - theirs[c][i])
		}
		snr := 10 * math.Log10(s/max(e, 1e-300))
		worst = min(worst, snr)
	}
	return worst
}

// Our encoder's streams decode as ffmpeg decodes them.
func TestDecodeOwnStreams(t *testing.T) {
	ff, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("no ffmpeg")
	}
	for _, tc := range []struct {
		channels, rate, kbps int
		lfe                  bool
	}{{1, 48000, 64, false}, {2, 44100, 128, false}, {6, 48000, 320, true}} {
		t.Run(fmt.Sprint(tc.channels, "ch-", tc.rate), func(t *testing.T) {
			e, err := NewEncoder(tc.channels, tc.lfe, tc.rate, tc.kbps)
			if err != nil {
				t.Fatal(err)
			}
			stream := encode(t, e, music(tc.channels, tc.rate, 2))
			ours, _ := decodeADTS(t, stream)
			got := match(t, ours, ffDecode(t, ff, stream, tc.channels))
			t.Logf("our decoding against ffmpeg's: %.1f dB", got)
			if got < 100 {
				t.Errorf("%.1f dB, want 100 or more", got)
			}
		})
	}
}

// ffmpeg's encoder's streams, with its short windows, intensity and
// mid/side stereo and TNS, decode as ffmpeg decodes them. With noise
// substitution, whose noise each decoder makes its own, the loudness
// matches.
func TestDecodeFFmpegStreams(t *testing.T) {
	ff, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("no ffmpeg")
	}
	for _, tc := range []struct {
		channels, rate, kbps int
		pns                  bool
	}{{1, 44100, 96, false}, {2, 48000, 128, false}, {2, 44100, 64, false}, {6, 48000, 320, false}, {2, 48000, 96, true},
		{4, 48000, 256, false}} { // quad: no standard configuration, its channels in a program config element
		t.Run(fmt.Sprintf("%dch-%d-%dk-pns%v", tc.channels, tc.rate, tc.kbps, tc.pns), func(t *testing.T) {
			pns := "0"
			if tc.pns {
				pns = "1"
			}
			stream := ffEncode(t, ff, music(tc.channels, tc.rate, 3), tc.rate, tc.kbps, "-aac_pns", pns)
			ours, d := decodeADTS(t, stream)
			theirs := ffDecode(t, ff, stream, tc.channels)
			if tc.channels == 4 {
				if got := fmt.Sprint(d.Speakers()); got != "[L R Ls Rs]" {
					t.Errorf("speakers %s, want [L R Ls Rs]", got)
				}
			}
			t.Logf("windows (sequence by shape): %v, bands by tool: %+v", d.seen, d.used)
			if d.seen[eightShort][0]+d.seen[eightShort][1] == 0 {
				t.Error("no short windows: the test does not reach them")
			}
			if !tc.pns {
				got := match(t, ours, theirs)
				t.Logf("our decoding against ffmpeg's: %.1f dB", got)
				if got < 90 {
					t.Errorf("%.1f dB, want 90 or more", got)
				}
				return
			}
			for c := range ours {
				var a, b float64
				for i := range min(len(ours[c]), len(theirs[c])) {
					a += ours[c][i] * ours[c][i]
					b += theirs[c][i] * theirs[c][i]
				}
				db := 10 * math.Log10(a/b)
				t.Logf("channel %d: loudness %+.3f dB of ffmpeg's", c, db)
				if math.Abs(db) > 0.2 {
					t.Errorf("channel %d: loudness %+.2f dB of ffmpeg's", c, db)
				}
			}
		})
	}
}

// TestDecodeFiles decodes the ADTS files in $BDTOOLS_AAC_DIR (a minute of
// real streams, cut with ffmpeg -c copy -f adts): an AAC-LC one as
// ffmpeg decodes it, an HE-AAC one, whose SBR is not decoded here,
// without errors and seen to be HE-AAC.
func TestDecodeFiles(t *testing.T) {
	dir := os.Getenv("BDTOOLS_AAC_DIR")
	if dir == "" {
		t.Skip("BDTOOLS_AAC_DIR not set")
	}
	ff, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("no ffmpeg")
	}
	files, _ := filepath.Glob(filepath.Join(dir, "*.aac"))
	for _, f := range files {
		t.Run(filepath.Base(f), func(t *testing.T) {
			stream, err := os.ReadFile(f) //nolint:gosec // test
			if err != nil {
				t.Fatal(err)
			}
			ours, d := decodeADTS(t, stream)
			t.Logf("%d Hz, %v, windows %v, bands by tool %+v, SBR %v", d.Rate(), d.Speakers(), d.seen, d.used, d.SBR())
			if d.SBR() {
				return
			}
			got := match(t, ours, ffDecode(t, ff, stream, len(ours)))
			t.Logf("our decoding against ffmpeg's: %.1f dB", got)
			if got < 90 {
				t.Errorf("%.1f dB, want 90 or more", got)
			}
		})
	}
}

// Pulses add to a long window's quantized values, away from zero (and
// down from zero itself), as the standard has it. No encoder at hand
// writes them, so this frame is made bit by bit: one band of book 1
// coding 1 0 0 0, then pulses of 3 at 1 and 2 at 3.
func TestPulses(t *testing.T) {
	w := &bitWriter{}
	w.u(3, idSCE)
	w.u(4, 0)
	w.u(8, 100) // global gain
	w.u(1, 0)   // ics_reserved_bit
	w.u(2, onlyLong)
	w.u(1, 0) // window shape
	w.u(6, 1) // max_sfb
	w.u(1, 0) // no prediction
	w.u(4, 1) // a section of book 1
	w.u(5, 1) // over one band
	w.u(uint(scalefactorBits[60]), scalefactorCode[60])
	w.u(1, 1) // pulses
	w.u(2, 1) // two of them
	w.u(6, 0) // from band 0
	w.u(5, 1)
	w.u(4, 3)
	w.u(5, 2)
	w.u(4, 2)
	w.u(1, 0) // no TNS
	w.u(1, 0) // no gain control
	idx := tupleIndex([]int{1, 0, 0, 0}, 1)
	w.u(uint(spectralBits[0][idx]), uint32(spectralCodes[0][idx]))
	w.u(3, idEND)
	w.align()
	d, err := NewDecoder(Config{Object: 2, RateIndex: 3, Rate: 48000, Channels: 1})
	if err != nil {
		t.Fatal(err)
	}
	r := &bitReader{b: w.b}
	r.u(3 + 4)
	c, err := d.readICS(r, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := c.quant[:4], []int32{1, -3, 0, -2}; fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("quantized values %v, want %v", got, want)
	}
	if _, err := d.Decode(w.b); err != nil {
		t.Errorf("decoding the frame: %v", err)
	}
}

// FuzzDecode feeds the decoder damaged frames: it gives an error or
// samples, never a panic.
func FuzzDecode(f *testing.F) {
	e, err := NewEncoder(2, false, 48000, 128)
	if err != nil {
		f.Fatal(err)
	}
	in := music(2, 48000, 0.2)
	for i := 0; i+FrameSamples <= len(in[0]); i += FrameSamples {
		fr, err := e.EncodeFrame([][]float64{in[0][i : i+FrameSamples], in[1][i : i+FrameSamples]})
		if err != nil {
			f.Fatal(err)
		}
		f.Add(fr)
	}
	f.Fuzz(func(t *testing.T, frame []byte) {
		for _, ch := range []int{2, 6} {
			d, err := NewDecoder(Config{Object: 2, RateIndex: 3, Rate: 48000, Channels: ch})
			if err != nil {
				t.Fatal(err)
			}
			_, _ = d.DecodeADTS(frame)
			if len(frame) > 7 {
				_, _ = d.Decode(frame[7:])
			}
		}
	})
}

// An AudioSpecificConfig gives the stream's object type, rate and
// channels, and for HE-AAC its core's.
func TestParseConfig(t *testing.T) {
	asc := func(fields ...[2]uint32) []byte {
		w := &bitWriter{}
		for _, f := range fields {
			w.u(uint(f[0]), f[1])
		}
		w.align()
		return w.b
	}
	for _, tc := range []struct {
		name string
		b    []byte
		want Config
	}{
		{"LC 48 kHz stereo", asc([2]uint32{5, 2}, [2]uint32{4, 3}, [2]uint32{4, 2}, [2]uint32{3, 0}), Config{2, 3, 48000, 2}},
		{"LC 44.1 kHz 5.1", asc([2]uint32{5, 2}, [2]uint32{4, 4}, [2]uint32{4, 6}, [2]uint32{3, 0}), Config{2, 4, 44100, 6}},
		{"HE-AAC over 24 kHz", asc([2]uint32{5, 5}, [2]uint32{4, 6}, [2]uint32{4, 2}, [2]uint32{4, 3}, [2]uint32{5, 2}, [2]uint32{3, 0}), Config{5, 6, 24000, 2}},
	} {
		got, err := ParseConfig(tc.b)
		if err != nil || got != tc.want {
			t.Errorf("%s: %+v, %v, want %+v", tc.name, got, err, tc.want)
		}
	}
	if _, err := ParseConfig(asc([2]uint32{5, 1}, [2]uint32{4, 3}, [2]uint32{4, 2})); err == nil {
		t.Error("AAC Main: no error")
	}
}
