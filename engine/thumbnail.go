package engine

import (
	"image"
	"io/fs"
	"log/slog"
	"maps"
	"math"
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/editorlink"
	"github.com/fredrikkvalvik/gomeng/engine/filekind"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// notedFiles remembers which files of a game were asked for.
type notedFiles struct {
	fs.FS
	asked map[paths.InGame]bool
}

func (n notedFiles) Open(name string) (fs.File, error) {
	n.asked[paths.NewInGame(name)] = true
	return n.FS.Open(name)
}

// drawThumbnail sends the small picture that the editor wants of a model or a template. Call
// it where the game is drawn.
func (g *game) drawThumbnail() {
	file, side := g.editor.WantsThumbnail()
	if !file.IsSet() {
		return
	}
	pixels, uses := g.thumbnail(file, side)
	g.editor.SendThumbnail(editorlink.Thumbnail{File: file, Uses: uses, Pixels: pixels})
}

// thumbnail draws a model or a template as it is in its file, with nothing behind it. There
// are no pixels if there is nothing to see. uses has every file that counts for it, also
// those that are not there.
func (g *game) thumbnail(file paths.InGame, side int) (pixels []byte, uses []paths.InGame) {
	source := notedFiles{g.source, map[paths.InGame]bool{}}
	small := bareGame(g.settings, source, noDisk())
	small.log, small.alone, small.daylight, small.cutout = slog.New(slog.DiscardHandler), true, true, true
	small.useSheets(g.scripts.Data())
	pixels = small.portrait(file, side, lookOf(g.global))
	return pixels, slices.Sorted(maps.Keys(source.asked))
}

// portrait draws a file in a game that has nothing else.
func (g *game) portrait(file paths.InGame, side int, themes scene.Document) []byte {
	entities, err := g.withoutScripts(file)
	if err != nil {
		return nil // where it is used, the game says what is wrong
	}
	if g.global, err = g.newWorld(scene.State{Document: themes}); err != nil {
		return nil
	}
	if g.current, err = g.newWorld(scene.State{Document: scene.Document{Format: scene.Format, Entities: entities}}); err != nil {
		return nil
	}
	size := image.Pt(side, side)
	extent, flat := scene.Extent{World: g.Extent().World}, g.visible()
	if extent.World == nil {
		if len(flat) == 0 {
			return nil
		}
		extent.Screen = union(flat)
	}
	look, eye := extent.LookAll(g.screen(), size, false)
	return g.closeUp(size, look, eye)
}

// closeUp draws what can be seen as large as fits. Only a picture shows how far that goes:
// images have empty edges, and a model does not fill the box around it.
func (g *game) closeUp(size image.Point, look scene.Look, eye *scene.Eye) []byte {
	const tries = 3 // the first can show it so small that its size is only roughly known
	pixels, p := make([]byte, 4*size.X*size.Y), &picture{}
	for i := range tries {
		if eye == nil && look.Scale > 1 {
			look.Scale = math.Floor(look.Scale) // so that pixels stay sharp
		}
		p.take(g, editorlink.Wanted{Size: size, Look: &look, Eye: eye}).Read(pixels)
		seen := drawnOn(pixels, size)
		if seen.Empty() {
			return nil
		}
		if i == tries-1 {
			break
		}
		corner := look.Corner(size)
		place := func(at image.Point) api.Vec2 {
			return api.Vec2{X: corner.X + float64(at.X)/look.Scale, Y: corner.Y + float64(at.Y)/look.Scale}
		}
		look = scene.LookAt(scene.Rect{Min: place(seen.Min), Max: place(seen.Max)}, size)
	}
	return pixels
}

// drawnOn returns the area of a picture that has something on it.
func drawnOn(pixels []byte, size image.Point) (seen image.Rectangle) {
	for y := range size.Y {
		for x := range size.X {
			if pixels[4*(y*size.X+x)+3] != 0 {
				seen = seen.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return seen
}

// withoutScripts returns the entities to draw for a file, without scripts, so that nothing happens.
func (g *game) withoutScripts(file paths.InGame) ([]scene.EntityData, error) {
	if filekind.Of(file) != api.RefTemplate {
		return []scene.EntityData{{ID: scene.NewID(), Name: "Model", Transform: scene.NewTransform(), Components: []scene.ComponentData{
			{Type: api.Transform3DComponent},
			{Type: api.ModelComponent, Fields: []api.Field{{Name: api.FileField, Value: api.Value{Kind: api.KindString, String: filekind.NameOf(file)}}}},
		}}}, nil
	}
	t, _, err := g.components.LoadTemplate(g.source, file)
	if err != nil {
		return nil, err
	}
	var entities []scene.EntityData
	if t.Is3D() {
		entities, _ = t.Copy3D(api.NoEntity, api.Vec3{}, scene.NewID)
	} else {
		entities, _ = t.Copy(api.NoEntity, api.Vec2{}, scene.NewID)
	}
	for i := range entities {
		entities[i].Components = slices.DeleteFunc(slices.Clone(entities[i].Components), func(c scene.ComponentData) bool { return c.Type == api.ScriptComponent })
	}
	return entities, nil
}
