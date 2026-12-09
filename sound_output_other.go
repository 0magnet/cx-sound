//go:build !js

package cxsound

// soundSilent is the output outside a page: it plays nothing.
type soundSilent struct{}

var soundOutput soundSilent

func (soundSilent) tonePlay(soundNote, int32)           {}
func (soundSilent) loopStart([]soundNote, int32, int32) {}
func (soundSilent) loopStop()                           {}
func (soundSilent) close()                              {}
