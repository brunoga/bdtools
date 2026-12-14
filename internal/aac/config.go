package aac

import (
	"errors"
	"fmt"
)

// Rates are the sampling rates by sampling frequency index.
var Rates = [13]int{96000, 88200, 64000, 48000, 44100, 32000, 24000, 22050, 16000, 12000, 11025, 8000, 7350}

// Speaker is a decoded channel's place.
type Speaker int

// The speakers a stream's channels can be.
const (
	SpeakerC Speaker = iota
	SpeakerL
	SpeakerR
	SpeakerLs
	SpeakerRs
	SpeakerLb
	SpeakerRb
	SpeakerCs
	SpeakerLFE
)

func (s Speaker) String() string {
	return [...]string{"C", "L", "R", "Ls", "Rs", "Lb", "Rb", "Cs", "LFE"}[s]
}

// Config is a stream's configuration, from its AudioSpecificConfig or its
// ADTS header.
type Config struct {
	// Object is the audio object type. 2 is AAC-LC, the one decoded here.
	// 5 (SBR) and 29 (PS) are HE-AAC, whose core is AAC-LC.
	Object    int
	RateIndex int
	Rate      int
	// Channels is the channel configuration, 1 to 7. 0 means the
	// stream describes its channels in a program config element.
	Channels int
}

// ParseConfig reads an AudioSpecificConfig, as MP4 and Matroska carry it.
// For HE-AAC it gives the core's configuration, with Object 5 or 29.
func ParseConfig(asc []byte) (Config, error) {
	r := &bitReader{b: asc}
	var c Config
	object := func() int {
		o := int(r.u(5))
		if o == 31 {
			o = 32 + int(r.u(6))
		}
		return o
	}
	rate := func() (int, int) {
		i := int(r.u(4))
		if i == 15 {
			return i, int(r.u(24))
		}
		if i >= len(Rates) {
			return i, 0
		}
		return i, Rates[i]
	}
	c.Object = object()
	c.RateIndex, c.Rate = rate()
	c.Channels = int(r.u(4))
	if c.Object == 5 || c.Object == 29 {
		// the extension's rate, then the core's object type
		rate()
		core := object()
		if core != 2 {
			return c, fmt.Errorf("aac: HE-AAC over object type %d", core)
		}
	}
	if r.err != nil {
		return c, errors.New("aac: a short AudioSpecificConfig")
	}
	return c, c.check()
}

func (c Config) check() error {
	switch {
	case c.Object != 2 && c.Object != 5 && c.Object != 29:
		return fmt.Errorf("aac: audio object type %d (only AAC-LC is decoded)", c.Object)
	case c.RateIndex >= 12:
		return fmt.Errorf("aac: sampling frequency index %d", c.RateIndex)
	case c.Channels > 7:
		return fmt.Errorf("aac: channel configuration %d", c.Channels)
	}
	return nil
}

// ADTS is an ADTS frame's header.
type ADTS struct {
	Config
	HeaderLen int // 7, or 9 with a CRC
	FrameLen  int // the header included
	Blocks    int // raw data blocks in the frame
	CRC       bool
}

// ParseADTS reads the ADTS header at the start of b.
func ParseADTS(b []byte) (ADTS, error) {
	var h ADTS
	if len(b) < 7 || b[0] != 0xff || b[1]&0xf6 != 0xf0 {
		return h, errors.New("aac: no ADTS sync word")
	}
	r := &bitReader{b: b}
	r.u(12) // sync
	r.u(1)  // ID
	r.u(2)  // layer
	h.CRC = r.u(1) == 0
	h.Object = int(r.u(2)) + 1
	h.RateIndex = int(r.u(4))
	r.u(1) // private bit
	h.Channels = int(r.u(3))
	r.u(4) // original/copy, home, copyright bits
	h.FrameLen = int(r.u(13))
	r.u(11) // buffer fullness
	h.Blocks = int(r.u(2)) + 1
	h.HeaderLen = 7
	if h.CRC {
		h.HeaderLen = 9
	}
	if h.RateIndex < len(Rates) {
		h.Rate = Rates[h.RateIndex]
	}
	if h.FrameLen < h.HeaderLen {
		return h, errors.New("aac: an ADTS frame shorter than its header")
	}
	return h, h.check()
}

// bitReader reads bits most significant first. Reading past the end
// gives zeros and sets err.
type bitReader struct {
	b   []byte
	pos int // in bits
	err error
}

func (r *bitReader) u(n int) uint32 {
	var v uint32
	for range n {
		v <<= 1
		if r.pos>>3 >= len(r.b) {
			r.err = errors.New("aac: the data ends early")
			r.pos++
			continue
		}
		v |= uint32(r.b[r.pos>>3]>>(7-r.pos&7)) & 1
		r.pos++
	}
	return v
}

func (r *bitReader) bit() bool { return r.u(1) == 1 }

func (r *bitReader) align() { r.pos = (r.pos + 7) &^ 7 }
