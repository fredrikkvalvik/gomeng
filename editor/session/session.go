// Package session is the editor without its window: it builds and runs a game,
// holds the scene and the data being edited, and keeps the game the same as those.
package session

import (
	"context"
	"fmt"
	"image"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/fredrikkvalvik/gomeng/editor/settings"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/filekind"
	"github.com/fredrikkvalvik/gomeng/engine/lacks"
	"github.com/fredrikkvalvik/gomeng/engine/modelfile"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/project"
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
	Since      time.Time // when Building or Starting began; zero in the other phases
	Rebuilding bool      // a new version is on its way while the old one runs
	Failed     string    // why the newest version did not build or start, or why the game ended, if something went wrong
	Problem    string    // what else is wrong now, if anything
	Playing    bool
	Entities   []Entity
	Selected   *protocol.EntityState // nil if nothing is selected
	Link       *Link                 // nil if that does not come from a placed template
	Scripts    []api.ScriptName      // those that there are
	Project    string                // the name of the game's directory
	Dir        paths.OnDisk          // the directory itself
	Scenes     []paths.InGame        // that there are
	Templates  []paths.InGame
	Names      Names // what those are listed under
	// StartScene is the one that the game starts with, and GlobalScene the one that is always
	// there. Either is empty if there is none.
	StartScene, GlobalScene paths.InGame
	SceneFile               paths.InGame // the scene or template that is being edited; empty until there is one
	Elsewhere               paths.InGame // the scene that the game has gone to, if it is not that one
	Tables                  []Table      // the data of the game, sorted by name
	Files                   []File       // in filekind.AssetDir, sorted by path
	// Changed says when each template, and each file in filekind.AssetDir, was last written.
	Changed map[paths.InGame]time.Time
	Types   api.Types // of data and scripts, from the last game that ran
	// Components are those of the engine and of the last game that ran. Told is false as long
	// as there was none.
	Components *scene.Catalogue
	Told       bool
	Comments   project.Comments // what the code says about all these and their fields, a moment later
	Overlays   Overlays         // that the user has chosen
	Unsaved    bool             // the scene or some data differs from its file
	// UnsavedScenes are the scenes and templates among them.
	UnsavedScenes []paths.InGame
	CanUndo       bool
	CanRedo       bool
}

// Entity is a line in the entity tree.
type Entity struct {
	ID, Parent api.EntityID
	Name       string
	// Running means that it is not in the scene being edited: a script has made
	// it, or it is in another scene that runs. It cannot be edited.
	Running bool
	Scene   paths.InGame // for a running one, the scene it is in
	Made    bool         // a script has made it
	Hidden  bool         // it, or one it moves with
	Is3D    bool         // it has a place in the 3D world; not known of a running one
	Main    string       // its first script, or else its first component; not known of a running one
	// Template is the one that is placed here. Part means that it comes with one, and is not at
	// its top.
	Template api.TemplateRef
	Part     bool
	Broken   bool // the template cannot be shown
	Lacks    bool // a reference in it is empty or points to nothing
}

// Session edits one game. It runs it, and replaces the running game when its
// code changes. The methods can be used from any goroutine.
type Session struct {
	*Workbench // the main one, whose Output everything goes to that is not about another

	settings  settings.Settings
	names     Names
	nameFile  nameFile
	kept      paths.InGame // the scene that the settings have, for followFiles only
	launcher  Launcher
	dir       paths.OnDisk // the game's
	log       *Log
	ctx       context.Context // ends when the session is closed
	cancel    context.CancelFunc
	exports   sync.WaitGroup // those that go on
	done      chan struct{}
	runAgain  chan struct{}
	typesCame chan struct{} // see followComments

	notifying sync.Mutex // held while calling Output.Changed, so views arrive in order

	mu          sync.Mutex // guards the fields below
	phase       Phase
	since       time.Time // see View
	building    bool
	problems    problems
	playing     bool
	scene       *sceneDocument            // the one that is shown; nil until the first game runs
	wanted      paths.InGame              // the one that the user has chosen before that
	open        []*sceneDocument          // the one that is shown, and those with edits
	lastUses    map[paths.InGame]fileUses // of the scenes and templates
	lacking     lackingIn                 // see lacks
	scenes      []paths.InGame            // that there are
	others      protocol.Others
	templates   []paths.InGame             // that there are
	files       []File                     // see assets
	times       map[paths.InGame]time.Time // see View.Changed
	models      modelfile.Known            // for whatIsThere
	workbenches []*Workbench               // those that are open beside the main one
	lastOpened  int                        // the id of the last one of them
	past        []*step                    // what Undo takes back, the last one first
	future      []*step                    // what Redo makes again, the last one first
	lastStep    int                        // see step.made
	game        *game                      // nil unless a game is running
	moving      bool                       // a new game is taking over from game
	selected    api.EntityID
	live        *protocol.EntityState
	reload      bool // the game that takes over must load the scene again
	behind      bool // game could not load the scene, so it still has the one before
	scripts     []api.ScriptName
	awaited     *awaitedScript // nil if there is none
	changes     []change       // sent to game, or for the one that takes over
	lastID      int
	show        protocol.Show // the pictures that the window wants
	standsStill bool          // what the windows show
	overlays    Overlays
	thumbnail   protocol.DrawThumbnail // has a File until the game has drawn it
	pick        question[*protocol.Placement]
	measure     question[scene.Extent]
	touch       question[[]api.Vec3]
	lastTool    int // of all workbenches
	data        gameData
	components  *scene.Catalogue // of the engine, and of the newest game that has run
	comments    project.Comments // never changed in place, because views share it
}

// problems are kept apart, because each is solved in its own way. Those of files
// are with the documents, those of data in gameData, and refused edits in the Workbench.
type problems struct {
	game    string // it does not build or has crashed
	scripts string // the game says when this changes
}

// Output is where a session shows what happens in a workbench. The functions are called one
// at a time, and must not call the session.
type Output struct {
	Gone            func() // the entry of the workbench is not there any more, so it is closed; never for the main one
	Log             *Log   // gets what the game logs
	Changed         func(View)
	Pictured        func(protocol.Picture)        // gets the pictures that ShowPictures asks for
	PreviewPictured func(protocol.PreviewPicture) // the same for ShowPreview
	ThumbnailDrawn  func(protocol.Thumbnail)      // the same for DrawThumbnail
}

// Start builds and launches the game in dir.
func Start(from Launcher, dir paths.OnDisk, out Output) *Session {
	ctx, cancel := context.WithCancel(context.Background())
	s := &Session{
		settings: settings.Of(paths.Nowhere, dir), // the window has those of the user
		launcher: from, dir: dir, log: out.Log, ctx: ctx, cancel: cancel,
		done: make(chan struct{}), runAgain: make(chan struct{}, 1), typesCame: make(chan struct{}, 1), components: scene.EngineTypes(),
	}
	s.Workbench = &Workbench{s: s, out: out}
	s.overlays = overlaysIn(s.settings)
	go func() {
		defer close(s.done)
		defer from.Clean()
		var following sync.WaitGroup
		defer following.Wait()
		s.followData() // before a game needs it
		s.followScenes()
		following.Go(func() { s.followFiles(ctx) })
		following.Go(func() { s.followComments(ctx) })
		s.run(ctx)
	}()
	return s
}

// Close stops the game and waits until it is gone.
func (s *Session) Close() {
	s.cancel()
	<-s.done
	s.exports.Wait()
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
		if s.game != nil {
			s.startOver()
		}
	})
}

// startOver is Stop for when mu is held.
func (s *Session) startOver() {
	s.playing = false
	s.send(protocol.Play{})
	s.loadScene()
}

// loadScene makes the running game start over with the editor's scene. Call it
// with mu held.
func (s *Session) loadScene() {
	state, err := s.startOf(s.scene)
	if err != nil {
		s.refused = err.Error()
		return
	}
	s.live = nil
	s.reload = s.moving
	s.send(protocol.Load{State: state})
}

// startOf returns the state of a game that begins with a scene of the editor.
func (s *Session) startOf(edited *sceneDocument) (state scene.GameState, err error) {
	state.Editing, state.Current.File = edited.path, edited.path
	state.Current.Document, err = edited.Document()
	return state, err
}

// Select chooses the entity to show. An empty ID selects nothing.
func (s *Session) Select(id api.EntityID) {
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
	s.update(func() {
		s.phase, s.building, s.playing, s.game, s.live = Stopped, false, false, nil, nil
		s.giveUpTool()
	})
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
			if failed {
				s.log.add(LogLine{Time: time.Now(), Level: slog.LevelError, Text: textOf(current.err)})
			}
			s.update(func() {
				s.behind = false
				s.phase, s.playing, s.game, s.live = Stopped, false, nil, nil
				s.giveUpTool()
				s.others = protocol.Others{}
				s.changes, s.awaited = nil, nil
				s.problems, s.refused = problems{game: textOf(current.err)}, ""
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
			s.phase, s.since = Building, time.Now()
		}
	})
	changed, err := s.launcher.Build(ctx)
	go watch(changed)
	if err != nil {
		return nil, err
	}
	if current != nil && current.hasEnded() {
		return nil, nil // the user closed it meanwhile, so it stays closed
	}
	if current == nil {
		s.update(func() { s.phase, s.since = Starting, time.Now() })
	}
	if next, err = launch(ctx, s.launcher, s.log); err != nil {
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
	opened, err := s.openFirst()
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
		s.giveUpTool()
		s.game, s.phase, s.behind = next, Running, false
		s.listScenes()
		s.others = protocol.Others{} // it tells about its own
		s.problems.scripts = ""
		s.changes = nil
		if s.data.late {
			// All of it instead of the edits, so that none can count twice.
			s.send(protocol.LoadData{Tables: s.allData()})
		}
		s.send(protocol.Select{Entity: s.selected})
		s.send(protocol.Play{Playing: s.playing})
		if s.standsStill {
			s.send(protocol.StandStill{On: true}) // first, so that no preview begins to move
		}
		if s.show.Space != (image.Point{}) {
			s.send(s.show)
		}
		if s.overlays.On {
			s.send(overlaysMessage(s.overlays))
		}
		for _, w := range s.all() {
			if w.preview.Space != (image.Point{}) {
				s.send(w.preview)
			}
		}
		if s.thumbnail.File.IsSet() {
			s.send(s.thumbnail)
		}
		switch {
		case opened != nil:
			s.use(opened)
			if s.wanted.IsSet() && s.wanted != opened.path { // chosen while the game loaded this one
				if doc, err := s.opened(s.wanted); err == nil {
					s.enter(doc)
				}
			}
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

// openFirst opens the scene that the user sees at first: the one that they have chosen already,
// or the one that was open the last time, or else the first one of the game. It returns nil if one is open already.
func (s *Session) openFirst() (*sceneDocument, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.scene != nil {
		return nil, nil
	}
	for _, file := range []paths.InGame{s.wanted, s.lastOpen()} {
		if !file.IsSet() {
			continue
		}
		if doc, err := s.opened(file); err == nil {
			return doc, nil
		}
	}
	s.listScenes()
	first := s.firstScene()
	if !first.IsSet() {
		return nil, fmt.Errorf("the game has no scene in %s", filekind.SceneDir.OnDisk(s.dir))
	}
	return s.opened(first)
}

// firstScene returns the scene that the game starts with. If its settings say nothing that is
// there, it is any other, and empty if there is none. Call it with mu held.
func (s *Session) firstScene() paths.InGame {
	start, _ := s.gameScenes()
	if slices.Contains(s.scenes, start) || len(s.scenes) == 0 {
		return start
	}
	return s.scenes[0]
}

// gameScenes returns the start scene and the global one, as the settings of the game have them
// now. They are empty for none. Call it with mu held.
func (s *Session) gameScenes() (start, global paths.InGame) {
	settings, _ := data.SettingsIn(s.allData())
	if settings.Start.IsSet() {
		start = filekind.FileOf(settings.Start)
	}
	if settings.Global.IsSet() {
		global = filekind.FileOf(settings.Global)
	}
	return start, global
}

// whereToBegin returns the state of the running game. Without one, a game
// begins with the editor's scene. That is opened, if it is not nil.
func (s *Session) whereToBegin(current *game, opened *sceneDocument) (begin protocol.Begin, err error) {
	if opened != nil {
		s.mu.Lock()
		defer s.mu.Unlock()
		begin.Data = s.startMoving()
		begin.State, err = s.startOf(opened)
		return begin, err
	}
	s.mu.Lock()
	behind := s.behind
	s.mu.Unlock()
	if current != nil && !behind {
		select {
		case <-current.saved: // one that came too late the last time
		default:
		}
		s.update(func() {
			begin.Data = s.startMoving()
			s.send(protocol.Save{})
		})
		select {
		case saved := <-current.saved:
			if saved.Problem != "" {
				return begin, fmt.Errorf("save the running game: %s", saved.Problem)
			}
			s.mu.Lock()
			defer s.mu.Unlock()
			begin.State, begin.Window, begin.Playing = saved.State, &saved.Window, s.playing
			return begin, nil
		case <-current.ended:
		case <-time.After(saveTime):
			slog.Warn("the running game did not hand over its state, so the scene starts over")
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	begin.Data = s.startMoving()
	begin.State, err = s.startOf(s.scene)
	return begin, err
}

// startMoving returns the data for the next game. All edits so far are in what that
// game gets, and those from here on are not, so it is told of them later. Call it
// with mu held, at the moment when the state is taken.
func (s *Session) startMoving() []api.DataTable {
	s.moving, s.data.late = true, false
	for i := range s.changes {
		s.changes[i].late = false
	}
	return s.allData()
}

// handle takes a message from a game.
func (s *Session) handle(from *game, m protocol.Message) {
	switch m := m.(type) {
	case protocol.Picture:
		s.showPicture(from, m)
		return
	case protocol.PreviewPicture:
		s.showPreviewPicture(from, m)
		return
	case protocol.Thumbnail:
		s.showThumbnail(from, m)
		return
	case protocol.Picked:
		answer(s, from, &s.pick, m.ID, m.Hit)
		return
	case protocol.Measured:
		answer(s, from, &s.measure, m.ID, m.Extent)
		return
	case protocol.Touched:
		answer(s, from, &s.touch, m.ID, m.Places)
		return
	case protocol.ToolUsed:
		s.answerTool(from, m)
		return
	}
	s.update(func() {
		if s.game != from {
			return // it has been replaced
		}
		switch m := m.(type) {
		case protocol.EntityState:
			if m.ID == s.selected && s.fits(m) {
				s.live = &m
			}
		case protocol.Others:
			if m.Scene != s.others.Scene {
				s.live = nil
			}
			s.others = m
		case protocol.Refused:
			s.takeBack(m)
		case protocol.Scripts:
			s.problems.scripts, s.scripts = m.Problem, m.Names
			s.giveAwaited()
		case protocol.Types:
			s.learnComponents(m.Types.Components)
			s.data.types = &m.Types
			s.compareData(false) // a type may have no file yet
			s.checkData()
			select {
			case s.typesCame <- struct{}{}:
			default: // it is about to look already
			}
		case protocol.Paused:
			s.playing = false
		case protocol.Ready:
			s.refused = m.Problem // the answer to Load
			s.behind = m.Problem != ""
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
		return s.isRunning(state.ID)
	}
	return slices.EqualFunc(protocol.StateOf(e, nil).Components, state.Components, func(a, b protocol.ComponentState) bool {
		return a.Type == b.Type && a.Script == b.Script
	})
}

// isRunning says if an entity runs that is not in the editor's scene. Call it
// with mu held.
func (s *Session) isRunning(id api.EntityID) bool {
	return slices.ContainsFunc(s.others.Entities, func(e protocol.EntityName) bool { return e.ID == id })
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
	gone := s.closeGone()
	shared, all := s.view(), s.all()
	views := make([]View, len(all))
	for i, w := range all {
		views[i] = w.complete(shared)
	}
	s.mu.Unlock()
	for i, w := range all {
		w.out.Changed(views[i])
	}
	for _, w := range gone {
		w.out.Gone()
	}
}

// mainOf returns the name of the first script of an entity, or else the type of its first
// component.
func mainOf(e *scene.Entity) string {
	for _, c := range e.Components {
		if script, ok := c.Data.(*scene.Script); ok {
			return string(script.Name)
		}
	}
	if len(e.Components) == 0 {
		return ""
	}
	return lacks.NameOf(e.Components[0])
}

// view returns what all workbenches show; each completes it. Call it with mu held.
func (s *Session) view() View {
	v := View{
		Phase: s.phase, Rebuilding: s.building && s.phase == Running, Failed: s.problems.game, Playing: s.playing,
		Project: string(s.dir.Base()), Dir: s.dir, Scenes: s.scenes, Templates: s.templates, Names: s.names,
		Scripts: s.scripts, Files: s.files, Changed: s.times, Unsaved: slices.ContainsFunc(s.documents(), isUnsaved),
		Components: s.components, Comments: s.comments, Overlays: s.overlays,
	}
	if s.phase == Building || s.phase == Starting {
		v.Since = s.since
	}
	if s.data.types != nil {
		v.Types, v.Told = *s.data.types, true
	}
	v.StartScene, v.GlobalScene = s.gameScenes()
	if s.scene == nil {
		return v
	}
	for _, e := range s.scene.Entities() {
		line := Entity{ID: e.ID(), Name: e.Name, Hidden: e.IsHidden(), Is3D: e.Is3D(), Main: mainOf(e), Lacks: s.lacks(e.ID())}
		if placed := e.Placed(); placed != nil {
			line.Template, line.Part, line.Broken = placed.Template, placed.Top != e.ID(), placed.Problem != ""
		}
		if e.Parent() != nil {
			line.Parent = e.Parent().ID()
		}
		v.Entities = append(v.Entities, line)
	}
	for _, e := range s.others.Entities {
		if s.scene.Entity(e.ID) != nil {
			continue // it ran beside the last scene, and the game has not told of this one yet
		}
		v.Entities = append(v.Entities, Entity{ID: e.ID, Parent: e.Parent, Name: e.Name, Running: true, Scene: e.Scene, Made: e.Made, Hidden: e.Hidden})
	}
	v.SceneFile, v.Elsewhere = s.scene.path, s.others.Scene
	for _, doc := range s.open {
		if doc.unsaved {
			v.UnsavedScenes = append(v.UnsavedScenes, doc.path)
		}
	}
	if s.isRunning(s.selected) {
		v.Selected = s.live // nil until the game has told
	} else if e := s.scene.Entity(s.selected); e != nil {
		v.Link = linkOf(s.scene.Scene, e)
		if v.Selected = s.live; v.Selected == nil {
			state := protocol.StateOf(e, nil)
			v.Selected = &state
		}
	}
	return v
}

// problem returns what is wrong now besides View.Failed, as a workbench shows it. Call it with mu
// held.
func (s *Session) problem(in *Workbench) string {
	all := []string{s.problems.scripts, in.refused}
	for _, doc := range s.open {
		all = append(all, doc.problem)
	}
	all = append(all, s.dataProblem())
	return strings.Join(slices.DeleteFunc(all, func(one string) bool { return one == "" }), "\n")
}

func textOf(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
