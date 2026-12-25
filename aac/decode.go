package aac

import (
	"errors"
	"fmt"
)

// Decoding AAC-LC (ISO/IEC 14496-3, 4.5 and 4.6): a frame's raw data
// block holds its channels' syntactic elements. Each channel's spectrum
// is read from Huffman-coded sections, scaled by its scale factors,
// shaped by the stereo tools and TNS, and turned back into samples by an
// inverse MDCT with overlap-add. HE-AAC's SBR and PS are not decoded:
// such a stream gives its AAC-LC core, at half the rate's bandwidth.

// The syntactic elements' ids.
const (
	idCCE = 2
	idDSE = 4
	idPCE = 5
	idFIL = 6
)

// The window sequences.
const (
	onlyLong = iota
	longStart
	eightShort
	longStop
)

// The special code books.
const (
	zeroHCB       = 0
	noiseHCB      = 13
	intensityHCB2 = 14
	intensityHCB  = 15
)

// slot is a channel element the decoder expects: its type, its instance
// tag (-1: any) and the speakers of its channels.
type slot struct {
	typ, tag int
	spk      []Speaker
}

// The elements of each channel configuration, in their order.
var configSlots = [8][]slot{
	1: {{idSCE, -1, []Speaker{SpeakerC}}},
	2: {{idCPE, -1, []Speaker{SpeakerL, SpeakerR}}},
	3: {{idSCE, -1, []Speaker{SpeakerC}}, {idCPE, -1, []Speaker{SpeakerL, SpeakerR}}},
	4: {{idSCE, -1, []Speaker{SpeakerC}}, {idCPE, -1, []Speaker{SpeakerL, SpeakerR}}, {idSCE, -1, []Speaker{SpeakerCs}}},
	5: {{idSCE, -1, []Speaker{SpeakerC}}, {idCPE, -1, []Speaker{SpeakerL, SpeakerR}}, {idCPE, -1, []Speaker{SpeakerLs, SpeakerRs}}},
	6: {{idSCE, -1, []Speaker{SpeakerC}}, {idCPE, -1, []Speaker{SpeakerL, SpeakerR}}, {idCPE, -1, []Speaker{SpeakerLs, SpeakerRs}},
		{idLFE, -1, []Speaker{SpeakerLFE}}},
	7: {{idSCE, -1, []Speaker{SpeakerC}}, {idCPE, -1, []Speaker{SpeakerL, SpeakerR}}, {idCPE, -1, []Speaker{SpeakerLs, SpeakerRs}},
		{idCPE, -1, []Speaker{SpeakerLb, SpeakerRb}}, {idLFE, -1, []Speaker{SpeakerLFE}}},
}

// Decoder decodes an AAC-LC stream one frame at a time. It keeps state
// from one frame to the next, so give it the frames in order. A Decoder
// must be used from one goroutine.
type Decoder struct {
	cfg      Config
	slots    []slot
	speakers []Speaker
	out      []int // each slot's first output channel
	chans    []*channel
	fb       *filterbank
	rng      uint32
	sbr      bool
	// seen counts the window sequences and shapes read, and used the
	// bands each tool worked on, for the tests.
	seen [4][2]int
	used struct{ ms, is, pns, tns, pulse int }
}

// channel is an output channel's state between frames.
type channel struct {
	overlap [1024]float64
	shape   int // the window shape of the frame before
}

// NewDecoder makes a Decoder for a stream with the configuration c. Use
// ParseConfig or ParseADTS to get c. A stream with channel configuration
// 0 describes its channels in a program config element, and the decoder
// reads it from the first frame.
func NewDecoder(c Config) (*Decoder, error) {
	if err := c.check(); err != nil {
		return nil, err
	}
	trees()
	d := &Decoder{cfg: c, fb: newFilterbank(), rng: 0x1f2e3d4c}
	if c.Channels > 0 {
		d.setSlots(configSlots[c.Channels])
	}
	return d, nil
}

func (d *Decoder) setSlots(s []slot) {
	d.slots = s
	d.speakers, d.out, d.chans = nil, nil, nil
	for _, sl := range s {
		d.out = append(d.out, len(d.speakers))
		d.speakers = append(d.speakers, sl.spk...)
		for range sl.spk {
			d.chans = append(d.chans, &channel{})
		}
	}
}

// Speakers gives the speaker of each decoded channel, in the order that
// Decode gives the channels. For a stream whose channels a program config
// element describes, the speakers are known only after the first frame.
func (d *Decoder) Speakers() []Speaker { return d.speakers }

// SBR reports whether the stream has turned out to carry SBR data, which
// means that it is HE-AAC. The decoder then gives only the AAC-LC core.
func (d *Decoder) SBR() bool { return d.sbr }

// Rate gives the stream's sampling rate in Hz.
func (d *Decoder) Rate() int { return d.cfg.Rate }

// DecodeADTS decodes one ADTS frame, header included. It gives 1024
// samples of each channel for each raw data block in the frame. The
// samples are in the range from -1 to 1.
func (d *Decoder) DecodeADTS(frame []byte) ([][]float32, error) {
	h, err := ParseADTS(frame)
	if err != nil {
		return nil, err
	}
	if h.FrameLen > len(frame) {
		return nil, errors.New("aac: an ADTS frame cut short")
	}
	data := frame[h.HeaderLen:h.FrameLen]
	if h.Blocks == 1 {
		return d.Decode(data)
	}
	// several blocks: their positions, then each with its CRC when the
	// frame has CRCs
	r := &bitReader{b: frame[7:h.FrameLen]}
	starts := []int{0}
	if h.CRC {
		if 7+2*h.Blocks > h.FrameLen {
			return nil, errors.New("aac: an ADTS frame shorter than its block positions")
		}
		for range h.Blocks - 1 {
			starts = append(starts, int(r.u(16)))
		}
		r.u(16)
		data = frame[7+2*h.Blocks : h.FrameLen]
		for _, s := range starts {
			if s >= len(data) {
				return nil, errors.New("aac: an ADTS block past its frame")
			}
		}
	}
	var out [][]float32
	for b := range h.Blocks {
		blk := data
		if h.CRC && b < len(starts) {
			blk = data[starts[b]:]
		}
		pcm, n, err := d.decode(blk)
		if err != nil {
			return nil, err
		}
		if !h.CRC {
			data = data[n:]
		}
		if out == nil {
			out = pcm
			continue
		}
		for c := range out {
			out[c] = append(out[c], pcm[c]...)
		}
	}
	return out, nil
}

// Decode decodes one raw data block, which is a frame without an ADTS
// header, as MP4 and Matroska files store it. It gives 1024 samples of
// each channel, in the range from -1 to 1.
func (d *Decoder) Decode(raw []byte) ([][]float32, error) {
	pcm, _, err := d.decode(raw)
	return pcm, err
}

// decode decodes a raw data block, and gives how many bytes it took.
func (d *Decoder) decode(raw []byte) ([][]float32, int, error) {
	r := &bitReader{b: raw}
	type found struct {
		slot int
		ics  []*ics
		ms   *msData
	}
	var got []found
	counts := map[int]int{} // elements of each type seen, for configs without tags
	for {
		id := int(r.u(3))
		if r.err != nil {
			return nil, 0, r.err
		}
		if id == idEND {
			break
		}
		switch id {
		case idSCE, idLFE, idCPE:
			tag := int(r.u(4))
			s := d.slotFor(id, tag, counts[id])
			counts[id]++
			var f found
			var err error
			if id == idCPE {
				f.ics, f.ms, err = d.readCPE(r)
			} else {
				var c *ics
				c, err = d.readICS(r, nil)
				f.ics = []*ics{c}
			}
			if err != nil {
				return nil, 0, err
			}
			if s < 0 {
				continue // not a channel of the configuration
			}
			f.slot = s
			got = append(got, f)
		case idCCE:
			return nil, 0, errors.New("aac: a coupling channel element (not decoded)")
		case idDSE:
			r.u(4) // tag
			align := r.bit()
			n := int(r.u(8))
			if n == 255 {
				n += int(r.u(8))
			}
			if align {
				r.align()
			}
			r.pos += 8 * n
		case idPCE:
			s, err := readPCE(r)
			if err != nil {
				return nil, 0, err
			}
			if d.cfg.Channels == 0 && d.slots == nil {
				d.setSlots(s)
			}
		case idFIL:
			n := int(r.u(4))
			if n == 15 {
				n += int(r.u(8)) - 1
			}
			if n > 0 {
				ext := r.u(4) // the extension's type, in the first byte's high bits
				if ext == 13 || ext == 14 {
					d.sbr = true
				}
				r.pos += 8*n - 4
			}
		}
		if r.err != nil {
			return nil, 0, r.err
		}
	}
	if d.slots == nil {
		return nil, 0, errors.New("aac: no channel configuration (no program config element yet)")
	}
	out := make([][]float32, len(d.speakers))
	for i := range out {
		out[i] = make([]float32, 1024)
	}
	for _, f := range got {
		base := d.out[f.slot]
		d.tools(f.ics, f.ms)
		for i, c := range f.ics {
			ch := d.chans[base+i]
			d.fb.synthesize(c, ch, out[base+i])
		}
	}
	r.align()
	return out, r.pos / 8, nil
}

// slotFor is the configuration's slot an element fills: by its instance
// tag when the configuration has tags, else the n-th of its type.
func (d *Decoder) slotFor(typ, tag, n int) int {
	k := 0
	for i, s := range d.slots {
		if s.typ != typ {
			continue
		}
		if s.tag >= 0 {
			if s.tag == tag {
				return i
			}
			continue
		}
		if k == n {
			return i
		}
		k++
	}
	return -1
}

// readPCE reads a program config element's channels as slots: the
// front elements first (a single one is the centre, the first pair left
// and right), then the side, the back and the LFE.
func readPCE(r *bitReader) ([]slot, error) {
	r.u(4) // tag
	r.u(2) // object type
	r.u(4) // rate index
	nFront, nSide, nBack := int(r.u(4)), int(r.u(4)), int(r.u(4))
	nLFE, nAssoc, nCC := int(r.u(2)), int(r.u(3)), int(r.u(4))
	if r.bit() {
		r.u(4) // mono mixdown
	}
	if r.bit() {
		r.u(4) // stereo mixdown
	}
	if r.bit() {
		r.u(3) // matrix mixdown
	}
	var s []slot
	pairs := func(n int, single Speaker, pair [][]Speaker) {
		p := 0
		for range n {
			cpe := r.bit()
			tag := int(r.u(4))
			if cpe {
				spk := pair[min(p, len(pair)-1)]
				p++
				s = append(s, slot{idCPE, tag, spk})
			} else {
				s = append(s, slot{idSCE, tag, []Speaker{single}})
			}
		}
	}
	pairs(nFront, SpeakerC, [][]Speaker{{SpeakerL, SpeakerR}, {SpeakerL, SpeakerR}})
	pairs(nSide, SpeakerCs, [][]Speaker{{SpeakerLs, SpeakerRs}})
	back := [][]Speaker{{SpeakerLs, SpeakerRs}}
	if nSide > 0 {
		back = [][]Speaker{{SpeakerLb, SpeakerRb}}
	}
	pairs(nBack, SpeakerCs, back)
	for range nLFE {
		s = append(s, slot{idLFE, int(r.u(4)), []Speaker{SpeakerLFE}})
	}
	r.pos += nAssoc * 4
	r.pos += nCC * 5
	r.align()
	n := int(r.u(8))
	r.pos += 8 * n // comment
	if r.err != nil {
		return nil, r.err
	}
	if len(s) == 0 {
		return nil, errors.New("aac: a program config element with no channels")
	}
	return s, nil
}

// icsInfo is a channel's (or a pair's common) window and bands.
type icsInfo struct {
	seq, shape int
	maxSfb     int
	groups     int
	groupLen   [8]int
	windows    int
	swb        []uint16 // the band offsets of a window
	numSwb     int      // the bands of a window at this rate
}

// ics is a channel's frame as read: its window, its bands' code books and
// scales, and its coefficients (a short window's at 128 w).
type ics struct {
	info       icsInfo
	globalGain int
	cb         [8][64]uint8
	sf         [8][64]int // the scale factor, the intensity position or the noise energy, by the band's book
	quant      [1024]int32
	coef       [1024]float64
	tns        tnsData
}

// msData is a pair's mid/side mask.
type msData struct {
	present int // 0 none, 1 by band, 2 all
	used    [8][64]bool
}

func (d *Decoder) readICSInfo(r *bitReader, in *icsInfo) error {
	if r.bit() {
		return errors.New("aac: ics_reserved_bit set")
	}
	in.seq = int(r.u(2))
	in.shape = int(r.u(1))
	d.seen[in.seq][in.shape]++
	ri := d.cfg.RateIndex
	if in.seq == eightShort {
		in.maxSfb = int(r.u(4))
		grouping := r.u(7)
		in.windows, in.groups = 8, 1
		in.groupLen = [8]int{1}
		for w := 1; w < 8; w++ {
			if grouping>>(7-w)&1 == 1 {
				in.groupLen[in.groups-1]++
			} else {
				in.groupLen[in.groups] = 1
				in.groups++
			}
		}
		in.swb = swbShort[ri]
	} else {
		in.maxSfb = int(r.u(6))
		if r.bit() {
			return errors.New("aac: prediction data (AAC Main or LTP, not decoded)")
		}
		in.windows, in.groups = 1, 1
		in.groupLen = [8]int{1}
		in.swb = swbLong[ri]
	}
	in.numSwb = len(in.swb) - 1
	if in.maxSfb > in.numSwb {
		return fmt.Errorf("aac: max_sfb %d of %d bands", in.maxSfb, in.numSwb)
	}
	return r.err
}

func (d *Decoder) readCPE(r *bitReader) ([]*ics, *msData, error) {
	var info icsInfo
	common := r.bit()
	ms := &msData{}
	if common {
		if err := d.readICSInfo(r, &info); err != nil {
			return nil, nil, err
		}
		ms.present = int(r.u(2))
		switch ms.present {
		case 1:
			for g := range info.groups {
				for b := range info.maxSfb {
					ms.used[g][b] = r.bit()
				}
			}
		case 3:
			return nil, nil, errors.New("aac: ms_mask_present 3")
		}
	}
	var in *icsInfo
	if common {
		in = &info
	}
	a, err := d.readICS(r, in)
	if err != nil {
		return nil, nil, err
	}
	b, err := d.readICS(r, in)
	if err != nil {
		return nil, nil, err
	}
	if !common {
		ms = nil
	}
	return []*ics{a, b}, ms, nil
}

// readICS reads an individual channel stream; common is a pair's shared
// window (nil: the channel's own follows).
func (d *Decoder) readICS(r *bitReader, common *icsInfo) (*ics, error) {
	c := &ics{}
	c.globalGain = int(r.u(8))
	if common != nil {
		c.info = *common
	} else if err := d.readICSInfo(r, &c.info); err != nil {
		return nil, err
	}
	in := &c.info
	// sections: each a code book over a run of bands
	bitsLen, esc := 5, uint32(31)
	if in.seq == eightShort {
		bitsLen, esc = 3, 7
	}
	for g := range in.groups {
		for k := 0; k < in.maxSfb; {
			cb := int(r.u(4))
			if cb == 12 {
				return nil, errors.New("aac: code book 12")
			}
			n := 0
			for {
				v := r.u(bitsLen)
				n += int(v)
				if v != esc || r.err != nil {
					break
				}
			}
			if k+n > in.maxSfb || r.err != nil {
				return nil, errors.New("aac: a section past max_sfb")
			}
			for range n {
				c.cb[g][k] = uint8(cb)
				k++
			}
		}
	}
	// scale factors, intensity positions and noise energies, each by
	// differences from the one before of its kind
	sf, is, noise := c.globalGain, 0, c.globalGain-90
	firstNoise := true
	for g := range in.groups {
		for b := range in.maxSfb {
			switch cb := c.cb[g][b]; cb {
			case zeroHCB:
			case intensityHCB, intensityHCB2:
				v, err := sfTree.read(r)
				if err != nil {
					return nil, err
				}
				is += v - 60
				c.sf[g][b] = is
			case noiseHCB:
				if firstNoise {
					noise += int(r.u(9)) - 256
					firstNoise = false
				} else {
					v, err := sfTree.read(r)
					if err != nil {
						return nil, err
					}
					noise += v - 60
				}
				c.sf[g][b] = noise
			default:
				v, err := sfTree.read(r)
				if err != nil {
					return nil, err
				}
				sf += v - 60
				if sf < 0 || sf > 255 {
					return nil, fmt.Errorf("aac: scale factor %d", sf)
				}
				c.sf[g][b] = sf
			}
		}
	}
	// pulses, added to a long window's quantized values
	var pul struct {
		n, start   int
		offs, amps [4]int
	}
	if r.bit() {
		if in.seq == eightShort {
			return nil, errors.New("aac: pulse data in a short window")
		}
		d.used.pulse++
		pul.n = int(r.u(2)) + 1
		pul.start = int(r.u(6))
		for i := range pul.n {
			pul.offs[i] = int(r.u(5))
			pul.amps[i] = int(r.u(4))
		}
	}
	if r.bit() {
		if err := c.tns.read(r, in); err != nil {
			return nil, err
		}
	}
	if r.bit() {
		return nil, errors.New("aac: gain control data (AAC SSR, not decoded)")
	}
	// the spectral data: within a band of a group, its windows one after
	// the other (a long window is window 0)
	var q [4]int
	for g, w0 := 0, 0; g < in.groups; g++ {
		glen := in.groupLen[g]
		for b := range in.maxSfb {
			cb := int(c.cb[g][b])
			if cb == zeroHCB || cb >= noiseHCB {
				continue
			}
			lo, width := int(in.swb[b]), int(in.swb[b+1]-in.swb[b])
			dim := bookDim[cb]
			for p := 0; p < glen*width; p += dim {
				if err := readTuple(r, cb, q[:dim]); err != nil {
					return nil, err
				}
				for i := range dim {
					w, k := w0+(p+i)/width, lo+(p+i)%width
					c.quant[w*128+k] = int32(q[i])
				}
			}
		}
		w0 += glen
	}
	if pul.n > 0 {
		if pul.start >= in.numSwb {
			return nil, errors.New("aac: pulse_start_sfb past the bands")
		}
		k := int(in.swb[pul.start])
		for i := range pul.n {
			k += pul.offs[i]
			if k >= 1024 {
				return nil, errors.New("aac: a pulse past the spectrum")
			}
			if c.quant[k] > 0 {
				c.quant[k] += int32(pul.amps[i])
			} else {
				c.quant[k] -= int32(pul.amps[i])
			}
		}
	}
	return c, r.err
}
