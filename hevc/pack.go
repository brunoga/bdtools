package hevc

// Pack writes the rows from r0 up to r1 of the picture into the two
// planes that hardware encoders take. r0 must be even. y gets the luma
// plane, and uv gets Cb and Cr interleaved. Each row is pitch bytes after
// the one before.
//
// An 8-bit picture is written as NV12, with one byte for each sample. A
// 10-bit picture is written as P010, with two little-endian bytes for each
// sample and the value in the top bits. You can pack different bands of
// rows from several goroutines at once.
func (p *Picture) Pack(y, uv []byte, pitch, r0, r1 int) {
	w := p.Width
	cw, ch := (w+1)/2, (p.Height+1)/2
	shift := uint(16 - p.BitDepth)
	for r := r0; r < r1; r++ {
		src := p.Y[r*p.StrideY : r*p.StrideY+w]
		if p.BitDepth == 8 {
			packBytes(y[r*pitch:r*pitch+w], src)
		} else {
			packWords(y[r*pitch:r*pitch+2*w], src, shift)
		}
	}
	for r := r0 / 2; r < min(ch, (r1+1)/2); r++ {
		cb, cr := p.Cb[r*p.StrideC:r*p.StrideC+cw], p.Cr[r*p.StrideC:r*p.StrideC+cw]
		if p.BitDepth == 8 {
			weaveBytes(uv[r*pitch:r*pitch+2*cw], cb, cr)
		} else {
			weaveWords(uv[r*pitch:r*pitch+4*cw], cb, cr, shift)
		}
	}
}

func packBytesGo(dst []byte, src []uint16) {
	for x, v := range src {
		dst[x] = byte(v)
	}
}

func packWordsGo(dst []byte, src []uint16, shift uint) {
	for x, v := range src {
		v <<= shift
		dst[2*x], dst[2*x+1] = byte(v), byte(v>>8)
	}
}

func weaveBytesGo(dst []byte, cb, cr []uint16) {
	for x := range cb {
		dst[2*x], dst[2*x+1] = byte(cb[x]), byte(cr[x])
	}
}

func weaveWordsGo(dst []byte, cb, cr []uint16, shift uint) {
	for x := range cb {
		b, r := cb[x]<<shift, cr[x]<<shift
		dst[4*x], dst[4*x+1], dst[4*x+2], dst[4*x+3] = byte(b), byte(b>>8), byte(r), byte(r>>8)
	}
}
