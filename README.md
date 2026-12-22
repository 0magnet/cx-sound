# cx-sound

A small synthesizer for [CX](https://github.com/skycoin/skycoin-cx) programs,
the library `sound` (`import "sys/sound"`). A program plays single tones and
loops a tune it gives as text.

Under js/wasm in a page, such as a program run from the skywire desk shell
(websh), the sound is Web Audio. Everywhere else every function does
nothing, so a program runs the same with no sound. The library reaches
nothing but the speakers, so it needs no `--enable`.

Register it with a cx through the extension API of skycoin-cx:

```go
package main

import (
	cxsound "github.com/0magnet/cx-sound"
	cx "github.com/skycoin/skycoin-cx/t11-cx-command-cx"
)

func main() { cx.MainWithLibraries(cxsound.Library()) }
```

`cmd/cx` is that program.

## Functions

| Function | |
|---|---|
| `sound.TonePlay(wave i32, pitch i32, delayMilliseconds i32, durationMilliseconds i32, volumePercent i32)` | Plays one note of a MIDI pitch after a delay. |
| `sound.LoopStart(notes str, stepMilliseconds i32, loopSteps i32) (problem str)` | Loops the notes, a loop of `loopSteps` steps, from the top until `LoopStop` or another `LoopStart`. `problem` is `""` or what is wrong with the notes. |
| `sound.LoopStop()` | Stops the loop at once. |

The waves are 0 square, 1 triangle, 2 sawtooth and 3 sine. Volumes go from
0 to 100.

The notes of `LoopStart` are entries separated by white space, each
`wave,pitch,startStep,durationMilliseconds,volumePercent` with the wave as
its name, in any order:

```
square,74,0,360,30 square,74,4,540,30 triangle,50,0,160,55
```

The loop schedules its notes 1.5 s ahead, so a program that stops without
`LoopStop` leaves at most that much playing. cx stops the loop when a run
ends. Each program has its own loop and tones, so several programs in one
process play at the same time, and one that ends stops only its own sound.

## Tests

`go test ./...` checks the note parser and runs `testdata/sound.cx` through
a cx with the library. The Web Audio output is checked by hand in a page.
