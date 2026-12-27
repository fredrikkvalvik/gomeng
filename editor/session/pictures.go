package session

import (
	"image"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// ShowPictures asks for pictures of the running scene that just fit in a space,
// in pixels. They come whenever the scene looks different, until the space is
// empty. pan is the place on the game's screen that is in their corner.
func (s *Session) ShowPictures(space image.Point, pan api.Vec2) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.show = protocol.Show{Space: space, Pan: pan}
	s.send(s.show)
}

// Pick finds the topmost entity at a point on the game's screen. It
// calls picked later, with nil if there is none. Only the last Pick gets an
// answer.
func (s *Session) Pick(at api.Vec2, picked func(*protocol.Placement)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lastPick++
	s.picked = picked
	s.send(protocol.Pick{ID: s.lastPick, At: at})
}

func (s *Session) showPicture(from *game, p protocol.Picture) {
	s.mu.Lock() // held during the call, so that no picture of an old game comes late
	defer s.mu.Unlock()
	if s.game == from {
		s.pictured(p)
	}
}

func (s *Session) answerPick(from *game, m protocol.Picked) {
	s.mu.Lock()
	picked := s.picked
	wanted := s.game == from && m.ID == s.lastPick && picked != nil
	if wanted {
		s.picked = nil
	}
	s.mu.Unlock()
	if wanted {
		picked(m.Hit)
	}
}
