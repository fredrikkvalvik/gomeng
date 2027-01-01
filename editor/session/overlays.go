package session

import (
	"maps"
	"slices"

	"github.com/fredrikkvalvik/gomeng/editor/settings"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

var (
	overlaysOn   = settings.New("overlays.on", false, "If the chosen overlays show over the game", settings.LocalOnly)
	hidePictures = settings.New("overlays.hide_pictures", false, "If nothing but those shows then", settings.LocalOnly)
	overlay      = settings.NewFamily[bool]("overlays.chosen.*", "If an overlay is chosen", settings.LocalOnly)
)

// Overlays says which overlays the user sees over the game: lines that players do not see, such as
// those around colliders.
type Overlays struct {
	On           bool // the others count only then
	HidePictures bool
	Chosen       map[string]bool // by name, never changed in place, because views share it
}

// overlaysIn returns what the user has chosen before.
func overlaysIn(s settings.Settings) Overlays {
	return Overlays{On: overlaysOn.Get(s), HidePictures: hidePictures.Get(s), Chosen: overlay.Get(s)}
}

// Any says if there is something to turn on.
func (o Overlays) Any() bool { return o.HidePictures || len(o.Chosen) > 0 }

// Equal says if they show the same.
func (o Overlays) Equal(other Overlays) bool {
	return o.On == other.On && o.HidePictures == other.HidePictures && maps.Equal(o.Chosen, other.Chosen)
}

// With returns them with one that is chosen or not. Choosing one turns them on.
func (o Overlays) With(name string, chosen bool) Overlays {
	o.Chosen = maps.Clone(o.Chosen)
	if !chosen {
		delete(o.Chosen, name)
		return o
	}
	if o.Chosen == nil {
		o.Chosen = map[string]bool{}
	}
	o.Chosen[name], o.On = true, true
	return o
}

// ShowOverlays shows other overlays from now on, also the next time that somebody opens the game.
func (s *Session) ShowOverlays(overlays Overlays) {
	s.update(func() {
		s.overlays = overlays
		s.settings.Keep(overlaysOn.To(overlays.On), hidePictures.To(overlays.HidePictures), overlay.To(overlays.Chosen))
		s.send(overlaysMessage(overlays))
	})
}

func overlaysMessage(o Overlays) protocol.ShowOverlays {
	if !o.On {
		return protocol.ShowOverlays{}
	}
	return protocol.ShowOverlays{Names: slices.Sorted(maps.Keys(o.Chosen)), HidePictures: o.HidePictures}
}
