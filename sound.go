// Package cxsound binds a small synthesizer for CX as the library sound,
// sys/sound. A CX program plays single tones and loops a tune it gives as
// text. Under js/wasm in a page, as in the skywire desk shell, the sound is
// Web Audio; elsewhere every function does nothing, so a program runs the
// same without sound.
package cxsound

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

// The waves of TonePlay and of the notes of LoopStart.
const (
	WaveSquare   int32 = 0
	WaveTriangle int32 = 1
	WaveSawtooth int32 = 2
	WaveSine     int32 = 3
)

// soundWaveNames are the Web Audio oscillator types, indexed by wave.
var soundWaveNames = [...]string{"square", "triangle", "sawtooth", "sine"}

// soundNote is one note of a loop: a wave and a MIDI pitch, starting at a
// step of the loop and held for a time, at a volume from 0 to 100.
type soundNote struct {
	wave                 int32
	pitch                int32
	startStep            int32
	durationMilliseconds int32
	volumePercent        int32
}

// soundNotesParse reads the notes of LoopStart: entries separated by white
// space, each "wave,pitch,startStep,durationMilliseconds,volumePercent"
// with the wave as its name, such as "square,74,0,360,30".
func soundNotesParse(text string) ([]soundNote, error) {
	var notes []soundNote
	for _, entry := range strings.Fields(text) {
		fields := strings.Split(entry, ",")
		if len(fields) != 5 {
			return nil, fmt.Errorf("note %q: want wave,pitch,startStep,durationMilliseconds,volumePercent", entry)
		}
		wave := int32(-1)
		for index, name := range soundWaveNames {
			if fields[0] == name {
				wave = int32(index)
			}
		}
		if wave < 0 {
			return nil, fmt.Errorf("note %q: unknown wave %q", entry, fields[0])
		}
		var numbers [4]int32
		for index := range numbers {
			number, err := strconv.ParseInt(fields[index+1], 10, 32)
			if err != nil || number < 0 {
				return nil, fmt.Errorf("note %q: %q is not a number from 0", entry, fields[index+1])
			}
			numbers[index] = int32(number)
		}
		if numbers[0] > 127 || numbers[3] > 100 {
			return nil, fmt.Errorf("note %q: pitch over 127 or volume over 100", entry)
		}
		notes = append(notes, soundNote{wave, numbers[0], numbers[1], numbers[2], numbers[3]})
	}
	return notes, nil
}

// soundPitchFrequency is the frequency in Hz of a MIDI pitch.
func soundPitchFrequency(pitch int32) float64 {
	return 440 * math.Pow(2, float64(pitch-69)/12)
}

// soundOutput is what plays the notes of one program.
type soundOutput interface {
	tonePlay(note soundNote, delayMilliseconds int32)
	loopStart(notes []soundNote, stepMilliseconds int32, loopSteps int32)
	loopStop()
	close()
}

// ProgramSound is the loop and the tones of one program.
type ProgramSound struct{ programSoundOutput soundOutput }

// ProgramSoundNew returns a sound that plays nothing yet.
func ProgramSoundNew() *ProgramSound { return &ProgramSound{soundOutputNew()} }

// LoopStart plays notes as a loop of loopSteps steps of stepMilliseconds
// each, from the top, until LoopStop or another LoopStart. The notes may
// come in any order. It returns the problem with the notes, or "".
func (programSound *ProgramSound) LoopStart(notes string, stepMilliseconds int32, loopSteps int32) string {
	parsed, err := soundNotesParse(notes)
	if err != nil {
		return err.Error()
	}
	if stepMilliseconds <= 0 || loopSteps <= 0 {
		return "the step and the loop length must be over 0"
	}
	for _, note := range parsed {
		if note.startStep >= loopSteps {
			return fmt.Sprintf("a note starts at step %d of a loop of %d", note.startStep, loopSteps)
		}
	}
	slices.SortStableFunc(parsed, func(a, b soundNote) int { return int(a.startStep - b.startStep) })
	programSound.programSoundOutput.loopStart(parsed, stepMilliseconds, loopSteps)
	return ""
}

// LoopStop stops the loop at once.
func (programSound *ProgramSound) LoopStop() { programSound.programSoundOutput.loopStop() }

// TonePlay plays one note of wave and MIDI pitch after delayMilliseconds,
// held for durationMilliseconds, at volumePercent from 0 to 100.
func (programSound *ProgramSound) TonePlay(wave int32, pitch int32, delayMilliseconds int32, durationMilliseconds int32, volumePercent int32) {
	if wave < 0 || int(wave) >= len(soundWaveNames) || pitch < 0 || pitch > 127 || delayMilliseconds < 0 || durationMilliseconds <= 0 || volumePercent <= 0 {
		return
	}
	programSound.programSoundOutput.tonePlay(soundNote{wave, pitch, 0, durationMilliseconds, min(volumePercent, 100)}, delayMilliseconds)
}

// Close stops the loop and the tones at once.
func (programSound *ProgramSound) Close() { programSound.programSoundOutput.close() }
