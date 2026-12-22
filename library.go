package cxsound

import (
	"sync"

	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	"github.com/skycoin/skycoin-cx/t4-cx-runtime-extension"
)

// programSounds holds the sound of each program that played one, until its
// run ends. programSoundsLock guards the map, as programs run at once.
var (
	programSoundsLock sync.Mutex
	programSounds     = map[*ast.CXProgram]*ProgramSound{}
)

// Library returns the sound library for extension.LibraryRegister. It
// reaches nothing but the speakers, so it needs no --enable. Each program has
// its own loop and tones, so programs with sound run at the same time in one
// process.
func Library() extension.Library {
	return extension.Library{
		LibraryProgramsConcurrent: true,
		LibraryProgramRunEnd:      programSoundEnd,
		LibraryFunctions: []extension.Function{
			{FunctionName: "sound.LoopStart", FunctionInputs: "str i32 i32", FunctionOutputs: "str", FunctionRun: opLoopStart},
			{FunctionName: "sound.LoopStop", FunctionRun: opLoopStop},
			{FunctionName: "sound.TonePlay", FunctionInputs: "i32 i32 i32 i32 i32", FunctionRun: opTonePlay},
		},
	}
}

// programSoundOf returns the sound of prgrm, a new one at its first call.
func programSoundOf(prgrm *ast.CXProgram) *ProgramSound {
	programSoundsLock.Lock()
	defer programSoundsLock.Unlock()
	programSound, found := programSounds[prgrm]
	if !found {
		programSound = ProgramSoundNew()
		programSounds[prgrm] = programSound
	}
	return programSound
}

// programSoundEnd stops what prgrm left playing when its run ends.
func programSoundEnd(prgrm *ast.CXProgram) {
	programSoundsLock.Lock()
	programSound, found := programSounds[prgrm]
	delete(programSounds, prgrm)
	programSoundsLock.Unlock()
	if found {
		programSound.Close()
	}
}

func opLoopStart(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	problem := programSoundOf(prgrm).LoopStart(string(inputs[0].StrBytesGet(prgrm)), inputs[1].I32Get(prgrm), inputs[2].I32Get(prgrm))
	outputs[0].StrBytesSet(prgrm, []byte(problem))
}

func opLoopStop(prgrm *ast.CXProgram, _ []ast.CXValue, _ []ast.CXValue) {
	programSoundOf(prgrm).LoopStop()
}

func opTonePlay(prgrm *ast.CXProgram, inputs []ast.CXValue, _ []ast.CXValue) {
	programSoundOf(prgrm).TonePlay(inputs[0].I32Get(prgrm), inputs[1].I32Get(prgrm), inputs[2].I32Get(prgrm), inputs[3].I32Get(prgrm), inputs[4].I32Get(prgrm))
}
