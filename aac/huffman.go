package aac

import (
	"errors"
	"sync"
)

// A code book for decoding: a binary tree of the codes, its nodes' two
// children by the next bit. A child of 0 or more is a node; a negative
// one is a leaf, the value -child-1.
type huffTree [][2]int32

func newTree(codes []uint32, bits []uint8) huffTree {
	t := huffTree{{0, 0}}
	for v, c := range codes {
		n := 0
		for i := int(bits[v]) - 1; i >= 0; i-- {
			b := c >> i & 1
			if i == 0 {
				t[n][b] = int32(-v - 1)
				break
			}
			if t[n][b] == 0 {
				t = append(t, [2]int32{})
				t[n][b] = int32(len(t) - 1)
			}
			n = int(t[n][b])
		}
	}
	return t
}

var errCode = errors.New("aac: a code not in its code book")

// read decodes one value.
func (t huffTree) read(r *bitReader) (int, error) {
	n := int32(0)
	for {
		c := t[n][r.u(1)]
		switch {
		case c < 0:
			return int(-c - 1), nil
		case c == 0 || r.err != nil:
			return 0, errCode
		}
		n = c
	}
}

var (
	treesOnce sync.Once
	sfTree    huffTree
	specTrees [12]huffTree // by code book, 1 to 11
)

func trees() {
	treesOnce.Do(func() {
		sfTree = newTree(scalefactorCode[:], scalefactorBits[:])
		for cb := 1; cb <= 11; cb++ {
			codes := make([]uint32, len(spectralCodes[cb-1]))
			for i, c := range spectralCodes[cb-1] {
				codes[i] = uint32(c)
			}
			specTrees[cb] = newTree(codes, spectralBits[cb-1])
		}
	})
}

// readTuple decodes a tuple of book cb (dim values) into q.
func readTuple(r *bitReader, cb int, q []int) error {
	idx, err := specTrees[cb].read(r)
	if err != nil {
		return err
	}
	dim := bookDim[cb]
	rng, off := bookMax[cb]*2+1, bookMax[cb]
	if bookUnsigned[cb] {
		rng, off = bookMax[cb]+1, 0
	}
	for i := dim - 1; i >= 0; i-- {
		q[i] = idx%rng - off
		idx /= rng
	}
	if !bookUnsigned[cb] {
		return nil
	}
	for i := range dim {
		if q[i] != 0 && r.bit() {
			q[i] = -q[i]
		}
	}
	if cb == 11 {
		for i := range dim {
			if abs(q[i]) != 16 {
				continue
			}
			n := 4
			for r.bit() {
				if n++; n > 12 {
					return errors.New("aac: an escape too long")
				}
			}
			v := 1<<n + int(r.u(n))
			if q[i] < 0 {
				v = -v
			}
			q[i] = v
		}
	}
	return r.err
}
