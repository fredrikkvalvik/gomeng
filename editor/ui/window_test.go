package ui

import (
	"image"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// recorder is a session that only remembers what the window asked for.
type recorder struct {
	added       []session.New
	onPart      func()            // what adding a part does, if a test needs that
	onOpen      func(name string) // the same for opening a scene
	selected    string
	playing     bool
	edits       []scene.Edit
	runs, stop  int
	calls       []string // the other calls, with their arguments
	saveError   error
	sceneError  error
	in3D        bool // that is what the last new scene was
	exportError error
	data        []data.Edit
	dataError   error
	editedAt    session.Place // of the last edit to data
	parts       []session.Part
	uses        []session.Use
	inCode      []session.CodeLine
	opened      chan string // what OpenCode was asked, if a test wants to know
	openFails   error
	travelled   session.Place // what the next Undo or Redo is about
	space       image.Point
	look        *scene.Look
	measured    func(scene.Extent)
	eye         *scene.Eye
	previews    []scene.Edit
	entries     []shownEntry              // what ShowEntry was called with
	picked      func(*protocol.Placement) // answers the last Pick
	pickedAt    api.Vec2
}

type shownEntry struct {
	at     session.Place
	space  image.Point
	around scene.Rect
}

func (r *recorder) call(parts ...string) { r.calls = append(r.calls, strings.Join(parts, " ")) }

func (r *recorder) Export() (string, error) { r.call("export"); return "/game/build", r.exportError }
func (r *recorder) Add(what session.New) (string, error) {
	r.call("add", what.Parent)
	r.added = append(r.added, what)
	return "b", nil
}
func (r *recorder) Follow(entity string, component int, field string) error {
	r.call("follow", entity, strconv.Itoa(component), field)
	return nil
}
func (r *recorder) FollowAll(entity string) error { r.call("follow all", entity); return nil }
func (r *recorder) Unlink(entity string) error    { r.call("unlink", entity); return nil }
func (r *recorder) MakeTemplate(entity, name string) error {
	r.call("make template", entity, name)
	return r.sceneError
}
func (r *recorder) TemplateIs3D(name string) (bool, error) {
	return strings.Contains(name, "box"), nil
}
func (r *recorder) Duplicate(entity string) (string, error) {
	r.call("duplicate", entity)
	return "b", nil
}
func (r *recorder) Move(entity, parent, before string) error {
	r.call("move", entity, parent, before)
	return nil
}
func (r *recorder) Undo() (session.Place, bool) { r.call("undo"); return r.travelled, true }
func (r *recorder) Redo() (session.Place, bool) { r.call("redo"); return r.travelled, true }
func (r *recorder) EditData(at session.Place, edits ...data.Edit) error {
	r.data, r.editedAt = append(r.data, edits...), at
	return r.dataError
}
func (r *recorder) RenameEntry(table, key, to string) error {
	r.call("rename", table, key, to)
	return r.dataError
}
func (r *recorder) AddPart(table, owner, field string) (string, error) {
	r.call("add part", table, owner, field)
	if r.onPart != nil {
		r.onPart()
	}
	return "part", nil
}
func (r *recorder) PartsOf(string, string) ([]session.Part, error) { return r.parts, nil }
func (r *recorder) Uses() ([]session.Use, error)                   { return r.uses, nil }
func (r *recorder) UsesInCode(string) ([]session.CodeLine, error)  { return r.inCode, nil }
func (r *recorder) ScriptCode(name string) (session.CodeLine, error) {
	return session.CodeLine{File: "scripts/" + name + ".go", Line: 7}, nil
}
func (r *recorder) OpenCode(command string, at session.CodeLine) error {
	if r.opened != nil {
		r.opened <- command + " " + at.String()
	}
	return r.openFails
}
func (r *recorder) AddEntry(table string) (string, error) {
	r.call("add to", table)
	return "new", nil
}
func (r *recorder) DuplicateEntry(table, key string, withParts bool) (string, error) {
	r.call("duplicate in", table, key, strconv.FormatBool(withParts))
	return key + "-2", nil
}
func (r *recorder) Revert() error { r.call("revert"); return nil }
func (r *recorder) OpenScene(name string) error {
	r.call("open", name)
	if r.onOpen != nil {
		r.onOpen(name)
	}
	return nil
}
func (r *recorder) NewTemplate(name string) error { r.call("new template", name); return nil }
func (r *recorder) NewScene(name string, in3D bool) error {
	r.call("new", name)
	r.in3D = in3D
	return r.sceneError
}
func (r *recorder) Save(replace bool) error {
	r.call("save", strconv.FormatBool(replace))
	if replace {
		return nil
	}
	return r.saveError
}

func (r *recorder) ShowPictures(show protocol.Show) {
	r.space, r.look, r.eye = show.Space, show.Look, show.Eye
}
func (r *recorder) ShowEntry(at session.Place, space image.Point, around scene.Rect) {
	r.entries = append(r.entries, shownEntry{at, space, around})
}
func (r *recorder) Preview(edit scene.Edit) { r.previews = append(r.previews, edit) }
func (r *recorder) Pick(at api.Vec2, picked func(*protocol.Placement)) {
	r.pickedAt, r.picked = at, picked
}
func (r *recorder) Measure(measured func(scene.Extent)) { r.measured = measured }

func (r *recorder) Run()  { r.runs++ }
func (r *recorder) Stop() { r.stop++ }

func (r *recorder) Select(id string)           { r.selected = id }
func (r *recorder) SetPlaying(playing bool)    { r.playing = playing }
func (r *recorder) Edit(edit scene.Edit) error { r.edits = append(r.edits, edit); return nil }

// screen is the editor's content in a UI without a window.
type screen struct {
	t  *testing.T
	ui *fluidui.UI
	m  *model
	r  *recorder
}

func newScreen(t *testing.T) *screen {
	t.Helper()
	s := &screen{t: t, ui: fluidui.NewUI(), m: newModel(), r: &recorder{}}
	s.m.connect(s.r)
	require.NoError(t, s.ui.AddTree(content(s.m)))
	s.frame()
	return s
}

// frame lets everything that waits for a frame happen.
func (s *screen) frame() {
	s.t.Helper()
	for range 5 {
		s.ui.Flush()
		s.ui.Update(16 * time.Millisecond)
		require.NoError(s.t, s.ui.Layout(fluidui.Rect{W: 800, H: 600}))
	}
}

func (s *screen) show(v session.View) {
	s.t.Helper()
	s.m.show(v)
	s.frame()
}

func (s *screen) widget(id string) *fluidui.Widget {
	s.t.Helper()
	w, ok := s.ui.Lookup(id)
	require.True(s.t, ok, "no widget %s", id)
	return w
}

// resize gives a surface a size of its own.
func (s *screen) resize(id string, width, height float64) {
	s.t.Helper()
	place := s.widget(id).Flex
	place.Right, place.Bottom, place.Grow = fluidui.Length{}, fluidui.Length{}, 0
	place.Width, place.Height = fluidui.Px(width), fluidui.Px(height)
	s.frame()
	bounds := s.widget(id).Bounds
	require.Equal(s.t, [2]float64{width, height}, [2]float64{bounds.W, bounds.H})
}

// press uses a control from the keyboard. Without a window there is no font to
// measure, so buttons have no size to click on.
func (s *screen) press(id string) {
	s.t.Helper()
	if s.ui.Focus(id) == nil { // it fails for a disabled control
		s.ui.KeyDown(fluidui.KeySpace, false)
		s.ui.KeyUp(fluidui.KeySpace, false)
	}
	s.frame()
}

// typeOver replaces the text of a field, without finishing the edit.
func (s *screen) typeOver(id, text string) {
	s.t.Helper()
	require.NoError(s.t, s.ui.Focus(id))
	require.NoError(s.t, s.ui.KeyDownWithModifiers(fluidui.KeyA, fluidui.Modifiers{Meta: true, Control: true}))
	for _, r := range text {
		s.ui.TextInput(string(r))
		s.frame()
	}
}

func float(f float64) api.Value { return api.Value{Kind: api.KindFloat, Float: f} }

// view shows a square at x with one script.
func view(x float64) session.View {
	state := &protocol.EntityState{ID: "a", Transform: scene.NewTransform(), Components: []protocol.ComponentState{
		{Type: "Script", Script: "Mover", Fields: []api.Field{
			{Name: "Speed", Value: float(2)},
			{Name: "On", Value: api.Value{Kind: api.KindBool}},
		}},
	}}
	state.Transform.Position = api.Vec2{X: x, Y: 10.12345}
	return session.View{Phase: session.Running, SceneFile: "main.toml", Entities: []session.Entity{{ID: "a", Name: "Square"}, {ID: "b", Parent: "a", Name: "Child"}}, Selected: state}
}

// The controls for view.
const (
	positionX = "a/-1/Position/6/0"
	positionY = "a/-1/Position/6/1"
	scaleX    = "a/-1/Scale/6/0"
	scaleY    = "a/-1/Scale/6/1"
	rotation  = "a/-1/Rotation/4/0"
	layer     = "a/-1/Layer/3/0"
	hidden    = "a/-1/Hidden/2/on"
	tint      = "a/-1/Tint/5/0"
	groups    = "a/-1/Groups/7/0"
	speed     = "a/0/Speed/4/0"
	on        = "a/0/On/2/on"
)

func TestLiveValuesDoNotDisturbTyping(t *testing.T) {
	s := newScreen(t)
	s.show(view(5))
	s.typeOver(positionX, "10")
	s.show(view(6))
	s.ui.TextInput("0")
	s.show(view(7))
	assert.Equal(t, "100", s.widget(positionX).Text)

	moved := view(8)
	moved.Selected.Transform.Position.Y = 20.98765
	s.show(moved)
	s.ui.KeyDown(fluidui.KeyEnter, false)
	require.Len(t, s.r.edits, 1)
	assert.Equal(t, []api.Value{float(100), float(20.98765)}, s.r.edits[0].(scene.SetField).Value.List, "Y must be the newest, unrounded")

	require.NoError(t, s.ui.Focus(speed))
	s.show(view(9))
	assert.Equal(t, "9", s.widget(positionX).Text, "live again after leaving the field")
	assert.Len(t, s.r.edits, 1)
}

func TestTheThemeLoads(t *testing.T) {
	_, err := loadTheme()
	assert.NoError(t, err)
}

func TestFormat(t *testing.T) {
	for want, v := range map[string]api.Value{
		"0":            float(0),
		"437.282":      float(437.2819),
		"0.00001235":   float(0.0000123456),
		"-2.5":         float(-2.5),
		"1000000":      float(1e6),
		"[1, a]":       {Kind: api.KindList, List: []api.Value{{Kind: api.KindInt, Int: 1}, {Kind: api.KindString, String: "a"}}},
		"{Name: true}": {Kind: api.KindStruct, Fields: []api.Field{{Name: "Name", Value: api.Value{Kind: api.KindBool, Bool: true}}}},
	} {
		assert.Equal(t, want, format(v))
	}
}

func TestEntitiesThatOnlyTheGameHasAreReadOnly(t *testing.T) {
	s := newScreen(t)
	v := session.View{Phase: session.Running, SceneFile: "main.toml", Playing: true, Elsewhere: "battle.toml",
		Entities: []session.Entity{{ID: "a", Name: "Square"}, {ID: "b", Name: "Enemy", Running: true}},
		Selected: &protocol.EntityState{ID: "b", Transform: scene.NewTransform(), Components: []protocol.ComponentState{
			{Type: "Script", Script: "Enemy", Fields: []api.Field{{Name: "Health", Value: api.Value{Kind: api.KindInt, Int: 3}}}},
		}},
	}
	s.show(v)
	assert.Equal(t, "Playing in battle. Stop goes back to main", s.widget("status").Text)
	assert.False(t, s.m.hasEntity.Get(), "it cannot be deleted or copied")
	for _, r := range s.m.rows.Get() {
		assert.Contains(t, []rowKind{headerRow, readOnlyRow}, r.kind, r.label)
	}

	v.Selected = &protocol.EntityState{ID: "a", Transform: scene.NewTransform()}
	s.show(v)
	assert.True(t, s.m.hasEntity.Get())
	assert.Contains(t, s.m.rows.Get(), row{kind: addRow, label: "Add component", key: "a/add"})
}

func TestRunningEntitiesAreGrouped(t *testing.T) {
	s := newScreen(t)
	made := func(id, name, parent string) session.Entity {
		return session.Entity{ID: id, Name: name, Parent: parent, Running: true, Scene: "main.toml", Made: true}
	}
	entities := []session.Entity{
		{ID: "a", Name: "Tower"}, {ID: "b", Name: "Bank", Running: true, Scene: "global.toml"},
		made("c1", "Coin", ""), made("e1", "Enemy", ""), made("h1", "Hat", "e1"), made("c2", "Coin", ""),
	}
	var lines []string
	for _, n := range treeNodes(entities) {
		lines = append(lines, strings.TrimSpace(n.Parent+" > "+n.Text+" "+n.Detail))
	}
	assert.Equal(t, []string{
		"> Tower", "> global", "scene/global.toml > Bank",
		"> Made by scripts", "made/ > Coin 2", "made/Coin > Coin", "made/ > Enemy 1", "made/Enemy > Enemy", "e1 > Hat", "made/Coin > Coin",
	}, lines)

	// Selecting one, for example with a click in the scene, unfolds its group.
	open := func() []string { return s.m.tree.view.State().Expanded }
	s.show(session.View{Phase: session.Running, SceneFile: "main.toml", Entities: entities})
	assert.Empty(t, open(), "everything starts folded")
	s.m.selected.Set("c2")
	s.frame()
	assert.ElementsMatch(t, []string{"made/", "made/Coin"}, open())
	assert.Equal(t, "c2", s.m.tree.view.State().Selected)
	s.show(session.View{Phase: session.Running, SceneFile: "main.toml", Entities: append(entities, made("c3", "Coin", ""))})
	assert.Contains(t, open(), "made/Coin", "it stays that way")

	s.press("fold")
	assert.Empty(t, open())
	s.press("fold")
	assert.ElementsMatch(t, []string{"scene/global.toml", "made/", "made/Coin", "made/Enemy", "e1"}, open())
}

func TestSearchForAnEntity(t *testing.T) {
	s := newScreen(t)
	v := session.View{Phase: session.Running, SceneFile: "main.toml", Entities: []session.Entity{
		{ID: "a", Name: "Menu"}, {ID: "b", Name: "Buttons", Parent: "a"}, {ID: "c", Name: "Start", Parent: "b"}, {ID: "d", Name: "Stop", Parent: "b"},
		{ID: "e", Name: "Tower"}, {ID: "f", Name: "Star", Running: true, Made: true},
	}}
	s.show(v)
	search := func(text string) {
		s.m.search.Set(text)
		s.frame()
	}
	shown := func() (ids []string) {
		for _, id := range []string{"a", "b", "c", "d", "e", "made/", "made/Star", "f"} {
			if _, ok := s.m.tree.view.RowBounds(id); ok {
				ids = append(ids, id)
			}
		}
		return ids
	}
	assert.Equal(t, []string{"a", "e", "made/"}, shown())
	search("sTAr")
	assert.Equal(t, []string{"a", "b", "c", "made/", "made/Star", "f"}, shown(), "with what they are under")
	s.show(v)
	assert.Equal(t, []string{"a", "b", "c", "made/", "made/Star", "f"}, shown(), "it stays that way")
	search("made")
	assert.Empty(t, shown(), "a group is not an entity")

	// What is not in the list can be selected in the scene.
	search("tower")
	s.m.selected.Set("d")
	s.frame()
	assert.Equal(t, []string{"e"}, shown())
	assert.Equal(t, "d", s.m.selected.Get())
	assert.Empty(t, s.m.tree.view.State().Selected)

	s.m.findEntity()
	s.ui.TextInput("stop")
	s.frame()
	assert.Equal(t, []string{"a", "b", "d"}, shown())
	s.ui.KeyDown(fluidui.KeyEscape, false)
	s.frame()
	assert.Empty(t, s.m.search.Get())
	assert.Empty(t, s.widget(searchID).Text)
	assert.Equal(t, []string{"a", "b", "c", "d", "e", "made/"}, shown(), "it shows what is selected")
	assert.Equal(t, "d", s.m.tree.view.State().Selected)
}

func (r *recorder) PutUnder(template bool, name, under string) error {
	r.call("put", strconv.FormatBool(template), name, "under", under)
	return nil
}

func (r *recorder) CopyScene(of, name string) error {
	r.call("copy", of, name)
	return r.sceneError
}
