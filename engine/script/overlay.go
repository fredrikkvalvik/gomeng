package script

import (
	"fmt"
	"reflect"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// Overlay is something that only who makes the game sees, for the Overlays of a system.
type Overlay = api.Overlay

// Lines is what an overlay draws with.
type Lines = api.Lines

// Overlayer is implemented by scripts that show in the editor what players do not see, such as
// how far something reaches. The overlay has the name of the script.
type Overlayer interface {
	// Overlay draws it for the entity of the script. Places count from where its Position
	// does. It is called while the overlay is seen, also before the game plays and so before
	// Start, and cannot change anything.
	Overlay(ctx Context, lines Lines)
}

// checkOverlay finds an Overlay that would never be called.
func checkOverlay(s Script) {
	if _, has := reflect.TypeOf(s).MethodByName("Overlay"); has && !hasOverlay(s) {
		panic(fmt.Sprintf("script: Overlay of %s must be Overlay(ctx script.Context, lines script.Lines)", s.ScriptName()))
	}
}

func hasOverlay(s Script) bool { _, ok := s.(Overlayer); return ok }

// Overlay lets a script draw its overlay, if it has one and has not failed.
func (h *Host) Overlay(id int, lines api.Lines) (err error) {
	defer catch(&err)
	in, err := h.get(id)
	if err != nil {
		return err
	}
	if o, ok := in.script.(Overlayer); ok && !in.stopped {
		h.overlay = true
		defer func() { h.overlay = false }()
		o.Overlay(in.ctx, lines)
	}
	return nil
}

// changes stops an overlay that wants to change something.
func (h *Host) changes() {
	if h.overlay {
		panic(api.OnlyDraws)
	}
}
