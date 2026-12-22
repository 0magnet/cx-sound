package cxsound

import (
	"bytes"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	cx "github.com/skycoin/skycoin-cx/t11-cx-command-cx"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	"github.com/skycoin/skycoin-cx/t4-cx-runtime-extension"
)

const programsConcurrentDeadline = 20 * time.Second

// soundRecorded is an output that keeps whether its loop plays.
type soundRecorded struct {
	soundRecordedLock sync.Mutex
	loopPlaying       bool
	closed            bool
}

func (s *soundRecorded) tonePlay(soundNote, int32) {}
func (s *soundRecorded) loopStart([]soundNote, int32, int32) {
	s.soundRecordedLock.Lock()
	defer s.soundRecordedLock.Unlock()
	s.loopPlaying = true
}
func (s *soundRecorded) loopStop() {
	s.soundRecordedLock.Lock()
	defer s.soundRecordedLock.Unlock()
	s.loopPlaying = false
}
func (s *soundRecorded) close() {
	s.loopStop()
	s.soundRecordedLock.Lock()
	defer s.soundRecordedLock.Unlock()
	s.closed = true
}
func (s *soundRecorded) stateGet() (loopPlaying bool, closed bool) {
	s.soundRecordedLock.Lock()
	defer s.soundRecordedLock.Unlock()
	return s.loopPlaying, s.closed
}

// Two programs loop a tune at the same time. When the first ends, only its
// own loop stops.
func TestProgramsConcurrent(t *testing.T) {
	var outputsLock sync.Mutex
	var outputs []*soundRecorded
	outputNew := soundOutputNew
	soundOutputNew = func() soundOutput {
		outputsLock.Lock()
		defer outputsLock.Unlock()
		outputs = append(outputs, &soundRecorded{})
		return outputs[len(outputs)-1]
	}
	defer func() { soundOutputNew = outputNew }()

	// gate.Wait reports that program number plays and waits for its release.
	playing := make(chan int32, 2)
	releases := [2]chan struct{}{make(chan struct{}), make(chan struct{})}
	if err := libraryRegisterOnce(); err != nil {
		t.Fatal(err)
	}
	if err := extension.LibraryRegister(extension.Library{
		LibraryProgramsConcurrent: true,
		LibraryFunctions: []extension.Function{{FunctionName: "gate.Wait", FunctionInputs: "i32", FunctionRun: func(prgrm *ast.CXProgram, inputs []ast.CXValue, _ []ast.CXValue) {
			number := inputs[0].I32Get(prgrm)
			playing <- number
			<-releases[number]
		}}},
	}); err != nil {
		t.Fatal(err)
	}

	var ended [2]chan int
	var printed [2]bytes.Buffer
	for number := range ended {
		source := filepath.Join(t.TempDir(), "loop.cx")
		program := "package main\nimport \"sys/sound\"\nimport \"sys/gate\"\nfunc main() {\n\tvar problem str\n\tproblem = sound.LoopStart(\"square,74,0,360,30\", 100, 4)\n\tprintf(\"[%s]\", problem)\n\tgate.Wait(" + string(rune('0'+number)) + ")\n}\n"
		if err := os.WriteFile(source, []byte(program), 0o600); err != nil {
			t.Fatal(err)
		}
		ended[number] = make(chan int, 1)
		go func() {
			ended[number] <- cx.ProgramRun([]string{source}, cx.ProgramRunOptions{ProgramRunOptionsStdoutWriter: &printed[number], ProgramRunOptionsStderrWriter: &printed[number]})
		}()
	}
	var order []int32
	for range ended {
		select {
		case number := <-playing:
			order = append(order, number)
		case <-time.After(programsConcurrentDeadline):
			for _, release := range releases {
				close(release)
			}
			t.Fatalf("only the programs %v play, so they take turns", order)
		}
	}

	playingCount := func() (playing int, closed int) {
		outputsLock.Lock()
		defer outputsLock.Unlock()
		for _, output := range outputs {
			loopPlaying, outputClosed := output.stateGet()
			if loopPlaying {
				playing++
			}
			if outputClosed {
				closed++
			}
		}
		return playing, closed
	}
	if playing, closed := playingCount(); playing != 2 || closed != 0 {
		t.Errorf("%d loops play and %d are closed while both programs run, want 2 and 0", playing, closed)
	}
	for step, want := range [2]int{1, 0} {
		close(releases[step])
		if code := <-ended[step]; code != 0 || printed[step].String() != "[]" {
			t.Errorf("program %d: exit %d, output %q", step, code, printed[step].String())
		}
		if playing, closed := playingCount(); playing != want || closed != step+1 {
			t.Errorf("%d loops play and %d are closed after %d programs ended, want %d and %d", playing, closed, step+1, want, step+1)
		}
	}
	if left := len(programSounds); left != 0 {
		t.Errorf("%d programs left their sound behind", left)
	}
}
