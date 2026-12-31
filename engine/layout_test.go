package engine

import (
	"image"
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/graphics"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// blank returns an image without colors.
func blank(width, height int) *graphics.Image {
	return graphics.NewImage(image.NewRGBA(image.Rect(0, 0, width, height)))
}

// part describes an entity with components.
func part(t testing.TB, id, parent string, components ...any) scene.EntityData {
	t.Helper()
	data := scene.EntityData{ID: scene.EntityID(id), Name: id, Parent: scene.EntityID(parent), Transform: scene.NewTransform()}
	for _, component := range components {
		c := &scene.Component{Data: component}
		c.Type = reflect.TypeOf(component).Elem().Name()
		if _, ok := component.(*scene.Shape); ok {
			c.Type = "Shape" // api.Shape is something else
		}
		fields, err := c.Fields()
		require.NoError(t, err)
		data.Components = append(data.Components, scene.ComponentData{Type: scene.ComponentName(c.Type), Fields: fields})
	}
	return data
}

func withScript(data scene.EntityData, name string) scene.EntityData {
	script := scene.ComponentData{Type: "Script", Fields: []api.Field{{Name: "Name", Value: textValue(name)}}}
	data.Components = append([]scene.ComponentData{script}, data.Components...)
	return data
}

func panel(width, height float64) *scene.Panel {
	return &scene.Panel{Size: api.Vec2{X: width, Y: height}, Color: "#000000"}
}

func button(width, height float64) *scene.Button {
	return &scene.Button{Size: api.Vec2{X: width, Y: height}}
}

func (h *hand) places(ids ...string) (at []api.Vec2) {
	h.t.Helper()
	h.g.arrange()
	for _, id := range ids {
		at = append(at, h.g.Entity(id).Transform.Position)
	}
	return at
}

func TestStack(t *testing.T) {
	column := &scene.Stack{Direction: api.DirectionColumn, Gap: 2, Padding: 5, Align: api.StackStart}
	row := &scene.Stack{Direction: api.DirectionRow, Gap: 4, Align: api.StackEnd}
	h := newHand(t,
		part(t, "menu", "", column, &scene.Panel{Color: "#000000"}),
		part(t, "a", "menu", panel(40, 10)),
		part(t, "row", "menu", row),
		part(t, "r1", "row", panel(10, 10)),
		part(t, "r2", "row", panel(20, 20)),
		part(t, "nothing", "menu"),
	)
	// 10 + 2 + 20 high and 40 wide, with 5 around it.
	assert.Equal(t, []scene.Rect{around(api.Vec2{X: 50, Y: 42})}, h.g.Areas(h.g.Entity("menu")), "the panel fits")
	assert.Equal(t, []api.Vec2{{X: 0, Y: -11}, {X: -3, Y: 6}, {X: -12, Y: 5}, {X: 7, Y: 0}, {}}, h.places("a", "row", "r1", "r2", "nothing"))

	hidden := scene.SetField{Entity: "a", Component: scene.TransformIndex, Field: "Hidden", Value: api.Value{Kind: api.KindBool, Bool: true}}
	require.NoError(t, h.g.Apply(hidden))
	assert.Equal(t, []scene.Rect{around(api.Vec2{X: 44, Y: 30})}, h.g.Areas(h.g.Entity("menu")), "the others take its place")
	assert.Equal(t, []api.Vec2{{}}, h.places("row"))

	big, _ := h.g.forScripts(h.g.Entity("r1"))
	big.SetScale(api.Vec2{X: 3, Y: 3})
	assert.Equal(t, []scene.Rect{around(api.Vec2{X: 64, Y: 40})}, h.g.Areas(h.g.Entity("menu")))

	logs := logged(t)
	before := h.places("r1")
	big.SetPosition(api.Vec2{X: 99})
	big.SetPosition(api.Vec2{X: 98})
	assert.Equal(t, before, h.places("r1"))
	assert.Regexp(t, `^[^\n]*the Stack of [^\n]*\n$`, logs.String(), "it says so once")

	move, err := h.g.current.scene.Apply(scene.SetField{Entity: "r1", Component: scene.TransformIndex, Field: "Position"})
	assert.Nil(t, move)
	assert.ErrorContains(t, err, "it cannot be moved, because the Stack of")
}

func TestAnchor(t *testing.T) {
	h := newHand(t,
		part(t, "window", "", panel(60, 40), &scene.Anchor{Side: "bottom right", Offset: api.Vec2{X: -5, Y: -5}}),
		part(t, "close", "window", panel(10, 10), &scene.Anchor{Side: "top right"}),
		part(t, "words", "window", &scene.Text{Text: "Hello", Size: 10, Align: api.TextLeft}, &scene.Anchor{Side: "left"}),
	)
	assert.Equal(t, []api.Vec2{{X: 165, Y: 75}, {X: 25, Y: -15}}, h.places("window", "close"))
	assert.Equal(t, -30.0, h.places("words")[0].X, "its left side, not its middle")
	assert.True(t, h.g.Entity("close").IsFixed(), "the screen does not move")
	assert.Same(t, h.g.Entity("close"), h.g.At(api.Vec2{X: 190, Y: 60}, nil))
}

func TestAnchorInAnOddSize(t *testing.T) {
	h := newHand(t,
		part(t, "bar", "", panel(62, 7)),
		part(t, "fill", "bar", panel(60, 5), &scene.Anchor{Side: "left", Offset: api.Vec2{X: 1}}),
	)
	assert.Equal(t, []api.Vec2{{}}, h.places("fill"), "one pixel of the bar is left on every side")
}

func TestHidden(t *testing.T) {
	h := newHand(t, touchable("a", "Feeler", 50, 50), part(t, "child", "a", panel(10, 10)))
	h.moves(50, 50)
	assert.Len(t, h.heard("a"), 1)
	e, _ := h.g.forScripts(h.g.Entity("a"))
	e.SetHidden(true)
	assert.True(t, e.Hidden())
	h.moves(50, 50)
	assert.Equal(t, []string{"left"}, h.heard("a"))
	assert.Nil(t, h.g.At(api.Vec2{X: 50, Y: 50}, nil), "nor is its child there")
}

func TestButtons(t *testing.T) {
	h := newHand(t,
		withScript(part(t, "menu", ""), "Menu"),
		part(t, "group", "menu"),
		part(t, "Play", "group", button(20, 10)),
		part(t, "Once", "group", button(20, 10)),
		part(t, "Close", "group", button(20, 10)),
	)
	h.sets("menu", "Once", entityValue("Once"))
	h.sets("menu", "Close", entityValue("Close"))
	place := func(id string, x float64) {
		h.g.Entity(id).Transform.Position = api.Vec2{X: x, Y: 50}
	}
	place("Play", 30)
	place("Once", 60)
	place("Close", 90)
	click := func(x float64) {
		h.presses(x, 50)
		h.releases(x, 50)
	}
	click(30)
	assert.Equal(t, []string{"Play"}, h.heard("menu"), "it goes up to the closest one that handles it")
	click(60)
	click(60)
	assert.Equal(t, []string{"Once"}, h.heard("menu"), "it is disabled after the first")

	h.presses(30, 50)
	h.releases(150, 50)
	assert.Empty(t, h.heard("menu"), "the user has changed their mind")

	add(t, h.g, part(t, "window", "", panel(200, 100), &scene.Area{}, &scene.Anchor{Side: "center"}))
	click(30)
	assert.Empty(t, h.heard("menu"), "a window covers it")
	require.NoError(t, h.g.Apply(scene.RemoveEntity{Entity: "window"}))

	click(90)
	click(30)
	assert.Equal(t, []string{"Close"}, h.heard("menu"), "after that, the menu is hidden")

	logs := logged(t)
	add(t, h.g, part(t, "lonely", "", button(20, 10)))
	h.g.Entity("lonely").Transform.Position = api.Vec2{X: 30, Y: 50}
	click(30)
	assert.Contains(t, logs.String(), "no script on it or its parents handles Pressed")
}

func TestButtonLooks(t *testing.T) {
	h := newHand(t, part(t, "b", "", button(20, 10)))
	normal, pointed, held, off, wide := blank(9, 9), blank(9, 9), blank(9, 9), blank(9, 9), blank(30, 12)
	for path, img := range map[string]*graphics.Image{"normal": normal, "pointed": pointed, "held": held, "off": off, "wide": wide} {
		h.g.images[api.RefTo[api.ImageRef](path)] = img
	}
	t.Cleanup(func() { clear(h.g.images) })
	e := h.g.Entity("b")
	e.Transform.Position = api.Vec2{X: 50, Y: 50}
	b := scene.ComponentsOf[scene.Button](e)[0]
	look := func() frameVisual { return h.g.buttonVisual(e, b).(frameVisual) }

	plain := look().image
	h.moves(50, 50)
	assert.NotSame(t, plain, look().image, "it is lighter")

	theme := &scene.Theme{ButtonImage: api.RefTo[api.ImageRef]("normal"), ButtonPointed: api.RefTo[api.ImageRef]("pointed"), ButtonHeld: api.RefTo[api.ImageRef]("held"), ButtonOff: api.RefTo[api.ImageRef]("off")}
	above := h.g.current.scene.Add("theme")
	above.Components = []*scene.Component{{Type: "Theme", Data: theme}}
	require.NoError(t, e.SetParent(above))
	assert.Same(t, pointed, look().image)
	h.presses(50, 50)
	assert.Same(t, held, look().image)
	h.moves(150, 50)
	assert.Same(t, normal, look().image, "it is not pressed if the button is released here")
	h.releases(150, 50)
	b.Disabled = true
	assert.Same(t, off, look().image)
	theme.ButtonOff = api.ImageRef{}
	assert.Same(t, normal, look().image)
	assert.True(t, look().faint)

	b.Disabled, b.Image, b.Size = false, api.RefTo[api.ImageRef]("wide"), api.Vec2{}
	assert.Same(t, wide, look().image, "its own image wins")
	assert.Equal(t, api.Vec2{X: 30, Y: 12}, look().size)
}

func TestTheme(t *testing.T) {
	words := &scene.Text{Text: "Hello", Align: api.TextLeft}
	h := newHand(t,
		part(t, "outer", "", &scene.Theme{TextSize: 30, TextColor: "#ff0000"}),
		part(t, "inner", "outer", &scene.Theme{TextSize: 12}),
		part(t, "words", "inner", words),
		part(t, "free", "", words),
	)
	h.g.arrange()
	full := h.g.themed(h.g.Entity("words"), words)
	assert.Equal(t, 12.0, full.Size, "the closest")
	assert.Equal(t, api.HexColor("#ff0000"), full.Color, "from the next, because the closest does not say")
	assert.Equal(t, 24.0, h.g.themed(h.g.Entity("free"), words).Size)

	look := h.g.global.scene.Add("Look")
	look.Components = []*scene.Component{{Type: "Theme", Data: &scene.Theme{TextSize: 8}}}
	t.Cleanup(func() { h.g.global.scene.Apply(scene.RemoveEntity{Entity: scene.EntityID(look.ID())}) })
	h.g.arranged = false
	h.g.arrange()
	assert.Equal(t, 8.0, h.g.themed(h.g.Entity("free"), words).Size, "the global scene counts everywhere")
}

func TestWrap(t *testing.T) {
	f := newFonts(anywhere{}, true) // 5 pixels for a letter
	words := &scene.Text{Text: "one two three\n\nunbreakable a", Font: api.PixelFont, Size: 8, Color: "#ffffff", Align: api.TextLeft, Width: 40}
	require.NoError(t, f.load(words.Font))
	assert.Equal(t, "one two\nthree\n\nunbreakable\na", f.visual(words, 1).(textVisual).text)
	words.Width = 0
	assert.Equal(t, words.Text, f.visual(words, 1).(textVisual).text)
}

func TestCut(t *testing.T) {
	assert.Equal(t, [3]strip{{2, 5, 0, 3}, {5, 9, 3, 24}, {9, 12, 27, 3}}, cut(2, 10, 3, 30))
	assert.Equal(t, [3]strip{{0, 3, 0, 2}, {3, 7, 2, 0}, {7, 10, 2, 2}}, cut(0, 10, 3, 4), "too small for both edges")
}

func TestWrongComponents(t *testing.T) {
	g := newSmall(t, "")
	for wrong, component := range map[string]any{
		"Direction of a Stack": &scene.Stack{Direction: "up", Align: api.StackStart},
		"Align of a Stack":     &scene.Stack{Direction: api.DirectionRow, Align: "left"},
		"Align of a Text":      &scene.Text{Align: "middle"},
		"Side of a Anchor":     &scene.Anchor{Side: "middle"},
		"must look like":       &scene.Panel{Color: "red"},
		"load image":           &scene.Button{Held: api.RefTo[api.ImageRef]("missing.png")},
		"TextSize of a Theme":  &scene.Theme{TextSize: -1},
	} {
		err := g.Apply(atTheEnd(g.current.scene, []scene.EntityData{part(t, "wrong", "", component)}))
		assert.ErrorContains(t, err, wrong)
		assert.Nil(t, g.Entity("wrong"))
	}
}

// A screen full of UI must be cheap, also when something in it changes on every
// update.
func BenchmarkUI300(b *testing.B) {
	g := &game{settings: api.GameSettings{Width: 320, Height: 180, SmallScreen: true, WholeSteps: true}, current: &world{scene: scene.New()}, images: images{}, fonts: newFonts(anywhere{}, true), plain: plainFrames{}}
	if err := g.fonts.load(api.FontRef{}); err != nil {
		b.Fatal(err)
	}
	add := func(parent *scene.Entity, components ...*scene.Component) *scene.Entity {
		e := g.current.scene.Add("e")
		e.Components = components
		if err := e.SetParent(parent); err != nil {
			b.Fatal(err)
		}
		return e
	}
	column := scene.Stack{Direction: api.DirectionColumn, Gap: 2, Align: api.StackStart}
	for range 10 {
		menu := add(nil, &scene.Component{Data: &column}, &scene.Component{Data: &scene.Panel{}}, &scene.Component{Data: &scene.Anchor{Side: "center"}})
		for range 29 {
			add(menu, &scene.Component{Data: button(60, 12)}, &scene.Component{Data: &scene.Text{Text: "A button", Align: api.TextCenter}})
		}
	}
	for b.Loop() {
		g.arranged = false
		g.arrange()
		g.topmost(g.lens(), api.Vec2{X: -1}, g.touched)
	}
}
