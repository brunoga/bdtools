package vc1

import "testing"

// TestSplitFrames checks where SplitFrames cuts a stream that has a
// sequence header, an entry point, a frame with a slice, a field, and a
// second frame.
func TestSplitFrames(t *testing.T) {
	sc := func(code byte, body ...byte) []byte { return append([]byte{0, 0, 1, code}, body...) }
	var s []byte
	for _, u := range [][]byte{sc(scSequence, 1), sc(scEntryPoint, 2), sc(scFrame, 3), sc(scSlice, 4), sc(scField, 5), sc(scFrame, 6), sc(scEntryPoint, 7), sc(scFrame, 8)} {
		s = append(s, u...)
	}
	aus := SplitFrames(s)
	if len(aus) != 3 {
		t.Fatalf("%d access units, want 3", len(aus))
	}
	for i, want := range [][]byte{{scSequence, scEntryPoint, scFrame, scSlice, scField}, {scFrame}, {scEntryPoint, scFrame}} {
		var got []byte
		for j := 0; j+3 < len(aus[i]); j++ {
			if aus[i][j] == 0 && aus[i][j+1] == 0 && aus[i][j+2] == 1 {
				got = append(got, aus[i][j+3])
			}
		}
		if string(got) != string(want) {
			t.Errorf("access unit %d has the units %x, want %x", i, got, want)
		}
	}
}
