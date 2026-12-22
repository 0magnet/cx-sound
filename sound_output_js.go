//go:build js

package cxsound

import (
	"sync"
	"syscall/js"
	"time"
)

// soundScheduleAheadSeconds is how far ahead the loop schedules its notes,
// so a program that dies leaves at most this much of the tune playing.
const soundScheduleAheadSeconds = 1.5

// soundScheduleInterval is how often the loop schedules more notes.
const soundScheduleInterval = 500 * time.Millisecond

// soundMasterVolume is the gain every sound goes through.
const soundMasterVolume = 0.18

// soundWebAudio plays one program through Web Audio. The context is made on the first
// sound, after the user typed, as browsers allow audio only then.
type soundWebAudio struct {
	mutex   sync.Mutex
	context js.Value
	master  js.Value
	loopBus js.Value
	loopEnd chan struct{}
}

// soundOutputNew makes the output of a program. The tests replace it.
var soundOutputNew = func() soundOutput { return &soundWebAudio{} }

func (s *soundWebAudio) contextReady() bool {
	if s.context.Truthy() {
		s.context.Call("resume")
		return true
	}
	constructor := js.Global().Get("AudioContext")
	if !constructor.Truthy() {
		constructor = js.Global().Get("webkitAudioContext")
	}
	if !constructor.Truthy() {
		return false
	}
	s.context = constructor.New()
	s.master = s.context.Call("createGain")
	s.master.Get("gain").Set("value", soundMasterVolume)
	s.master.Call("connect", s.context.Get("destination"))
	return true
}

func (s *soundWebAudio) now() float64 { return s.context.Get("currentTime").Float() }

// noteSchedule plays note on bus from start, with a short attack and a
// decay, so notes in a row stay separate.
func (s *soundWebAudio) noteSchedule(bus js.Value, note soundNote, start float64) {
	duration := float64(note.durationMilliseconds) / 1000
	oscillator := s.context.Call("createOscillator")
	oscillator.Set("type", soundWaveNames[note.wave])
	oscillator.Get("frequency").Set("value", soundPitchFrequency(note.pitch))
	envelope := s.context.Call("createGain")
	gain := envelope.Get("gain")
	gain.Call("setValueAtTime", 0.0001, start)
	gain.Call("exponentialRampToValueAtTime", float64(note.volumePercent)/100, start+0.01)
	gain.Call("exponentialRampToValueAtTime", 0.0001, start+duration)
	oscillator.Call("connect", envelope)
	envelope.Call("connect", bus)
	oscillator.Call("start", start)
	oscillator.Call("stop", start+duration+0.02)
}

func (s *soundWebAudio) tonePlay(note soundNote, delayMilliseconds int32) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.contextReady() {
		s.noteSchedule(s.master, note, s.now()+float64(delayMilliseconds)/1000)
	}
}

func (s *soundWebAudio) loopStart(notes []soundNote, stepMilliseconds int32, loopSteps int32) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if !s.contextReady() {
		return
	}
	s.loopStopLocked()
	bus := s.context.Call("createGain")
	bus.Call("connect", s.master)
	end := make(chan struct{})
	s.loopBus, s.loopEnd = bus, end
	if len(notes) == 0 {
		return
	}
	step := float64(stepMilliseconds) / 1000
	length := step * float64(loopSteps)
	origin := s.now() + 0.05
	next, pass := 0, 0
	schedule := func() {
		s.mutex.Lock()
		defer s.mutex.Unlock()
		select {
		case <-end:
			return // stopped while this waited for the mutex
		default:
		}
		horizon := s.now() + soundScheduleAheadSeconds
		for {
			start := origin + float64(pass)*length + float64(notes[next].startStep)*step
			if start > horizon {
				return
			}
			s.noteSchedule(bus, notes[next], start)
			if next++; next == len(notes) {
				next, pass = 0, pass+1
			}
		}
	}
	go func() {
		ticker := time.NewTicker(soundScheduleInterval)
		defer ticker.Stop()
		for {
			select {
			case <-end:
				return
			default:
			}
			schedule()
			select {
			case <-end:
				return
			case <-ticker.C:
			}
		}
	}()
}

func (s *soundWebAudio) loopStop() {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.loopStopLocked()
}

// loopStopLocked silences the loop at once by cutting off its bus.
func (s *soundWebAudio) loopStopLocked() {
	if s.loopEnd != nil {
		close(s.loopEnd)
		s.loopEnd = nil
	}
	if s.loopBus.Truthy() {
		s.loopBus.Call("disconnect")
		s.loopBus = js.Undefined()
	}
}

func (s *soundWebAudio) close() {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.loopStopLocked()
	if s.context.Truthy() {
		s.context.Call("close")
		s.context, s.master = js.Undefined(), js.Undefined()
	}
}
