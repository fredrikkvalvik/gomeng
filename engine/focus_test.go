package engine

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// typist is a hand that can also press keys.
type typist struct{ *hand }

func (p typist) types(keys ...api.Key) {
	p.g.typed(typing{pressed: keys})
	p.g.step(1. / 60)
}

func (p typist) holds(keys ...api.Key) {
	held := map[api.Key]bool{}
	var pressed []api.Key
	for _, key := range keys {
		held[key] = true
		if !p.g.keys[key] {
			pressed = append(pressed, key)
		}
	}
	p.g.typed(typing{pressed: pressed, held: held})
	p.g.step(1. / 60)
}

func (p typist) list(id, name string) (words []string) {
	p.t.Helper()
	for _, v := range field(p.t, p.g, p.g.Entity(id), name).List {
		words = append(words, v.String)
	}
	return words
}

func (p typist) button(id string) *scene.Button {
	return scene.ComponentsOf[scene.Button](p.g.Entity(id))[0]
}

// menuOf describes an entity with a Menu and buttons of 20 by 20 at some places,
// which are named after their order: menu1, menu2 and so on.
func menuOf(id string, places ...api.Vec2) []scene.EntityData {
	menu := touchable(id, "Menu", 100, 50)
	menu.Components[1] = scene.ComponentData{Type: "Menu"}
	all := []scene.EntityData{menu}
	for i, at := range places {
		name := id + string(rune('1'+i))
		button := touchable(name, "", at.X, at.Y)
		button.Parent = menu.ID
		button.Components = []scene.ComponentData{{Type: "Button", Fields: button.Components[1].Fields}}
		all = append(all, button)
	}
	return all
}

func newTypist(t *testing.T, entities ...scene.EntityData) typist {
	p := typist{newHand(t, entities...)}
	p.g.step(1. / 60)
	return p
}

func column(count int) (places []api.Vec2) {
	for i := range count {
		places = append(places, api.Vec2{Y: float64(i) * 24})
	}
	return places
}

func TestMenuInAColumn(t *testing.T) {
	logs := logged(t)
	p := newTypist(t, menuOf("m", column(3)...)...)
	assert.Equal(t, "m1", p.g.selected(), "the first one at the start")
	for _, step := range []struct {
		key  api.Key
		want string
	}{
		{"ArrowDown", "m2"}, {"ArrowDown", "m3"}, {"ArrowDown", "m1"}, {"ArrowUp", "m3"},
		{"ArrowLeft", "m3"}, {"ArrowRight", "m3"}, {"Tab", "m1"}, {"Tab", "m2"}, {"Q", "m2"},
	} {
		p.types(step.key)
		assert.Equal(t, step.want, p.g.selected(), step.key)
	}
	p.g.typed(typing{pressed: []api.Key{"Tab"}, held: map[api.Key]bool{"Shift": true}})
	assert.Equal(t, "m1", p.g.selected(), "back")
	p.types("S")
	assert.Equal(t, "m2", p.g.selected())
	p.types("Enter")
	p.types("Space")
	assert.Equal(t, []string{"m2", "m2"}, p.list("m", "Heard"))
	assert.Equal(t, []string{"m1", "m2", "m3", "m1", "m3", "m1", "m2", "m1", "m2"}, p.list("m", "Selected"))
	assert.Empty(t, logs.String())
}

// Three in the first row, two in the second and a wide gap.
func TestMenuInAGrid(t *testing.T) {
	p := newTypist(t, menuOf("m", api.Vec2{X: 0}, api.Vec2{X: 24}, api.Vec2{X: 48}, api.Vec2{X: 0, Y: 24}, api.Vec2{X: 24, Y: 24})...)
	for _, step := range []struct {
		key  api.Key
		want string
	}{
		{"ArrowRight", "m2"}, {"ArrowDown", "m5"}, {"ArrowRight", "m3"}, {"ArrowRight", "m1"},
		{"ArrowLeft", "m3"}, {"ArrowDown", "m5"}, {"ArrowDown", "m2"},
	} {
		p.types(step.key)
		assert.Equal(t, step.want, p.g.selected(), step.key)
	}
}

func TestMenuSkipsWhatCannotBePressed(t *testing.T) {
	entities := append(menuOf("m", column(3)...), touchable("a", "Typist", 300, 300))
	entities[1].Components[0].Fields = append(entities[1].Components[0].Fields, api.Field{Name: "Disabled", Value: api.Value{Kind: api.KindBool, Bool: true}})
	p := newTypist(t, entities...)
	assert.Equal(t, "m2", p.g.selected())
	p.button("m2").Disabled = true
	p.types()
	assert.Equal(t, "m3", p.g.selected(), "the next one takes over")
	p.button("m1").Disabled = false
	p.g.Entity("m3").Transform.Hidden = true
	p.types()
	assert.Equal(t, "m1", p.g.selected())
	p.g.destroy("m1")
	p.types("Enter")
	assert.Empty(t, p.g.selected())
	assert.Equal(t, []string{"Enter"}, p.heard("a"), "without a button, the scripts get the key")
	assert.Empty(t, p.list("m", "Heard"))
}

func TestSelectFromAScript(t *testing.T) {
	logs := logged(t)
	p := newTypist(t, menuOf("m", column(3)...)...)
	p.sets("m", "Choose", entityValue("m3"))
	p.types()
	assert.Equal(t, "m3", p.g.selected())
	p.types()
	assert.Equal(t, []string{"m1", "m3"}, p.list("m", "Selected"))
	assert.Empty(t, logs.String())
	p.sets("m", "Choose", entityValue("m"))
	p.types()
	assert.Equal(t, "m3", p.g.selected())
	assert.Contains(t, logs.String(), "the entity has no Button")
}

func TestMouseAndKeysShareTheSelection(t *testing.T) {
	p := newTypist(t, menuOf("m", column(3)...)...) // at 100 and 50, 74, 98
	p.moves(100, 74)
	assert.Equal(t, "m1", p.g.selected(), "it has not come from anywhere")
	p.moves(101, 74)
	assert.Equal(t, "m2", p.g.selected())
	p.types("ArrowDown")
	p.moves(101, 74)
	assert.Equal(t, "m3", p.g.selected(), "it lies still")
	assert.NotEqual(t, p.g.buttonVisual(p.g.Entity("m3"), p.button("m3")), p.g.buttonVisual(p.g.Entity("m2"), p.button("m2")))
	assert.Equal(t, p.g.buttonVisual(p.g.Entity("m1"), p.button("m1")), p.g.buttonVisual(p.g.Entity("m2"), p.button("m2")), "only one is lit")
	p.presses(101, 74)
	assert.Equal(t, "m2", p.g.selected())
	p.releases(101, 74)
	assert.Equal(t, []string{"m2"}, p.list("m", "Heard"))
	p.moves(300, 300)
	assert.Equal(t, "m2", p.g.selected(), "it stays when the mouse leaves")
}

// asWindow makes the first entity a Window too, and hides it.
func asWindow(entities []scene.EntityData) []scene.EntityData {
	entities[0].Components = append(entities[0].Components, scene.ComponentData{Type: "Window"})
	entities[0].Transform.Hidden = true
	return entities
}

func TestWindowTakesTheKeys(t *testing.T) {
	inside := touchable("in", "Typist", 0, 200)
	inside.Parent = "w"
	entities := append(asWindow(menuOf("w", column(2)...)), inside, touchable("out", "Typist", 300, 300))
	p := newTypist(t, append(entities, menuOf("m", column(2)...)...)...)
	held := func(id string) int64 { return field(t, p.g, p.g.Entity(id), "Held").Int }

	p.types("ArrowDown", "Q")
	assert.Equal(t, "m2", p.g.selected())
	assert.Equal(t, []string{"Q"}, p.heard("in"), "all is as without a Window while it is hidden")
	assert.Equal(t, []string{"Q"}, p.heard("out"))

	p.holds("ArrowLeft")
	assert.EqualValues(t, 1, held("out"))
	p.g.Entity("w").Transform.Hidden = false
	p.holds("ArrowLeft")
	before := held("out")
	assert.Equal(t, "w1", p.g.selected())
	p.holds("ArrowLeft", "Q")
	assert.Equal(t, before, held("out"))
	assert.Equal(t, []string{"Q"}, p.heard("in"))
	assert.Empty(t, p.heard("out"))

	// A key that closes it is not for the others, and neither is what follows it
	// at once. What was held all the time counts again.
	p.sets("w", "Close", entityValue("w1"))
	p.holds("ArrowLeft", "Enter", "E")
	assert.True(t, p.g.Entity("w").Transform.Hidden)
	assert.Empty(t, p.heard("out"))
	assert.Equal(t, "m2", p.g.selected(), "the other Menu goes on where it was")
	p.holds("ArrowLeft", "Enter", "E")
	assert.Equal(t, before+1, held("out"))
	assert.False(t, p.g.holds("Enter", p.g.Entity("out")))
	assert.False(t, p.g.holds("E", p.g.Entity("out")))
	p.holds()
	p.holds("E")
	assert.True(t, p.g.holds("E", p.g.Entity("out")), "pressed again")

	p.g.Entity("w").Transform.Hidden = false
	p.types()
	assert.Equal(t, "w1", p.g.selected())
}

func TestAMenuThatIsShownAgainBeginsAnew(t *testing.T) {
	p := newTypist(t, menuOf("m", column(2)...)...)
	p.types("ArrowDown")
	p.g.Entity("m").Transform.Hidden = true
	p.types()
	p.g.Entity("m").Transform.Hidden = false
	p.types()
	assert.Equal(t, "m1", p.g.selected())
	p.types()
	assert.Equal(t, []string{"m1", "m2", "m1"}, p.list("m", "Selected"))
}

func TestAMenuBeginsAnewWithItsScene(t *testing.T) {
	menu := menuOf("m", column(2)...)
	p := newTypist(t, menu...)
	p.types("ArrowDown")
	assert.Equal(t, "m2", p.g.selected())
	for _, before := range []string{"another button", "the same button"} {
		require.NoError(t, p.g.switchScene(api.RefTo[api.SceneRef]("main")))
		for _, data := range menu {
			add(t, p.g, data) // it is not in the file
		}
		p.types()
		p.types()
		assert.Equal(t, "m1", p.g.selected(), before)
		assert.Equal(t, []string{"m1"}, p.list("m", "Selected"), before)
	}
}

func TestTheTopmostWindowCounts(t *testing.T) {
	low, high := asWindow(menuOf("low", column(2)...)), asWindow(menuOf("high", column(2)...))
	low[0].Transform.Hidden, high[0].Transform.Hidden = false, false
	high[0].Transform.Layer = 5
	p := newTypist(t, append(high, low...)...)
	assert.Equal(t, "high1", p.g.selected())
	p.g.Entity("low").Transform.Layer = 6
	p.types()
	assert.Equal(t, "low1", p.g.selected())
	p.g.destroy("low")
	p.types()
	assert.Equal(t, "high1", p.g.selected())
}

func TestWindowTakesTheMouse(t *testing.T) {
	entities := append(asWindow(menuOf("w", column(1)...)), touchable("a", "Feeler", 50, 50), touchable("b", "Button", 200, 50))
	p := newTypist(t, entities...)
	p.presses(50, 50)
	p.moves(60, 50)
	p.heard("a")
	p.g.Entity("w").Transform.Hidden = false
	p.moves(60, 50)
	assert.Empty(t, p.heard("a"), "the window is not known before the next update")
	p.moves(65, 50)
	assert.Equal(t, []string{"ended {60 50} over ", "left"}, p.heard("a"), "the drag is over")
	p.releases(65, 50)
	p.presses(200, 50)
	p.releases(200, 50)
	assert.Zero(t, p.clicks("b"))
	p.presses(100, 50)
	p.releases(100, 50)
	assert.Equal(t, []string{"w1"}, p.list("w", "Heard"))
}

func TestSelectionAfterLoading(t *testing.T) {
	p := newTypist(t, asWindow(menuOf("w", column(2)...))...)
	p.g.Entity("w").Transform.Hidden = false
	p.types()
	p.types("ArrowDown")
	p.types()
	state, err := p.g.Save()
	require.NoError(t, err)
	require.NoError(t, p.g.Load(state))
	p.types()
	p.types()
	assert.Equal(t, []string{"w1", "w2", "w1"}, p.list("w", "Selected"), "its scripts hear where it is")
}
