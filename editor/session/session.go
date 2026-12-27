// Package session is the editor without its window: it builds and runs a game,
// holds the scene being edited and keeps the two the same.
package session

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"reflect"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/value"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// saveTime is how long a game gets to hand over its state.
const saveTime = 2 * time.Second

// Phase is what the game is doing.
type Phase string

// The phases of a session.
const (
	Building Phase = "Building" // for the first time, or again after it stopped
	Starting Phase = "Starting"
	Running  Phase = "Running"
	Stopped  Phase = "Stopped"
)

// View is everything there is to show about a session.
type View struct {
	Phase      Phase
	Rebuilding bool   // a new version is on its way while the old one runs
	Problem    string // what is wrong now, if anything
	Playing    bool
	Entities   []Entity
	Selected   *protocol.EntityState // nil if nothing is selected
}

// Entity is a line in the entity tree.
type Entity struct{ ID, Parent, Name string }

// Session edits one game. It runs it, and replaces the running game when its
// code changes. The methods can be used from any goroutine.
type Session struct {
	launcher launcher
	cancel   context.CancelFunc
	done     chan struct{}
	runAgain chan struct{}
	changed  func(View)

	notifying sync.Mutex // held while calling changed, so views arrive in order

	mu       sync.Mutex // guards the fields below
	phase    Phase
	building bool
	problems problems
	playing  bool
	scene    *scene.Scene // the editor's copy; nil until the first game sends it
	game     *game        // nil unless a game is running
	moving   bool         // a new game is taking over from game
	selected string       // an entity ID
	live     *protocol.EntityState
	changes  map[int]change // made in game, by the ID of the message
	lastID   int
}

// problems are kept apart, because each is solved in its own way.
type problems struct {
	game    string // it does not build or has crashed
	scripts string // the game says when this changes
	edit    string // the last edit was refused
}

// change is an edit the game may still refuse.
type change struct {
	edit, undo scene.Edit
	late       bool // the game that takes over has not seen it
}

// Start builds and launches the game in dir. It calls changed, one call at a
// time, whenever there is something new to show. changed must not call the
// session.
func Start(dir string, changed func(View)) *Session {
	return start(&project{dir: dir}, changed)
}

func start(from launcher, changed func(View)) *Session {
	ctx, cancel := context.WithCancel(context.Background())
	s := &Session{
		launcher: from, cancel: cancel, changed: changed,
		done: make(chan struct{}), runAgain: make(chan struct{}, 1),
		changes: map[int]change{},
	}
	go func() {
		defer close(s.done)
		defer from.clean()
		s.run(ctx)
	}()
	return s
}

// Close stops the game and waits until it is gone.
func (s *Session) Close() {
	s.cancel()
	<-s.done
}

// Run starts the game again after it has stopped.
func (s *Session) Run() {
	select {
	case s.runAgain <- struct{}{}:
	default: // it is about to already
	}
}

// Stop puts the running game back to the scene as it was edited, paused.
func (s *Session) Stop() {
	s.update(func() {
		if s.game == nil {
			return
		}
		doc, err := s.scene.Document()
		if err != nil {
			s.problems.edit = err.Error()
			return
		}
		s.playing = false
		s.send(protocol.Play{})
		s.send(protocol.Load{State: scene.State{Document: doc}})
	})
}

// Select chooses the entity to show. An empty ID selects nothing.
func (s *Session) Select(id string) {
	s.update(func() {
		s.selected, s.live = id, nil
		s.send(protocol.Select{Entity: id})
	})
}

// SetPlaying starts or pauses the game's scripts.
func (s *Session) SetPlaying(playing bool) {
	s.update(func() {
		if s.game != nil {
			s.playing = playing
			s.send(protocol.Play{Playing: playing})
		}
	})
}

// Edit changes the editor's scene, and the running game if there is one. The
// game can still refuse it: then it is undone, and the view says why.
func (s *Session) Edit(edit scene.Edit) error {
	err := errors.New("the game has not started yet")
	s.update(func() {
		if s.scene == nil {
			return
		}
		var undo scene.Edit
		if undo, err = s.scene.Apply(edit); err != nil {
			return
		}
		s.problems.edit = ""
		s.live = withEdit(s.live, edit)
		if s.game != nil {
			s.lastID++
			s.changes[s.lastID] = change{edit: edit, undo: undo, late: s.moving}
			s.send(protocol.Change{ID: s.lastID, Edit: edit})
		}
	})
	return err
}

// run keeps a game running until ctx ends. Only it starts and replaces games.
func (s *Session) run(ctx context.Context) {
	var current *game
	for ctx.Err() == nil {
		current = s.cycle(ctx, current)
	}
	if current != nil {
		current.stop()
		<-current.ended
	}
	s.update(func() { s.phase, s.building, s.playing, s.game, s.live = Stopped, false, false, nil, nil })
}

// cycle builds the game, starts it in place of current, and waits until that
// has to be done again. It returns the game that runs then, if any.
func (s *Session) cycle(ctx context.Context, current *game) *game {
	watching, stopWatching := context.WithCancel(ctx)
	defer stopWatching()
	codeChanged := make(chan struct{}, 1)
	next, err := s.renew(ctx, current, func(changed func(context.Context) bool) {
		if changed(watching) {
			codeChanged <- struct{}{}
		}
	})
	if next != nil {
		current = next
	}
	if ctx.Err() != nil {
		return current
	}
	s.update(func() {
		s.building = false
		s.problems.game = textOf(err)
		if current == nil {
			s.phase = Stopped
		}
	})

	failed := err != nil
	for {
		var ended <-chan struct{}
		if current != nil {
			ended = current.ended
		}
		select {
		case <-ctx.Done():
			return current
		case <-ended:
			failed = current.err != nil
			s.update(func() {
				s.phase, s.playing, s.game, s.live = Stopped, false, nil, nil
				s.problems = problems{game: textOf(current.err)}
			})
			current = nil
		case <-codeChanged:
			if current != nil || failed {
				return current
			}
			// A game that the user closed stays closed.
		case <-s.runAgain:
			if current == nil {
				return nil
			}
		}
	}
}

// renew builds the game and starts it in place of current, which may be nil.
// It returns nil if current should stay. It calls watch in a goroutine, with
// what waits for the next change to the code.
func (s *Session) renew(ctx context.Context, current *game, watch func(changed func(context.Context) bool)) (next *game, err error) {
	s.update(func() {
		s.building = true
		if current == nil {
			s.phase = Building
		}
	})
	changed, err := s.launcher.build(ctx)
	go watch(changed)
	if err != nil {
		return nil, err
	}
	if current != nil && current.hasEnded() {
		return nil, nil // the user closed it meanwhile, so it stays closed
	}
	if current == nil {
		s.update(func() { s.phase = Starting })
	}
	if next, err = launch(ctx, s.launcher); err != nil {
		return nil, err
	}
	if err := s.takeOver(next, current); err != nil {
		next.stop()
		<-next.ended
		return nil, err
	}
	go next.talk(func(m protocol.Message) { s.handle(next, m) })
	return next, nil
}

// takeOver lets next continue where current is, and ends current. If it fails,
// nothing has changed.
func (s *Session) takeOver(next, current *game) error {
	begin, err := s.whereToBegin(current)
	if err == nil {
		err = next.begin(begin)
	}
	var loaded *scene.Scene
	if err == nil && begin.State == nil {
		loaded, _, err = scene.FromDocument(next.scene) // the game has logged the warnings
	}
	s.update(func() {
		s.moving = false
		var late []int
		for id, c := range s.changes {
			if c.late {
				late = append(late, id)
			}
		}
		if err != nil {
			for _, id := range late {
				c := s.changes[id]
				c.late = false
				s.changes[id] = c
			}
			return
		}
		if loaded != nil {
			s.scene = loaded
		}
		s.game, s.phase = next, Running
		s.problems.scripts = ""
		s.send(protocol.Select{Entity: s.selected})
		s.send(protocol.Play{Playing: s.playing})
		slices.Sort(late)
		changes := s.changes
		s.changes = map[int]change{}
		for _, id := range late {
			c := changes[id]
			c.late = false
			s.changes[id] = c
			s.send(protocol.Change{ID: id, Edit: c.edit})
		}
	})
	if err != nil {
		return err
	}
	if current != nil {
		current.stop()
		<-current.ended
	}
	return nil
}

// whereToBegin gets the state of the running game. Without one, a game begins
// with the editor's scene, or the first time with its own.
func (s *Session) whereToBegin(current *game) (begin protocol.Begin, err error) {
	if current != nil {
		select {
		case <-current.saved: // one that came too late the last time
		default:
		}
		s.update(func() {
			s.moving = true // edits from here on are not in the state
			s.send(protocol.Save{})
		})
		select {
		case saved := <-current.saved:
			if saved.Problem != "" {
				return begin, fmt.Errorf("save the running game: %s", saved.Problem)
			}
			return protocol.Begin{State: &saved.State, Window: &saved.Window}, nil
		case <-current.ended:
		case <-time.After(saveTime):
			slog.Warn("the running game did not hand over its state, so the scene starts over")
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.scene == nil {
		return begin, nil
	}
	doc, err := s.scene.Document()
	if err != nil {
		return begin, err
	}
	return protocol.Begin{State: &scene.State{Document: doc}}, nil
}

// handle takes a message from a game.
func (s *Session) handle(from *game, m protocol.Message) {
	s.update(func() {
		if s.game != from {
			return // it has been replaced
		}
		switch m := m.(type) {
		case protocol.EntityState:
			if m.ID == s.selected {
				s.live = &m
			}
		case protocol.Refused:
			s.undo(m)
		case protocol.Scripts:
			s.problems.scripts = m.Problem
		case protocol.Ready:
			s.problems.edit = m.Problem // the answer to Stop
		default:
			slog.Warn("message from the game not understood", "type", fmt.Sprintf("%T", m))
		}
	})
}

// undo takes back an edit the game refused. Call it with mu held.
func (s *Session) undo(refused protocol.Refused) {
	s.problems.edit = refused.Reason
	c, ok := s.changes[refused.ID]
	if !ok {
		return
	}
	delete(s.changes, refused.ID)
	redo, err := s.scene.Apply(c.undo)
	if err != nil {
		slog.Error("refused edit not undone", "error", err)
		return
	}
	if !reflect.DeepEqual(redo.Value, c.edit.Value) {
		// The field has been edited again since, and that edit counts.
		if _, err := s.scene.Apply(redo); err != nil {
			slog.Error("newer edit not kept", "error", err)
		}
	}
}

// send sends a message if a game is running. Call it with mu held.
func (s *Session) send(m protocol.Message) {
	if s.game == nil {
		return
	}
	if err := s.game.conn.Send(m); err != nil {
		slog.Warn("message to the game not sent", "error", err) // run notices that it is gone
	}
}

// update makes a change and shows the result.
func (s *Session) update(change func()) {
	s.notifying.Lock()
	defer s.notifying.Unlock()
	s.mu.Lock()
	change()
	view := s.view()
	s.mu.Unlock()
	s.changed(view)
}

func (s *Session) view() View {
	v := View{
		Phase: s.phase, Rebuilding: s.building && s.phase == Running,
		Problem: s.problems.String(), Playing: s.playing, Selected: s.live,
	}
	if s.scene == nil {
		return v
	}
	for _, e := range s.scene.Entities() {
		line := Entity{ID: e.ID(), Name: e.Name}
		if e.Parent() != nil {
			line.Parent = e.Parent().ID()
		}
		v.Entities = append(v.Entities, line)
	}
	if e := s.scene.Entity(s.selected); e != nil && v.Selected == nil {
		state := protocol.StateOf(e, nil)
		v.Selected = &state
	}
	return v
}

func (p problems) String() string {
	all := slices.DeleteFunc([]string{p.game, p.scripts, p.edit}, func(one string) bool { return one == "" })
	return strings.Join(all, "\n")
}

func textOf(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// withEdit returns the state as it will be when the game has made the edit, so
// the old value does not come back until then. Views share states, so it makes
// a new one.
func withEdit(state *protocol.EntityState, edit scene.Edit) *protocol.EntityState {
	if state == nil || state.ID != edit.Entity {
		return state
	}
	edited := *state
	if edit.Component == scene.TransformIndex {
		if err := value.SetField(&edited.Transform, edit.Field, edit.Value); err != nil {
			return state
		}
		return &edited
	}
	if edit.Component >= len(state.Components) {
		return state
	}
	edited.Components = slices.Clone(state.Components)
	c := &edited.Components[edit.Component]
	c.Fields = slices.Clone(c.Fields)
	for i := range c.Fields {
		if c.Fields[i].Name == edit.Field {
			c.Fields[i].Value = edit.Value
		}
	}
	return &edited
}
