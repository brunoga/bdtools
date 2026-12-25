// Package av1 encodes AV1 video, as the AV1 Bitstream and Decoding
// Process Specification defines it. The encoder writes the Main profile,
// which means 4:2:0 pictures at 8 or 10 bits.
//
// The encoder writes temporal units. A temporal unit is what a decoder
// needs to show the next picture. Write them one after another into an
// IVF file, or put each one into a Matroska or MP4 frame. Those
// containers also need the sequence header, which SequenceHeader gives.
//
// The encoder itself lives in an internal package, whose names follow
// the specification. This package is its public API.
package av1

import impl "github.com/brunoga/bdtools/internal/av1"

// EncoderOptions holds an encoder's settings. Width, Height, BitDepth and
// the frame rate must be set. In the other fields, the zero value picks
// the default that the field's comment gives.
type EncoderOptions struct {
	// Width and Height are the size of the pictures, in samples. Each is
	// at least 16.
	Width, Height int
	// BitDepth is 8 or 10.
	BitDepth int
	// QIndex is the quantizer index, from 1 to 255. Lower values give
	// better pictures and larger output. 0 codes losslessly.
	QIndex int
	// FPSNum and FPSDen give the frame rate as a fraction.
	FPSNum, FPSDen int
	// Primaries, Transfer and Matrix are the colour description that the
	// stream states, as H.273 code points. 0 means unspecified.
	Primaries, Transfer, Matrix int
	// FullRange says that the samples use the full range of values,
	// instead of the limited range that video usually uses.
	FullRange bool
	// TileColsLog2 and TileRowsLog2 ask for 1<<n tile columns and tile
	// rows, as far as the limits of AV1 allow. The encoder codes tiles at
	// once. -1 asks for the fewest tiles that the limits allow, which is
	// one tile up to 4096x2304.
	//
	// Each tile starts its probabilities and its neighbours afresh, so
	// more tiles give larger output. On two 120-picture 1080p clips, one
	// tile was 5.9% smaller than 2x2 tiles and took 1.31 times the time.
	// One tile was 3.6% smaller than two columns and took 1.17 times the
	// time. The encoder still codes the superblock rows of a tile, and
	// several frames, at once.
	TileColsLog2, TileRowsLog2 int
	// Keyint is the key frame interval. 0 picks 250, and 1 codes only
	// key frames.
	Keyint int
	// MiniGOP is how many pictures a mini-GOP has. The encoder codes a
	// mini-GOP as a pyramid, the last picture first. 0 picks 32, and 1
	// codes each picture from the one before.
	MiniGOP int
	// Speed trades output size for time. 0 is the default.
	//
	//   - -2 searches the partitions without pruning. On two 120-picture
	//     1080p clips it was 5.3 times slower than 0, and 3.0% smaller.
	//   - -1 also searches the partitions after a whole block that is
	//     skipped. It tries intra prediction everywhere, codes every inter
	//     candidate in full and searches its transforms, and picks the
	//     best candidate's interpolation filter by coding it with each.
	//     It was 2.8 times slower than 0, and 2.3% smaller.
	//   - 0 searches every tool. It tries intra prediction in inter
	//     pictures where its estimate is near inter's. It codes in full
	//     the inter candidates whose estimates are near the best one's,
	//     with their largest transforms and DCT_DCT, and then searches the
	//     best one's transforms.
	//   - 1 leaves out warped motion, masked compound, inter-intra,
	//     compound prediction from two earlier frames, and joint compound
	//     motion search. It gives luma's two deblocking levels the same
	//     value, and it tries nine of the self-guided filter's sixteen
	//     sets. On six clips it was 1.56 times faster than 0, and 2.6%
	//     larger.
	//   - 2 also uses only four references, and codes only three
	//     candidates in full. It was 1.88 times faster than 0, and 3.8%
	//     larger.
	Speed int
	// Tune is the measure that the encoder aims to do well by. "" and
	// "psnr" are the default, and they choose the bit allocation and the
	// filters by squared error. "vmaf" codes the anchor pictures a little
	// coarser and uses sharper deblocking. From speed 2 on, it also turns
	// off CDEF on the deep pictures of the pyramid.
	//
	// On six 240-picture clips at speed 2, "vmaf" was 3.7% smaller for
	// the same VMAF and 0.2% smaller for the same SSIM. It was 0.6%
	// larger for the same PSNR-Y and 1.1% larger for the same PSNR-YUV,
	// and it took 3.5% less CPU time. At speed 0, the same four figures
	// were 1.7% smaller, 0.3% smaller, 0.2% smaller and 0.4% larger.
	Tune string
}

// Source is a picture to encode. It holds 4:2:0 planes with one uint16
// for each sample, whatever the bit depth, and it has the encoder's
// picture size.
type Source struct {
	Y, Cb, Cr        []uint16
	StrideY, StrideC int
}

// Encoder codes pictures as AV1. An Encoder must be used from one
// goroutine, but it spreads its own work over several goroutines.
type Encoder struct {
	e *impl.Encoder
}

// NewEncoder makes an Encoder with the options o. It fails if an option
// has a value that the encoder does not support.
func NewEncoder(o EncoderOptions) (*Encoder, error) {
	e, err := impl.NewEncoder(impl.EncoderOptions(o))
	if err != nil {
		return nil, err
	}
	return &Encoder{e: e}, nil
}

// Encode takes the next picture in display order and returns the
// temporal units that are complete. The encoder codes a mini-GOP once all
// of its pictures are in, and it does that while the next pictures come
// in. So the units of a mini-GOP come back from a later call to Encode,
// or from Flush. The encoder copies the picture, so you can reuse src.
func (e *Encoder) Encode(src *Source) ([][]byte, error) {
	units, err := e.e.Encode((*impl.Source)(src))
	return data(units), err
}

// Flush codes the pictures that the encoder still holds and returns their
// temporal units. Call it at the end of the stream.
func (e *Encoder) Flush() ([][]byte, error) {
	units, err := e.e.Flush()
	return data(units), err
}

// SequenceHeader gives the sequence header OBU. Matroska and MP4 files
// store it in the track's configuration record.
func (e *Encoder) SequenceHeader() []byte { return e.e.SequenceHeader() }

func data(units []impl.Unit) [][]byte {
	if units == nil {
		return nil
	}
	out := make([][]byte, len(units))
	for i, u := range units {
		out[i] = u.Data
	}
	return out
}
