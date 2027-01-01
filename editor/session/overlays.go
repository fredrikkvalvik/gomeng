package session

import (
	"maps"
	"slices"

	"github.com/fredrikkvalvik/gomeng/editor/settings"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// ShowOverlays shows other overlays from now on, also the next time that somebody opens the game.
func (s *Session) ShowOverlays(overlays settings.Overlays) {
	s.update(func() {
		s.overlays = overlays
		s.settings.KeepOverlays(overlays)
		s.send(overlaysMessage(overlays))
	})
}

func overlaysMessage(o settings.Overlays) protocol.ShowOverlays {
	if !o.On {
		return protocol.ShowOverlays{}
	}
	return protocol.ShowOverlays{Names: slices.Sorted(maps.Keys(o.Chosen)), HidePictures: o.HidePictures}
}
