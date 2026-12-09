package cxsound

import (
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	"github.com/skycoin/skycoin-cx/t4-cx-runtime-extension"
)

// Library returns the sound library for extension.LibraryRegister. It
// reaches nothing but the speakers, so it needs no --enable.
func Library() extension.Library {
	return extension.Library{
		LibraryRunEnd: soundRunEnd,
		LibraryFunctions: []extension.Function{
			{FunctionName: "sound.LoopStart", FunctionInputs: "str i32 i32", FunctionOutputs: "str", FunctionRun: opLoopStart},
			extension.Bind("sound.LoopStop", extension.NoneToNone(LoopStop)),
			{FunctionName: "sound.TonePlay", FunctionInputs: "i32 i32 i32 i32 i32", FunctionRun: opTonePlay},
		},
	}
}

func opLoopStart(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	problem := LoopStart(string(inputs[0].StrBytesGet(prgrm)), inputs[1].I32Get(prgrm), inputs[2].I32Get(prgrm))
	outputs[0].StrBytesSet(prgrm, []byte(problem))
}

func opTonePlay(prgrm *ast.CXProgram, inputs []ast.CXValue, _ []ast.CXValue) {
	TonePlay(inputs[0].I32Get(prgrm), inputs[1].I32Get(prgrm), inputs[2].I32Get(prgrm), inputs[3].I32Get(prgrm), inputs[4].I32Get(prgrm))
}
