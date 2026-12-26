package mp4

import (
	"bytes"
	"encoding/binary"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/brunoga/bdtools/aac"
	"github.com/brunoga/bdtools/mkv"
)

// aacSource gives one second of a stereo tone, coded by package aac, as
// raw AAC frames.
type aacSource struct {
	frames  [][]byte
	asc     []byte
	priming int
	n       int
}

func newAACSource(t *testing.T, priming int) *aacSource {
	t.Helper()
	enc, err := aac.NewEncoder(2, false, 48000, 128)
	if err != nil {
		t.Fatal(err)
	}
	s := &aacSource{asc: enc.Config(), priming: priming}
	pcm := [][]float64{make([]float64, aac.FrameSamples), make([]float64, aac.FrameSamples)}
	for n := 0; n < 48000; n += aac.FrameSamples {
		for i := range aac.FrameSamples {
			v := 0.5 * math.Sin(2*math.Pi*440*float64(n+i)/48000)
			pcm[0][i], pcm[1][i] = v, v
		}
		f, err := enc.EncodeFrame(pcm)
		if err != nil {
			t.Fatal(err)
		}
		h, err := aac.ParseADTS(f)
		if err != nil {
			t.Fatal(err)
		}
		s.frames = append(s.frames, f[h.HeaderLen:])
	}
	return s
}

func (s *aacSource) Track() mkv.Track {
	return mkv.Track{Type: mkv.TypeAudio, CodecID: "A_AAC", CodecPrivate: s.asc,
		SampleRate: 48000, Channels: 2, Language: "eng", Priming: s.priming}
}

func (s *aacSource) Next() (mkv.Frame, error) {
	if s.n == len(s.frames) {
		return mkv.Frame{}, io.EOF
	}
	at := time.Duration(s.n) * time.Second * aac.FrameSamples / 48000
	f := mkv.Frame{PTS: at, Order: at, Keyframe: true, Data: s.frames[s.n]}
	s.n++
	return f, nil
}

// audioEdit gives the media time of the last edit list entry in the file,
// which is the audio track's, because the audio track comes last.
func audioEdit(t *testing.T, b []byte) int64 {
	t.Helper()
	i := bytes.LastIndex(b, []byte("elst"))
	if i < 0 {
		t.Fatal("no elst box")
	}
	e := b[i+4:] // version and flags, then the entry count
	if e[0] != 1 {
		t.Fatalf("elst version %d", e[0])
	}
	n := int(binary.BigEndian.Uint32(e[4:]))
	last := e[8+(n-1)*20:]
	return int64(binary.BigEndian.Uint64(last[8:]))
}

// TestAACPriming muxes AAC with and without the encoder's priming, and
// checkRollGroup checks that a track with priming has the roll group that
// Apple's players need before they use the edit list, with the same bytes
// that ffmpeg writes, and that a track without priming has none.
func checkRollGroup(t *testing.T, b []byte, priming, frames int) {
	t.Helper()
	sgpd := []byte{0, 0, 0, 0x1a, 's', 'g', 'p', 'd', 1, 0, 0, 0, 'r', 'o', 'l', 'l',
		0, 0, 0, 2, 0, 0, 0, 1, 0xff, 0xff}
	sbgp := []byte{0, 0, 0, 0x1c, 's', 'b', 'g', 'p', 0, 0, 0, 0, 'r', 'o', 'l', 'l',
		0, 0, 0, 1, 0, 0, 0, byte(frames), 0, 0, 0, 1}
	for _, want := range [][]byte{sgpd, sbgp} {
		has := bytes.Contains(b, want)
		if has != (priming > 0) {
			t.Errorf("priming %d: has %s box %v", priming, want[4:8], has)
		}
	}
}

// checks that the audio's edit list skips the priming, and that ffmpeg,
// which follows the edit list, decodes that many samples fewer.
func TestAACPriming(t *testing.T) {
	for _, priming := range []int{0, aac.Delay} {
		f, err := os.Open("../mkv/testdata/mvhevc.hevc")
		if err != nil {
			t.Fatal(err)
		}
		v, err := mkv.NewVideoSource(f, mkv.HEVC, 24000, 1001, 0)
		if err != nil {
			t.Fatal(err)
		}
		src := newAACSource(t, priming)
		out := filepath.Join(t.TempDir(), "aac.mp4")
		of, err := os.Create(out)
		if err != nil {
			t.Fatal(err)
		}
		err = Mux(of, []mkv.Source{v, src}, Options{FPSNum: 24000, FPSDen: 1001})
		_ = of.Close()
		_ = f.Close()
		if err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		if got := audioEdit(t, b); got != int64(priming) {
			t.Errorf("priming %d: the audio's edit starts at %d", priming, got)
		}
		checkRollGroup(t, b, priming, len(src.frames))
		ff, err := exec.LookPath("ffmpeg")
		if err != nil {
			continue
		}
		dec, err := exec.CommandContext(t.Context(), ff, "-v", "error", "-i", out, "-map", "0:a", "-f", "s16le", "-").Output() //nolint:gosec // test
		if err != nil {
			t.Fatalf("ffmpeg: %v", err)
		}
		all := len(src.frames) * aac.FrameSamples
		if got := len(dec) / 4; got != all-priming {
			t.Errorf("priming %d: ffmpeg decodes %d samples, want %d", priming, got, all-priming)
		}
	}
}
