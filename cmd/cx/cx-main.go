// Command cx is cx of skycoin-cx with the sound library, sys/sound.
package main

import (
	cxsound "github.com/skycoin/skycoin-cx-sound"
	cx "github.com/skycoin/skycoin-cx/t11-cx-command-cx"
)

func main() { cx.MainWithLibraries(cxsound.Library()) }
