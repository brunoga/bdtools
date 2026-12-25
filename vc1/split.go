package vc1

// SplitFrames splits a VC-1 Advanced Profile elementary stream into
// access units, so that you can give them to Decode one at a time. Each
// access unit holds one frame. A sequence header and an entry point that
// come before a frame are kept with it, in the same access unit. The
// units that follow a frame, such as its second field and its slices,
// stay with that frame. The access units are slices of stream, not
// copies.
func SplitFrames(stream []byte) [][]byte {
	var aus [][]byte
	start, frame := 0, false
	for i := 0; i+3 < len(stream); i++ {
		if stream[i] != 0 || stream[i+1] != 0 || stream[i+2] != 1 {
			continue
		}
		c := stream[i+3]
		if (c == scFrame || c == scSequence || c == scEntryPoint) && frame {
			aus = append(aus, stream[start:i])
			start, frame = i, false
		}
		if c == scFrame {
			frame = true
		}
		i += 2
	}
	return append(aus, stream[start:])
}
