package session

import (
	"image"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// ShowPictures asks for pictures of the running scene. They come whenever it looks
// different, until their space is empty. See protocol.Show for what they can be.
func (s *Session) ShowPictures(show protocol.Show) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.show = show
	s.send(s.show)
}

// ShowEntry asks for pictures of an entry of data by itself that just fit in a space,
// in pixels. They come whenever it looks different, until the space is empty. Asking
// again for the same starts it over. What is around the entry is in them too; see
// protocol.ShowEntry.
func (s *Session) ShowEntry(at Place, space image.Point, around scene.Rect) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.showEntry = protocol.ShowEntry{Table: at.Table, Key: at.Key, Space: space, Around: around}
	s.send(s.showEntry)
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

// Measure finds out how far everything goes that the game shows. It calls measured
// later. Only the last Measure gets an answer.
func (s *Session) Measure(measured func(scene.Extent)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lastMeasure++
	s.measured = measured
	s.send(protocol.Measure{ID: s.lastMeasure})
}

func (s *Session) showPicture(from *game, p protocol.Picture) {
	s.mu.Lock() // held during the call, so that no picture of an old game comes late
	defer s.mu.Unlock()
	if s.game == from {
		s.pictured(p)
	}
}

func (s *Session) showEntryPicture(from *game, p protocol.EntryPicture) {
	s.mu.Lock() // see showPicture
	defer s.mu.Unlock()
	if s.game == from {
		s.entryPictured(p)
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

func (s *Session) answerMeasure(from *game, m protocol.Measured) {
	s.mu.Lock()
	measured := s.measured
	wanted := s.game == from && m.ID == s.lastMeasure && measured != nil
	if wanted {
		s.measured = nil
	}
	s.mu.Unlock()
	if wanted {
		measured(m.Extent)
	}
}
