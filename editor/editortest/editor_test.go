package editortest

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// pair is a project with two entities of the same name and one of another.
var pair = Project{
	"assets/box.png":   Image(20, 20),
	"data/sheets.toml": "format = 1\n\n[[entry]]\nkey = \"box\"\nimage = \"assets/box.png\"\n",
	"scenes/main.toml": `format = 1

[[entity]]
id = "one"
name = "Twin"

[[entity]]
id = "two"
name = "Twin"

[[entity]]
id = "three"
name = "Box"
position = [100.0, 100.0]

[[entity.component]]
type = "Sprite"
image = "assets/box.png"
`,
}

// failure takes the place of a test that fails, and keeps what it says.
type failure struct {
	testing.TB
	said string
}

func (f *failure) Errorf(format string, args ...any) { f.said += fmt.Sprintf(format, args...) }
func (f *failure) Fatalf(format string, args ...any) { f.Errorf(format, args...); f.FailNow() }
func (f *failure) Fatal(args ...any)                 { f.said += fmt.Sprint(args...); f.FailNow() }
func (f *failure) FailNow()                          { panic(f) }

// failureOf returns what a test says that does something wrong.
func failureOf(t *testing.T, e *Editor, wrong func()) string {
	t.Helper()
	f := &failure{TB: t}
	e.t, e.Game.t = f, f
	defer func() { e.t, e.Game.t = t, t }()
	func() {
		defer func() {
			if stopped := recover(); stopped != nil && stopped != any(f) {
				panic(stopped)
			}
		}()
		wrong()
	}()
	require.NotEmpty(t, f.said, "it did not fail")
	return f.said
}

// A mistake in a test must end it where the mistake is, and not pass or fail later.
func TestAWrongTestFails(t *testing.T) {
	for name, wrong := range map[string]struct {
		do   func(*Editor)
		says string
	}{
		"a name that is not there":    {func(e *Editor) { e.Click("Nobody") }, `"Nobody": nothing in view has that name`},
		"part of a name":              {func(e *Editor) { e.Click("Bo") }, "nothing in view has that name"},
		"a name that two things have": {func(e *Editor) { e.Click("Twin") }, "2 things have that name"},
		"a panel that is not there":   {func(e *Editor) { e.Panel("Nowhere", func(*Scope) {}) }, `Nowhere: 0 parts of the window in view are named "Nowhere"`},
		"a place in another panel":    {func(e *Editor) { e.Panel("Files", func(files *Scope) { files.Click("Box") }) }, `Files: "Box": nothing in view has that name`},
		"a place outside the picture": {func(e *Editor) { e.Click(At(-5000, 0)) }, "outside the picture"},
		"behind a menu":               {func(e *Editor) { e.RightClick("Box"); e.Click("Play") }, "nothing in the open menu has that name"},
		"a button that is off":        {func(e *Editor) { e.Click("Back") }, `"Back": it is disabled`},
		"text without a field":        {func(e *Editor) { e.Type("hello") }, "nothing that has the focus takes text"},
		"text in a button":            {func(e *Editor) { e.Fill("Play", "hello") }, "it does not take text"},
		"a value of a button":         {func(e *Editor) { e.Value("Play") }, `"Play" has no value`},
		"a key that is not held":      {func(e *Editor) { e.Press("hyper+a") }, `"hyper" is not a key that can be held`},
		"a key that is not there":     {func(e *Editor) { e.Press("enterr") }, `"enterr" is not a key`},
		"an entity that is not there": {func(e *Editor) { e.Entity("Nobody", func(*Entity) {}) }, `0 entities are named "Nobody"`},
		"two entities for one":        {func(e *Editor) { e.Entity("Twin", func(*Entity) {}) }, `2 entities are named "Twin"`},
		"no entities at all":          {func(e *Editor) { e.Entities(With("Camera"), func([]*Entity) {}) }, "no entity is with Camera"},
		"an entity that has gone":     {func(e *Editor) { e.Entity("Box", func(box *Entity) { box.Choose("Delete"); box.Select() }) }, "Box: Box is no longer in the scene"},
		"a drag of nothing":           {func(e *Editor) { e.Entities(Named("Twin"), func(all []*Entity) { all[0].DragTo(api.Vec2{}) }) }, "a click in the scene does not hit Twin"},
		"a dialog without an answer":  {func(e *Editor) { e.Press("cmd+p"); e.Dialog("Go to Anything", func(*Scope) {}) }, "the dialog is still open"},
		"a field that is not there": {func(e *Editor) {
			e.Entity("Box", func(box *Entity) { box.Field("Speed", func(f *Field) { f.Value() }) })
		}, `Box > Speed: "Speed": nothing in view has that name`},
		"an entry that is not there": {func(e *Editor) { e.Table("sheets", func(s *Table) { s.Entry("hero", func(*Entry) {}) }) }, `sheets: there is no entry "hero"`},
		"a sheet that is not there":  {func(e *Editor) { e.Sheet("hero", func(*Sheet) {}) }, `sheets: there is no entry "hero"`},
		"a place in no preview":      {func(e *Editor) { e.Click(InPreview(0, 0)) }, `0, 0 in the preview: nothing in view has that name`},
		"a row that is not there":    {func(e *Editor) { e.Sheet("box", func(box *Sheet) { box.Row(1, func(*Row) {}) }) }, "sheet box: there is no row 1: there are 0"},
		"a column that is not there": {func(e *Editor) { e.Table("sheets", func(s *Table) { s.Column("Speed") }) }, `sheets: there is no column "Speed"`},
		"a list that is not there": {func(e *Editor) {
			e.Table("sheets", func(s *Table) {
				s.Entry("box", func(box *Entry) { box.List("Parts", func(*List) {}) })
			})
		}, `0 parts of the window in view are named "Parts"`},
		"a menu without the item": {func(e *Editor) {
			e.Table("sheets", func(s *Table) { s.Entry("box", func(box *Entry) { box.Choose("Fly") }) })
		}, "nothing in the open menu has that name"},
		"a place in no 3D world":     {func(e *Editor) { e.Click(InWorld(0, 0, 0)) }, "the editor does not show that"},
		"a 3D place of something 2D": {func(e *Editor) { e.Entity("Box", func(box *Entity) { box.Place3D() }) }, "Box has no place in the 3D world"},
		"a handle that is not there": {func(e *Editor) { e.Entity("Box", func(box *Entity) { box.Handle("along X", func(*Handle) {}) }) }, `Box: the handle "along X": there is no such handle in 2D`},
		"turning a side": {func(e *Editor) {
			e.Entity("Box", func(box *Entity) { box.Handle("left", func(h *Handle) { h.TurnBy(9, 1) }) })
		}, "Box > left: it turns nothing"},
		"a pinch on a button":       {func(e *Editor) { e.Pinch("Play", 2) }, "nothing there gets larger"},
		"choices of a button":       {func(e *Editor) { e.Choices("Zoom in (pinch, wheel or +)") }, "has no choices"},
		"holding no key":            {func(e *Editor) { e.Holding("spacebar", func() {}) }, `"spacebar" is not a key`},
		"an answer to nothing":      {func(e *Editor) { e.Game.AnswerOne() }, "nobody has asked a silent game anything"},
		"a scene that is not there": {func(e *Editor) { e.Game.GoTo("nowhere") }, "no such file"},
		"a component it has not": {func(e *Editor) {
			e.Entity("Box", func(box *Entity) { box.Component("Camera", func(*Scope) {}) })
		}, "Camera"},
		"a window that is not there": {func(e *Editor) { e.Window("Nowhere", func() {}) }, `0 windows begin with "Nowhere"`},
		"a key for another window": {func(e *Editor) {
			e.Table("sheets", func(sheets *Table) { sheets.Click(cell("box", "Key")) })
			e.Click("Open its workbench")
			e.Press("cmd+z")
		}, `the window "sheets box`},
		"a menu bar without it":    {func(e *Editor) { e.Command("Fly") }, `the menu bar has no "Fly"`},
		"a panel to stretch":       {func(e *Editor) { e.StretchPanel("Nowhere", 5) }, `0 parts of the window in view are named "Nowhere"`},
		"a width of no column":     {func(e *Editor) { e.Table("sheets", func(s *Table) { s.Width("Speed") }) }, "nothing in view has that name"},
		"pointing at nothing":      {func(e *Editor) { e.PointAt("Nobody") }, `"Nobody": nothing in view has that name`},
		"a drag to nowhere":        {func(e *Editor) { e.Drag("Box", "Nobody") }, `"Nobody": nothing in view has that name`},
		"a file that is not there": {func(e *Editor) { e.Read("scenes/none.toml") }, "no such file"},
	} {
		t.Run(name, func(t *testing.T) {
			Run(t, pair, func(t *testing.T, e *Editor) {
				assert.Contains(t, failureOf(t, e, func() { wrong.do(e) }), wrong.says)
			})
		})
	}
}

func TestAFaultInTheEditorFailsTheTest(t *testing.T) {
	Run(t, pair, func(t *testing.T, e *Editor) {
		assert.Contains(t, failureOf(t, e, func() { e.fault("no bulb (ui.lit)") }), "no bulb (ui.lit)")

		e.ExpectFault("no bulb")
		e.fault("no bulb (ui.lit)")
		assert.Contains(t, failureOf(t, e, func() { e.fault("no bulb (ui.lit)") }), "no bulb", "only one was expected")

		assert.Contains(t, failureOf(t, e, func() { e.ExpectFault("no power"); e.missFaults() }), `"no power" did not come`)
		e.fault("no power")
	})
}

func TestAFailureSaysWhatHappened(t *testing.T) {
	Run(t, pair, func(t *testing.T, e *Editor) {
		e.Click("Box")
		e.Fill("Position X", "120")
		assert.Contains(t, e.steps, `fill "Position X" with "120"`)
		assert.Contains(t, e.outline(), `text-field "Position X" = "120"`)
		assert.Contains(t, e.outline(), `tree-item "Box", selected`)
		assert.Contains(t, fmt.Sprint(e.Game.messages()), "Change scene.SetField")
	})
}

func TestTheMenuOfARightClick(t *testing.T) {
	Run(t, pair, func(t *testing.T, e *Editor) {
		e.RightClick("Box")
		e.Click("Duplicate")
		assert.Equal(t, []string{"Twin", "Twin", "Box", "Box copy"}, e.Game.Entities())
		assert.False(t, e.Sees("Make Template"), "the menu has closed")
	})
}

func TestStartWithoutAProject(t *testing.T) {
	Run(t, nil, func(t *testing.T, e *Editor) {
		assert.False(t, e.Sees("Play"))
		e.Outside.Folder = e.OtherProject(pair)
		e.Click("Open Project…")
		assert.Equal(t, []string{"Twin", "Twin", "Box"}, e.Game.Entities())
		assert.Equal(t, e.Outside.Folder, e.Dir)
	})
}

func TestAWorldIn3D(t *testing.T) {
	const ball = "\n[[entity]]\nid = \"ball\"\nname = \"Ball\"\n\n[[entity.component]]\ntype = \"Transform3D\"\nposition = [2.0, 0.0, 1.0]\n"
	Run(t, pair.With("scenes/main.toml", pair["scenes/main.toml"]+ball), func(t *testing.T, e *Editor) {
		require.NotNil(t, e.Game.Eye())
		e.Entity("Ball", func(ball *Entity) {
			assert.Equal(t, api.Vec3{X: 2, Z: 1}, ball.Place3D())
			e.Click(InWorld(2, 0, 1))
			assert.True(t, ball.IsSelected())
			e.Click(InWorld(-3, 0, 1))
			assert.False(t, ball.IsSelected(), "there is nothing")
		})
	})
}

func TestAProjectIsNotChangedByATest(t *testing.T) {
	with := pair.With("scenes/cave.toml", "format = 1\n")
	assert.NotContains(t, pair, "scenes/cave.toml")
	assert.NotContains(t, with.Without("scenes/main.toml"), "scenes/main.toml")
	for _, name := range []string{"first", "second"} {
		t.Run(name, func(t *testing.T) {
			Run(t, pair, func(t *testing.T, e *Editor) {
				assert.NotContains(t, e.Read("scenes/main.toml"), "120.0")
				e.Click("Box")
				e.Fill("Position X", "120")
				e.Press("cmd+s")
				assert.Contains(t, e.Read("scenes/main.toml"), "120.0")
			})
		})
	}

}
