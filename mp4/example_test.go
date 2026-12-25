package mp4_test

import (
	"os"

	"github.com/brunoga/bdtools/mkv"
	"github.com/brunoga/bdtools/mp4"
)

// This example writes an MP4 file from a raw HEVC stream, such as an
// encoder writes, and an AC-3 track. The film is 24000/1001 frames a
// second. It is not run as a test, because it needs the two files.
func ExampleMux() {
	video, err := os.Open("film.hevc")
	if err != nil {
		panic(err)
	}
	defer video.Close()
	audio, err := os.Open("film.ac3")
	if err != nil {
		panic(err)
	}
	defer audio.Close()

	v, err := mkv.NewVideoSource(video, mkv.HEVC, 24000, 1001, 0)
	if err != nil {
		panic(err)
	}
	a, err := mkv.NewAudioSource(audio, mkv.AC3, false, "eng")
	if err != nil {
		panic(err)
	}
	out, err := os.Create("film.mp4")
	if err != nil {
		panic(err)
	}
	defer out.Close()
	if err := mp4.Mux(out, []mkv.Source{v, a}, mp4.Options{FPSNum: 24000, FPSDen: 1001}); err != nil {
		panic(err)
	}
}
