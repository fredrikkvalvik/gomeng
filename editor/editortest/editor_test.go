package editortest

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// pair is a project with two entities of the same name and one of another.
var pair = Project{
	"assets/box.png": Image(20, 20),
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
		"a panel that is not there":   {func(e *Editor) { e.Click(In("Nowhere", "Box")) }, `0 parts of the window are named "Nowhere"`},
		"a place in another panel":    {func(e *Editor) { e.Click(In("Files", "Box")) }, "nothing in view has that name"},
		"a place outside the picture": {func(e *Editor) { e.Click(At(-5000, 0)) }, "outside the picture"},
		"behind a menu":               {func(e *Editor) { e.RightClick("Box"); e.Click("Play") }, "nothing in the open menu has that name"},
		"a button that is off":        {func(e *Editor) { e.Click("Back") }, `"Back": it is disabled`},
		"text without a field":        {func(e *Editor) { e.Type("hello") }, "nothing that has the focus takes text"},
		"text in a button":            {func(e *Editor) { e.Fill("Play", "hello") }, "it does not take text"},
		"a value of a button":         {func(e *Editor) { e.Value("Play") }, `"Play" has no value`},
		"a key that is not held":      {func(e *Editor) { e.Press("hyper+a") }, `"hyper" is not a key that can be held`},
		"a key that is not there":     {func(e *Editor) { e.Press("enterr") }, `"enterr" is not a key`},
		"an entity that is not there": {func(e *Editor) { e.Game.Transform("Nobody") }, `0 entities named "Nobody"`},
		"a field that is not there":   {func(e *Editor) { e.Game.Field("Box", "Speed") }, "0 components of Box have a field Speed"},
		"an entry that is not there":  {func(e *Editor) { e.Game.Entry("towers", "archer", "Cost") }, "no entry archer in towers"},
		"a file that is not there":    {func(e *Editor) { e.Read("scenes/none.toml") }, "no such file"},
	} {
		t.Run(name, func(t *testing.T) {
			Run(t, pair, func(t *testing.T, e *Editor) {
				assert.Contains(t, failureOf(t, e, func() { wrong.do(e) }), wrong.says)
			})
		})
	}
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

func TestADragThatIsHeld(t *testing.T) {
	Run(t, pair, func(t *testing.T, e *Editor) {
		held := e.Hold(At(100, 100)).To(At(150, 100))
		assert.InDelta(t, 150, e.Game.Transform("Box").Position.X, 1, "it follows the pointer")
		e.Press("escape")
		held.Release()
		assert.InDelta(t, 100, e.Game.Transform("Box").Position.X, 1)
	})
}

func TestAProjectIsNotChangedByATest(t *testing.T) {
	with := pair.With("scenes/cave.toml", "format = 1\n")
	assert.NotContains(t, pair, "scenes/cave.toml")
	assert.NotContains(t, with.Without("scenes/main.toml"), "scenes/main.toml")
	for range 2 {
		Run(t, pair, func(t *testing.T, e *Editor) {
			assert.NotContains(t, e.Read("scenes/main.toml"), "120.0")
			e.Click("Box")
			e.Fill("Position X", "120")
			e.Press("cmd+s")
			assert.Contains(t, e.Read("scenes/main.toml"), "120.0")
		})
	}
}
