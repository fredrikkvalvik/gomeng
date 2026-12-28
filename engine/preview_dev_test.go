//go:build dev

package engine

import (
	"image"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/editorlink"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// viewer is an editor that looks at an entry.
type viewer struct {
	editorlink.Link
	entry    *editorlink.Entry
	problems []string
}

func (v *viewer) WantsEntry() *editorlink.Entry { return v.entry }

func (v *viewer) SendEntry(p editorlink.EntryPicture) bool {
	v.problems = append(v.problems, p.Problem)
	return true
}

func (v *viewer) ask(table, key string) {
	v.entry = &editorlink.Entry{Table: table, Key: key, Space: image.Pt(200, 200)}
	v.problems = nil
}

// previewed starts a game in dir with an editor.
func previewed(t *testing.T, dir string) (*game, *viewer) {
	t.Helper()
	t.Chdir(dir)
	start := "scenes/menu.toml"
	if _, err := os.Stat(start); err != nil {
		start = "scenes/main.toml"
	}
	cfg := Config{Width: 320, Height: 180, UnitPixels: 16, SmallScreen: true, WholeSteps: true, Scene: start}
	if _, err := os.Stat("scenes/global.toml"); err == nil {
		cfg.Global = "scenes/global.toml"
	}
	g, err := newGame(cfg)
	require.NoError(t, err)
	require.NoError(t, g.open())
	v := &viewer{Link: editorlink.None}
	g.editor = v
	t.Cleanup(g.scripts.Close)
	t.Cleanup(func() {
		if g.previewer.scripts != nil {
			g.previewer.scripts.Close()
		}
	})
	return g, v
}

// waitForPreview returns when the copy of the scripts is there.
func waitForPreview(t *testing.T, g *game) {
	t.Helper()
	require.Eventually(t, func() bool { g.previewer.update(g); return g.previewer.game != nil }, 10*time.Second, time.Millisecond)
}

// Every entry that can be shown by itself must have something to show.
func TestPreviewsOfTheExamples(t *testing.T) {
	skipIfShort(t)
	dirs, err := filepath.Glob("../examples/*/data")
	require.NoError(t, err)
	start, err := os.Getwd()
	require.NoError(t, err)
	shown := 0
	for _, dir := range dirs {
		g, v := previewed(t, filepath.Join(start, filepath.Dir(dir)))
		for _, typ := range g.scripts.Types().Data {
			if !typ.Preview {
				continue
			}
			for _, table := range g.scripts.Data() {
				if table.Name != typ.Name {
					continue
				}
				for _, e := range table.Entries {
					v.ask(table.Name, e.Key)
					waitForPreview(t, g)
					for range 30 {
						g.previewer.update(g)
					}
					assert.Empty(t, v.problems, "%s: %s %s", dir, table.Name, e.Key)
					assert.True(t, g.previewer.framed, "%s: %s %s", dir, table.Name, e.Key)
					shown++
				}
			}
		}
	}
	assert.Greater(t, shown, 25)
}

func TestPreview(t *testing.T) {
	skipIfShort(t)
	g, v := previewed(t, "../examples/defense")
	entities := len(g.current.scene.Entities())
	p := &g.previewer
	p.update(g)
	assert.Nil(t, p.copying, "nothing runs before the editor asks")

	v.ask("enemies", "ogre")
	waitForPreview(t, g)
	sheet := func() api.SheetRef {
		for _, e := range p.game.current.scene.Entities() {
			if e.Name == "Enemy" {
				return scene.ComponentsOf[scene.Sprite](e)[0].Sheet
			}
		}
		return ""
	}
	assert.Equal(t, api.SheetRef("ogre"), sheet())
	assert.Len(t, p.game.global.scene.Entities(), 1, "the Theme, but not the music")
	assert.Len(t, g.current.scene.Entities(), entities, "the real game has nothing of it")

	running := p.game
	frames := map[int]bool{}
	for range 60 {
		p.update(g)
		for _, e := range p.game.current.scene.Entities() {
			for _, sprite := range scene.ComponentsOf[scene.Sprite](e) {
				frames[sprite.Frame] = true
			}
		}
	}
	assert.Len(t, frames, 4, "it walks")
	assert.Same(t, running, p.game, "it goes on")
	for _, e := range p.game.current.scene.Entities() {
		e.Transform.Position.X += 100
	}
	p.update(g)
	assert.Same(t, running, p.game, "it does not start over at once")
	for range previewRest + 1 {
		p.update(g)
	}
	assert.NotSame(t, running, p.game, "nothing was left in the picture")
	require.NoError(t, g.EditData(data.SetField{Table: "enemies", Key: "ogre", Field: "Sheet", Value: api.Value{Kind: api.KindString, String: "wolf"}}))
	v.entry.Version++
	p.update(g)
	assert.Equal(t, api.SheetRef("wolf"), sheet())

	require.NoError(t, g.EditData(data.SetField{Table: "enemies", Key: "ogre", Field: "Sheet", Value: api.Value{Kind: api.KindString, String: "none"}}))
	v.entry.Version++
	p.update(g)
	p.update(g)
	require.Len(t, v.problems, 1, "it is told once")
	assert.Contains(t, v.problems[0], `"none"`)
	assert.Empty(t, g.ScriptProblem())

	v.ask("enemies", "wolf")
	p.update(g)
	assert.Empty(t, v.problems, "another entry is not affected")
	v.entry = nil
	running = p.game
	p.update(g)
	assert.Same(t, running, p.game)
}

func TestPartOfAPreview(t *testing.T) {
	g := &game{config: Config{Width: 320, Height: 180}}
	area := func(x, y, width, height float64) scene.Rect {
		return scene.Rect{Min: api.Vec2{X: x, Y: y}, Max: api.Vec2{X: x + width, Y: y + height}}
	}
	assert.Equal(t, area(-22, -22, 44, 44), g.around(area(-20, -20, 40, 40)))
	assert.Equal(t, area(-15, -15, 30, 30), g.around(area(-4, -4, 8, 8)), "small things stay small")
	assert.Equal(t, area(-160, -15, 320, 30), g.around(area(-500, -1, 1000, 2)), "it is no larger than the screen")
}

func TestPreviewShowsMoreAround(t *testing.T) {
	skipIfShort(t)
	g, v := previewed(t, "../examples/defense")
	p := &g.previewer
	v.ask("towers", "archer")
	waitForPreview(t, g)
	p.update(g)
	running, near := p.game, p.part
	reach := func(units float64) {
		at := api.Vec2{X: units, Y: units}
		v.entry.Around = scene.Rect{Min: api.Vec2{X: -at.X, Y: -at.Y}, Max: at}
		p.update(g)
	}
	reach(2.5) // 40 pixels
	middle := p.game.View(p.entity()).Apply(p.entity().Transform.Position)
	assert.Less(t, p.part.Min.X, middle.X-40)
	assert.Greater(t, p.part.Max.Y, middle.Y+40)
	assert.Less(t, p.part.Max.X-p.part.Min.X, 100., "but not much more")
	reach(1000)
	assert.LessOrEqual(t, p.part.Max.X-p.part.Min.X, 4*320.+1)
	assert.LessOrEqual(t, p.part.Max.Y-p.part.Min.Y, 4*180.+1)
	assert.Less(t, p.part.Min.X, middle.X)
	reach(0)
	assert.Equal(t, near, p.part)
	assert.Same(t, running, p.game, "it did not start over")
}
