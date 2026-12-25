// Package hdr reads and writes the metadata that HDR10 and HDR10+ video
// carries beside its pictures.
//
// There are two kinds. The static metadata describes the whole stream. It
// is the mastering display's colour volume, from SMPTE ST 2086, and the
// content light level, from CTA-861.3. The dynamic metadata of HDR10+
// describes each scene. It comes from SMPTE ST 2094-40, and it travels as
// an ITU-T T.35 message. This package passes HDR10+ metadata around as the
// payload of that message.
//
// HEVC carries the metadata in SEI messages, and AV1 carries it in
// metadata OBUs. The package reads it from HEVC and writes it for both.
package hdr

import (
	"bytes"
	"encoding/binary"
)

// Mastering is the mastering display's colour volume. Its values are in
// the units that the SEI message uses. Chromaticities are in steps of
// 0.00002, and luminance is in steps of 0.0001 cd/m².
type Mastering struct {
	// Primaries are green, blue and red (the SEI's order), each x then y.
	Primaries  [3][2]uint16
	WhitePoint [2]uint16
	MaxLuma    uint32
	MinLuma    uint32
}

// LightLevel is the content light level, in cd/m². MaxCLL is the
// brightest pixel, and MaxFALL is the brightest average of a frame.
type LightLevel struct {
	MaxCLL, MaxFALL uint16
}

// Static is a stream's static HDR metadata. A nil field means that the
// stream does not have that part.
type Static struct {
	Mastering *Mastering
	Light     *LightLevel
}

// Empty reports whether s has neither part.
func (s Static) Empty() bool { return s.Mastering == nil && s.Light == nil }

// SEI payload types.
const (
	seiT35       = 4
	seiMastering = 137
	seiLight     = 144
)

// hdr10PlusPrefix starts an ITU-T T.35 message carrying HDR10+ metadata:
// the United States' country code, Samsung's provider code, the oriented
// code 1 and application identifier 4.
var hdr10PlusPrefix = []byte{0xb5, 0x00, 0x3c, 0x00, 0x01, 0x04}

// IsHDR10Plus reports whether a T.35 payload is HDR10+ metadata.
func IsHDR10Plus(t35 []byte) bool { return bytes.HasPrefix(t35, hdr10PlusPrefix) }

// HEVCMetadata is the HDR metadata that an access unit's SEI messages
// carry.
type HEVCMetadata struct {
	Static Static
	// HDR10Plus is the T.35 payload of HDR10+ metadata for this picture,
	// nil when there is none.
	HDR10Plus []byte
}

// ParseHEVC reads the HDR metadata from the prefix SEI NAL units of an
// HEVC access unit in Annex B format, where each NAL unit starts with a
// start code.
func ParseHEVC(au []byte) HEVCMetadata {
	var md HEVCMetadata
	for _, nal := range annexB(au) {
		if len(nal) < 3 || nal[0]>>1&0x3f != 39 { // prefix SEI
			continue
		}
		messages(unescape(nal[2:]), func(typ int, p []byte) {
			switch typ {
			case seiMastering:
				if m, ok := parseMastering(p); ok {
					md.Static.Mastering = &m
				}
			case seiLight:
				if len(p) >= 4 {
					md.Static.Light = &LightLevel{binary.BigEndian.Uint16(p), binary.BigEndian.Uint16(p[2:])}
				}
			case seiT35:
				if IsHDR10Plus(p) {
					md.HDR10Plus = append([]byte(nil), p...)
				}
			}
		})
	}
	return md
}

func parseMastering(p []byte) (Mastering, bool) {
	if len(p) < 24 {
		return Mastering{}, false
	}
	var m Mastering
	for i := range 3 {
		m.Primaries[i] = [2]uint16{binary.BigEndian.Uint16(p[4*i:]), binary.BigEndian.Uint16(p[4*i+2:])}
	}
	m.WhitePoint = [2]uint16{binary.BigEndian.Uint16(p[12:]), binary.BigEndian.Uint16(p[14:])}
	m.MaxLuma, m.MinLuma = binary.BigEndian.Uint32(p[16:]), binary.BigEndian.Uint32(p[20:])
	return m, true
}

func (m Mastering) bytes() []byte {
	b := make([]byte, 24)
	for i, p := range m.Primaries {
		binary.BigEndian.PutUint16(b[4*i:], p[0])
		binary.BigEndian.PutUint16(b[4*i+2:], p[1])
	}
	binary.BigEndian.PutUint16(b[12:], m.WhitePoint[0])
	binary.BigEndian.PutUint16(b[14:], m.WhitePoint[1])
	binary.BigEndian.PutUint32(b[16:], m.MaxLuma)
	binary.BigEndian.PutUint32(b[20:], m.MinLuma)
	return b
}

// HEVCStaticSEI gives a prefix SEI NAL unit that carries the static
// metadata s. The NAL unit has no start code. HEVCStaticSEI gives nil if
// s is empty.
func HEVCStaticSEI(s Static) []byte {
	var msgs []byte
	if s.Mastering != nil {
		msgs = appendMessage(msgs, seiMastering, s.Mastering.bytes())
	}
	if s.Light != nil {
		l := make([]byte, 4)
		binary.BigEndian.PutUint16(l, s.Light.MaxCLL)
		binary.BigEndian.PutUint16(l[2:], s.Light.MaxFALL)
		msgs = appendMessage(msgs, seiLight, l)
	}
	if msgs == nil {
		return nil
	}
	return hevcSEINAL(msgs)
}

// HEVCT35SEI gives a prefix SEI NAL unit, without a start code, that
// carries a T.35 payload, such as HDR10+ metadata.
func HEVCT35SEI(t35 []byte) []byte {
	return hevcSEINAL(appendMessage(nil, seiT35, t35))
}

func hevcSEINAL(msgs []byte) []byte {
	rbsp := append(msgs, 0x80) // rbsp_trailing_bits
	return append([]byte{39 << 1, 1}, escape(rbsp)...)
}

func appendMessage(b []byte, typ int, p []byte) []byte {
	for ; typ >= 255; typ -= 255 {
		b = append(b, 0xff)
	}
	b = append(b, byte(typ))
	n := len(p)
	for ; n >= 255; n -= 255 {
		b = append(b, 0xff)
	}
	return append(append(b, byte(n)), p...)
}

// messages calls each with every SEI message of an RBSP.
func messages(b []byte, each func(typ int, payload []byte)) {
	for len(b) > 1 { // the last byte is rbsp_trailing_bits
		typ, size := 0, 0
		for len(b) > 0 && b[0] == 0xff {
			typ += 255
			b = b[1:]
		}
		if len(b) == 0 {
			return
		}
		typ += int(b[0])
		b = b[1:]
		for len(b) > 0 && b[0] == 0xff {
			size += 255
			b = b[1:]
		}
		if len(b) == 0 {
			return
		}
		size += int(b[0])
		b = b[1:]
		if size > len(b) {
			return
		}
		each(typ, b[:size])
		b = b[size:]
	}
}

// annexB splits an Annex B stream into NAL units (without start codes).
func annexB(b []byte) [][]byte {
	var nals [][]byte
	start := -1
	for i := 0; i+2 < len(b); i++ {
		if b[i] == 0 && b[i+1] == 0 && b[i+2] == 1 {
			if start >= 0 {
				end := i
				if end > start && b[end-1] == 0 {
					end--
				}
				nals = append(nals, b[start:end])
			}
			start = i + 3
			i += 2
		}
	}
	if start >= 0 && start < len(b) {
		nals = append(nals, b[start:])
	}
	return nals
}

// unescape removes emulation prevention bytes.
func unescape(b []byte) []byte {
	if !bytes.Contains(b, []byte{0, 0, 3}) {
		return b
	}
	out := make([]byte, 0, len(b))
	zeros := 0
	for _, c := range b {
		if zeros >= 2 && c == 3 {
			zeros = 0
			continue
		}
		if c == 0 {
			zeros++
		} else {
			zeros = 0
		}
		out = append(out, c)
	}
	return out
}

// escape inserts emulation prevention bytes.
func escape(b []byte) []byte {
	out := make([]byte, 0, len(b)+len(b)/64)
	zeros := 0
	for _, c := range b {
		if zeros >= 2 && c <= 3 {
			out = append(out, 3)
			zeros = 0
		}
		if c == 0 {
			zeros++
		} else {
			zeros = 0
		}
		out = append(out, c)
	}
	return out
}

// AV1 metadata OBU types.
const (
	av1MetaCLL  = 1
	av1MetaMDCV = 2
	av1MetaT35  = 4
)

// AV1StaticOBUs gives the metadata OBUs that carry the static metadata
// s, one after the other.
func AV1StaticOBUs(s Static) []byte {
	var out []byte
	if s.Light != nil {
		p := make([]byte, 4)
		binary.BigEndian.PutUint16(p, s.Light.MaxCLL)
		binary.BigEndian.PutUint16(p[2:], s.Light.MaxFALL)
		out = append(out, av1MetadataOBU(av1MetaCLL, p)...)
	}
	if s.Mastering != nil {
		// AV1 orders the primaries red, green, blue, gives chromaticities in
		// 0.16 fixed point (the SEI in 0.00002), and luminance in 24.8 (max)
		// and 18.14 (min) fixed point (the SEI in 0.0001 cd/m²).
		m := s.Mastering
		p := make([]byte, 24)
		xy := func(v uint16) uint16 { return uint16(min(65535, (uint32(v)*65536+25000)/50000)) } //nolint:gosec // clamped
		for i, src := range []int{2, 0, 1} {
			binary.BigEndian.PutUint16(p[4*i:], xy(m.Primaries[src][0]))
			binary.BigEndian.PutUint16(p[4*i+2:], xy(m.Primaries[src][1]))
		}
		binary.BigEndian.PutUint16(p[12:], xy(m.WhitePoint[0]))
		binary.BigEndian.PutUint16(p[14:], xy(m.WhitePoint[1]))
		binary.BigEndian.PutUint32(p[16:], uint32(uint64(m.MaxLuma)*256/10000))   //nolint:gosec // in range
		binary.BigEndian.PutUint32(p[20:], uint32(uint64(m.MinLuma)*16384/10000)) //nolint:gosec // in range
		out = append(out, av1MetadataOBU(av1MetaMDCV, p)...)
	}
	return out
}

// AV1T35OBU gives a metadata OBU that carries a T.35 payload, such as
// HDR10+ metadata.
func AV1T35OBU(t35 []byte) []byte { return av1MetadataOBU(av1MetaT35, t35) }

func av1MetadataOBU(typ byte, payload []byte) []byte {
	body := append([]byte{typ}, payload...) // metadata_type, a leb128 below 128
	body = append(body, 0x80)               // trailing bits
	out := []byte{5<<3 | 2}                 // OBU_METADATA, has_size_field
	n := len(body)
	for {
		c := byte(n & 0x7f)
		n >>= 7
		if n == 0 {
			out = append(out, c)
			break
		}
		out = append(out, c|0x80)
	}
	return append(out, body...)
}

// HDR10PlusPeak gives how bright a scene's brightest pixels are, in
// cd/m², as its HDR10+ metadata says. t35 is the T.35 payload. The value
// is the largest maxscl of the first window. ok is false when the payload
// does not give it.
func HDR10PlusPeak(t35 []byte) (nits float64, ok bool) {
	if !IsHDR10Plus(t35) {
		return 0, false
	}
	r := &bitReader{b: t35[len(hdr10PlusPrefix):]}
	r.u(8) // application_version
	windows := int(r.u(2))
	for range windows - 1 {
		// window_upper_left_corner_x, y, lower_right x, y (16 each), centre
		// x, y (16), rotation angle (8), semimajor, semiminor (16), axes
		// (16), overlap process option (1).
		r.u(16 * 4)
		r.u(16 * 2)
		r.u(8)
		r.u(16 * 3)
		r.u(1)
	}
	r.u(27)          // targeted_system_display_maximum_luminance
	if r.u(1) == 1 { // targeted_system_display_actual_peak_luminance_flag
		rows, cols := int(r.u(5)), int(r.u(5))
		r.u(4 * rows * cols)
	}
	var peak uint64
	for range 3 {
		peak = max(peak, r.u(17))
	}
	if r.err || peak == 0 {
		return 0, false
	}
	return float64(peak) / 10, true
}

// bitReader reads bits, most significant first.
type bitReader struct {
	b   []byte
	pos int
	err bool
}

func (r *bitReader) u(n int) uint64 {
	var v uint64
	for range n {
		if r.pos >= 8*len(r.b) {
			r.err = true
			return 0
		}
		v = v<<1 | uint64(r.b[r.pos>>3]>>(7-r.pos&7)&1)
		r.pos++
	}
	return v
}
