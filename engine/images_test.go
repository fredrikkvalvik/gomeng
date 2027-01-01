package engine

import (
	"fmt"
	"image"
	"iter"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/editorlink"
	"github.com/fredrikkvalvik/gomeng/engine/graphics"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// allChanged says that every file has changed, whenever it is asked.
type allChanged struct{}

func (allChanged) Changed(files iter.Seq[paths.InGame]) []paths.InGame { return slices.Collect(files) }

// redrawn is an editor that counts how often it should get a new picture.
type redrawn struct {
	editorlink.Link
	times int
}

func (r *redrawn) Redraw() { r.times++ }

// redraws gives the game such an editor.
func (h *hand) redraws() *redrawn {
	editor, files := &redrawn{}, h.g.files
	h.g.editor = editor
	h.t.Cleanup(func() {
		h.g.editor, h.g.files = nil, files
		clear(h.g.images)
	})
	return editor
}

func TestImagesAreLoadedAgain(t *testing.T) {
	dir := t.TempDir()
	path, late := filepath.Join(dir, "a.png"), filepath.Join(dir, "late.png")
	paintFile(t, path, image.Pt(4, 4))
	h := newPainter(t, part(t, "sheet", "", &scene.Sprite{Sheet: api.RefTo[api.SheetRef]("hero")}), part(t, "whole", "", &scene.Sprite{Image: api.RefTo[api.ImageRef](path)}),
		part(t, "row", "", &scene.Stack{Direction: api.DirectionRow, Align: api.StackStart}), part(t, "image", "row", &scene.Sprite{Image: api.RefTo[api.ImageRef](path)}), part(t, "beside", "row", panel(2, 2)))
	editor := h.redraws()
	h.paints(`
[[entry]]
key = "hero"
image = "` + path + `"
frameSize = [2.0, 2.0]
`)
	h.g.arrange()
	before := h.g.Entity("beside").Transform.Position
	h.g.files = allChanged{}

	paintFile(t, path, image.Pt(8, 4))
	h.g.reloadImages()
	assert.Equal(t, image.Pt(8, 4), h.shows("whole").Size())
	assert.Equal(t, image.Pt(2, 2), h.shows("sheet").Size())
	h.g.arrange()
	assert.Equal(t, before.X+2, h.g.Entity("beside").Transform.Position.X, "the row has become 4 pixels wider, on both sides")
	assert.Equal(t, 1, editor.times)

	logs := logged(t)
	require.NoError(t, os.WriteFile(path, []byte("half a pic"), 0o644))
	h.g.reloadImages()
	assert.Equal(t, image.Pt(8, 4), h.shows("whole").Size(), "it keeps the old one")
	assert.Contains(t, logs.String(), "image not reloaded")

	// One that was not there can still come.
	assert.Error(t, h.g.Apply(scene.SetField{Entity: "whole", Component: 0, Field: "Image", Value: textValue(late)}))
	h.sprite("whole").Image = api.RefTo[api.ImageRef](late) // as in a file
	h.g.lookAgain()
	assert.Nil(t, h.g.imageOf(h.sprite("whole")))
	paintFile(t, late, image.Pt(6, 6))
	h.g.reloadImages()
	assert.Equal(t, image.Pt(6, 6), h.shows("whole").Size())
}

// A map must not fail on an image that has become too small for a tile.
func TestAMapSurvivesASmallerImage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tiles.png")
	paintFile(t, path, image.Pt(16, 8))
	h := newPainter(t)
	h.paints(fmt.Sprintf("[[entry]]\nkey = \"tiles\"\nimage = %q\nframeSize = [8.0, 8.0]\n", path))
	add(t, h.g, part(t, "map", "", &scene.Tilemap{Sheet: api.RefTo[api.SheetRef]("tiles"), CellSize: api.Vec2{X: 8, Y: 8}, Rows: [][]int{{1, 2}}}))
	h.redraws()
	h.g.files = allChanged{}
	logs := logged(t)
	paintFile(t, path, image.Pt(4, 4))
	h.g.reloadImages()
	assert.Contains(t, logs.String(), "does not fit")
	assert.NotPanics(t, func() { h.g.Draw(graphics.NewTarget(image.Pt(200, 100))) })
}

func TestImagesThatAreTooLarge(t *testing.T) {
	dir := t.TempDir()
	paintFile(t, filepath.Join(dir, "wide.png"), image.Pt(graphics.LargestSide, 1))
	paintFile(t, filepath.Join(dir, "wider.png"), image.Pt(graphics.LargestSide+1, 1))
	all := images{}
	assert.EqualError(t, all.loadAll(os.DirFS(dir), api.RefTo[api.ImageRef]("wide.png"), api.RefTo[api.ImageRef]("wider.png")),
		"load image wider.png: it is 16385 by 1 pixels, and a side can have 16384 at most")
	assert.NotNil(t, all[api.RefTo[api.ImageRef]("wide.png")])
	assert.Nil(t, all[api.RefTo[api.ImageRef]("wider.png")])
}
