package ui

import (
	"image"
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

// recorder is a session that only remembers what the window asked for. It is for tests of how
// the window turns a drag, a click or a key into edits, to the last decimal, and of messages
// that come in a certain order. What a user can do and see is tested with editortest. A call
// that no such test needs is left to the interface, and panics.
type recorder struct {
	controls
	selected    string
	calls       []string // the other calls, with their arguments
	added       []session.New
	edits       []scene.Edit
	previews    []scene.Edit
	data        []data.Edit
	editedAt    session.Place // of the last edit to data
	exportError error
	look        *scene.Look
	eye         *scene.Eye
	entries     []shownEntry              // what ShowEntry was called with
	picked      func(*protocol.Placement) // answers the last Pick
	pickedAt    api.Vec2
}

type shownEntry struct {
	at     session.Place
	space  image.Point
	around scene.Rect
}

func (r *recorder) Select(id string) { r.selected = id }
func (r *recorder) Add(what session.New) (string, error) {
	r.added = append(r.added, what)
	return "b", nil
}
func (r *recorder) Edit(edit scene.Edit) error { r.edits = append(r.edits, edit); return nil }
func (r *recorder) Preview(edit scene.Edit)    { r.previews = append(r.previews, edit) }
func (r *recorder) EditData(at session.Place, edits ...data.Edit) error {
	r.data, r.editedAt = append(r.data, edits...), at
	return nil
}
func (r *recorder) Save(bool) error { r.calls = append(r.calls, "save"); return nil }
func (r *recorder) Export() (string, error) {
	r.calls = append(r.calls, "export")
	return "/game/build", r.exportError
}
func (r *recorder) Uses() ([]session.Use, error)                  { return nil, nil }
func (r *recorder) UsesInCode(string) ([]session.CodeLine, error) { return nil, nil }
func (r *recorder) ShowPictures(show protocol.Show)               { r.look, r.eye = show.Look, show.Eye }
func (r *recorder) ShowEntry(at session.Place, space image.Point, around scene.Rect) {
	r.entries = append(r.entries, shownEntry{at, space, around})
}
func (r *recorder) Pick(at api.Vec2, picked func(*protocol.Placement)) {
	r.pickedAt, r.picked = at, picked
}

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
	groups = "a/-1/Groups/7/0"
	on     = "a/0/On/2/on"
)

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
