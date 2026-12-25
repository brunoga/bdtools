// Package gpu drives hardware video encoders and decoders through their
// system libraries. It supports NVENC and NVDEC, which come with NVIDIA's
// driver, VAAPI, which Mesa and Intel's media driver provide on Linux,
// VideoToolbox on macOS, and Media Foundation on Windows. The package loads
// these libraries at run time, so it needs neither cgo nor ffmpeg.
//
// Each encoder takes NV12 pictures, or P010 pictures for 10 bits. It writes
// an Annex B H.264 or HEVC stream, or an AV1 stream of OBUs in the low-
// overhead format, where each OBU carries its size. Each decoder takes a
// compressed stream and gives back pictures in the same layouts.
//
// Open starts an encoder, and OpenDecoder starts a decoder. Both return an
// error that wraps ErrUnavailable or ErrDecodeUnavailable when the library
// or the device is not there, so a program can try one kind after another.
package gpu

import (
	"errors"
	"fmt"
	"io"
	"math"
)

// Codec is the output codec.
type Codec int

const (
	H264 Codec = iota
	HEVC
	AV1
)

// Config describes the stream to encode.
type Config struct {
	Codec          Codec
	Width, Height  int
	FPSNum, FPSDen int
	// QP is the constant quantiser for P pictures; I and B pictures get
	// ffmpeg's default factors for the encoder from it, so a value means
	// what it did when these encoders were driven through ffmpeg's -qp.
	// For AV1 it is on the same 0-51 scale and mapped by AV1QIndex.
	QP int
	// CQ, when set, has NVENC encode H.264 and HEVC at a constant quality
	// (variable rate, its targetQuality) instead of constant QP: the
	// encoder moves each picture's quantiser where it gains most, which at
	// the size of a constant-QP encode keeps its worst pictures nearer the
	// source. It is what ffmpeg's -rc vbr -cq CQ -b:v 0 sets. Other
	// encoders, and AV1, keep to QP.
	CQ int
	// GOP is the keyframe interval in frames; 0 picks DefaultGOP.
	GOP int
	// Device is the VAAPI render node (VAAPI only).
	Device string
	// BitDepth is 8 (or 0) or 10. Ten encodes HEVC Main 10 or 10-bit AV1
	// from P010 pictures: from an 8-bit source the picture is the same, but
	// the encoder works at finer precision, which shows as less banding and
	// a few percent fewer bits for the same quality. H.264 is 8-bit only.
	BitDepth int
	// Color, when set, is the colour signalling the stream states (its
	// VUI, or AV1's colour config): an HDR source's BT.2020 and PQ, say.
	Color *ColorInfo
	// Views is 2 for stereo MV-HEVC (HEVC on NVENC): the left eye as the
	// base layer, the right as layer 1 predicted from it, each picture
	// given through StereoEncoder.EncodeStereo. 0 or 1 is one view.
	Views int
	// LowLatency encodes each picture as it comes, for a stream a player
	// reads live: no B-frames (so no reordering), no lookahead, and each
	// picture's bitstream written before the next is taken (NVENC; the
	// other encoders keep their own pace).
	LowLatency bool
	// BitRate, when set, has VideoToolbox encode at this average bit rate,
	// in bits per second, instead of at a constant quality. VideoToolbox
	// also falls back to an average bit rate when its encoder refuses a
	// constant quality, as the encoders of Intel Macs do. There, 0 picks
	// a rate from QP with VTBitRate. Other encoders ignore BitRate.
	BitRate int
}

// Picture is the frame an encoder wants filled: a full-resolution luma
// plane and a half-resolution plane of interleaved Cb/Cr, each row Pitch
// bytes apart. At Depth 8 it is NV12, a byte a sample; at 10 it is P010,
// two bytes a sample, little-endian, the value in the top ten bits.
type Picture struct {
	Y, UV []byte
	Pitch int
	Depth int
}

// Encoder encodes pictures to an Annex B stream.
type Encoder interface {
	// Encode asks fill to draw the next picture, then encodes it.
	Encode(fill func(*Picture)) error
	// Close finishes the stream (the encoder may hold pictures back for
	// B-frames) and releases the device.
	Close() error
}

// StereoEncoder is an Encoder opened with Config.Views 2: it takes both
// eyes of each picture.
type StereoEncoder interface {
	Encoder
	// EncodeStereo asks fill to draw the left and right eyes of the next
	// picture, then encodes them as the base layer and layer 1.
	EncodeStereo(fill func(left, right *Picture)) error
}

// DefaultGOP is the keyframe interval when none is given: 250 frames, as
// x264 and x265 default to, about 10 s at film rates. Against a 2 s interval
// it saves 7% at the same quality, and players seek within it fine.
const DefaultGOP = 250

// ErrUnavailable says the encoder's library or device is not present.
var ErrUnavailable = errors.New("gpu: not available")

// Kind names a hardware encoder.
type Kind string

const (
	NVENC        Kind = "nvenc"
	VAAPI        Kind = "vaapi"
	VideoToolbox Kind = "videotoolbox"
	// MediaFoundation is the encoder MFT a Windows GPU driver installs:
	// Intel Quick Sync, AMD AMF, NVIDIA's too.
	MediaFoundation Kind = "mediafoundation"
)

// ErrDepth says the encoder or codec cannot encode the bit depth asked.
var ErrDepth = errors.New("gpu: bit depth not supported")

// Open starts an encoder writing to w.
func Open(k Kind, cfg Config, w io.Writer) (Encoder, error) {
	if cfg.GOP == 0 {
		cfg.GOP = DefaultGOP
	}
	switch cfg.BitDepth {
	case 0:
		cfg.BitDepth = 8
	case 8:
	case 10:
		if cfg.Codec == H264 {
			return nil, fmt.Errorf("%w: 10-bit H.264 (High 10) is not something GPU encoders do", ErrDepth)
		}
		if k == MediaFoundation {
			return nil, fmt.Errorf("%w: 10-bit through Media Foundation", ErrDepth)
		}
	default:
		return nil, fmt.Errorf("%w: %d-bit", ErrDepth, cfg.BitDepth)
	}
	if cfg.Views == 2 && (k != NVENC || cfg.Codec != HEVC) {
		return nil, fmt.Errorf("%w: stereo MV-HEVC is NVENC's, as HEVC", ErrUnavailable)
	}
	switch k {
	case NVENC:
		return openNVENC(cfg, w)
	case VAAPI:
		return openVAAPI(cfg, w)
	case VideoToolbox:
		return openVideoToolbox(cfg, w)
	case MediaFoundation:
		return openMediaFoundation(cfg, w)
	}
	return nil, ErrUnavailable
}

// VTQuality maps a constant quantiser, where lower is better, onto
// VideoToolbox's quality, which goes from 0 to 1 with higher better. QP 0
// maps to 1, and QP 51 maps to 0.
func VTQuality(qp int) float64 { return max(0, min(1, 1-float64(qp)/51)) }

// VTBitRate picks an average bit rate, in bits per second, for a
// VideoToolbox encoder that has no constant quality. It is a rule of
// thumb, not a measurement. It starts from 0.1 bits per pixel for H.264
// at QP 23, and 0.06 for HEVC, and halves the rate for every 6 that QP
// goes up, as the quantiser's step size doubles. It keeps the rate
// between 100 kbit/s and 200 Mbit/s.
func VTBitRate(cfg Config) int {
	bpp := 0.1
	if cfg.Codec == HEVC {
		bpp = 0.06
	}
	fps := 30.0
	if cfg.FPSNum > 0 && cfg.FPSDen > 0 {
		fps = float64(cfg.FPSNum) / float64(cfg.FPSDen)
	}
	r := bpp * math.Exp2(float64(23-cfg.QP)/6) * float64(cfg.Width*cfg.Height) * fps
	return int(max(100e3, min(200e6, r)))
}

// AV1QIndex maps a quantiser on the H.264/HEVC 0-51 scale to an AV1
// quantizer index (1-255), so that a value means about the same picture
// quality in AV1 as in HEVC. Index 0 would be AV1's lossless mode, which
// no --crf means, so the bottom of the scale stops at 1.
//
// The line was measured on NVENC (same preset, tuning and B-frames for
// both codecs) over 300 frames of a Blu-ray 3D: for HEVC QP 14, 18, 24 and
// 30, the AV1 index with the same luma PSNR against the source was 26, 49,
// 92 and 139, and the line fits those within 3 (about 0.2 dB). At equal
// PSNR the AV1 encodes were 11-15% smaller.
func AV1QIndex(qp int) int {
	v := av1Slope*float64(qp) + av1Offset
	return max(1, min(255, int(v+0.5)))
}

const (
	av1Slope  = 7.1
	av1Offset = -76.0
)

// NVENCMaxBitRate is NVENC's ceiling at a constant quality, in bits a
// second, for a w x h picture: a Blu-ray's most and then some for HD (50
// Mbit/s, which NVENC declares level 4.1, as HD HEVC is), an Ultra HD
// Blu-ray's for larger pictures (100 Mbit/s, level 5.0). Neither holds
// back an encode at any --crf a film is converted at; higher, NVENC
// declares levels players refuse (6.1 at 300 Mbit/s). A size of 0 (not
// known yet) takes the larger.
func NVENCMaxBitRate(w, h int) uint32 {
	if w*h > 0 && w*h <= 1920*1088 {
		return 50_000_000
	}
	return 100_000_000
}
