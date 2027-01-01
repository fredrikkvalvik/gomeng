package engine

import (
	"image"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/editorlink"
	"github.com/fredrikkvalvik/gomeng/engine/graphics"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/engine/window"
)

// chart is a system with overlays that a test makes.
type chart struct {
	listed []script.Overlay
	asked  int // how often its overlays were listed
}

func (c *chart) Overlays() []script.Overlay {
	c.asked++
	return c.listed
}

// chart adds a system that has one overlay named Chart.
func (h *hand) chart(draw func(game script.Game, lines script.Lines), components ...any) *chart {
	h.t.Helper()
	made := &chart{listed: []script.Overlay{{Name: "Chart", For: components, Draw: draw}}}
	h.uses(made)
	return made
}

func (h *hand) uses(made *chart) {
	h.t.Helper()
	all, err := newSystems([]api.Loader{script.NewLoader(func() *chart { return made })})
	require.NoError(h.t, err)
	h.g.systems = append(slices.Clip(h.g.systems), all...)
	h.g.wipe()
}

// overlay returns the lines of an overlay now.
func (h *hand) overlay(name string) []OverlayLine {
	h.t.Helper()
	lines, ok := (&Stage{g: h.g}).Overlay(name)
	require.True(h.t, ok, "%s is not there, or has failed", name)
	return lines
}

func ranger(t *testing.T, id, parent api.EntityID, x, y, reach float64) scene.EntityData {
	data := withScript(part(t, id, parent), "Ranger")
	data.Transform.Position = api.Vec2{X: x, Y: y}
	c := &data.Components[len(data.Components)-1]
	c.Fields = append(c.Fields, api.Field{Name: "Fields", Value: api.Value{Kind: api.KindStruct, Fields: []api.Field{{Name: "Reach", Value: number(reach)}}}})
	return data
}

func TestOverlayOfAScript(t *testing.T) {
	parent := part(t, "parent", "")
	parent.Transform.Position, parent.Transform.Scale = api.Vec2{X: 100}, api.Vec2{X: 2, Y: 2}
	h := newHand(t, parent, ranger(t, "one", "", 10, 20, 5), ranger(t, "two", "parent", 10, 20, 5))

	lines := h.overlay("Ranger")
	require.Len(t, lines, 4, "one circle and one path for each")
	red, green := api.Color{R: 1, A: 1}, api.Color{G: 1, A: 1}
	assert.Equal(t, OverlayLine{About: entityRef("one"), Places: []api.Vec3{{X: 10, Y: 20}}, Closed: true, Radius: 5, Color: red}, lines[0])
	assert.Equal(t, OverlayLine{About: entityRef("one"), Places: []api.Vec3{{X: 10, Y: 20}, {X: 15, Y: 20}}, Color: green}, lines[1])
	assert.Equal(t, OverlayLine{About: entityRef("two"), Places: []api.Vec3{{X: 120, Y: 40}}, Closed: true, Radius: 10, Color: red}, lines[2], "where its Position is")
	assert.False(t, field(t, h.g, h.g.Entity("one"), "Started").Bool, "also before the game plays")
}

func TestOverlayAboutAnotherEntity(t *testing.T) {
	h := newHand(t, ranger(t, "one", "", 10, 20, 5), ranger(t, "two", "", 40, 20, 5))
	h.sets("one", "Does", textValue("other"))
	h.sets("one", "Whom", entityValue("two"))
	lines := h.overlay("Ranger")
	assert.Equal(t, entityRef("two"), lines[1].About)
	assert.Equal(t, entityRef("two"), lines[2].About, "until it says something else")
}

func TestOverlayCannotChangeTheGame(t *testing.T) {
	for _, does := range []string{"move", "spawn", "send", "after"} {
		t.Run(does, func(t *testing.T) {
			logs := logged(t)
			h := newHand(t, ranger(t, "one", "", 10, 20, 5), ranger(t, "two", "", 40, 20, 5))
			h.sets("two", "Does", textValue(does))
			h.g.overlays.wanted.On = []string{"Ranger", "Hidden"}
			for range 3 {
				h.g.askOverlays()
				assert.Empty(t, h.g.overlays.lines, "none of it is seen")
				h.g.overlays.fresh = false
				h.g.step(1. / 60)
			}
			assert.Equal(t, 1, strings.Count(logs.String(), "overlay turned off"), logs)
			assert.Contains(t, logs.String(), "an overlay only draws")
			assert.Equal(t, api.Vec2{X: 40, Y: 20}, h.g.Entity("two").Transform.Position)
			assert.True(t, field(t, h.g, h.g.Entity("two"), "Started").Bool, "the script goes on")
			assert.Empty(t, h.g.ScriptProblem())

			h.sets("two", "Does", textValue(""))
			_, ok := (&Stage{g: h.g}).Overlay("Ranger")
			assert.False(t, ok, "it stays off")
			use, err := h.g.replaceSystems(nil)
			require.NoError(t, err)
			use()
			assert.Len(t, h.overlay("Ranger"), 4, "until the code is another one")
		})
	}
}

func TestOverlayOfASystem(t *testing.T) {
	h := newHand(t, part(t, "a", "", &scene.Area{Size: api.Vec2{X: 20, Y: 10}}))
	drawn := 0
	c := h.chart(func(game script.Game, lines script.Lines) {
		drawn++
		lines.Loop(script.Vec2{}, script.Vec2{X: 10}, script.Vec2{X: 10, Y: 10})
		for e, area := range script.All[script.Area](game) {
			area.Size = script.Vec2{X: 1000} // only its copy
			lines.About(e)
			lines.Circle(e.Position(), 3)
		}
	}, script.Area{})
	for range 3 {
		h.g.askOverlays()
		h.g.overlays.fresh = false
		h.g.step(1. / 60)
	}
	assert.Zero(t, drawn, "nobody asks for what is off")

	lines := h.overlay("Chart")
	require.Len(t, lines, 2)
	assert.False(t, lines[0].About.IsSet())
	assert.True(t, lines[0].Closed)
	assert.Equal(t, entityRef("a"), lines[1].About)
	assert.Equal(t, 1, drawn)
	assert.Equal(t, 1, c.asked, "they are listed once")
	assert.Equal(t, api.Vec2{X: 20, Y: 10}, scene.ComponentsOf[scene.Area](h.g.Entity("a"))[0].Size)
}

func TestOverlayTypes(t *testing.T) {
	h := newHand(t)
	h.chart(func(script.Game, script.Lines) {}, script.Area{}, script.Text{})
	types := h.g.Types()
	assert.Equal(t, []api.OverlayType{
		{Name: "Areas", Components: []api.ComponentName{"Area", "Button"}}, {Name: "Chart", Components: []api.ComponentName{"Area", "Text"}},
		{Name: "Hidden"}, {Name: "Ranger", Script: true},
	}, types.Overlays)
	assert.Same(t, types, h.g.Types())
	h.g.wipe()
	assert.Same(t, types, h.g.Types(), "nothing about them has changed")
}

func TestOverlayThatCannotBe(t *testing.T) {
	logs := logged(t)
	h := newHand(t)
	h.uses(&chart{listed: []script.Overlay{
		{Name: "Nothing"}, {Name: "Wrong", For: []any{3}, Draw: func(script.Game, script.Lines) {}},
		{Name: "Endless", Draw: func(_ script.Game, lines script.Lines) { lines.Path(script.Vec2{X: math.Inf(1)}, script.Vec2{}) }},
	}})
	h.overlay("Endless")
	assert.Empty(t, h.overlay("Endless"))
	assert.Contains(t, logs.String(), "an overlay needs a Name and a Draw")
	assert.Contains(t, logs.String(), "the overlay Wrong is For a int, which is no component")
	assert.Equal(t, 1, strings.Count(logs.String(), "the overlay Endless has a place that is not a number, or endless"))
}

// What is off is drawn for the selected entity, in the pictures of the editor.
func TestOverlayOfTheSelected(t *testing.T) {
	h := newHand(t, ranger(t, "one", "", 10, 20, 5), ranger(t, "two", "", 40, 20, 5), part(t, "a", "", &scene.Area{Size: api.Vec2{X: 20, Y: 10}}))
	var asked []bool
	h.chart(func(game script.Game, lines script.Lines) {
		lines.Path(script.Vec2{}, script.Vec2{X: 1}) // about nothing
		for _, id := range []api.EntityID{"one", "a"} {
			e, _ := game.Entity(entityRef(id))
			asked = append(asked, lines.About(e))
			lines.Path(script.Vec2{}, script.Vec2{X: 1})
		}
	}, script.Area{})
	about := func(selected api.EntityID, on ...string) (all []string) {
		h.g.overlays.wanted, h.g.overlays.fresh = editorlink.Overlays{On: on, Selected: selected}, false
		h.g.askOverlays()
		for _, l := range h.g.overlays.lines {
			quiet := ""
			if l.quiet {
				quiet = " quiet"
			}
			all = append(all, l.of+" "+string(l.about)+quiet)
		}
		return all
	}
	assert.Equal(t, []string{"Ranger one quiet", "Ranger one quiet"}, about("one"))
	assert.Empty(t, asked, "it is for something else")
	assert.Equal(t, []string{"Areas a quiet", "Chart a quiet"}, about("a"))
	assert.Equal(t, []bool{false, true}, asked)
	assert.Equal(t, []string{"Areas a quiet", "Chart ", "Chart one", "Chart a"}, about("a", "Chart"))
}

func TestOverlaysOfTheEngine(t *testing.T) {
	button := part(t, "button", "", &scene.Button{Size: api.Vec2{X: 40, Y: 20}})
	button.Transform.Position = api.Vec2{X: 100, Y: 100}
	hidden := part(t, "hidden", "", &scene.Panel{Size: api.Vec2{X: 10, Y: 10}})
	hidden.Transform.Hidden = true
	h := newHand(t, button, hidden, part(t, "in it", "hidden", &scene.Area{Size: api.Vec2{X: 4, Y: 4}}))

	var areas []OverlayLine
	for _, l := range h.overlay("Areas") {
		if l.About == entityRef("button") {
			areas = append(areas, l)
		}
		assert.NotEqual(t, entityRef("in it"), l.About, "nothing hidden reacts to the mouse")
	}
	require.Len(t, areas, 1)
	assert.Equal(t, []api.Vec3{{X: 80, Y: 90}, {X: 120, Y: 90}, {X: 120, Y: 110}, {X: 80, Y: 110}}, areas[0].Places)

	lines := h.overlay("Hidden")
	require.Len(t, lines, 1)
	assert.Equal(t, entityRef("hidden"), lines[0].About)
}

// picture draws the game with the overlays that are wanted.
func (h *hand) picture(size image.Point) *image.RGBA {
	h.t.Helper()
	skipIfShort(h.t)
	picture := image.NewRGBA(image.Rectangle{Max: size})
	require.True(h.t, window.Do(func() {
		target := graphics.NewTarget(size)
		defer target.Free()
		h.g.overlays.fresh = false
		h.g.render(target, picture.Rect)
		target.Read(picture.Pix)
	}))
	return picture
}

func TestOverlayInAPicture(t *testing.T) {
	square := part(t, "square", "", &scene.Panel{Size: api.Vec2{X: 40, Y: 40}, Color: "#ffffff"})
	square.Transform.Position = api.Vec2{X: 60, Y: 60}
	h := newHand(t, square)
	h.chart(func(_ script.Game, lines script.Lines) {
		lines.Color(script.Color{R: 1, A: 1})
		lines.Path(script.Vec2{Y: 60}, script.Vec2{X: 200, Y: 60})
	})
	h.g.overlays.wanted.On = []string{"Chart"}
	for _, times := range []int{1, 4} {
		picture := h.picture(h.g.screen().Mul(times))
		red := 0
		for y := range picture.Rect.Dy() {
			if c := picture.RGBAAt(60*times, y); c.R > 200 && c.G < 60 {
				red++
			}
		}
		assert.Equal(t, 2, red, "it is as thin in every size, and over everything")
		assert.Greater(t, picture.RGBAAt(60*times, 45*times).G, uint8(200))
		h.g.overlays.wanted.HidePictures = true
		assert.Zero(t, h.picture(h.g.screen().Mul(times)).RGBAAt(60*times, 45*times).G)
		h.g.overlays.wanted.HidePictures = false
	}
}

func TestOverlayIn3D(t *testing.T) {
	h := newRoom(t, withScript(part(t, "plate", "", in3D(2, 0, 0)), "Ranger"), part(t, "box", "", in3D(-3, 0, 0), boxOfSize(2, "#ffffff"), &scene.Area{}))
	h.sets("plate", "Reach", number(1))
	h.chart(func(_ script.Game, lines script.Lines) {
		lines.Color(script.Color{B: 1, A: 1})
		lines.Circle3D(script.Vec3{}, script.Vec3{Z: 1}, 3)
		lines.Path3D(script.Vec3{X: 4, Y: -4}, script.Vec3{X: 4, Y: 4})
	})
	assert.Equal(t, []api.Vec3{{X: 4, Y: -4}, {X: 4, Y: 4}}, h.overlay("Chart")[1].Places)
	assert.Len(t, h.overlay("Areas"), 6, "a box")
	h.g.overlays.wanted.On = []string{"Chart", "Ranger", "Areas"}
	at := h.pixels()
	assert.Greater(t, at(0, 3).B, uint8(150), "the circle")
	assert.Greater(t, at(4, 1).B, uint8(150), "the path")
	assert.Greater(t, at(2, 1).R, uint8(150), "on the plane of the entity")
	assert.Greater(t, at(-2, 0).B, at(-2, 0).R, "the side of the box, in front of it")
}

func BenchmarkOverlay500(b *testing.B) {
	g := newSmall(b, "")
	draw := func(_ script.Game, lines script.Lines) {
		for i := range 500 {
			at := script.Vec2{X: float64(i % 25 * 10), Y: float64(i / 25 * 10)}
			if i%2 == 0 {
				lines.Circle(at, 4)
				continue
			}
			lines.Loop(at, at.Add(script.Vec2{X: 8}), at.Add(script.Vec2{X: 8, Y: 8}), at.Add(script.Vec2{Y: 8}))
		}
	}
	all, err := newSystems([]api.Loader{script.NewLoader(func() *chart {
		return &chart{listed: []script.Overlay{{Name: "Chart", Draw: draw}}}
	})})
	require.NoError(b, err)
	g.systems = append(g.systems, all...)
	g.wipe()
	for name, on := range map[string][]string{"off": nil, "on": {"Chart"}} {
		b.Run(name, func(b *testing.B) {
			g.overlays.wanted.On = on
			b.ReportAllocs()
			window.Do(func() {
				target := graphics.NewTarget(image.Pt(1920, 1080))
				defer target.Free()
				for b.Loop() {
					g.overlays.fresh = false
					g.render(target, target.Bounds())
					graphics.Submit()
				}
			})
		})
	}
}
