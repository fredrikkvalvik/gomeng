// Package session is the editor without its window: it builds and runs a game,
// holds the scene being edited and keeps the two the same.
package session

import (
	"context"
	"fmt"
	"log/slog"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/fredrikkvalvik/gomeng/engine/scene"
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
	Scripts    []string              // the names of the scripts there are
	SceneFile  string                // its name; empty until there is a scene
	Unsaved    bool                  // the scene differs from its file
	CanUndo    bool
	CanRedo    bool
}

// Entity is a line in the entity tree.
type Entity struct{ ID, Parent, Name string }

// Session edits one game. It runs it, and replaces the running game when its
// code changes. The methods can be used from any goroutine.
type Session struct {
	launcher launcher
	dir      string // the game's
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
	scene    *scene.Scene // the editor's copy; nil until the first game says where it is
	file     sceneFile
	unsaved  bool
	past     []*step // what Undo takes back, the last one first
	future   []*step // what Redo makes again, the last one first
	game     *game   // nil unless a game is running
	moving   bool    // a new game is taking over from game
	selected string  // an entity ID
	live     *protocol.EntityState
	reload   bool     // the game that takes over must load the scene again
	scripts  []string // their names
	changes  []change // sent to game, or for the one that takes over
	lastID   int
}

// problems are kept apart, because each is solved in its own way.
type problems struct {
	game    string // it does not build or has crashed
	scripts string // the game says when this changes
	edit    string // the last edit was refused
	file    string // the scene file has changed and cannot be loaded
}

// Start builds and launches the game in dir. It calls changed, one call at a
// time, whenever there is something new to show. changed must not call the
// session.
func Start(dir string, changed func(View)) *Session {
	return start(&project{dir: dir}, dir, changed)
}

func start(from launcher, dir string, changed func(View)) *Session {
	ctx, cancel := context.WithCancel(context.Background())
	s := &Session{
		launcher: from, dir: dir, cancel: cancel, changed: changed,
		done: make(chan struct{}), runAgain: make(chan struct{}, 1),
	}
	go func() {
		defer close(s.done)
		defer from.clean()
		var following sync.WaitGroup
		defer following.Wait()
		following.Go(func() { s.followFile(ctx) })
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
		s.playing = false
		s.send(protocol.Play{})
		s.loadScene()
	})
}

// loadScene makes the running game start over with the editor's scene. Call it
// with mu held.
func (s *Session) loadScene() {
	doc, err := s.scene.Document()
	if err != nil {
		s.problems.edit = err.Error()
		return
	}
	s.live = nil
	s.reload = s.moving
	s.send(protocol.Load{State: scene.State{Document: doc}})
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
				s.changes = nil
				s.problems = problems{game: textOf(current.err), file: s.problems.file}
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
	opened, err := s.openIfNew(next.scenePath)
	var begin protocol.Begin
	if err == nil {
		begin, err = s.whereToBegin(current, opened)
	}
	if err == nil {
		err = next.begin(begin)
	}
	s.update(func() {
		s.moving = false
		late := slices.DeleteFunc(slices.Clone(s.changes), func(c change) bool { return !c.late })
		for i := range s.changes {
			s.changes[i].late = false
		}
		if err != nil {
			if s.game == nil {
				s.changes = nil // there is no game to refuse them
			}
			s.reload = false
			return
		}
		s.game, s.phase = next, Running
		s.problems.scripts = ""
		s.changes = nil
		s.send(protocol.Select{Entity: s.selected})
		s.send(protocol.Play{Playing: s.playing})
		switch {
		case opened != nil:
			s.use(opened)
		case s.reload:
			s.loadScene()
		default:
			for _, c := range late {
				c.late = false
				s.changes = append(s.changes, c)
				s.send(protocol.Change{ID: c.id, Edit: c.edit})
			}
		}
		s.reload = false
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

// openIfNew opens the scene at a path in the game's directory. It returns nil if
// that is the scene being edited.
func (s *Session) openIfNew(path string) (*openedScene, error) {
	if !filepath.IsAbs(path) {
		path = filepath.Join(s.dir, path)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.scene != nil && s.file.path == path {
		return nil, nil
	}
	if s.unsaved {
		return nil, fmt.Errorf("the game now starts with %s: save your edits to %s first, and then the code again", filepath.Base(path), filepath.Base(s.file.path))
	}
	return openScene(path)
}

// whereToBegin returns the state of the running game. Without one, a game
// begins with the editor's scene. That is opened, if it is not nil.
func (s *Session) whereToBegin(current *game, opened *openedScene) (begin protocol.Begin, err error) {
	if opened != nil {
		begin.State.Document, err = opened.scene.Document()
		return begin, err
	}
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
			return protocol.Begin{State: saved.State, Window: &saved.Window}, nil
		case <-current.ended:
		case <-time.After(saveTime):
			slog.Warn("the running game did not hand over its state, so the scene starts over")
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	// All edits so far are in this state, and those from here on are not.
	s.moving = true
	for i := range s.changes {
		s.changes[i].late = false
	}
	begin.State.Document, err = s.scene.Document()
	return begin, err
}

// handle takes a message from a game.
func (s *Session) handle(from *game, m protocol.Message) {
	s.update(func() {
		if s.game != from {
			return // it has been replaced
		}
		switch m := m.(type) {
		case protocol.EntityState:
			if m.ID == s.selected && s.fits(m) {
				s.live = &m
			}
		case protocol.Refused:
			s.takeBack(m)
		case protocol.Scripts:
			s.problems.scripts, s.scripts = m.Problem, m.Names
		case protocol.Ready:
			s.problems.edit = m.Problem // the answer to Load
		default:
			slog.Warn("message from the game not understood", "type", fmt.Sprintf("%T", m))
		}
	})
}

// fits says if a state has the components that the entity has in the editor. One
// from before an edit does not, and would show or change the wrong ones. Call it
// with mu held.
func (s *Session) fits(state protocol.EntityState) bool {
	e := s.scene.Entity(state.ID)
	if e == nil {
		return false
	}
	return slices.EqualFunc(protocol.StateOf(e, nil).Components, state.Components, func(a, b protocol.ComponentState) bool {
		return a.Type == b.Type && a.Script == b.Script
	})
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
		Problem: s.problems.String(), Playing: s.playing,
		Scripts: s.scripts, Unsaved: s.unsaved, CanUndo: len(s.past) > 0, CanRedo: len(s.future) > 0,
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
	v.SceneFile = filepath.Base(s.file.path)
	if e := s.scene.Entity(s.selected); e != nil {
		if v.Selected = s.live; v.Selected == nil {
			state := protocol.StateOf(e, nil)
			v.Selected = &state
		}
	}
	return v
}

func (p problems) String() string {
	all := slices.DeleteFunc([]string{p.game, p.scripts, p.edit, p.file}, func(one string) bool { return one == "" })
	return strings.Join(all, "\n")
}

func textOf(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
