//go:build !js

package cxsound

// soundSilent is the output outside a page: it plays nothing.
type soundSilent struct{}

// soundOutputNew makes the output of a program. The tests replace it.
var soundOutputNew = func() soundOutput { return soundSilent{} }

func (soundSilent) tonePlay(soundNote, int32)           {}
func (soundSilent) loopStart([]soundNote, int32, int32) {}
func (soundSilent) loopStop()                           {}
func (soundSilent) close()                              {}
