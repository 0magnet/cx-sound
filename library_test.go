package cxsound

import (
	"bytes"
	"sync"
	"testing"

	cx "github.com/skycoin/skycoin-cx/t11-cx-command-cx"
	"github.com/skycoin/skycoin-cx/t4-cx-runtime-extension"
)

// testdata/sound.cx starts and stops a loop and plays a tone through a cx
// that registers the library, which outside a page plays nothing.
// libraryRegisterOnce registers the library once for all tests.
var libraryRegisterOnce = sync.OnceValue(func() error { return extension.LibraryRegister(Library()) })

func TestLibraryProgram(t *testing.T) {
	if err := libraryRegisterOnce(); err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	code := cx.ProgramRun([]string{"testdata/sound.cx"}, cx.ProgramRunOptions{ProgramRunOptionsStdoutWriter: &output, ProgramRunOptionsStderrWriter: &output})
	const want = "loop []\nlate a note starts at step 9 of a loop of 4\ndone\n"
	if code != 0 || output.String() != want {
		t.Errorf("exit %d, output %q, want %q", code, output.String(), want)
	}
}

func TestNotesParse(t *testing.T) {
	notes, err := soundNotesParse(" square,74,0,360,30\n\ttriangle,50,2,160,55 ")
	want := []soundNote{{WaveSquare, 74, 0, 360, 30}, {WaveTriangle, 50, 2, 160, 55}}
	if err != nil || len(notes) != len(want) || notes[0] != want[0] || notes[1] != want[1] {
		t.Fatalf("notes %v, error %v", notes, err)
	}
	for _, bad := range []string{"square,74,0,360", "organ,74,0,360,30", "square,128,0,360,30", "square,74,-1,360,30", "square,74,0,360,101", "square,x,0,360,30"} {
		if _, err := soundNotesParse(bad); err == nil {
			t.Errorf("%q parsed", bad)
		}
	}
}

func TestPitchFrequency(t *testing.T) {
	for pitch, want := range map[int32]float64{69: 440, 57: 220, 81: 880} {
		if got := soundPitchFrequency(pitch); got < want-0.001 || got > want+0.001 {
			t.Errorf("pitch %d: %v, want %v", pitch, got, want)
		}
	}
}
