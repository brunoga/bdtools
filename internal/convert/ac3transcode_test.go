package convert

import (
	"context"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/brunoga/bdtools/internal/aac"
	"github.com/brunoga/bdtools/internal/mkv"
	"github.com/brunoga/bdtools/resample"
)

// A PCM track coded as AC-3 for an MP4 keeps its timeline: its late start
// and its gap move to the AC-3 frames that hold those samples, and the
// AC-3 decodes. The encoder's delay is skipped at the start, so a frame
// starts where its first sample was in the source.
func TestPCMToAC3KeepsTheTimeline(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "track.wav")
	const rate, secs = 48000, 2
	data := make([]byte, rate*secs*4)
	for i := range rate * secs {
		v := int16(8000 * math.Sin(2*math.Pi*440*float64(i)/rate))
		binary.LittleEndian.PutUint16(data[4*i:], uint16(v))
		binary.LittleEndian.PutUint16(data[4*i+2:], uint16(v))
	}
	hdr := []byte("RIFF\x00\x00\x00\x00WAVEfmt \x10\x00\x00\x00\x01\x00\x02\x00")
	hdr = binary.LittleEndian.AppendUint32(hdr, rate)
	hdr = binary.LittleEndian.AppendUint32(hdr, rate*4)
	hdr = append(hdr, 4, 0, 16, 0)
	hdr = append(hdr, "data"...)
	hdr = binary.LittleEndian.AppendUint32(hdr, uint32(len(data)))
	binary.LittleEndian.PutUint32(hdr[4:], uint32(len(hdr)-8+len(data)))
	if err := os.WriteFile(path, append(hdr, data...), 0o600); err != nil {
		t.Fatal(err)
	}
	head := int64(len(hdr))
	e := extra{path: path, track: Track{ID: 4352, Type: "LPCM", StreamID: "A_LPCM"},
		sync: []mkv.SyncPoint{{Offset: head, At: 500 * time.Millisecond}, {Offset: head + rate*4, At: 1700 * time.Millisecond}}}
	r := NewRunner(CurrentGOOS, DefaultOptions(), nil)
	out, sync, _, err := r.transcodeAudio(context.Background(), e, mkv.WAV, "ac3")
	if err != nil {
		t.Fatal(err)
	}
	ms := func(d time.Duration) float64 { return float64(d) / float64(time.Millisecond) }
	if len(sync) != 2 {
		t.Fatalf("sync points %v, want 2", sync)
	}
	// The first frame starts with the source; the gap's frame is the first
	// whose first sample is past it (frame 32: sample 49152; stereo frames
	// are 1280 bytes at 320 kb/s).
	want := []struct {
		off int64
		at  float64
	}{{0, 500}, {32 * 1280, 1700 + 1152.0/48}}
	for i, w := range want {
		if sync[i].Offset != w.off || math.Abs(ms(sync[i].At)-w.at) > 0.05 {
			t.Errorf("sync point %d: %d at %.3f ms, want %d at %.3f ms", i, sync[i].Offset, ms(sync[i].At), w.off, w.at)
		}
	}
	f, err := os.Open(out) //nolint:gosec // test
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	a, err := mkv.NewAudioSource(f, mkv.AC3, false, "eng")
	if err != nil {
		t.Fatal(err)
	}
	a.SetSyncPoints(sync)
	if tr := a.Track(); tr.CodecID != "A_AC3" || tr.Channels != 2 || tr.SampleRate != 48000 {
		t.Errorf("track %+v, want AC-3 stereo at 48 kHz", tr)
	}
	n := 0
	for {
		if _, err := a.Next(); err != nil {
			break
		}
		n++
	}
	if n < 62 || a.Delay() == 0 || len(a.Gaps()) != 1 {
		t.Errorf("%d frames, delay %v, gaps %v", n, a.Delay(), a.Gaps())
	}
}

// A DTS track (5.1, as discs have it) codes as 5.1 AC-3 at 640 kb/s, from
// where the source starts.
func TestDTSToAC3(t *testing.T) {
	ff, err := LookPath("ffmpeg")
	if err != nil {
		t.Skip("no ffmpeg")
	}
	path := filepath.Join(t.TempDir(), "track.dts")
	cmd := exec.CommandContext(t.Context(), ff, "-v", "error", "-f", "lavfi", "-i", "sine=f=440:r=48000:d=2", //nolint:gosec // test
		"-af", "pan=5.1|c0=c0|c1=c0|c2=c0|c3=c0|c4=c0|c5=c0", "-c:a", "dca", "-strict", "-2", "-f", "dts", path)
	if msg, err := cmd.CombinedOutput(); err != nil {
		t.Skipf("making DTS: %v %s", err, msg)
	}
	e := extra{path: path, track: Track{ID: 4353, Type: "DTS", StreamID: "A_DTS"},
		sync: []mkv.SyncPoint{{Offset: 0, At: 300 * time.Millisecond}}}
	r := NewRunner(CurrentGOOS, DefaultOptions(), nil)
	out, sync, _, err := r.transcodeAudio(t.Context(), e, mkv.DTS, "ac3")
	if err != nil {
		t.Fatal(err)
	}
	if len(sync) != 1 || sync[0].Offset != 0 || (sync[0].At-300*time.Millisecond).Abs() > 100*time.Microsecond {
		t.Errorf("sync points %v, want one at 300 ms", sync)
	}
	f, err := os.Open(out) //nolint:gosec // test
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	a, err := mkv.NewAudioSource(f, mkv.AC3, false, "eng")
	if err != nil {
		t.Fatal(err)
	}
	if tr := a.Track(); tr.Channels != 6 {
		t.Errorf("%d channels, want 6", tr.Channels)
	}
}

// goertzel is the power of frequency hz in x (at 48 kHz).
func goertzel(x []float64, hz float64) float64 {
	w := 2 * math.Pi * hz / 48000
	c := 2 * math.Cos(w)
	var s1, s2 float64
	for _, v := range x {
		s1, s2 = v+c*s1-s2, s1
	}
	return (s1*s1 + s2*s2 - c*s1*s2) / float64(len(x)*len(x))
}

// 7.1 PCM at 96 kHz codes as 5.1 at 48: each channel's tone where it
// belongs, the sides and backs both in the surrounds.
func TestPCM71At96kHz(t *testing.T) {
	ff, err := LookPath("ffmpeg")
	if err != nil {
		t.Skip("no ffmpeg to decode with")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "71.wav")
	// FL FR FC LFE BL BR SL SR
	freqs := []float64{440, 660, 880, 50, 1100, 1320, 1540, 1760}
	const rate, n = 96000, 96000
	data := make([]byte, 0, n*8*3)
	for i := range n {
		for _, f := range freqs {
			v := int32(0.25 * math.Sin(2*math.Pi*f*float64(i)/rate) * (1 << 23))
			data = append(data, byte(v), byte(v>>8), byte(v>>16))
		}
	}
	hdr := wavHeader(8, rate, 24, wavMask(8, true), uint32(len(data))) //nolint:gosec // small
	if err := os.WriteFile(path, append(hdr, data...), 0o600); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "71.ac3")
	s, err := openPCM(path, mkv.WAV)
	if err != nil {
		t.Fatal(err)
	}
	c, err := codeAudio(s, "ac3", out)
	s.close()
	if err != nil {
		t.Fatal(err)
	}
	if c.kbps != 640 || c.delay != 0 {
		t.Errorf("%d kb/s, delay %d, want 640 and 0 (the encoder's and the decimator's skipped)", c.kbps, c.delay)
	}
	pcm, err := exec.CommandContext(t.Context(), ff, "-v", "error", "-err_detect", "crccheck", "-i", out, "-f", "f64le", "-c:a", "pcm_f64le", "-").Output() //nolint:gosec // test
	if err != nil {
		t.Fatal(err)
	}
	// ffmpeg's 5.1: L R C LFE Ls Rs.
	ch := make([][]float64, 6)
	for i := 0; i+48 <= len(pcm); i += 48 {
		for c := range 6 {
			ch[c] = append(ch[c], math.Float64frombits(binary.LittleEndian.Uint64(pcm[i+8*c:])))
		}
	}
	want := [][]float64{{440}, {660}, {880}, {50}, {1100, 1540}, {1320, 1760}}
	for c, fs := range want {
		x := ch[c][4800 : len(ch[c])-4800]
		for _, f := range fs {
			if p := goertzel(x, f); p < 1e-4 {
				t.Errorf("channel %d: no %g Hz (power %g)", c, f, p)
			}
		}
		for _, other := range freqs {
			if slices.Contains(fs, other) || c == 3 {
				continue
			}
			if p := goertzel(x, other); p > 1e-5 {
				t.Errorf("channel %d: %g Hz leaks in (power %g)", c, other, p)
			}
		}
	}
}

// TestDTSFileToAC3 codes the DTS in $BDTOOLS_DTS to AC-3 here and gives
// the SNR of each channel against ffmpeg's decoding of the DTS core.
func TestDTSFileToAC3(t *testing.T) {
	path := os.Getenv("BDTOOLS_DTS")
	if path == "" {
		t.Skip("BDTOOLS_DTS not set")
	}
	ff, err := LookPath("ffmpeg")
	if err != nil {
		t.Skip("no ffmpeg")
	}
	out := filepath.Join(t.TempDir(), "x.ac3")
	start := time.Now()
	ds, err := openPCM(path, mkv.DTS)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := codeAudio(ds, "ac3", out); err != nil {
		t.Fatal(err)
	}
	took := time.Since(start)
	dec := func(args ...string) [][]float64 {
		b, err := exec.CommandContext(t.Context(), ff, append([]string{"-v", "error"}, append(args, "-f", "f64le", "-c:a", "pcm_f64le", "-")...)...).Output() //nolint:gosec // test
		if err != nil {
			t.Fatal(err)
		}
		ch := make([][]float64, 6)
		for i := 0; i+48 <= len(b); i += 48 {
			for c := range 6 {
				ch[c] = append(ch[c], math.Float64frombits(binary.LittleEndian.Uint64(b[i+8*c:])))
			}
		}
		return ch
	}
	ref := dec("-core_only", "1", "-i", path, "-ac", "6")
	got := dec("-i", out)
	for c := range 6 {
		var s, n float64
		for k := 4800; k+256 < len(got[c]) && k < len(ref[c]); k++ {
			d := got[c][k+256] - ref[c][k]
			s += ref[c][k] * ref[c][k]
			n += d * d
		}
		t.Logf("channel %d: SNR %.1f dB (signal RMS %.5f, error RMS %.5f)", c, 10*math.Log10(s/n), math.Sqrt(s/float64(len(ref[c]))), math.Sqrt(n/float64(len(ref[c]))))
	}
	t.Logf("%.1f s of audio in %v", float64(len(ref[0]))/48000, took)
}

// Coded as AAC, a PCM track keeps its timeline too: the sync points fall
// on frame starts (ADTS headers), however long each frame is.
func TestPCMToAACKeepsTheTimeline(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "track.wav")
	const rate, secs = 48000, 2
	data := make([]byte, rate*secs*4)
	for i := range rate * secs {
		v := int16(8000 * math.Sin(2*math.Pi*440*float64(i)/rate))
		binary.LittleEndian.PutUint16(data[4*i:], uint16(v))
		binary.LittleEndian.PutUint16(data[4*i+2:], uint16(v))
	}
	hdr := wavHeader(2, rate, 16, wavMask(2, false), uint32(len(data))) //nolint:gosec // small
	if err := os.WriteFile(path, append(hdr, data...), 0o600); err != nil {
		t.Fatal(err)
	}
	head := int64(len(hdr))
	e := extra{path: path, track: Track{ID: 4352, Type: "LPCM", StreamID: "A_LPCM"},
		sync: []mkv.SyncPoint{{Offset: head, At: 500 * time.Millisecond}, {Offset: head + rate*4, At: 1700 * time.Millisecond}}}
	r := NewRunner(CurrentGOOS, DefaultOptions(), nil)
	out, sync, format, err := r.transcodeAudio(context.Background(), e, mkv.WAV, "aac")
	if err != nil {
		t.Fatal(err)
	}
	if format != mkv.AAC || len(sync) != 2 {
		t.Fatalf("format %v, sync %v", format, sync)
	}
	b, err := os.ReadFile(out) //nolint:gosec // test
	if err != nil {
		t.Fatal(err)
	}
	for _, sp := range sync {
		if sp.Offset+1 >= int64(len(b)) || b[sp.Offset] != 0xff || b[sp.Offset+1]&0xf6 != 0xf0 {
			t.Errorf("sync point at %d is no frame start", sp.Offset)
		}
	}
	if d := sync[0].At - 500*time.Millisecond; d < -time.Millisecond || d > time.Millisecond {
		t.Errorf("first point at %v, want 500 ms, the encoder's delay skipped", sync[0].At)
	}
}

// --audio-transcode aac codes an MP4 output's PCM track as AAC.
func TestRunnerTranscodesToAAC(t *testing.T) {
	ff, err := LookPath("ffmpeg")
	if err != nil {
		t.Skip("no ffmpeg to make the source")
	}
	work := t.TempDir()
	src := filepath.Join(work, "Source.mov")
	if out, err := exec.CommandContext(context.Background(), ff, "-v", "error", "-f", "lavfi", "-i", "testsrc2=s=320x240:r=24:d=2", //nolint:gosec // test
		"-f", "lavfi", "-i", "sine=f=440:r=48000:d=2", "-ac", "2", "-c:v", "libx264", "-c:a", "pcm_s16be", src).CombinedOutput(); err != nil {
		t.Skipf("making the source: %v %s", err, out)
	}
	o := DefaultOptions()
	o.Input, o.Output, o.TempDir = src, filepath.Join(work, "Out.mp4"), filepath.Join(work, "t")
	o.Encoder, o.Codec, o.BitDepth, o.CRF, o.AudioTranscode = EncoderBuiltin, CodecH265, 8, 26, "aac"
	if err := NewRunner(CurrentGOOS, o, nil).Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	probe, err := exec.CommandContext(context.Background(), "ffprobe", "-v", "error", "-select_streams", "a", //nolint:gosec // test
		"-show_entries", "stream=codec_name,channels", "-of", "csv=p=0", o.Output).Output()
	if err != nil || strings.TrimSpace(string(probe)) != "aac,2" {
		t.Fatalf("audio %q (%v)", probe, err)
	}
	cmd := exec.CommandContext(context.Background(), ff, "-v", "error", "-i", o.Output, "-f", "null", "-") //nolint:gosec // test
	if msg, err := cmd.CombinedOutput(); err != nil || len(msg) > 0 {
		t.Errorf("ffmpeg: %v %s", err, msg)
	}
}

// An AAC track at 44.1 kHz decodes here, comes to 48 kHz through the
// resampler, and codes as AC-3 that keeps its place on the timeline: its
// first frame where the source starts, the AC-3 encoder's delay and the
// resampler's skipped.
func TestAACToAC3(t *testing.T) {
	const rate, secs = 44100, 2
	enc, err := aac.NewEncoder(2, false, rate, 128)
	if err != nil {
		t.Fatal(err)
	}
	var stream []byte
	for f := 0; f < rate*secs/aac.FrameSamples; f++ {
		pcm := [][]float64{make([]float64, aac.FrameSamples), make([]float64, aac.FrameSamples)}
		for i := range aac.FrameSamples {
			v := 0.25 * math.Sin(2*math.Pi*440*float64(f*aac.FrameSamples+i)/rate)
			pcm[0][i], pcm[1][i] = v, v
		}
		fr, err := enc.EncodeFrame(pcm)
		if err != nil {
			t.Fatal(err)
		}
		stream = append(stream, fr...)
	}
	path := filepath.Join(t.TempDir(), "track.aac")
	if err := os.WriteFile(path, stream, 0o600); err != nil {
		t.Fatal(err)
	}
	// decoded here, at 48 kHz: the tone at its pitch and about its level
	s, err := openPCM(path, mkv.AAC)
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(s.speakers) != fmt.Sprint([]int{spkL, spkR}) || s.delay != mustResampler(t, rate).Delay() {
		t.Errorf("speakers %v, delay %d", s.speakers, s.delay)
	}
	var left []float64
	for {
		c, err := s.next()
		if err != nil {
			break
		}
		left = append(left, c[0]...)
	}
	crossings, peak := 0, 0.0
	mid := left[48000/2 : 48000*3/2]
	for i := 1; i < len(mid); i++ {
		if mid[i-1] < 0 && mid[i] >= 0 {
			crossings++
		}
		peak = max(peak, math.Abs(mid[i]))
	}
	if crossings < 438 || crossings > 442 || peak < 0.22 || peak > 0.28 {
		t.Errorf("a second of the decoded tone: %d cycles, peak %.3f, want 440 and 0.25", crossings, peak)
	}
	// coded as AC-3, timed from the source's start
	e := extra{path: path, track: Track{ID: 4354, Type: "AAC", StreamID: "A_AAC"},
		sync: []mkv.SyncPoint{{Offset: 0, At: 400 * time.Millisecond}}}
	r := NewRunner(CurrentGOOS, DefaultOptions(), nil)
	out, sync, format, err := r.transcodeAudio(t.Context(), e, mkv.AAC, "ac3")
	if err != nil {
		t.Fatal(err)
	}
	if format != mkv.AC3 || len(sync) != 1 || sync[0].Offset != 0 || (sync[0].At-400*time.Millisecond).Abs() > 50*time.Microsecond {
		t.Errorf("format %v, sync points %v, want one at 400 ms", format, sync)
	}
	f, err := os.Open(out) //nolint:gosec // test
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	a, err := mkv.NewAudioSource(f, mkv.AC3, false, "eng")
	if err != nil {
		t.Fatal(err)
	}
	if tr := a.Track(); tr.CodecID != "A_AC3" || tr.Channels != 2 || tr.SampleRate != 48000 {
		t.Errorf("track %+v, want AC-3 stereo at 48 kHz", tr)
	}
}

func mustResampler(t *testing.T, rate int) *resample.Resampler {
	t.Helper()
	r, err := resample.New(rate, 48000)
	if err != nil {
		t.Fatal(err)
	}
	return r
}
