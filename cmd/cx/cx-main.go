// Command cx is cx of skycoin-cx with the sound library, sys/sound.
package main

import (
	cxsound "github.com/0magnet/cx-sound"
	cx "github.com/skycoin/skycoin-cx/t11-cx-command-cx"
)

func main() { cx.MainWithLibraries(cxsound.Library()) }
