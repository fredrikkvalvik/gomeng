package engine

import (
	"log/slog"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scripting"
)

// scriptCopy is a copy of the scripts of the real game, for a second one that the editor shows
// something with.
type scriptCopy struct {
	scripts *scripting.Manager // nil until the first copy has come
	types   *api.Types         // those of the real game when it was time to copy the scripts
	copying chan copyResult    // nil unless scripts are being copied
	log     *problemLog        // of the scripts, and for the game that uses them
}

type copyResult struct {
	scripts *scripting.Manager
	log     *problemLog
	err     error
}

// follow gets a new copy whenever the real game has new scripts. It returns true when one has
// come, and then those from before are gone.
func (c *scriptCopy) follow(real *game) bool {
	if types := real.scripts.Types(); types != c.types && c.copying == nil {
		c.types = types
		done := make(chan copyResult, 1)
		c.copying = done
		go func() {
			log := &problemLog{}
			scripts, err := real.scripts.Copy(slog.New(log))
			done <- copyResult{scripts, log, err}
		}()
	}
	select {
	case r := <-c.copying:
		c.copying = nil
		if r.err != nil {
			if c.scripts == nil {
				real.logger().Error("previews do not work", "error", r.err)
			}
			return false // the real game says what is wrong with new scripts
		}
		if c.scripts != nil {
			c.scripts.Close()
		}
		c.scripts, c.log = r.scripts, r.log
		return true
	default:
		return false
	}
}

// close ends a copy that is not used again.
func (c *scriptCopy) close() {
	if c.scripts != nil {
		c.scripts.Close()
	}
	if c.copying != nil {
		go func() {
			if r := <-c.copying; r.scripts != nil {
				r.scripts.Close()
			}
		}()
	}
}
