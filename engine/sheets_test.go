package engine

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

// painted has 4 by 2 frames of 2 by 2 pixels.
const painted = `
[[entry]]
key = "hero"
image = "square.png"
frameSize = [2.0, 2.0]
animations = [
  { name = "walk", first = 0, frames = 4, rate = 10.0 },
  { name = "wave", first = 5, frames = 2, rate = 10.0 },
]

[[entry]]
key = "large"
image = "square.png"
frameSize = [4.0, 4.0]
`

// newPainter returns a game with these sheets and an image for them.
func newPainter(t *testing.T, entities ...scene.EntityData) *hand {
	t.Helper()
	h := newHand(t)
	h.g.images[api.RefTo[api.ImageRef]("square.png")] = blank(8, 4)
	t.Cleanup(func() {
		delete(h.g.images, api.RefTo[api.ImageRef]("square.png"))
		require.NoError(t, h.g.SetData(nil)) // it is the same game in every test
	})
	h.paints(painted)
	clear(h.g.warned) // of what the game before it lacks
	for _, e := range entities {
		add(t, h.g, e)
	}
	return h
}

// paints gives the game sheets, as they are in a file.
func (h *hand) paints(sheets string) {
	h.t.Helper()
	entries, err := data.Decode(api.SheetTable, []byte("format = 1\n"+sheets))
	require.NoError(h.t, err)
	require.NoError(h.t, h.g.SetData([]api.DataTable{{Name: api.SheetTable, Entries: entries}}))
}

func place(t *testing.T, x, y float64) api.Value {
	t.Helper()
	v, err := value.Of(api.Vec2{X: x, Y: y})
	require.NoError(t, err)
	return v
}

// paintFile makes a PNG file of a size.
func paintFile(t *testing.T, path string, size image.Point) {
	t.Helper()
	file, err := os.Create(path)
	require.NoError(t, err)
	defer file.Close()
	require.NoError(t, png.Encode(file, image.NewRGBA(image.Rectangle{Max: size})))
}

func (h *hand) sprite(id string) *scene.Sprite {
	h.t.Helper()
	return scene.ComponentsOf[scene.Sprite](h.g.Entity(id))[0]
}

// shows returns the part of its image that a sprite draws.
func (h *hand) shows(id string) image.Rectangle {
	h.t.Helper()
	img := h.g.imageOf(h.sprite(id))
	require.NotNil(h.t, img)
	return img.Bounds()
}

func TestSpritesPlay(t *testing.T) {
	playing := &scene.Sprite{Sheet: api.RefTo[api.SheetRef]("hero"), Animation: "walk"}
	h := newPainter(t, part(t, "game", "", playing), part(t, "menu", "", playing, &scene.Realtime{}), part(t, "still", "", &scene.Sprite{Sheet: api.RefTo[api.SheetRef]("hero"), Frame: 6}))
	h.g.speed = 0
	h.g.step(0.1)
	assert.Equal(t, 0, h.sprite("game").Frame)
	assert.Equal(t, 1, h.sprite("menu").Frame)
	h.g.speed = 2
	h.g.step(0.1)
	assert.Equal(t, 2, h.sprite("game").Frame)
	assert.Equal(t, 2, h.sprite("menu").Frame)
	assert.Equal(t, image.Rect(4, 0, 6, 2), h.shows("game"))
	assert.Equal(t, image.Rect(4, 2, 6, 4), h.shows("still"), "nothing plays")
	assert.Equal(t, []scene.Rect{around(api.Vec2{X: 2, Y: 2})}, h.g.Areas(h.g.Entity("game")), "only the frame counts")
}

func TestScriptsPlayAnimations(t *testing.T) {
	h := newPainter(t, withScript(part(t, "a", "", &scene.Sprite{Sheet: api.RefTo[api.SheetRef]("hero"), Animation: "walk"}), "Painter"))
	h.g.step(0.2)
	require.Empty(t, h.g.ScriptProblem())
	assert.Equal(t, 2, h.sprite("a").Frame)
	var rate float64
	var copied bool
	var all []string
	h.seen("a", "Rate", &rate)
	h.seen("a", "Copied", &copied)
	h.seen("a", "All", &all)
	assert.Equal(t, 10.0, rate)
	assert.True(t, copied)
	assert.Equal(t, []string{"hero", "large"}, all)
	assert.Equal(t, 10.0, h.g.sheets[api.RefTo[api.SheetRef]("hero")].Animations[0].Rate, "scripts have copies")

	h.sets("a", "Play", textValue("wave"))
	h.g.step(0.1)
	h.g.step(0.05)
	assert.Equal(t, 1, h.sprite("a").Frame, "playing it again does not start it over")
	assert.Equal(t, image.Rect(4, 2, 6, 4), h.shows("a"))

	logs := logged(t)
	h.sets("a", "Play", textValue("fly"))
	h.g.step(0.01)
	assert.Equal(t, "wave", h.sprite("a").Animation)
	assert.Contains(t, logs.String(), `there is no animation \"fly\" in the sheet \"hero\"`)
	h.sets("a", "Play", textValue(""))
	h.sets("a", "Sheet", textValue("nothing"))
	h.g.step(0.01)
	assert.Equal(t, api.RefTo[api.SheetRef]("hero"), h.sprite("a").Sheet)
	assert.Contains(t, logs.String(), `there is no sheet \"nothing\"`)
}

// The sheets are the ones of the data at any time.
func TestSheetsChangeWhilePlaying(t *testing.T) {
	h := newPainter(t, part(t, "a", "", &scene.Sprite{Sheet: api.RefTo[api.SheetRef]("hero"), Animation: "walk"}))
	h.g.step(0.35)
	require.Equal(t, 3, h.sprite("a").Frame)
	require.Len(t, h.g.Areas(h.g.Entity("a")), 1)
	logs := logged(t)
	h.paints(`
[[entry]]
key = "hero"
image = "square.png"
frameSize = [4.0, 4.0]
animations = [{ name = "walk", first = 0, frames = 2, rate = 5.0 }]
`)
	assert.Equal(t, image.Rect(0, 0, 4, 4), h.shows("a"), "it has become shorter")
	assert.Equal(t, []scene.Rect{around(api.Vec2{X: 4, Y: 4})}, h.g.Areas(h.g.Entity("a")))
	h.g.step(0.2)
	assert.Equal(t, 1, h.sprite("a").Frame)
	require.NoError(t, h.g.EditData(data.SetField{Table: api.SheetTable, Key: "hero", Field: "Offset", Value: place(t, 2, 0)}))
	assert.Equal(t, image.Rect(2, 0, 6, 4), h.shows("a"))
	assert.Contains(t, logs.String(), "there is no frame 1", "it no longer fits")

	h.paints("")
	assert.Nil(t, h.g.imageOf(h.sprite("a")))
	assert.Empty(t, h.g.Areas(h.g.Entity("a")))
	h.g.step(0.2)
	assert.Contains(t, logs.String(), `there is no sheet \"hero\"`)
	assert.Equal(t, "walk", h.sprite("a").Animation, "it is as before when the sheet comes back")
	h.paints(painted)
	assert.Equal(t, image.Rect(2, 0, 4, 2), h.shows("a"))
}

// What is not there is shown as nothing, but nobody can ask for it.
func TestWhatIsNotThere(t *testing.T) {
	h := newPainter(t)
	logs := logged(t)
	lacking := map[string]*scene.Sprite{
		`there is no sheet \"nobody\"`:                        {Sheet: api.RefTo[api.SheetRef]("nobody")},
		`there is no animation \"fly\" in the sheet \"hero\"`: {Sheet: api.RefTo[api.SheetRef]("hero"), Animation: "fly"},
		"there is no frame 8":                                 {Sheet: api.RefTo[api.SheetRef]("hero"), Frame: 8},
		"missing.png":                                         {Image: api.RefTo[api.ImageRef]("missing.png")},
		`there is no animation \"walk\" without a sheet`:      {Image: api.RefTo[api.ImageRef]("square.png"), Animation: "walk"},
	}
	state, err := h.g.Save()
	require.NoError(t, err)
	for problem, sprite := range lacking {
		data := part(t, problem, "", sprite)
		assert.Error(t, h.g.Apply(scene.AddEntities{Entities: []scene.EntityData{data}, At: []int{0}}), problem)
		assert.Nil(t, h.g.Entity(problem))
		state.Current.Document.Entities = append(state.Current.Document.Entities, data, part(t, problem+" again", "", sprite))
	}
	assert.Empty(t, logs.String())
	require.NoError(t, h.g.Load(state))
	h.g.step(0.1)
	h.g.arrange()
	for problem := range lacking {
		require.NotNil(t, h.g.Entity(problem))
		assert.Contains(t, logs.String(), problem)
	}
	assert.Equal(t, len(lacking), strings.Count(logs.String(), "something cannot be shown"), "once for all that need it")

	// Other edits still work, also to what lacks something.
	const nobody = `there is no sheet \"nobody\"`
	set := func(field string, to api.Value) error {
		return h.g.Apply(scene.SetField{Entity: nobody, Component: 0, Field: field, Value: to})
	}
	require.NoError(t, h.g.Apply(scene.Rename{Entity: nobody, Name: "Somebody"}))
	require.NoError(t, set("Direction", api.Value{Kind: api.KindInt, Int: 1}))
	assert.ErrorContains(t, set("Sheet", textValue("others")), "others")
	require.NoError(t, set("Sheet", textValue("hero")))
	assert.ErrorContains(t, set("Sheet", textValue("nobody")), "nobody")
	assert.Equal(t, api.RefTo[api.SheetRef]("hero"), h.sprite(nobody).Sheet)
}

func TestAnotherSheetWithoutTheAnimation(t *testing.T) {
	h := newPainter(t, part(t, "hero", "", &scene.Sprite{Sheet: api.RefTo[api.SheetRef]("hero"), Animation: "walk"}))
	set := func(field, to string) scene.SetField {
		return scene.SetField{Entity: "hero", Field: field, Value: textValue(to)}
	}
	require.Error(t, h.g.Apply(set("Sheet", "large")))
	require.NoError(t, h.g.Apply(scene.Together{Edits: []scene.Edit{set("Sheet", "large"), set("Animation", "")}}))
	assert.Equal(t, scene.Sprite{Sheet: api.RefTo[api.SheetRef]("large")}, *h.sprite("hero"))
}

// A bar whose image is not there still gets longer and shorter.
func TestScriptsChangeWhatLacksSomething(t *testing.T) {
	h := newPainter(t, part(t, "bar", "", panel(10, 10)))
	bar := scene.ComponentsOf[scene.Panel](h.g.Entity("bar"))[0]
	bar.Image = api.RefTo[api.ImageRef]("missing.png") // as in a file
	e, _ := h.g.forScripts(h.g.Entity("bar"))
	e.SetComponent(scene.Panel{Image: api.RefTo[api.ImageRef]("missing.png"), Size: api.Vec2{X: 4, Y: 10}, Color: "#000000"})
	assert.Equal(t, 4.0, bar.Size.X)
	e.SetComponent(scene.Panel{Image: api.RefTo[api.ImageRef]("another.png"), Size: api.Vec2{X: 5, Y: 10}, Color: "#000000"})
	assert.Equal(t, 4.0, bar.Size.X)
}

// Images are loaded when a sheet begins to need them.
func TestASheetGetsAnotherImage(t *testing.T) {
	h := newPainter(t, part(t, "a", "", &scene.Sprite{Sheet: api.RefTo[api.SheetRef]("hero")}))
	path := filepath.Join(t.TempDir(), "other.png")
	paintFile(t, path, image.Pt(6, 6))
	t.Cleanup(func() { delete(h.g.images, api.RefTo[api.ImageRef](path)) })
	require.NoError(t, h.g.EditData(data.SetField{Table: api.SheetTable, Key: "hero", Field: "Image", Value: textValue(path)}))
	assert.Equal(t, image.Pt(6, 6), h.g.images[api.RefTo[api.ImageRef](path)].Bounds().Size())
	assert.Equal(t, image.Rect(0, 0, 2, 2), h.shows("a"))
}
