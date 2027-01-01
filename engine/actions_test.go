package engine

import (
	"math"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

const jumps = `
[[entry]]
key = "jump"
inputs = ["Space", "J"]

[[entry]]
key = "pause"
inputs = ["Escape"]
`

func action(key string) api.ActionRef { return api.RefTo[api.ActionRef](key) }

// actor is touchable with an Actor that knows the actions jump and pause.
func actor(id api.EntityID, x, y float64) scene.EntityData {
	data := touchable(id, "Actor", x, y)
	data.Components[0].Fields = append(data.Components[0].Fields, api.Field{Name: "Fields", Value: api.Value{Kind: api.KindStruct, Fields: []api.Field{
		{Name: "Jump", Value: textValue("jump")}, {Name: "Pause", Value: textValue("pause")},
	}}})
	return data
}

// newActor is newTypist for a game with actions, as they are in a file.
func newActor(t *testing.T, actions string, entities ...scene.EntityData) typist {
	p := typist{newHand(t)}
	p.acts(actions)
	t.Cleanup(func() { require.NoError(t, p.g.SetData(nil)) }) // it is the same game in every test
	for _, e := range entities {
		add(t, p.g, e)
	}
	p.g.step(1. / 60)
	return p
}

func (p typist) acts(actions string) {
	p.t.Helper()
	entries, err := data.Decode(api.ActionTable, []byte("format = 1\n"+actions))
	require.NoError(p.t, err)
	require.NoError(p.t, p.g.SetData([]api.DataTable{{Name: api.ActionTable, Entries: entries}}))
}

func (p typist) vector(id api.EntityID, name api.FieldName) (at []float64) {
	p.t.Helper()
	for _, v := range field(p.t, p.g, p.g.Entity(id), name).List {
		at = append(at, v.Float)
	}
	return at
}

func (p typist) does(id api.EntityID) bool {
	p.t.Helper()
	return field(p.t, p.g, p.g.Entity(id), "Holds").Bool
}

func TestActions(t *testing.T) {
	logs := logged(t)
	p := newActor(t, jumps, actor("a", 50, 50))
	p.holds("J")
	assert.True(t, p.does("a"))
	p.holds("Space", "Escape")
	assert.True(t, p.does("a"))
	p.holds("Q")
	assert.False(t, p.does("a"))
	assert.Equal(t, []string{"J: jump", "Space: jump", "Escape: pause back", "Q:"}, p.list("a", "Did"), "a key can mean several things")
	assert.Empty(t, logs.String())

	p.acts(strings.Replace(jumps, `"J"`, `"K"`, 1))
	p.holds("K")
	assert.True(t, p.does("a"), "the table changes while the game runs")
	p.holds("J")
	assert.False(t, p.does("a"))
}

func TestDirections(t *testing.T) {
	p := newActor(t, "", actor("a", 50, 50))
	slant := math.Sqrt2 / 2
	for _, want := range []struct {
		held   []api.Key
		x, y   float64
		across float64
	}{
		{[]api.Key{"ArrowLeft"}, -1, 0, -1},
		{[]api.Key{"D"}, 1, 0, 1},
		{[]api.Key{"D", "ArrowRight"}, 1, 0, 1},
		{[]api.Key{"D", "S"}, slant, slant, 1},
		{[]api.Key{"A", "D", "W"}, 0, -1, 0},
		{nil, 0, 0, 0},
	} {
		p.holds(want.held...)
		assert.InDeltaSlice(t, []float64{want.x, want.y}, p.vector("a", "Way"), 1e-9, want.held)
		assert.Equal(t, want.across, field(t, p.g, p.g.Entity("a"), "Along").Float, want.held)
	}
}

func TestTheUsualActions(t *testing.T) {
	logs := logged(t)
	p := newActor(t, "", actor("a", 50, 50))
	assert.Equal(t, []api.Key{"Escape"}, p.g.actions.Inputs(action("back")), "without a table")
	p.acts("[[entry]]\nkey = \"back\"\n\n[[entry]]\nkey = \"up\"\ninputs = []\n\n[[entry]]\nkey = \"left\"\ninputs = [\"Q\"]\n\n[[entry]]\nkey = \"new\"\n")
	assert.Equal(t, []api.Key{"Escape"}, p.g.actions.Inputs(action("back")), "an entry without inputs changes nothing")
	assert.Empty(t, p.g.actions.Inputs(action("up")), "it has none, and that is what the file says")
	assert.Equal(t, []api.Key{"Q"}, p.g.actions.Inputs(action("left")))
	assert.Empty(t, p.g.actions.Inputs(action("new")))
	assert.NotContains(t, logs.String(), "there is no action \\\"new")
	p.acts("")
	assert.Equal(t, []api.Key{"ArrowUp", "W"}, p.g.actions.Inputs(action("up")), "as before")
}

func TestAnUnknownActionWarnsOnce(t *testing.T) {
	logs := logged(t)
	p := newActor(t, jumps, actor("a", 50, 50))
	p.sets("a", "Asks", textValue("fly"))
	p.holds("Space")
	p.holds()
	p.holds("Space")
	assert.Equal(t, 1, strings.Count(logs.String(), `there is no action \"fly\"`), logs.String())
}

// Only what the user does is an action, and not what a script makes of it or saves for later.
func TestAPressIsAnActionOnlyOnce(t *testing.T) {
	p := newActor(t, jumps, actor("a", 50, 50))
	p.sets("a", "Resend", api.Value{Kind: api.KindBool, Bool: true})
	p.types("J")
	state, err := p.g.Save()
	require.NoError(t, err)
	p.g.step(0.2)
	did := p.list("a", "Did")
	require.Len(t, did, 3)
	assert.Contains(t, did[1:], "J:", "the one that the script made")
	require.NoError(t, p.g.Load(state))
	p.g.step(0.2)
	assert.Equal(t, []string{"J: jump", "J:", "J:"}, p.list("a", "Did"), "those that were saved")
}

// With shoot on the left button of the mouse, pressing Pause must not shoot.
func TestAClickOnAButtonIsNoAction(t *testing.T) {
	covering := touchable("cover", "Feeler", 300, 300)
	p := newActor(t, "[[entry]]\nkey = \"jump\"\ninputs = [\"MouseLeft\", \"MouseRight\"]\n",
		append(menuOf("m", column(1)...), actor("a", 600, 600), covering)...)
	click := func(x, y float64, key api.Key) {
		at := pointing{at: api.Vec2{X: x, Y: y}, pressed: key == "MouseLeft", down: key == "MouseLeft"}
		p.g.play(1./60, at, typing{pressed: []api.Key{key}, held: map[api.Key]bool{key: true}})
	}
	release := func(x, y float64) { p.g.play(1./60, pointing{at: api.Vec2{X: x, Y: y}}, typing{}) }

	click(100, 50, "MouseLeft")
	assert.False(t, p.does("a"))
	click(200, 200, "MouseLeft") // it is still the same press
	release(200, 200)
	click(100, 50, "MouseRight")
	assert.False(t, p.does("a"))
	release(100, 50)
	click(300, 300, "MouseLeft")
	assert.True(t, p.does("a"), "an Area can be as large as the map")
	release(300, 300)
	click(400, 200, "MouseLeft")
	assert.True(t, p.does("a"))
	assert.Equal(t, "MouseLeft: jump", p.list("a", "Did")[len(p.list("a", "Did"))-1])
	assert.Contains(t, p.list("a", "Did"), "MouseRight:", "scripts still hear of the click")
}

func TestActionsInAMenu(t *testing.T) {
	p := newActor(t, `
[[entry]]
key = "down"
inputs = ["J", "K", "MouseRight"]

[[entry]]
key = "confirm"
inputs = ["K", "L", "MouseLeft"]
`, menuOf("m", column(3)...)...)
	for _, step := range []struct {
		key  api.Key
		want api.EntityID
	}{
		{"J", "m2"}, {"S", "m2"}, {"ArrowDown", "m3"}, {"W", "m2"}, {"Tab", "m3"}, {"K", "m1"}, {"MouseRight", "m1"}, {"MouseLeft", "m1"},
	} {
		p.types(step.key)
		isEntity(t, step.want, p.g.selected(), step.key)
	}
	assert.Empty(t, p.list("m", "Heard"), "K moves, and the mouse presses only what it is on")
	p.types("Space")
	assert.Empty(t, p.list("m", "Heard"), "the game has other keys for it")
	p.types("L")
	p.types("Enter")
	assert.Equal(t, []string{"m1", "m1"}, p.list("m", "Heard"), "Enter always works")
}

func TestActionsInAWindow(t *testing.T) {
	inside := actor("in", 0, 200)
	inside.Parent = "w"
	p := newActor(t, jumps, append(asWindow(menuOf("w")), inside, actor("out", 300, 300))...)
	p.g.Entity("w").Transform.Hidden = false
	p.types()
	p.holds("J")
	assert.True(t, p.does("in"))
	assert.False(t, p.does("out"))
	p.g.Entity("w").Transform.Hidden = true
	p.holds("J")
	assert.False(t, p.does("out"), "it went down in the window")
	p.holds("J", "Space")
	assert.True(t, p.does("out"), "another key of the same action")
}

func TestAKeyThatIsNone(t *testing.T) {
	p := newActor(t, "")
	entries, err := data.Decode(api.ActionTable, []byte("format = 1\n[[entry]]\nkey = \"jump\"\ninputs = [\"space\"]\n"))
	require.NoError(t, err)
	problems := data.Check(*p.g.scripts.Types(), []api.DataTable{{Name: api.ActionTable, Entries: entries}})
	require.Len(t, problems, 1)
	assert.Contains(t, problems[0].String(), `"space" is none of the choices, such as ArrowLeft`)
}

func TestWhichKeyATestPresses(t *testing.T) {
	p := newActor(t, "[[entry]]\nkey = \"jump\"\ninputs = [\"J\", \"Space\"]\n\n[[entry]]\nkey = \"rest\"\n")
	stage := &Stage{g: p.g}
	for input, want := range map[api.Key]api.Key{"jump": "J", "left": "ArrowLeft", "Q": "Q", "MouseLeft": "MouseLeft", "rest": "", "fly": "", "space": ""} {
		key, ok := stage.KeyFor(input)
		assert.Equal(t, want, key, input)
		assert.Equal(t, want != "", ok, input)
	}
}
