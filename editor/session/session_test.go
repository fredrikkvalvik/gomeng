package session

import (
	"context"
	"errors"
	"image"
	"net"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// fakeGame is a launcher whose games are functions in this process.
type fakeGame struct {
	builds chan error    // the results of builds; more of them succeed
	edited chan struct{} // the code changes
	deaf   bool          // it never connects
	play   func(ctx context.Context, conn net.Conn) error
}

func (g fakeGame) Build(context.Context) (func(context.Context) bool, error) {
	changed := func(ctx context.Context) bool {
		select {
		case <-g.edited:
			return true
		case <-ctx.Done():
			return false
		}
	}
	select {
	case err := <-g.builds:
		return changed, err
	default:
		return changed, nil
	}
}

func (g fakeGame) Start(ctx context.Context) (<-chan net.Conn, <-chan error, error) {
	address, connected, err := listen(ctx)
	if err != nil {
		return nil, nil, err
	}
	var conn net.Conn
	if !g.deaf {
		if conn, err = net.Dial("tcp", address); err != nil {
			return nil, nil, err
		}
	}
	exited := make(chan error, 1)
	go func() { exited <- g.play(ctx, conn) }()
	return connected, exited, nil
}

func (g fakeGame) Export(context.Context) error { return nil }

func (g fakeGame) Folders(context.Context, []string) (map[string]paths.OnDisk, error) {
	return nil, nil
}

func (g fakeGame) Clean() {}

// viewer keeps the newest view of a session.
type viewer struct {
	mu      sync.Mutex
	last    View
	lines   []LogLine
	photo   protocol.Picture
	preview protocol.PreviewPicture
	drawn   protocol.Thumbnail
}

func (v *viewer) output() Output {
	return Output{Log: NewLog(v.showLog), Changed: v.show, Pictured: v.showPicture, PreviewPictured: v.showPreview, ThumbnailDrawn: v.showThumbnail}
}

func (v *viewer) showPicture(p protocol.Picture) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.photo = p
}

func (v *viewer) showPreview(p protocol.PreviewPicture) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.preview = p
}

func (v *viewer) showThumbnail(drawn protocol.Thumbnail) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.drawn = drawn
}

func (v *viewer) thumbnail() protocol.Thumbnail {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.drawn
}

func (v *viewer) previewPicture() protocol.PreviewPicture {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.preview
}

func (v *viewer) picture() protocol.Picture {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.photo
}

func (v *viewer) showLog(lines []LogLine) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.lines = lines
}

func (v *viewer) log() []LogLine {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.lines
}

func (v *viewer) show(view View) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.last = view
}

func (v *viewer) view() View {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.last
}

func (v *viewer) waitFor(t *testing.T, what string, done func(View) bool) View {
	t.Helper()
	return v.waitAtMost(t, 5*time.Second, what, done)
}

func (v *viewer) waitAtMost(t *testing.T, limit time.Duration, what string, done func(View) bool) View {
	t.Helper()
	require.Eventually(t, func() bool { return done(v.view()) }, limit, time.Millisecond, what)
	return v.view()
}

func inPhase(p Phase) func(View) bool { return func(v View) bool { return v.Phase == p } }

func float(f float64) api.Value { return api.Value{Kind: api.KindFloat, Float: f} }

// player is the game's side of one fake game.
type player struct {
	begin    protocol.Begin
	conn     *protocol.Conn
	received chan protocol.Message // all but Save, which it answers itself
	quit     chan error
}

// saved is the running state of every player.
var saved = protocol.Saved{
	State:  scene.GameState{Current: scene.State{Document: scene.Document{Format: 1, Entities: []scene.EntityData{{ID: "moved", Transform: scene.NewTransform()}}}}},
	Window: image.Pt(3, 4),
}

// studio is a session with fake games.
type studio struct {
	t *testing.T
	*Session
	*viewer
	launcher fakeGame
	players  chan *player // the games that have begun
	refuse   chan string  // a problem for the next Ready
	id       api.EntityID // the entity in the scene
	path     paths.OnDisk // the scene file

	meanwhile func() // happens after the next Begin and before its Ready
}

// The scenes of most tests: the one that the game starts with, and one that a test makes.
const mainScene, menuScene paths.InGame = "scenes/main.toml", "scenes/menu.toml"

// gameWith makes the files of a game that starts with a scene.
func gameWith(t *testing.T, start *scene.Scene) (dir, path paths.OnDisk) {
	t.Helper()
	dir = paths.OnDisk(t.TempDir())
	path = mainScene.OnDisk(dir)
	require.NoError(t, os.Mkdir(string(path.Folder()), 0o755))
	require.NoError(t, start.Save(path))
	writeFile(t, data.FileOf(api.SettingsTable).OnDisk(dir), "format = 1\ntitle = \"Test\"\nstart = \"main\"\n")
	return dir, path
}

// writeFile writes a file as another program would, and the folders that it is in.
func writeFile(t *testing.T, path paths.OnDisk, text string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(string(path.Folder()), 0o755))
	require.NoError(t, os.WriteFile(string(path), []byte(text), 0o644))
}

func readFile(t *testing.T, path paths.OnDisk) string {
	t.Helper()
	text, err := os.ReadFile(string(path))
	require.NoError(t, err)
	return string(text)
}

// newStudio starts a session. before is for what has to be there by then.
func newStudio(t *testing.T, before ...func(*studio)) *studio {
	t.Helper()
	loaded := scene.New()
	square := loaded.Add("Square")
	square.Components = []*scene.Component{{Type: "Script", Data: &scene.Script{Name: "Mover"}}}
	require.NoError(t, loaded.Add("Child").SetParent(square))
	dir, path := gameWith(t, loaded)

	s := &studio{t: t, viewer: &viewer{}, id: square.ID(), path: path, players: make(chan *player, 1), refuse: make(chan string, 1)}
	s.launcher = fakeGame{builds: make(chan error, 1), edited: make(chan struct{}), play: func(ctx context.Context, tcp net.Conn) error {
		defer tcp.Close()
		p := &player{conn: protocol.NewConn(tcp), received: make(chan protocol.Message, 100), quit: make(chan error, 1)}
		if err := p.conn.Send(protocol.Hello{Version: protocol.Version}); err != nil {
			return err
		}
		m, err := p.conn.Receive()
		if err != nil {
			return err
		}
		p.begin = m.(protocol.Begin)
		if s.meanwhile != nil {
			s.meanwhile()
			s.meanwhile = nil
		}
		select {
		case problem := <-s.refuse:
			p.conn.Send(protocol.Ready{Problem: problem})
			return errors.New("exit status 1")
		default:
			p.conn.Send(protocol.Ready{})
		}
		go func() {
			for {
				m, err := p.conn.Receive()
				if err != nil {
					return
				}
				if _, ok := m.(protocol.Save); ok {
					p.conn.Send(saved)
				} else {
					p.received <- m
				}
			}
		}()
		s.players <- p
		select {
		case err := <-p.quit:
			return err
		case <-ctx.Done():
			return ctx.Err()
		}
	}}
	for _, prepare := range before {
		prepare(s)
	}
	s.Session = Start(s.launcher, dir, s.output())
	t.Cleanup(s.Close)
	return s
}

// next returns the next game that begins, after its first messages.
func (s *studio) next(selected api.EntityID, playing bool) *player {
	s.t.Helper()
	select {
	case p := <-s.players:
		assert.Equal(s.t, protocol.Select{Entity: selected}, <-p.received)
		assert.Equal(s.t, protocol.Play{Playing: playing}, <-p.received)
		s.waitFor(s.t, "running", func(v View) bool { return v.Phase == Running && !v.Rebuilding })
		return p
	case <-time.After(5 * time.Second):
		require.Fail(s.t, "no game began")
		return nil
	}
}

// running returns a session with a game that has begun.
func running(t *testing.T) (*studio, *player) {
	t.Helper()
	s := newStudio(t)
	return s, s.next("", false)
}

func TestShowsTheScene(t *testing.T) {
	s, p := running(t)
	assert.EqualValues(t, s.id, p.begin.State.Current.Document.Entities[0].ID)
	assert.Nil(t, p.begin.Window)
	view := s.viewer.view()
	require.Len(t, view.Entities, 2)
	assert.Equal(t, Entity{ID: s.id, Name: "Square", Main: "Mover"}, view.Entities[0])
	assert.Equal(t, s.id, view.Entities[1].Parent)
	assert.False(t, view.Playing, "games start paused")
	assert.Nil(t, view.Selected)
}

func TestSelectShowsLiveValues(t *testing.T) {
	s, p := running(t)
	s.Select(s.id)
	assert.Equal(t, protocol.Select{Entity: s.id}, <-p.received)
	require.NotNil(t, s.viewer.view().Selected, "the scene's values show until the game answers")

	live := protocol.EntityState{ID: s.id, Transform: scene.NewTransform()}
	live.Transform.Position.X = 9
	require.NoError(t, p.conn.Send(live)) // from before its component was added
	live.Components = []protocol.ComponentState{{Type: "Script", Script: "Mover"}}
	live.Transform.Position.X = 5
	require.NoError(t, p.conn.Send(protocol.EntityState{ID: "another"}))
	require.NoError(t, p.conn.Send(live))
	s.waitFor(t, "live state", func(v View) bool { return v.Selected.Transform.Position.X == 5 })
	assert.Equal(t, live, *s.viewer.view().Selected)
}

func (s *studio) speed(f float64) scene.Edit {
	return scene.SetField{Entity: s.id, Component: 0, Field: "Speed", Value: float(f)}
}

func TestEditChangesTheSceneAndTheGame(t *testing.T) {
	s, p := running(t)
	s.Select(s.id)
	<-p.received
	live := protocol.EntityState{ID: s.id, Transform: scene.NewTransform(), Components: []protocol.ComponentState{
		{Type: "Script", Script: "Mover", Fields: []api.Field{{Name: "Radius", Value: float(1)}, {Name: "Speed", Value: float(1)}}},
	}}
	live.Transform.Position.X = 5
	require.NoError(t, p.conn.Send(live))
	s.waitFor(t, "live state", func(v View) bool { return v.Selected.Transform.Position.X == 5 })

	require.NoError(t, s.Edit(s.speed(3)))
	assert.Equal(t, s.speed(3), (<-p.received).(protocol.Change).Edit)
	selected := s.viewer.view().Selected
	assert.Equal(t, []api.Field{{Name: "Radius", Value: float(1)}, {Name: "Speed", Value: float(3)}}, selected.Components[0].Fields)
	assert.Equal(t, 5.0, selected.Transform.Position.X, "the other live values stay")

	assert.Error(t, s.Edit(scene.SetField{Entity: s.id, Component: 9}))
	assert.Empty(t, p.received, "a bad edit must not reach the game")

	// Without the game, the editor's copy shows only what was edited.
	p.quit <- nil
	view := s.waitFor(t, "stopped", inPhase(Stopped))
	assert.Empty(t, view.Failed, "closing the game is not a problem")
	assert.Equal(t, []api.Field{{Name: "Speed", Value: float(3)}}, view.Selected.Components[0].Fields)
	assert.Zero(t, view.Selected.Transform.Position.X, "movement by scripts must not end up in the scene")
}

func TestRefusedEditsAreUndone(t *testing.T) {
	s, p := running(t)
	s.Select(s.id)
	<-p.received
	fields := func() []api.Field { return s.viewer.view().Selected.Components[0].Fields }
	refuse := func(id int) {
		require.NoError(t, p.conn.Send(protocol.Refused{ID: id, Reason: "too fast"}))
		s.waitFor(t, "refused", func(v View) bool { return v.Problem == "too fast" })
	}
	require.NoError(t, s.Edit(s.speed(3)))
	refuse((<-p.received).(protocol.Change).ID)
	assert.Empty(t, fields(), "the scene did not have the field before")

	// A newer edit of the same field stays.
	require.NoError(t, s.Edit(s.speed(4)))
	assert.Empty(t, s.viewer.view().Problem)
	require.NoError(t, s.Edit(s.speed(5)))
	refuse((<-p.received).(protocol.Change).ID)
	assert.Equal(t, []api.Field{{Name: "Speed", Value: float(5)}}, fields())
}

func TestPlayPauseAndStop(t *testing.T) {
	s, p := running(t)
	for _, playing := range []bool{true, false, true} {
		s.SetPlaying(playing)
		assert.Equal(t, protocol.Play{Playing: playing}, <-p.received)
		assert.Equal(t, playing, s.viewer.view().Playing)
	}
	require.NoError(t, p.conn.Send(protocol.Paused{}))
	s.waitFor(t, "paused by closing the window", func(v View) bool { return !v.Playing })

	require.NoError(t, s.Edit(s.speed(3)))
	<-p.received
	s.Stop()
	assert.Equal(t, protocol.Play{}, <-p.received)
	assert.False(t, s.viewer.view().Playing)
	load := (<-p.received).(protocol.Load)
	assert.Empty(t, load.State.Current.Scripts, "scripts start over")
	s.assertEdited(load.State.Current.Document)
}

// assertEdited checks that a document is the editor's copy after speed(3).
func (s *studio) assertEdited(doc scene.Document) {
	s.t.Helper()
	loaded, _, err := scene.EngineTypes().FromDocument(doc)
	require.NoError(s.t, err)
	fields := loaded.Entity(s.id).Components[0].Data.(*scene.Script).Fields.Fields
	assert.Equal(s.t, []api.Field{{Name: "Speed", Value: float(3)}}, fields)
}

func TestChangedCodeReplacesTheGame(t *testing.T) {
	s, old := running(t)
	s.Select(s.id)
	s.SetPlaying(true)
	s.launcher.edited <- struct{}{}
	p := s.next(s.id, true)
	assert.Equal(t, protocol.Begin{State: saved.State, Data: old.begin.Data, Window: &saved.Window, Playing: true}, p.begin)
	assert.Len(t, s.viewer.view().Entities, 2, "the running state must not end up in the editor's scene")

	_, err := old.conn.Receive()
	assert.Error(t, err, "the old game still runs")
	require.NoError(t, s.Edit(s.speed(3)))
	assert.IsType(t, protocol.Change{}, <-p.received)
}

func TestAFailedReplacementKeepsTheOldGame(t *testing.T) {
	s, p := running(t)
	s.launcher.builds <- errors.New("main.go:3: syntax error")
	s.launcher.edited <- struct{}{}
	view := s.waitFor(t, "build error", func(v View) bool { return strings.Contains(v.Failed, "main.go:3") })
	assert.Equal(t, Running, view.Phase)

	s.refuse <- "bad scene"
	s.launcher.edited <- struct{}{}
	view = s.waitFor(t, "start error", func(v View) bool { return strings.Contains(v.Failed, "bad scene") && !v.Rebuilding })
	assert.Equal(t, Running, view.Phase)
	require.NoError(t, s.Edit(s.speed(3)))
	assert.IsType(t, protocol.Change{}, <-p.received)

	s.launcher.edited <- struct{}{}
	s.next("", false)
	assert.Empty(t, s.viewer.view().Failed)
}

func TestRunAgain(t *testing.T) {
	s, p := running(t)
	require.NoError(t, s.Edit(s.speed(3)))
	s.SetPlaying(true)
	p.quit <- errors.New("exit status 2")
	assert.Contains(t, s.waitFor(t, "stopped", inPhase(Stopped)).Failed, "exit status 2")

	s.Run()
	p = s.next("", false)
	assert.Empty(t, s.viewer.view().Failed)
	assert.Nil(t, p.begin.Window)
	s.assertEdited(p.begin.State.Current.Document)
}

func TestChangedCodeRunsOnlyAGameThatFailed(t *testing.T) {
	s, p := running(t)
	p.quit <- nil
	s.waitFor(t, "stopped", inPhase(Stopped))
	s.launcher.edited <- struct{}{}
	time.Sleep(20 * time.Millisecond)
	assert.Equal(t, Stopped, s.viewer.view().Phase, "the user closed it")

	s.Run()
	s.next("", false).quit <- errors.New("exit status 2")
	s.waitFor(t, "stopped", inPhase(Stopped))
	s.launcher.edited <- struct{}{}
	s.next("", false)
}

func TestScriptProblems(t *testing.T) {
	s, p := running(t)
	for _, problem := range []string{"mover.go:3", ""} {
		require.NoError(t, p.conn.Send(protocol.Scripts{Problem: problem}))
		s.waitFor(t, "problem", func(v View) bool { return v.Problem == problem })
	}
}

func TestFirstGameFails(t *testing.T) {
	hello := func(version int) func(context.Context, net.Conn) error {
		return func(ctx context.Context, tcp net.Conn) error {
			defer tcp.Close()
			if err := protocol.NewConn(tcp).Send(protocol.Hello{Version: version}); err != nil {
				return err
			}
			if version == protocol.Version {
				return errors.New("exit status 2")
			}
			<-ctx.Done()
			return ctx.Err()
		}
	}
	failed := make(chan error, 1)
	failed <- errors.New("mover.go:3: syntax error")
	for problem, launcher := range map[string]fakeGame{
		"mover.go:3":         {builds: failed},
		"get a newer gomeng": {play: hello(protocol.Version + 1)},
		"exit status 2":      {play: hello(protocol.Version)},
		"without connecting": {deaf: true, play: func(context.Context, net.Conn) error { return nil }},
		"exit status 1":      {deaf: true, play: func(context.Context, net.Conn) error { return errors.New("exit status 1") }},
	} {
		v := &viewer{}
		dir, _ := gameWith(t, scene.New())
		session := Start(launcher, dir, v.output())
		view := v.waitFor(t, problem, inPhase(Stopped))
		assert.Contains(t, view.Failed, problem)
		assert.Zero(t, view.Since, "nothing is on its way")
		assert.Error(t, session.Edit(scene.SetField{}), "there is no such entity")
		session.Close()
	}
}

func TestCloseStopsAGameThatNeverConnects(t *testing.T) {
	v := &viewer{}
	started := make(chan struct{})
	dir, _ := gameWith(t, scene.New())
	session := Start(fakeGame{deaf: true, play: func(ctx context.Context, _ net.Conn) error {
		close(started)
		<-ctx.Done()
		return ctx.Err()
	}}, dir, v.output())
	<-started
	session.Close()
	assert.Equal(t, Stopped, v.view().Phase)
	assert.Empty(t, v.view().Failed)
}
