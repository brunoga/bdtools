package mkv

import (
	"bufio"
	"encoding/binary"
	"errors"
	"io"
	"time"
)

// PGSSource reads a .sup file of Blu-ray subtitles. In such a file, each
// presentation graphics segment follows "PG" and its PTS and DTS. The
// source gives one frame for each display set. A display set is the
// segments from a presentation composition to its end segment, and its
// frame has the composition's time.
type PGSSource struct {
	r     *bufio.Reader
	track Track
}

// NewPGSSource reads a .sup file.
func NewPGSSource(r io.Reader, lang string) *PGSSource {
	return &PGSSource{r: bufio.NewReaderSize(r, 1<<18),
		track: Track{Type: TypeSubtitle, CodecID: "S_HDMV/PGS", Language: lang}}
}

// Track describes the track.
func (p *PGSSource) Track() Track { return p.track }

// SetName names the track.
func (p *PGSSource) SetName(n string) { p.track.Name = n }

// SetDefault marks the track the one a player picks among the subtitles.
func (p *PGSSource) SetDefault(d bool) { p.track.Default = d }

// SetForced marks the track forced: shown even with subtitles off, as for
// dialogue in another language.
func (p *PGSSource) SetForced(f bool) { p.track.Forced = f }

// Next returns the next display set.
func (p *PGSSource) Next() (Frame, error) {
	var (
		data  []byte
		pts   int64
		start bool
	)
	for {
		var h [13]byte
		if _, err := io.ReadFull(p.r, h[:]); err != nil {
			if start {
				return p.frame(pts, data), nil
			}
			return Frame{}, io.EOF
		}
		if h[0] != 'P' || h[1] != 'G' {
			return Frame{}, errors.New("mkv: not a .sup file")
		}
		size := int(binary.BigEndian.Uint16(h[11:]))
		seg := make([]byte, 3+size)
		copy(seg, h[10:])
		if _, err := io.ReadFull(p.r, seg[3:]); err != nil {
			return Frame{}, io.EOF
		}
		if !start {
			pts = int64(binary.BigEndian.Uint32(h[2:]))
			start = true
		}
		data = append(data, seg...)
		if h[10] == 0x80 { // end of display set
			return p.frame(pts, data), nil
		}
	}
}

func (p *PGSSource) frame(pts int64, data []byte) Frame {
	t := time.Duration(pts) * time.Second / 90000
	return Frame{PTS: t, Order: t, Keyframe: true, Data: data}
}
