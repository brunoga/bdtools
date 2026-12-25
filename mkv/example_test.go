package mkv_test

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/brunoga/bdtools/mkv"
)

// lines is a Source of plain text subtitles. Each frame is one line,
// shown for two seconds.
type lines struct {
	text []string
	n    int
}

func (l *lines) Track() mkv.Track {
	return mkv.Track{Type: mkv.TypeSubtitle, CodecID: "S_TEXT/UTF8", Language: "eng"}
}

func (l *lines) Next() (mkv.Frame, error) {
	if l.n == len(l.text) {
		return mkv.Frame{}, io.EOF
	}
	at := time.Duration(l.n) * 3 * time.Second
	f := mkv.Frame{PTS: at, Order: at, Keyframe: true, Data: []byte(l.text[l.n]), Duration: 2 * time.Second}
	l.n++
	return f, nil
}

// This example writes a Matroska file with one subtitle track from a
// Source of its own, then reads the file back.
func Example() {
	f, err := os.CreateTemp("", "example-*.mkv")
	if err != nil {
		panic(err)
	}
	defer os.Remove(f.Name())
	defer f.Close()

	src := &lines{text: []string{"Hello.", "How are you?", "Goodbye."}}
	if err := mkv.Mux(f, []mkv.Source{src}, mkv.Options{WritingApp: "example"}); err != nil {
		panic(err)
	}

	b, err := os.ReadFile(f.Name())
	if err != nil {
		panic(err)
	}
	r, err := mkv.NewReader(bytes.NewReader(b))
	if err != nil {
		panic(err)
	}
	fmt.Println("track:", r.Tracks[0].CodecID, r.Tracks[0].Language)
	for {
		p, err := r.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			panic(err)
		}
		fmt.Println(p.Time, p.Duration, string(p.Data))
	}
	// Output:
	// track: S_TEXT/UTF8 eng
	// 0s 2s Hello.
	// 3s 2s How are you?
	// 6s 2s Goodbye.
}
