//go:build dev

package editorlink

import (
	"errors"
	"image"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/value"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// fakeGame has a scene, and one field in every running script.
type fakeGame struct {
	scene   *scene.Scene
	loaded  []scene.GameState
	file    paths.InGame
	others  []Other
	loadErr error
	problem string
	names   []api.ScriptName
	types   *api.Types
	data    []api.DataTable
	outline *scene.Outline
}

func (g *fakeGame) Entity(id api.EntityID) *scene.Entity { return g.scene.Entity(id) }

func (g *fakeGame) Running() (paths.InGame, []Other) { return g.file, g.others }

func (g *fakeGame) Load(state scene.GameState) error {
	g.loaded = append(g.loaded, state)
	return g.loadErr
}

func (g *fakeGame) Save() (scene.GameState, error) {
	doc, err := g.scene.Document()
	return scene.GameState{Current: scene.State{Document: doc}}, err
}

func (g *fakeGame) Apply(edit scene.Edit) error {
	_, err := g.scene.Apply(edit)
	return err
}

func (g *fakeGame) At(p api.Vec2, _ *scene.Eye) *scene.Entity {
	if p.X != 1 {
		return nil
	}
	return g.scene.Entities()[0]
}

func (g *fakeGame) Extent() scene.Extent {
	return scene.Extent{Screen: scene.Rect{Max: api.Vec2{X: 8, Y: 6}}}
}
func (g *fakeGame) Outline(*scene.Entity, *scene.Eye) *scene.Outline { return g.outline }

func (g *fakeGame) Areas(*scene.Entity) []scene.Rect {
	return []scene.Rect{{Max: api.Vec2{X: 2, Y: 2}}}
}

// View is that of a camera which shows everything twice as large.
func (g *fakeGame) View(*scene.Entity) scene.Matrix { return scene.Matrix{A: 2, D: 2} }

func (g *fakeGame) Look(e *scene.Entity) scene.Matrix { return g.View(e).Mul(e.World()) }

func (g *fakeGame) ScriptProblem() string { return g.problem }

func (g *fakeGame) ScriptNames() []api.ScriptName { return g.names }

func (g *fakeGame) Types() *api.Types { return g.types }

func (g *fakeGame) SetData(tables []api.DataTable) error {
	g.data = tables
	return nil
}

func (g *fakeGame) EditData(edit data.Edit) (err error) {
	g.data, _, err = data.Apply(g.data, edit)
	return err
}

// Surface finds a place where X is not 0.
func (g *fakeGame) Surface(_ api.EntityID, at []api.Vec2, _ *scene.Eye) (places []api.Vec3) {
	for _, p := range at {
		if p.X != 0 {
			places = append(places, api.Vec3{X: p.X, Z: p.Y})
		}
	}
	return places
}

// PreviewSurface finds the ID of the preview at every point.
func (g *fakeGame) PreviewSurface(id int, at []api.Vec2, _ bool) (places []api.Vec3) {
	for range at {
		places = append(places, api.Vec3{X: float64(id)})
	}
	return places
}

// RunTool answers with the button that was clicked, or a mistake if there was none.
func (g *fakeGame) RunTool(call api.ToolCall) (api.ToolAnswer, error) {
	if call.Act.ID == "" {
		return api.ToolAnswer{}, errors.New("nothing was clicked")
	}
	return api.ToolAnswer{Controls: []api.ToolControl{{ID: call.Act.ID}}}, nil
}

func (g *fakeGame) WindowPosition() image.Point { return image.Pt(3, 4) }

func (g *fakeGame) ScriptFields(*scene.Component) ([]api.Field, error) {
	return []api.Field{{Name: "Live", Value: api.Value{Kind: api.KindBool, Bool: true}}}, nil
}

// launch connects a game to an editor that answers with begin. It returns the
// editor's end of the connection, and the result of Connect once there is one.
func launch(t *testing.T, game *fakeGame, begin protocol.Begin) (*protocol.Conn, Link, error) {
	t.Helper()
	conn, m, link, err := greet(t, game, begin)
	assert.Equal(t, protocol.Ready{Problem: textOf(game.loadErr)}, m)
	return conn, link, err
}

// greet connects a game to an editor that says something first, and returns the answer.
func greet(t *testing.T, game *fakeGame, first protocol.Message) (*protocol.Conn, protocol.Message, Link, error) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer listener.Close()
	t.Setenv(protocol.AddressEnv, listener.Addr().String())

	var link Link
	var linkErr error
	connected := make(chan struct{})
	go func() {
		link, linkErr = Connect(game)
		close(connected)
	}()
	accepted, err := listener.Accept()
	require.NoError(t, err)
	conn := protocol.NewConn(accepted)
	t.Cleanup(func() { conn.Close() })
	require.NoError(t, conn.ReceiveHello())
	require.NoError(t, conn.Send(first))
	m, err := conn.Receive()
	require.NoError(t, err)
	<-connected
	return conn, m, link, linkErr
}

// connect returns a game that has begun, its link, the editor's end of the
// connection and what arrives there.
func connect(t *testing.T) (*fakeGame, Link, *protocol.Conn, <-chan protocol.Message, *scene.Entity) {
	t.Helper()
	game := &fakeGame{scene: scene.New()}
	entity := game.scene.Add("Square")
	entity.Components = []*scene.Component{
		{Type: "Sprite", Data: &scene.Sprite{Image: api.RefTo[api.ImageRef]("a.png")}},
		{Type: "Script", Data: &scene.Script{Name: "Mover"}},
	}
	conn, link, err := launch(t, game, protocol.Begin{})
	require.NoError(t, err)
	game.loaded = nil
	received := make(chan protocol.Message, 100)
	go func() {
		for {
			m, err := conn.Receive()
			if err != nil {
				return
			}
			received <- m
		}
	}()
	return game, link, conn, received, entity
}

// updateUntil runs the link like a game loop does.
func updateUntil(t *testing.T, link Link, done func() bool) {
	t.Helper()
	require.Eventually(t, func() bool { return link.Update() == nil && done() }, 2*time.Second, time.Millisecond)
}

func TestWithoutAnEditorTheGamePlays(t *testing.T) {
	t.Setenv(protocol.AddressEnv, "")
	link, err := Connect(&fakeGame{scene: scene.New()})
	require.NoError(t, err)
	assert.NoError(t, link.Update())
	assert.True(t, link.Playing())
}

func TestBegin(t *testing.T) {
	state := scene.GameState{Current: scene.State{Document: scene.Document{Format: 1}}}
	begin := protocol.Begin{State: state, Window: &image.Point{X: 1, Y: 2}, Playing: true}

	game := &fakeGame{scene: scene.New()}
	_, link, err := launch(t, game, begin)
	require.NoError(t, err)
	assert.Equal(t, []scene.GameState{state}, game.loaded)
	assert.Equal(t, begin.Window, link.Window())
	assert.True(t, link.Playing())

	_, _, err = launch(t, &fakeGame{scene: scene.New(), loadErr: errors.New("no")}, begin)
	assert.Error(t, err, "a game without a scene must not open its window")
}

func TestDescribe(t *testing.T) {
	types := api.Types{Scripts: []api.ScriptType{{Name: "Mover"}}}
	game := &fakeGame{scene: scene.New(), types: &types}
	_, answer, _, err := greet(t, game, protocol.Describe{})
	assert.Equal(t, protocol.Types{Types: types}, answer)
	assert.ErrorIs(t, err, ErrClosed, "it does not go on to play")
	assert.Empty(t, game.loaded)
}

func TestPlayAndPause(t *testing.T) {
	_, link, conn, received, _ := connect(t)
	assert.False(t, link.Playing(), "the game starts paused")
	require.NoError(t, conn.Send(protocol.Play{Playing: true}))
	updateUntil(t, link, link.Playing)
	require.NoError(t, conn.Send(protocol.Play{}))
	updateUntil(t, link, func() bool { return !link.Playing() })

	require.NoError(t, conn.Send(protocol.Play{Playing: true}))
	updateUntil(t, link, link.Playing)
	require.NoError(t, link.Pause())
	assert.False(t, link.Playing())
	assert.Equal(t, protocol.Paused{}, <-received)
}

func TestChange(t *testing.T) {
	_, link, conn, received, entity := connect(t)
	edit := scene.SetField{Entity: entity.ID(), Component: scene.TransformIndex, Field: "Rotation", Value: api.Value{Kind: api.KindInt, Int: 90}}
	bad := edit
	bad.Field = "Missing"
	require.NoError(t, conn.Send(protocol.Change{ID: 7, Edit: bad}))
	require.NoError(t, conn.Send(protocol.Change{ID: 8, Edit: edit}))
	updateUntil(t, link, func() bool { return entity.Transform.Rotation == 90 })
	refused := (<-received).(protocol.Refused)
	assert.Equal(t, 7, refused.ID)
	assert.Contains(t, refused.Reason, "Missing")
}

func TestLoadAndSave(t *testing.T) {
	game, link, conn, received, entity := connect(t)
	state := scene.GameState{Current: scene.State{Document: scene.Document{Format: 1}}}
	game.loadErr = errors.New("no")
	require.NoError(t, conn.Send(protocol.Load{State: state}))
	require.NoError(t, conn.Send(protocol.Save{}))
	updateUntil(t, link, func() bool { return len(received) == 2 })
	assert.Equal(t, []scene.GameState{state}, game.loaded)
	assert.Equal(t, protocol.Ready{Problem: "no"}, <-received)
	saved := (<-received).(protocol.Saved)
	assert.Equal(t, entity.ID(), saved.State.Current.Document.Entities[0].ID)
	assert.Equal(t, image.Pt(3, 4), saved.Window)
}

func TestScriptsAreSentWhenTheyChange(t *testing.T) {
	game, link, _, received, _ := connect(t)
	for _, want := range []protocol.Scripts{{Names: []api.ScriptName{"Mover"}}, {Problem: "oops", Names: []api.ScriptName{"Mover"}}, {}} {
		game.problem, game.names = want.Problem, want.Names
		require.NoError(t, link.Update())
		require.NoError(t, link.Update())
		assert.Equal(t, want, <-received)
	}
	assert.Empty(t, received)
}

func TestOthers(t *testing.T) {
	game, link, _, received, _ := connect(t)
	parent, child := game.scene.Add("Enemy"), game.scene.Add("Hat")
	require.NoError(t, child.SetParent(parent))
	game.file, game.others = "scenes/battle.toml", []Other{{parent, "scenes/battle.toml", true}, {child, "scenes/battle.toml", true}}
	updateUntil(t, link, func() bool { return len(received) > 0 })
	assert.Equal(t, protocol.Others{Scene: "scenes/battle.toml", Entities: []protocol.EntityName{
		{ID: parent.ID(), Name: "Enemy", Scene: "scenes/battle.toml", Made: true},
		{ID: child.ID(), Name: "Hat", Parent: parent.ID(), Scene: "scenes/battle.toml", Made: true},
	}}, <-received)
}

func TestStateOfTheSelectedEntity(t *testing.T) {
	_, link, conn, received, entity := connect(t)
	require.NoError(t, conn.Send(protocol.Select{Entity: entity.ID()}))
	updateUntil(t, link, func() bool { return len(received) == 1 })
	sprite, err := value.Fields(&scene.Sprite{Image: api.RefTo[api.ImageRef]("a.png")})
	require.NoError(t, err)
	assert.Equal(t, protocol.EntityState{ID: entity.ID(), Transform: scene.NewTransform(), Components: []protocol.ComponentState{
		{Type: "Sprite", Fields: sprite},
		{Type: "Script", Script: "Mover", Fields: []api.Field{{Name: "Live", Value: api.Value{Kind: api.KindBool, Bool: true}}}},
	}}, <-received)

	entity.Transform.Position.X = 5
	updateUntil(t, link, func() bool { return len(received) == 1 })
	assert.Equal(t, 5.0, (<-received).(protocol.EntityState).Transform.Position.X)
}

// States that say nothing new would make the editor draw ten times a second.
func TestAStateIsSentOnceUntilItChanges(t *testing.T) {
	_, link, conn, received, entity := connect(t)
	// next returns the X of the states that come in a while, in which there could be three.
	next := func() (all []float64) {
		for end := time.Now().Add(3 * stateInterval); time.Now().Before(end); time.Sleep(time.Millisecond) {
			require.NoError(t, link.Update())
			for len(received) > 0 {
				if state, ok := (<-received).(protocol.EntityState); ok {
					all = append(all, state.Transform.Position.X)
				}
			}
		}
		return all
	}
	require.NoError(t, conn.Send(protocol.Select{Entity: entity.ID()}))
	assert.Equal(t, []float64{0}, next())
	entity.Transform.Position.X = 1
	assert.Equal(t, []float64{1}, next())

	require.NoError(t, conn.Send(protocol.Play{Playing: true}))
	require.NoError(t, conn.Send(protocol.StandStill{On: true}))
	assert.NotEmpty(t, next(), "the editor may have a new idea of the entity after a message")
	entity.Transform.Position.X = 2
	assert.Empty(t, next(), "nobody looks")
	require.NoError(t, conn.Send(protocol.StandStill{}))
	assert.Equal(t, []float64{2}, next())
}

func TestUpdateFailsWhenTheEditorIsGone(t *testing.T) {
	_, link, conn, _, _ := connect(t)
	require.NoError(t, conn.Close())
	require.Eventually(t, func() bool { return link.Update() != nil }, 2*time.Second, time.Millisecond)
	assert.ErrorIs(t, link.Update(), ErrClosed)
}

func TestPictures(t *testing.T) {
	_, link, conn, received, entity := connect(t)
	taken := byte(0)
	send := func() bool {
		require.NoError(t, link.Update())
		wanted, ok := link.WantsPicture()
		if ok {
			taken++
			link.SendPicture(Picture{Size: wanted.Size, Screen: image.Pt(8, 6), Read: func(pixels []byte) { pixels[0] = taken }})
		}
		return ok
	}
	next := func() protocol.Picture {
		t.Helper()
		updateUntil(t, link, func() bool { return len(received) > 0 })
		return (<-received).(protocol.Picture)
	}
	assert.False(t, send(), "nobody has asked for one")

	require.NoError(t, conn.Send(protocol.Show{Space: image.Pt(2, 1)}))
	require.Eventually(t, send, 2*time.Second, time.Millisecond)
	assert.Equal(t, protocol.Picture{Size: image.Pt(2, 1), Screen: image.Pt(8, 6), Pixels: []byte{1, 0, 0, 0, 0, 0, 0, 0}}, next())
	assert.False(t, send(), "nothing has changed")
	link.Redraw()
	assert.True(t, send())
	next()

	require.NoError(t, conn.Send(protocol.Select{Entity: entity.ID()}))
	require.Eventually(t, send, 2*time.Second, time.Millisecond)
	updateUntil(t, link, func() bool { return len(received) == 2 })
	for range 2 {
		if picture, ok := (<-received).(protocol.Picture); ok {
			assert.Equal(t, entity.ID(), picture.Selected.Entity)
			assert.Len(t, picture.Selected.Areas, 1)
		}
	}

	require.NoError(t, conn.Send(protocol.Play{Playing: true}))
	updateUntil(t, link, link.Playing)
	require.Eventually(t, send, 2*time.Second, time.Millisecond)
	require.Eventually(t, send, 2*time.Second, time.Millisecond, "a playing game changes all the time")
}

// Each case is a game that plays while the editor does not have the focus.
func TestPicturesWithoutTheFocus(t *testing.T) {
	// taken sends the picture that is wanted, if one is.
	taken := func(t *testing.T, link Link) bool {
		require.NoError(t, link.Update())
		wanted, ok := link.WantsPicture()
		if ok {
			link.SendPicture(Picture{Size: wanted.Size, Read: func([]byte) {}})
		}
		return ok
	}
	for name, test := range map[string]struct {
		message protocol.Message // that makes the picture wrong
		moves   bool             // from then on
	}{
		"the focus comes back": {protocol.StandStill{}, true},
		"a pause":              {protocol.Play{}, false},
		"another entity":       {protocol.Select{Entity: "a"}, false},
	} {
		t.Run(name, func(t *testing.T) {
			_, link, conn, received, _ := connect(t)
			go func() {
				for range received { // so that there are always buffers
				}
			}()
			require.NoError(t, conn.Send(protocol.Show{Space: image.Pt(2, 1)}))
			require.NoError(t, conn.Send(protocol.StandStill{On: true}))
			require.NoError(t, conn.Send(protocol.Play{Playing: true}))
			updateUntil(t, link, link.Playing)
			assert.True(t, taken(t, link), "how it looks now")
			assert.False(t, taken(t, link), "it stands still")

			link.Redraw()
			assert.True(t, taken(t, link), "the scripts are new")
			assert.False(t, taken(t, link))

			require.NoError(t, conn.Send(test.message))
			require.Eventually(t, func() bool { return taken(t, link) }, 2*time.Second, time.Millisecond)
			if test.moves {
				require.Eventually(t, func() bool { return taken(t, link) }, 2*time.Second, time.Millisecond)
			} else {
				assert.False(t, taken(t, link))
			}
		})
	}
}

func TestOverlays(t *testing.T) {
	_, link, conn, _, entity := connect(t)
	assert.Equal(t, Overlays{}, link.Overlays())
	require.NoError(t, conn.Send(protocol.ShowOverlays{Names: []string{"Areas"}, HidePictures: true}))
	require.NoError(t, conn.Send(protocol.Select{Entity: entity.ID()}))
	updateUntil(t, link, func() bool { return link.Overlays().Selected.IsSet() })
	assert.Equal(t, Overlays{On: []string{"Areas"}, HidePictures: true, Selected: entity.ID()}, link.Overlays())
}

// The editor's end is not read here, as if the editor hangs.
func TestASlowEditorMissesPictures(t *testing.T) {
	game := &fakeGame{scene: scene.New()}
	conn, link, err := launch(t, game, protocol.Begin{Playing: true})
	require.NoError(t, err)
	space := image.Pt(4000, 2000) // more than the network holds
	require.NoError(t, conn.Send(protocol.Show{Space: space}))
	updateUntil(t, link, func() bool { _, wanted := link.WantsPicture(); return wanted })
	for range pictureBuffers {
		link.SendPicture(Picture{Size: space, Read: func([]byte) {}})
	}
	_, wanted := link.WantsPicture()
	assert.False(t, wanted, "the game would wait for the editor")
	go func() {
		for {
			if _, err := conn.Receive(); err != nil {
				return
			}
		}
	}()
	updateUntil(t, link, func() bool { _, wanted := link.WantsPicture(); return wanted })
}

func TestSeveralPreviews(t *testing.T) {
	_, link, conn, received, _ := connect(t)
	show := func(id int, key api.EntryKey, side int) {
		t.Helper()
		require.NoError(t, conn.Send(protocol.ShowPreview{ID: id, Of: api.DataID{Table: "towers", Key: key}, Space: image.Pt(side, side)}))
	}
	keys := func() (all []api.EntryKey) {
		for _, p := range link.WantsPreviews() {
			all = append(all, p.Of.Key)
		}
		return all
	}
	show(0, "archer", 2)
	show(4, "cannon", 2)
	show(0, "mage", 2)
	updateUntil(t, link, func() bool { return assert.ObjectsAreEqual([]api.EntryKey{"mage", "cannon"}, keys()) })

	picture := func(id int) PreviewPicture {
		return PreviewPicture{ID: id, Picture: Picture{Size: image.Pt(1, 1), Read: func([]byte) {}}}
	}
	assert.True(t, link.SendPreview(picture(4)))
	for sent := false; !sent; {
		p, ok := (<-received).(protocol.PreviewPicture)
		sent = ok && p.ID == 4
	}
	require.NoError(t, conn.Send(protocol.ChangeData{}))
	updateUntil(t, link, func() bool {
		all := link.WantsPreviews()
		return all[0].Data == 1 && all[1].Data == 1
	})

	speeds := func(want ...float64) {
		t.Helper()
		updateUntil(t, link, func() bool {
			all := link.WantsPreviews()
			return all[0].Speed == want[0] && all[1].Speed == want[1]
		})
	}
	require.NoError(t, conn.Send(protocol.ShowPreview{ID: 0, Of: api.DataID{Table: "towers", Key: "mage"}, Space: image.Pt(2, 2), Speed: 1}))
	speeds(1, 0)
	require.NoError(t, conn.Send(protocol.StandStill{On: true}))
	speeds(0, 0)
	require.NoError(t, conn.Send(protocol.StandStill{}))
	speeds(1, 0)

	show(0, "", 0)
	updateUntil(t, link, func() bool { return assert.ObjectsAreEqual([]api.EntryKey{"cannon"}, keys()) })
	assert.False(t, link.SendPreview(picture(0)))
}

func TestPick(t *testing.T) {
	_, link, conn, received, entity := connect(t)
	require.NoError(t, conn.Send(protocol.Pick{ID: 1, At: api.Vec2{X: 1}}))
	require.NoError(t, conn.Send(protocol.Pick{ID: 2}))
	updateUntil(t, link, func() bool { return len(received) == 2 })
	first := (<-received).(protocol.Picked)
	assert.Equal(t, 1, first.ID)
	assert.Equal(t, entity.ID(), first.Hit.Entity)
	assert.Equal(t, protocol.Picked{ID: 2}, <-received)
	assert.NotEmpty(t, first.Hit.Areas)
}

func TestMeasure(t *testing.T) {
	game, link, conn, received, _ := connect(t)
	require.NoError(t, conn.Send(protocol.Measure{ID: 3}))
	updateUntil(t, link, func() bool { return len(received) == 1 })
	assert.Equal(t, protocol.Measured{ID: 3, Extent: game.Extent()}, <-received)
}

func TestUseTool(t *testing.T) {
	_, link, conn, received, _ := connect(t)
	require.NoError(t, conn.Send(protocol.UseTool{ID: 3, Call: api.ToolCall{Act: api.ToolAct{Kind: api.ToolClick, ID: "Grow"}}}))
	require.NoError(t, conn.Send(protocol.UseTool{ID: 4}))
	updateUntil(t, link, func() bool { return len(received) == 2 })
	assert.Equal(t, protocol.ToolUsed{ID: 3, Answer: api.ToolAnswer{Controls: []api.ToolControl{{ID: "Grow"}}}}, <-received)
	assert.Equal(t, protocol.ToolUsed{ID: 4, Problem: "nothing was clicked"}, <-received)
}

func TestTheEditorsOwnEye(t *testing.T) {
	game, link, conn, received, entity := connect(t)
	game.outline = &scene.Outline{Lines: [][]api.Vec2{{{X: 1}, {Y: 1}}}, Seen: true, Middle: api.Vec3{Z: 2}}
	eye := &scene.Eye{Turn: 30, Distance: 5}
	require.NoError(t, conn.Send(protocol.Select{Entity: entity.ID()}))
	require.NoError(t, conn.Send(protocol.Show{Space: image.Pt(4, 4), Eye: eye}))
	updateUntil(t, link, func() bool { wanted, ok := link.WantsPicture(); return ok && wanted.Eye != nil })
	wanted, _ := link.WantsPicture()
	assert.Equal(t, eye, wanted.Eye)
	link.SendPicture(Picture{Size: image.Pt(1, 1), Screen: image.Pt(1, 1), Read: func([]byte) {}})
	for m := range received {
		if p, ok := m.(protocol.Picture); ok {
			assert.True(t, p.Eye)
			assert.Equal(t, game.outline, p.Selected.Outline)
			assert.Len(t, p.Selected.Areas, 1, "the handles on its plane go by them")
			return
		}
	}
}

func TestLargePicturesAreSmallerWhileTheSceneMoves(t *testing.T) {
	_, link, conn, received, _ := connect(t)
	go func() { // they are too large to keep
		for range received {
		}
	}()
	next := func() image.Point {
		t.Helper()
		var wanted Wanted
		updateUntil(t, link, func() (ok bool) { wanted, ok = link.WantsPicture(); return ok })
		link.SendPicture(Picture{Size: wanted.Size, Read: func([]byte) {}})
		assert.InDelta(t, float64(wanted.Size.X)/960, wanted.Look.Scale, 0.01, "it shows the same part")
		return wanted.Size
	}
	full := image.Pt(3840, 2160)
	still := &link.(*editor).stillAfter
	*still = time.Hour // however slow this computer is
	require.NoError(t, conn.Send(protocol.Show{Space: full, Look: &scene.Look{Scale: 4}}))
	assert.Equal(t, full, next(), "a single change")
	require.NoError(t, conn.Send(protocol.Play{Playing: true}))
	updateUntil(t, link, link.Playing)
	for range 3 {
		assert.Equal(t, image.Pt(2560, 1440), next())
	}
	require.NoError(t, conn.Send(protocol.Play{}))
	updateUntil(t, link, func() bool { return !link.Playing() })
	assert.Equal(t, image.Pt(2560, 1440), next())
	require.NoError(t, link.Update())
	_, wanted := link.WantsPicture()
	assert.False(t, wanted, "it can still move again")
	*still = time.Millisecond
	assert.Equal(t, full, next(), "sharp again when nothing moves")
	require.NoError(t, link.Update())
	_, wanted = link.WantsPicture()
	assert.False(t, wanted)
}

func TestData(t *testing.T) {
	game := &fakeGame{scene: scene.New(), types: &api.Types{}}
	ogre := []api.DataTable{{Name: "enemies", Entries: []api.DataEntry{{Key: "ogre"}}}}
	conn, link, err := launch(t, game, protocol.Begin{Data: ogre})
	require.NoError(t, err)
	assert.Equal(t, ogre, game.data)
	require.NoError(t, conn.Send(protocol.ChangeData{Edit: data.Rename{Table: "enemies", Key: "ogre", To: "troll"}}))
	updateUntil(t, link, func() bool { return game.data[0].Entries[0].Key == "troll" })
	require.NoError(t, conn.Send(protocol.LoadData{Tables: ogre}))
	updateUntil(t, link, func() bool { return game.data[0].Entries[0].Key == "ogre" })
}

func TestTypesAreSentWhenTheyChange(t *testing.T) {
	game, link, _, received, _ := connect(t)
	next := func() protocol.Types {
		t.Helper()
		var types protocol.Types
		updateUntil(t, link, func() bool {
			for len(received) > 0 {
				if m, ok := (<-received).(protocol.Types); ok {
					types = m
					return true
				}
			}
			return false
		})
		return types
	}
	game.types = &api.Types{Scripts: []api.ScriptType{{Name: "Mover"}}}
	assert.Equal(t, *game.types, next().Types)
	game.types = &api.Types{Data: []api.DataType{{Name: "enemies"}}}
	assert.Equal(t, *game.types, next().Types)
}

func TestTouch(t *testing.T) {
	_, link, conn, received, _ := connect(t)
	require.NoError(t, conn.Send(protocol.Touch{ID: 4, Entity: "a", At: []api.Vec2{{X: 1, Y: 2}, {}, {X: 3}}}))
	updateUntil(t, link, func() bool { return len(received) == 1 })
	assert.Equal(t, protocol.Touched{ID: 4, Places: []api.Vec3{{X: 1, Z: 2}, {X: 3}}}, <-received)

	require.NoError(t, conn.Send(protocol.TouchPreview{ID: 5, Preview: 2, At: []api.Vec2{{X: 1}}}))
	updateUntil(t, link, func() bool { return len(received) == 1 })
	assert.Equal(t, protocol.Touched{ID: 5, Places: []api.Vec3{{X: 2}}}, <-received)
}
