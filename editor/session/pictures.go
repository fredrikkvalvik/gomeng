package session

import (
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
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

// StandStill says if the scene of a game that plays and all previews stand still. See
// protocol.StandStill.
func (s *Session) StandStill(on bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.standsStill != on {
		s.standsStill = on
		s.send(protocol.StandStill{On: on})
	}
}

// ShowPreview asks for pictures of something by itself. They come whenever it looks
// different, until their space is empty. See protocol.ShowPreview for what they can be.
// Each workbench has its own. It leaves out a Try that the workbench may not make.
func (w *Workbench) ShowPreview(show protocol.ShowPreview) {
	s := w.s
	s.mu.Lock()
	defer s.mu.Unlock()
	if !w.isOpen() {
		return
	}
	if show.Try != nil && w.mayChange(partsInData(show.Try), !w.isMain()) != nil {
		show.Try = nil
	}
	show.ID = w.id
	w.preview = show
	s.send(w.preview)
}

// DrawThumbnail asks for a small picture of a model or a template, which comes later. Only
// the last one gets an answer. See protocol.DrawThumbnail.
func (s *Session) DrawThumbnail(file paths.InGame, side int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.thumbnail = protocol.DrawThumbnail{File: file, Side: side}
	s.send(s.thumbnail)
}

// Pick finds the topmost entity at a point on the game's screen. It
// calls picked later, with nil if there is none. Only the last Pick gets an
// answer.
func (s *Session) Pick(at api.Vec2, picked func(*protocol.Placement)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.send(protocol.Pick{ID: s.pick.ask(picked), At: at})
}

// Measure finds out how far everything goes that the game shows. It calls measured
// later. Only the last Measure gets an answer.
func (s *Session) Measure(measured func(scene.Extent)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.send(protocol.Measure{ID: s.measure.ask(measured)})
}

// question is something that the session asks the game. Only the last one gets an answer.
type question[T any] struct {
	last     int     // the ID of it
	answered func(T) // or nil if nothing waits
}

// ask notes what waits for the answer, and returns the ID for the message.
func (q *question[T]) ask(answered func(T)) int {
	q.last++
	q.answered = answered
	return q.last
}

// answer hands on what a game has said to the question with an ID, if that is still of use.
func answer[T any](s *Session, from *game, q *question[T], id int, says T) {
	s.mu.Lock()
	answered := q.answered
	wanted := s.game == from && id == q.last && answered != nil
	if wanted {
		q.answered = nil
	}
	s.mu.Unlock()
	if wanted {
		answered(says)
	}
}

func (s *Session) showPicture(from *game, p protocol.Picture) {
	s.mu.Lock() // held during the call, so that no picture of an old game comes late
	defer s.mu.Unlock()
	if s.game == from {
		s.out.Pictured(p)
	}
}

func (s *Session) showPreviewPicture(from *game, p protocol.PreviewPicture) {
	s.mu.Lock() // see showPicture
	defer s.mu.Unlock()
	if s.game != from {
		return
	}
	for _, w := range s.all() {
		if w.id == p.ID {
			w.out.PreviewPictured(p)
		}
	}
}

func (s *Session) showThumbnail(from *game, t protocol.Thumbnail) {
	s.mu.Lock() // see showPicture
	defer s.mu.Unlock()
	if s.game != from {
		return // the new game draws it again
	}
	if t.File == s.thumbnail.File {
		s.thumbnail = protocol.DrawThumbnail{}
	}
	s.out.ThumbnailDrawn(t)
}
