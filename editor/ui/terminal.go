package ui

import (
	"bytes"
	"io"
	"log"
)

// quietTerminal leaves out of the terminal what FluidUI says about the graphics card each
// time. It has no setting for that. What goes wrong still shows, as it is logged the same way.
func quietTerminal() { log.SetOutput(withoutHardware{log.Writer()}) }

type withoutHardware struct{ io.Writer }

func (w withoutHardware) Write(line []byte) (int, error) {
	if bytes.Contains(line, []byte("FluidUI: hardware: ")) {
		return len(line), nil
	}
	return w.Writer.Write(line)
}
