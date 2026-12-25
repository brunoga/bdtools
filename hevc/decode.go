package hevc

import (
	"runtime"
	"sync/atomic"
)

// Picture is a decoded picture. It holds 4:2:0 planes with one uint16
// for each sample, whatever the bit depth. The conformance window is
// already applied. Width and Height are the window's size, and the planes
// start at its top left corner. The planes can be larger than the window,
// so use StrideY and StrideC to step from one row to the next.
//
// The planes are valid only until the callback that receives the Picture
// returns, so copy them if you need them later.
type Picture struct {
	Width, Height    int
	BitDepth         int
	Y, Cb, Cr        []uint16 // from the window's top left
	StrideY, StrideC int
	PTS              int64
	// FrameRateNum and FrameRateDen are the VUI's timing (0 if absent).
	FrameRateNum, FrameRateDen int
	// Primaries, Transfer and Matrix are the VUI's colour description
	// (H.273 code points; 2, unspecified, when there is none).
	Primaries, Transfer, Matrix int
	FullRange                   bool
	// Left and Top are the window's offset in the coded picture.
	Left, Top int
	// Layer is 0 for the base layer, 1 for MV-HEVC's second view (when
	// the decoder is told to decode it, SetLayers).
	Layer int
}

// mvField is a prediction block's motion, kept per 4x4 block for the
// pictures that come after (temporal prediction) and the deblocking.
type mvField struct {
	mv     [2]mv
	refIdx [2]int8
	pred   uint8 // bit 0 list 0, bit 1 list 1; 0 intra
}

type mv struct{ x, y int16 }

// Reference marking.
const (
	unused = iota
	shortTerm
	longTerm
)

type picture struct {
	y, cb, cr []uint16
	strideY   int
	strideC   int
	poc       int
	ref       int // unused, shortTerm, longTerm
	output    bool
	latency   int
	pts       int64
	sps       *sps
	mvf       []mvField // 4x4 blocks
	mvfW      int
	// Each slice's reference POCs and long-term flags, by list and index,
	// for temporal prediction from this picture; slice of each CTB.
	refPOC   [][2][16]int32
	refLT    [][2][16]bool
	ctbSlice []int16
	corrupt  bool // made up for a missing reference
	surface  int  // the accelerator's, or -1
	prog     progress
}

// Decoder decodes an H.265/HEVC elementary stream in Annex B format, where
// each NAL unit starts with a start code. A Decoder must be used from one
// goroutine, but it spreads its own work over several goroutines.
type Decoder struct {
	spss [16]*sps
	ppss [64]*pps
	vps  [16]*vpsInfo

	// The second layer (MV-HEVC's second view), decoded when asked: a
	// decoder of its own, sharing the parameter sets, predicting from
	// this one's pictures (base, from it).
	ext   *Decoder
	base  *Decoder
	layer int

	dpb   []*picture
	pool  []*picture
	cur   *picture
	sps   *sps // the active SPS
	pps   *pps
	first bool // no picture yet, or after an end of sequence

	pocTid0    int // the POC of the previous TemporalId 0 picture
	noRASLOut  bool
	curPicType int
	slices     []*sliceHeader
	prevSlice  *sliceHeader
	pts        int64
	errors     int
	lastPPS    *pps // the PPS last activated
	threads    int  // goroutines decoding a picture
	out        func(*Picture) error

	refs refState
	// Frame threading: the frame of the picture being parsed, and the
	// frames free (the rest are decoding).
	f           *frame
	frames      chan *frame
	asyncErrors atomic.Int64
	outQ        []queued

	accel Accel
	acc   accelState
}

// New makes a Decoder that uses as many goroutines as there are CPUs.
func New() *Decoder {
	d := &Decoder{first: true}
	d.SetThreads(runtime.GOMAXPROCS(0))
	return d
}

// SetThreads sets how many goroutines decode the rows of a picture. The
// decoder also decodes several pictures at once, half as many as n and at
// most 8. Each of those holds a picture in memory. Call SetThreads before
// you start decoding.
func (d *Decoder) SetThreads(n int) {
	d.threads = max(n, 1)
	nf := min(8, max(1, n/2))
	d.frames = make(chan *frame, nf)
	for range nf {
		d.frames <- &frame{d: d, threads: d.threads}
	}
}

// SetLayers sets how many layers the decoder decodes. With 1, which is
// the default, it decodes only the base layer and skips the others. With
// 2, it decodes both views of MV-HEVC, and each Picture's Layer says
// which view it is. Call SetLayers before you start decoding.
func (d *Decoder) SetLayers(n int) {
	if n < 2 || d.accel != nil {
		d.ext = nil
		return
	}
	e := &Decoder{first: true, base: d, layer: 1}
	e.SetThreads(d.threads)
	d.ext = e
}

// Errors gives how many slices could not be decoded.
func (d *Decoder) Errors() int {
	n := d.errors + int(d.asyncErrors.Load())
	if d.ext != nil {
		n += d.ext.Errors()
	}
	return n
}

// Decode decodes the NAL units in au. au is usually one access unit, but
// it can be any run of whole NAL units. pts is the presentation time that
// the pictures in au carry. Decode calls out for each picture that is due
// for output, in output order. If out returns an error, Decode stops and
// returns it.
func (d *Decoder) Decode(au []byte, pts int64, out func(*Picture) error) error {
	d.out = out
	d.pts = pts
	if d.ext != nil {
		d.ext.out, d.ext.pts = out, pts
	}
	for _, n := range nalUnits(au) {
		if err := d.nal(&n); err != nil {
			return err
		}
	}
	if d.ext != nil {
		if err := d.ext.deliver(false); err != nil {
			return err
		}
	}
	return d.deliver(false)
}

// Flush finishes the last picture and calls out for every picture that
// the decoder still holds. Call it at the end of the stream.
func (d *Decoder) Flush(out func(*Picture) error) error {
	d.out = out
	if err := d.finishPicture(); err != nil {
		return err
	}
	if d.ext != nil {
		// After the base layer's last picture, which it predicts from.
		if err := d.ext.Flush(out); err != nil {
			return err
		}
	}
	for {
		ok, err := d.bump()
		if err != nil {
			return err
		}
		if !ok {
			break
		}
	}
	for len(d.outQ) > 0 {
		if err := d.deliver(true); err != nil {
			return err
		}
	}
	return nil
}

func (d *Decoder) nal(n *nalUnit) error {
	r := &bits{b: n.rbsp}
	if n.typ == nalVPS || n.typ == nalSPS || n.typ == nalPPS {
		// The parameter sets of every layer share their identifiers.
		err := d.paramSet(n, r)
		if d.ext != nil {
			d.ext.spss, d.ext.ppss, d.ext.vps = d.spss, d.ppss, d.vps
		}
		return err
	}
	if n.layer != 0 {
		if n.layer == 1 && d.ext != nil && d.accel == nil {
			return d.ext.unit(n, r)
		}
		return nil // other layers (SHVC, more views)
	}
	return d.unit(n, r)
}

// paramSet reads a parameter set: the VPS for the layers it describes
// (a bad one only matters to them), the second layer's SPS and PPS when
// it is decoded.
func (d *Decoder) paramSet(n *nalUnit, r *bits) error {
	var err error
	switch {
	case n.typ == nalVPS:
		if d.parseVPS(r) != nil && len(r.b) > 0 {
			d.vps[r.b[0]>>4] = nil
		}
		return nil
	case n.layer != 0 && d.ext == nil:
		return nil
	case n.typ == nalSPS:
		err = d.parseSPS(r, n.layer)
	default:
		err = d.parsePPS(r)
	}
	if err != nil {
		if _, ok := err.(unsupported); ok {
			return err
		}
		d.errors++
	}
	return nil
}

// unit handles a NAL unit of the decoder's layer other than a parameter
// set.
func (d *Decoder) unit(n *nalUnit, r *bits) error {
	switch {
	case n.typ == nalEOS || n.typ == nalEOB:
		if err := d.finishPicture(); err != nil {
			return err
		}
		d.first = true
		if d.ext != nil {
			if err := d.ext.finishPicture(); err != nil {
				return err
			}
			d.ext.first = true
		}
		return nil
	case n.typ <= nalCRA && (n.typ <= nalRASLR || n.typ >= nalBLAWLP):
		return d.slice(n, r)
	}
	return nil
}

func isIRAP(t int) bool { return t >= nalBLAWLP && t <= nalRsvIRAP23 }

func isRASL(t int) bool { return t == nalRASLN || t == nalRASLR }

// computePOC derives a picture's POC (8.3.1) from its slice header.
func (d *Decoder) computePOC(h *sliceHeader, n *nalUnit, s *sps) int {
	maxLsb := 1 << s.log2MaxPOCLsb
	if isIRAP(n.typ) && d.noRASLOutFor(n.typ) {
		return h.pocLsb
	}
	prevLsb := d.pocTid0 & (maxLsb - 1)
	prevMsb := d.pocTid0 - prevLsb
	msb := prevMsb
	switch {
	case h.pocLsb < prevLsb && prevLsb-h.pocLsb >= maxLsb/2:
		msb += maxLsb
	case h.pocLsb > prevLsb && h.pocLsb-prevLsb > maxLsb/2:
		msb -= maxLsb
	}
	if n.typ >= nalBLAWLP && n.typ <= nalBLANLP {
		msb = 0
	}
	return msb + h.pocLsb
}

// noRASLOutFor reports NoRaslOutputFlag of an IRAP picture of type t: set
// for IDR and BLA pictures, and for a CRA one that starts the stream.
func (d *Decoder) noRASLOutFor(t int) bool {
	return t != nalCRA || d.first
}

// slice handles a coded slice segment.
func (d *Decoder) slice(n *nalUnit, r *bits) error {
	// Peek at first_slice_segment_in_pic_flag: a new picture.
	if len(n.rbsp) == 0 {
		return nil
	}
	if n.rbsp[0]&0x80 != 0 {
		if err := d.finishPicture(); err != nil {
			return err
		}
	} else if d.cur == nil {
		return nil // a picture whose first slice is missing (or was skipped)
	}
	var prev *sliceHeader
	if n.rbsp[0]&0x80 == 0 {
		prev = d.prevSlice
	}
	h, err := d.parseSliceHeader(r, n, prev)
	if err != nil {
		if _, ok := err.(unsupported); ok {
			return err
		}
		d.errors++
		return nil
	}
	if h.firstSliceInPic {
		if isRASL(n.typ) && d.noRASLOut {
			return nil // the leading pictures of a CRA the stream starts with
		}
		if err := d.startPicture(h, n); err != nil {
			if _, ok := err.(unsupported); ok {
				return err
			}
			if _, ok := err.(accelError); ok {
				return err
			}
			d.errors++
			return nil
		}
	}
	if d.cur == nil {
		return nil
	}
	if !h.dependent {
		d.prevSlice = h
	}
	if err := d.decodeSlice(h, n, r); err != nil {
		d.errors++
	}
	return nil
}

// decodeSlices decodes the picture's slice segments: each slice (with
// its dependent segments) on its own goroutine, as nothing is predicted
// across slices. Each CTB's slice is known before, from the segments'
// addresses, for the availability of neighbours.
func (f *frame) decodeSlices() {
	pend := f.pending
	if len(pend) == 0 {
		return
	}
	ps, s := &f.ps, f.sps
	nCtb := s.ctbW * s.ctbH
	var tasks [][]*sliceDec
	for k, sd := range pend {
		p := sd.p
		start := p.rsToTS[sd.h.segmentAddr]
		end := nCtb
		if k+1 < len(pend) {
			end = max(start, p.rsToTS[pend[k+1].h.segmentAddr])
		}
		sd.endTS = end
		for ts := start; ts < end; ts++ {
			rs := p.tsToRS[ts]
			ps.ctbSlice[rs] = sd.sliceIdx
			f.pic.ctbSlice[rs] = sd.refIdx
		}
		if sd.h.dependent && len(tasks) > 0 {
			sd.chain = tasks[len(tasks)-1][0].chain
			tasks[len(tasks)-1] = append(tasks[len(tasks)-1], sd)
		} else {
			sd.chain = &sliceChain{}
			tasks = append(tasks, []*sliceDec{sd})
		}
	}
	var failed atomic.Int32
	f.parallel(len(tasks), 1, func(lo, hi int) {
		for _, task := range tasks[lo:hi] {
			for _, sd := range task {
				if err := sd.decode(sd.data); err != nil {
					failed.Add(1)
				}
			}
		}
	})
	f.errors.Add(failed.Load())
}

// startPicture begins a picture: its POC, reference picture set, output
// of what it frees, and a buffer.
func (d *Decoder) startPicture(h *sliceHeader, n *nalUnit) error {
	p := d.ppss[h.ppsID]
	s := p.sps
	irap := isIRAP(n.typ)
	if irap {
		d.noRASLOut = d.noRASLOutFor(n.typ)
	}
	if irap && d.noRASLOut {
		// C.5.2.2: an IRAP that starts afresh outputs (or, told so,
		// drops) what is waiting, and empties the buffer.
		noOutput := h.noOutputOfPrior
		if n.typ == nalCRA {
			noOutput = true
		}
		if !noOutput {
			for {
				ok, err := d.bump()
				if err != nil {
					return err
				}
				if !ok {
					break
				}
			}
		}
		d.pool = append(d.pool, d.dpb...)
		d.dpb = d.dpb[:0]
	}
	if d.sps != s {
		// Streams send their SPS again and again: the pictures serve as
		// long as their layout is the same.
		if o := d.sps; o == nil || o.width != s.width || o.height != s.height || o.bitDepth != s.bitDepth ||
			o.bitDepthC != s.bitDepthC || o.ctbW != s.ctbW || o.ctbH != s.ctbH || o.log2Ctb != s.log2Ctb {
			if d.accel != nil {
				for _, p := range d.pool {
					d.accel.Release(p.surface)
				}
			}
			d.pool = nil
		}
		d.sps = s
	}
	d.pps = p
	poc := h.poc
	// The reference picture set (8.3.2).
	if err := d.applyRPS(h, n, poc); err != nil {
		return err
	}
	// The second layer's: the base layer's picture of the access unit
	// (F.8.1.3), a long-term reference while this one decodes.
	d.refs.interLayer = nil
	if h.interLayer {
		b := d.base
		if b == nil || b.cur == nil || b.cur.poc != poc {
			return errStream
		}
		d.refs.interLayer = b.cur
	}
	// C.5.2.2: free and output what the new picture needs room for.
	d.removeUnused()
	for {
		waiting := 0
		late := false
		for _, pic := range d.dpb {
			if pic.output {
				waiting++
				if s.maxLatency > 0 && pic.latency >= s.maxLatency {
					late = true
				}
			}
		}
		if waiting > s.maxReorder || late || len(d.dpb) >= s.maxDecPicBuf {
			ok, err := d.bump()
			if err != nil {
				return err
			}
			if !ok {
				break
			}
			d.removeUnused()
			continue
		}
		break
	}
	pic, err := d.newPicture(s)
	if err != nil {
		return err
	}
	pic.poc = poc
	pic.pts = d.pts
	pic.ref = shortTerm
	pic.output = h.picOutput && (!isRASL(n.typ) || !d.noRASLOut)
	d.cur = pic
	d.curPicType = n.typ
	d.slices = d.slices[:0]
	if n.temporalID == 0 && !isRASL(n.typ) && n.typ != nalRADLN && n.typ != nalRADLR &&
		(n.typ > nalSubLayerNR || n.typ%2 != 0) {
		d.pocTid0 = poc
	}
	d.first = false
	if d.accel == nil {
		d.f = <-d.frames
		d.f.begin(pic, s, p)
	}
	return nil
}

func (d *Decoder) newPicture(s *sps) (*picture, error) {
	var pic *picture
	// A picture in the pool may still be read by frames decoding.
	for i := len(d.pool) - 1; i >= 0; i-- {
		if d.pool[i].prog.users.Load() == 0 {
			pic = d.pool[i]
			d.pool = append(d.pool[:i], d.pool[i+1:]...)
			pic.sps = s
			break
		}
	}
	if pic != nil {
	} else if d.accel != nil {
		surface, err := d.accel.NewSurface(s.width, s.height, s.bitDepth)
		if err != nil {
			return nil, accelError{err}
		}
		pic = &picture{sps: s, surface: surface}
	} else {
		w := s.ctbW << s.log2Ctb
		h := s.ctbH << s.log2Ctb
		pic = &picture{
			y: make([]uint16, w*h), cb: make([]uint16, w*h/4), cr: make([]uint16, w*h/4),
			strideY: w, strideC: w / 2, sps: s,
			mvfW: w >> 2, mvf: make([]mvField, (w>>2)*(h>>2)),
			ctbSlice: make([]int16, s.ctbW*s.ctbH),
			surface:  -1,
		}
	}
	if pic.surface < 0 {
		pic.resetProgress(s.ctbH)
	}
	pic.refPOC = pic.refPOC[:0]
	pic.refLT = pic.refLT[:0]
	pic.corrupt = false
	pic.latency = 0
	return pic, nil
}

// applyRPS marks the buffer's pictures by the current picture's reference
// picture set, making up any that are missing (8.3.2, 8.3.3), and keeps
// the sets for the reference lists.
func (d *Decoder) applyRPS(h *sliceHeader, n *nalUnit, poc int) error {
	s := d.ppss[h.ppsID].sps
	ps := &d.refs
	ps.stCurrBefore = ps.stCurrBefore[:0]
	ps.stCurrAfter = ps.stCurrAfter[:0]
	ps.ltCurr = ps.ltCurr[:0]
	if n.typ == nalIDRWRADL || n.typ == nalIDRNLP {
		for _, pic := range d.dpb {
			pic.ref = unused
		}
		return nil
	}
	maxLsb := 1 << s.log2MaxPOCLsb
	keep := map[*picture]int{}
	find := func(p int, full bool) *picture {
		for _, pic := range d.dpb {
			if pic.ref == unused {
				continue
			}
			v := pic.poc
			if !full {
				v &= maxLsb - 1
			}
			if v == p {
				return pic
			}
		}
		return nil
	}
	// Long-term first: a picture can only be one or the other.
	type lt struct {
		pic  *picture
		used bool
	}
	var lts []lt
	for i := range h.numLongTerm {
		p := h.ltPOC[i]
		pic := find(p, h.ltMSBPresent[i])
		if pic == nil {
			full := p
			if !h.ltMSBPresent[i] {
				full = poc - (poc & (maxLsb - 1)) + p
			}
			var err error
			if pic, err = d.missingRef(s, full); err != nil {
				return err
			}
		}
		lts = append(lts, lt{pic, h.ltUsed[i]})
		keep[pic] = longTerm
	}
	rps := &h.stRPS
	for i := range rps.num() {
		p := poc + rps.deltaPOC[i]
		var pic *picture
		for _, c := range d.dpb {
			if c.ref == shortTerm && c.poc == p && keep[c] == 0 {
				pic = c
				break
			}
		}
		if pic == nil {
			if !rps.used[i] {
				continue // only kept for later pictures: nothing to make up
			}
			var err error
			if pic, err = d.missingRef(s, p); err != nil {
				return err
			}
		}
		keep[pic] = shortTerm
		if !rps.used[i] {
			continue
		}
		if i < rps.numNeg {
			ps.stCurrBefore = append(ps.stCurrBefore, pic)
		} else {
			ps.stCurrAfter = append(ps.stCurrAfter, pic)
		}
	}
	for _, l := range lts {
		if l.used {
			ps.ltCurr = append(ps.ltCurr, l.pic)
		}
	}
	for _, pic := range d.dpb {
		pic.ref = keep[pic]
	}
	return nil
}

// missingRef makes up a reference the stream lost (or never had: a CRA's
// leading pictures' after a random access), grey, and puts it in the
// buffer.
func (d *Decoder) missingRef(s *sps, poc int) (*picture, error) {
	pic, err := d.newPicture(s)
	if err != nil {
		return nil, err
	}
	mid := uint16(1 << (s.bitDepth - 1))
	for i := range pic.y {
		pic.y[i] = mid
	}
	midC := uint16(1 << (s.bitDepthC - 1))
	for i := range pic.cb {
		pic.cb[i], pic.cr[i] = midC, midC
	}
	clear(pic.mvf)
	pic.poc = poc
	pic.ref = shortTerm
	pic.output = false
	pic.corrupt = true
	pic.setAllFinal()
	d.dpb = append(d.dpb, pic)
	return pic, nil
}

// removeUnused frees the pictures neither waiting for output nor
// referenced.
func (d *Decoder) removeUnused() {
	kept := d.dpb[:0]
	for _, pic := range d.dpb {
		if !pic.output && pic.ref == unused {
			d.pool = append(d.pool, pic)
			continue
		}
		kept = append(kept, pic)
	}
	d.dpb = kept
}

// bump outputs the picture waiting with the smallest POC (C.5.2.4),
// reporting false when none waits.
func (d *Decoder) bump() (bool, error) {
	var best *picture
	for _, pic := range d.dpb {
		if pic.output && (best == nil || pic.poc < best.poc) {
			best = pic
		}
	}
	if best == nil {
		return false, nil
	}
	best.output = false
	err := d.emit(best)
	d.removeUnused()
	return true, err
}

func (d *Decoder) emit(pic *picture) error {
	s := pic.sps
	l, r, t, b := s.confWin[0], s.confWin[1], s.confWin[2], s.confWin[3]
	p := &Picture{
		Width: s.width - l - r, Height: s.height - t - b, BitDepth: s.bitDepth,
		StrideY: pic.strideY, StrideC: pic.strideC,
		PTS: pic.pts, Left: l, Top: t, Layer: d.layer,
		Primaries: s.primaries, Transfer: s.transfer, Matrix: s.matrix, FullRange: s.fullRange,
	}
	if s.timeScale > 0 && s.unitsInTick > 0 {
		p.FrameRateNum, p.FrameRateDen = s.timeScale, s.unitsInTick
	}
	if d.accel != nil {
		return d.accel.Output(pic.surface, p)
	}
	if d.out == nil {
		return nil
	}
	p.Y = pic.y[t*pic.strideY+l:]
	p.Cb = pic.cb[t/2*pic.strideC+l/2:]
	p.Cr = pic.cr[t/2*pic.strideC+l/2:]
	// Given out once decoded, which the pictures decoding after it do
	// not wait for; kept from reuse until then.
	pic.prog.users.Add(1)
	d.outQ = append(d.outQ, queued{pic, p})
	return d.deliver(len(d.outQ) > 2*cap(d.frames)+2)
}

// queued is a picture due out, waiting for its decoding to end.
type queued struct {
	pic *picture
	p   *Picture
}

// deliver gives out the queued pictures decoded, in order, waiting for
// the first if wait.
func (d *Decoder) deliver(wait bool) error {
	for len(d.outQ) > 0 {
		q := d.outQ[0]
		if !q.pic.done() {
			if !wait {
				return nil
			}
			q.pic.waitAll()
		}
		wait = false
		d.outQ = d.outQ[1:]
		var err error
		if d.out != nil {
			err = d.out(q.p)
		}
		q.pic.prog.users.Add(-1)
		if err != nil {
			return err
		}
	}
	return nil
}

// finishPicture completes the picture being decoded: its loop filters,
// and its place in the buffer (C.5.2.3).
func (d *Decoder) finishPicture() error {
	pic := d.cur
	if pic == nil {
		return nil
	}
	if d.accel != nil {
		if err := d.accelDecode(); err != nil {
			d.cur = nil
			return err
		}
	} else {
		pic.prog.users.Add(1)
		go d.f.run()
		d.f = nil
	}
	d.cur = nil
	s := pic.sps
	for _, p := range d.dpb {
		if p.output {
			p.latency++
		}
	}
	d.dpb = append(d.dpb, pic)
	for {
		waiting := 0
		late := false
		for _, p := range d.dpb {
			if p.output {
				waiting++
				if s.maxLatency > 0 && p.latency >= s.maxLatency {
					late = true
				}
			}
		}
		if waiting <= s.maxReorder && !late {
			return nil
		}
		ok, err := d.bump()
		if err != nil || !ok {
			return err
		}
	}
}

// buildRefLists makes a P or B slice's reference picture lists (8.3.4).
func (d *Decoder) buildRefLists(h *sliceHeader) bool {
	ps := &d.refs
	var il []*picture
	if ps.interLayer != nil {
		il = []*picture{ps.interLayer}
	}
	total := len(ps.stCurrBefore) + len(ps.stCurrAfter) + len(ps.ltCurr) + len(il)
	if total == 0 {
		return false
	}
	for l := range 2 {
		n := h.numRefIdx[l]
		ps.refList[l] = ps.refList[l][:0]
		ps.refIsLT[l] = ps.refIsLT[l][:0]
		if n == 0 {
			continue
		}
		var temp []*picture
		var tempLT []bool
		first, second := ps.stCurrBefore, ps.stCurrAfter
		if l == 1 {
			first, second = second, first
		}
		// F.8.3.4: the inter-layer reference after the pictures before in
		// list 0, last in list 1 (RefPicSetInterLayer0).
		for len(temp) < max(n, total) {
			for _, p := range first {
				temp = append(temp, p)
				tempLT = append(tempLT, false)
			}
			if l == 0 {
				for _, p := range il {
					temp = append(temp, p)
					tempLT = append(tempLT, true)
				}
			}
			for _, p := range second {
				temp = append(temp, p)
				tempLT = append(tempLT, false)
			}
			for _, p := range ps.ltCurr {
				temp = append(temp, p)
				tempLT = append(tempLT, true)
			}
			if l == 1 {
				for _, p := range il {
					temp = append(temp, p)
					tempLT = append(tempLT, true)
				}
			}
		}
		for i := range n {
			j := i
			if h.refPicListMod[l] {
				j = h.listEntry[l][i]
				if j >= len(temp) {
					return false
				}
			}
			ps.refList[l] = append(ps.refList[l], temp[j])
			ps.refIsLT[l] = append(ps.refIsLT[l], tempLT[j])
		}
	}
	return true
}
