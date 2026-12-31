//go:build dev

package engine

import (
	"image"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/editorlink"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/window"
)

// viewer is an editor that looks at a preview.
type viewer struct {
	editorlink.Link
	wants    *editorlink.Preview
	others   []editorlink.Preview // beside that
	problems []string
}

func (v *viewer) WantsPreviews() []editorlink.Preview {
	all := slices.Clone(v.others)
	if v.wants != nil {
		all = append(all, *v.wants)
	}
	return all
}

func (v *viewer) SendPreview(p editorlink.PreviewPicture) bool {
	v.problems = append(v.problems, p.Problem)
	return true
}

func (v *viewer) ask(table, key string) {
	v.wants = &editorlink.Preview{Table: table, Key: key, Speed: 1, Wanted: editorlink.Wanted{Size: image.Pt(200, 200)}}
	v.problems = nil
}

// previewed starts a game in dir with an editor.
func previewed(t *testing.T, dir string) (*game, *viewer) {
	t.Helper()
	t.Chdir(dir)
	settings, err := data.LoadSettings(os.DirFS("."))
	require.NoError(t, err)
	settings.Width, settings.Height, settings.UnitPixels, settings.SmallScreen, settings.WholeSteps = 320, 180, 16, true, true
	g, err := newGame(settings, nil)
	require.NoError(t, err)
	g.adjust = func(s *api.GameSettings) { *s = settings }
	require.NoError(t, g.open(settings.Start))
	v := &viewer{Link: editorlink.None}
	g.editor = v
	t.Cleanup(g.scripts.Close)
	t.Cleanup(func() {
		v.wants, v.others = nil, nil
		g.previews.update(g)
		if g.previews.spare != nil {
			g.previews.spare.close()
		}
	})
	return g, v
}

// waitForPreview returns when the copy of the scripts is there.
func waitForPreview(t *testing.T, g *game) {
	t.Helper()
	require.Eventually(t, func() bool {
		g.previews.update(g)
		return !slices.ContainsFunc(g.previews.open, func(p *previewer) bool { return p.game == nil })
	}, 10*time.Second, time.Millisecond)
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
					v.wants.Surface = typ.Workbench != nil // a map with nothing on it yet is fine there
					waitForPreview(t, g)
					for range 30 {
						g.previews.update(g)
					}
					assert.Empty(t, v.problems, "%s: %s %s", dir, table.Name, e.Key)
					assert.True(t, g.previews.of(0).framed, "%s: %s %s", dir, table.Name, e.Key)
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
	g.previews.update(g)
	assert.Empty(t, g.previews.open, "nothing runs before the editor asks")

	v.ask("enemies", "ogre")
	waitForPreview(t, g)
	p := g.previews.of(0)
	walk := func() api.AnimationRef {
		for _, e := range p.game.current.scene.Entities() {
			if e.Name == "Enemy" {
				return scene.ComponentsOf[scene.Sprite](e)[0].Animation
			}
		}
		return api.AnimationRef{}
	}
	assert.Equal(t, api.RefTo[api.AnimationRef]("ogre/walk"), walk())
	assert.Len(t, p.game.global.scene.Entities(), 1, "the Theme, but not the music")
	assert.Len(t, g.current.scene.Entities(), entities, "the real game has nothing of it")

	running := p.game
	frames := map[int]bool{}
	for range 60 {
		g.previews.update(g)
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
	g.previews.update(g)
	assert.Same(t, running, p.game, "it does not start over at once")
	for range previewRest + 1 {
		g.previews.update(g)
	}
	assert.NotSame(t, running, p.game, "nothing was left in the picture")
	require.NoError(t, g.EditData(data.SetField{Table: "enemies", Key: "ogre", Field: "Walk", Value: api.Value{Kind: api.KindString, String: "wolf/walk"}}))
	v.wants.Version++
	g.previews.update(g)
	assert.Equal(t, api.RefTo[api.AnimationRef]("wolf/walk"), walk())

	require.NoError(t, g.EditData(data.SetField{Table: "enemies", Key: "ogre", Field: "Walk", Value: api.Value{Kind: api.KindString, String: "none/walk"}}))
	v.wants.Version++
	g.previews.update(g)
	g.previews.update(g)
	require.Len(t, v.problems, 1, "it is told once")
	assert.Contains(t, v.problems[0], `"none/walk"`)
	assert.Empty(t, g.ScriptProblem())

	v.ask("enemies", "wolf")
	g.previews.update(g)
	assert.Empty(t, v.problems, "another entry is not affected")
	v.wants = nil
	running = p.game
	g.previews.update(g)
	assert.Same(t, running, p.game)
}

func TestAPreviewThatRemembers(t *testing.T) {
	skipIfShort(t)
	g, v := previewed(t, "testdata/world")
	v.ask("ideas", "flat")
	waitForPreview(t, g)
	p := g.previews.of(0)
	entities := func() int { return len(p.game.current.scene.Entities()) }
	small := entities()
	next := *v.wants
	next.Key = "herd"
	v.wants = &next
	g.previews.update(g)
	assert.Equal(t, 3*(small-1), entities()-1, "it has three enemies, and the other one")

	running := p.game
	remember := func(more int64) {
		next := *v.wants
		next.Remembered = []api.Field{{Name: "more", Value: api.Value{Kind: api.KindInt, Int: more}}}
		v.wants = &next
		g.previews.update(g)
	}
	remember(2)
	assert.Equal(t, 5*(small-1), entities()-1)
	assert.Same(t, running, p.game, "it goes on with what the editor remembers now")
	v.wants.Version++
	g.previews.update(g)
	assert.NotSame(t, running, p.game)
	assert.Equal(t, 5*(small-1), entities()-1, "and starts with it")
	assert.Empty(t, v.problems)
}

// A preview can have scripts that nothing else knows.
func TestAPreviewWithHelpers(t *testing.T) {
	skipIfShort(t)
	g, v := previewed(t, "testdata/world")
	v.ask("ideas", "helped")
	waitForPreview(t, g)
	p := g.previews.of(0)
	for range 3 {
		g.previews.update(g)
	}
	assert.Empty(t, v.problems)
	var at []float64
	for _, e := range p.game.current.scene.Entities() {
		if e.Name == "Enemy" {
			at = append(at, e.Transform.Position.X)
		}
	}
	require.Len(t, at, 2, "each helper has its own fields")
	assert.Equal(t, 1.0, at[1]-at[0], "and its own place") // both move on in every update
}

// The preview of a tower has the scripts of the whole game that a tower meets.
func TestTheFiringRangeOfDefense(t *testing.T) {
	skipIfShort(t)
	g, v := previewed(t, "../examples/defense")
	p := g.previews.of(0)
	enemies := map[string]bool{}
	watch := func(seconds float64) (shots, bursts int) {
		seen := map[string]bool{}
		for range int(seconds * window.UpdatesPerSecond) {
			g.previews.update(g)
			for _, e := range p.game.current.scene.Entities() {
				switch {
				case seen[e.ID()]:
					continue
				case e.Name == "Shot":
					shots++
				case e.Name == "Burst":
					bursts++
				case e.Name == "Enemy":
					enemies[e.ID()] = true
				}
				seen[e.ID()] = true
			}
		}
		return shots, bursts
	}

	v.ask("towers", "cannon")
	waitForPreview(t, g)
	shots, bursts := watch(8)
	assert.InDelta(t, 4, shots, 1, "one in 1.8 seconds")
	assert.InDelta(t, 4, bursts, 1)
	assert.Greater(t, len(enemies), 1, "a goblin takes two shots, and then the next one comes")
	assert.Equal(t, []api.PreviewHandle{{Name: "To", Place: api.Vec3{X: 2.25, Y: 0.25}}}, p.script.Handles, "the tower stays")

	next := *v.wants
	next.Handles = []api.PreviewHandle{{Name: "To", Place: api.Vec3{X: 5}}}
	v.wants = &next
	watch(0.1)
	shots, _ = watch(0.5)
	assert.Zero(t, shots, "that is too far away")
	assert.InDelta(t, 4.5, named(p.game, "Enemy").Transform.Position.X, 0.4, "it comes from there")
	shots, _ = watch(3)
	assert.Positive(t, shots)

	next.Remembered = []api.Field{{Name: "Enemy", Value: api.Value{Kind: api.KindString, String: "ogre"}}}
	g.previews.update(g)
	watch(1)
	assert.Equal(t, api.RefTo[api.AnimationRef]("ogre/walk"), scene.ComponentsOf[scene.Sprite](named(p.game, "Enemy"))[0].Animation)

	v.ask("towers", "fireball")
	g.previews.update(g)
	running := p.game
	_, bursts = watch(8)
	assert.GreaterOrEqual(t, bursts, 2, "there is another trap after a while")
	assert.NotSame(t, running, p.game)

	v.ask("towers", "wall")
	watch(1)
	assert.Nil(t, named(p.game, "Enemy"))
	assert.Empty(t, v.problems)
}

func TestTheTowerWorkbenchOfDefense(t *testing.T) {
	skipIfShort(t)
	g, _ := previewed(t, "../examples/defense")
	var bench *api.WorkbenchType
	for _, table := range g.scripts.Types().Data {
		if table.Name == "towers" {
			bench = table.Workbench
		}
	}
	require.NotNil(t, bench)
	assert.Equal(t, []string{"Parts", "Stats"}, bench.Panels)

	text := func(s string) api.Value { return api.Value{Kind: api.KindString, String: s} }
	whole := func(n int64) api.Value { return api.Value{Kind: api.KindInt, Int: n} }
	use := func(call api.ToolCall) (labels map[string][]string, answer api.ToolAnswer) {
		call.Tool = bench.ID
		answer, err := g.scripts.RunTool(call)
		require.NoError(t, err)
		labels = map[string][]string{}
		for _, c := range answer.Controls {
			assert.NotEqual(t, api.ToolProblem, c.Kind, c.Label)
			labels[c.Panel] = append(labels[c.Panel], c.Label)
		}
		return labels, answer
	}

	cannon := []api.Field{{Name: "Damage", Value: whole(5)}, {Name: "Splash", Value: api.Value{Kind: api.KindFloat, Float: 1}}, {Name: "Pause", Value: api.Value{Kind: api.KindFloat, Float: 2}}}
	labels, _ := use(api.ToolCall{Key: "cannon", Fields: cannon})
	assert.Equal(t, []string{"Does", "Template", "Look", "Shot", "Projectile", "Flight", "Effect", "Card: Cannon"}, labels["Parts"])
	assert.Equal(t, []string{
		"Enemy", "Range", "Pause", "Damage", "Splash", "Slow",
		"2.5 damage in a second", "goblin: 2 shots", "wolf: 2 shots", "ogre: 11 shots", "ogre king: 96 shots",
	}, labels["Stats"])

	labels, _ = use(api.ToolCall{Key: "wall", Fields: []api.Field{{Name: "Does", Value: text("blocks")}}})
	assert.Equal(t, map[string][]string{"Parts": {"Does", "Template", "Look", "Card: Wall"}}, labels)
	labels, _ = use(api.ToolCall{Key: "fireball", Fields: []api.Field{{Name: "Does", Value: text("bursts")}, {Name: "Damage", Value: whole(10)}}})
	assert.Equal(t, []string{"Does", "Template", "Look", "Effect", "Card: Fireball"}, labels["Parts"])
	assert.Equal(t, []string{"Enemy", "Damage", "Splash", "Slow", "goblin: 1 burst", "wolf: 1 burst", "ogre: 6 bursts", "ogre king: 48 bursts"}, labels["Stats"])

	// There is a card with that key already, for something else.
	_, answer := use(api.ToolCall{Key: "supplies", Act: api.ToolAct{Kind: api.ToolClick, ID: "Parts/Make a card"}})
	require.Len(t, answer.Data, 1)
	made := answer.Data[0]
	assert.Equal(t, "cards", made.Table)
	assert.Equal(t, "supplies-2", made.Key)
	assert.Contains(t, made.Fields, api.Field{Name: "Tower", Value: text("supplies")})
	assert.Contains(t, made.Fields, api.Field{Name: "Name", Value: text("Supplies")})
	assert.Contains(t, made.Fields, api.Field{Name: "Template", Value: text("card")}, "as the other cards")
}

func TestPreviewsAreApart(t *testing.T) {
	skipIfShort(t)
	g, v := previewed(t, "testdata/world")
	v.ask("ideas", "crate")
	other := *v.wants
	other.ID, other.Key = 7, "blink"
	v.others = []editorlink.Preview{other}
	waitForPreview(t, g)
	crate, blink := g.previews.of(0), g.previews.of(7)
	assert.NotSame(t, crate.scripts, blink.scripts)
	running := crate.game
	for range 40 {
		g.previews.update(g)
	}
	assert.Same(t, running, crate.game, "only the other one has started over")
	require.Empty(t, v.problems)

	v.wants = nil
	g.previews.update(g)
	assert.Equal(t, []*previewer{blink}, g.previews.open)
	v.others = nil
	g.previews.update(g)
	assert.Empty(t, g.previews.open)
	v.ask("ideas", "blink")
	g.previews.update(g)
	assert.Same(t, crate, g.previews.of(0), "one is kept, so the next is there at once")
	assert.True(t, crate.framed)
}

func TestWhatAPreviewShowsAtLeast(t *testing.T) {
	g := &game{settings: api.GameSettings{Width: 320, Height: 180}}
	area := func(x, y, width, height float64) scene.Rect {
		return scene.Rect{Min: api.Vec2{X: x, Y: y}, Max: api.Vec2{X: x + width, Y: y + height}}
	}
	assert.Equal(t, area(-20, -20, 40, 40), g.atLeast(area(-20, -20, 40, 40)))
	assert.Equal(t, area(-15, -15, 30, 30), g.atLeast(area(-4, -4, 8, 8)), "small things stay small")
	assert.Equal(t, area(-500, -15, 1000, 30), g.atLeast(area(-500, -1, 1000, 2)))
}

// far returns how far the crate in the preview of an idea is along X and Z.
func far(t *testing.T, g *game) (x, z float64) {
	t.Helper()
	crate := named(g.previews.of(0).game, "Crate")
	require.NotNil(t, crate)
	at := crate.World3D().Origin()
	return at.X, at.Z
}

func TestPreviewIn3D(t *testing.T) {
	skipIfShort(t)
	g, v := previewed(t, "testdata/world")
	p := g.previews.of(0)
	v.ask("ideas", "crate")
	waitForPreview(t, g)
	require.Empty(t, v.problems)
	require.True(t, p.framed)
	require.NotNil(t, p.first.World)
	assert.GreaterOrEqual(t, p.first.World.Max.X, 6., "the handle can be seen as well")
	assert.Equal(t, []api.PreviewHandle{{Name: "Target", Place: api.Vec3{X: 6}, Is3D: true}, {Name: "Start", Is3D: true}}, p.script.Handles)
	assert.NotZero(t, p.game.world3D(p.game.cameraFor(p.view(g).Eye), nil, 100).Sun.Light, "there is light")

	eye := &scene.Eye{Distance: 3}
	change := func(how func(*editorlink.Preview)) {
		next := *v.wants // it is another one for every message
		how(&next)
		v.wants = &next
		g.previews.update(g)
	}
	change(func(w *editorlink.Preview) { w.Look, w.Eye = &scene.Look{Scale: 1}, eye })
	assert.Equal(t, eye, p.view(g).Eye, "the user has looked around")

	running, first := p.game, p.first
	change(func(w *editorlink.Preview) {
		w.Speed = 0
		w.Handles = []api.PreviewHandle{{Name: "Target", Place: api.Vec3{X: 2}, Is3D: true}}
	})
	x, z := far(t, g)
	assert.Equal(t, [2]float64{1, 2}, [2]float64{x, z}, "a handle counts in a pause")
	try := func(far float64) data.Edit {
		return data.SetField{Table: "ideas", Key: "crate", Field: "Far", Value: api.Value{Kind: api.KindFloat, Float: far}}
	}
	change(func(w *editorlink.Preview) { w.Try = try(3) })
	x, _ = far(t, g)
	assert.Equal(t, 3., x)
	change(func(w *editorlink.Preview) { w.Try = nil })
	x, _ = far(t, g)
	assert.Equal(t, 1., x, "it is taken back")
	assert.Same(t, running, p.game, "nothing of that starts it over")

	require.NoError(t, g.EditData(try(4)))
	change(func(w *editorlink.Preview) { w.Version++ })
	assert.NotSame(t, running, p.game)
	x, z = far(t, g)
	assert.Equal(t, [2]float64{4, 2}, [2]float64{x, z}, "the handle stays")
	assert.NotEqual(t, first, p.first)
	require.Empty(t, v.problems)
}

func TestAPreviewStartsOver(t *testing.T) {
	skipIfShort(t)
	g, v := previewed(t, "testdata/world")
	p := g.previews.of(0)
	v.ask("ideas", "blink")
	waitForPreview(t, g)
	running := p.game
	for range 25 {
		g.previews.update(g)
	}
	assert.Same(t, running, p.game)
	for range 10 {
		g.previews.update(g)
	}
	assert.NotSame(t, running, p.game)
	require.Empty(t, v.problems)
}

func TestAPreviewThatTakesTooLong(t *testing.T) {
	skipIfShort(t)
	g, v := previewed(t, "testdata/world")
	set := func(field string, value api.Value) data.Edit {
		return data.SetField{Table: "ideas", Key: "crate", Field: field, Value: value}
	}
	require.NoError(t, g.EditData(set("Stuck", api.Value{Kind: api.KindBool, Bool: true})))
	v.ask("ideas", "crate")
	waitForPreview(t, g)
	require.Len(t, v.problems, 1)
	assert.Contains(t, v.problems[0], "not done after 2s")

	stopped := time.Now()
	for far := range 5 {
		next := *v.wants
		next.Try = set("Far", api.Value{Kind: api.KindFloat, Float: float64(far)})
		v.wants = &next
		g.previews.update(g)
	}
	assert.Less(t, time.Since(stopped), previewLimit/2, "a drag does not try again")
	assert.Len(t, v.problems, 1, "it is told once")

	require.NoError(t, g.EditData(set("Stuck", api.Value{Kind: api.KindBool})))
	next := *v.wants
	next.Try, next.Version = nil, next.Version+1
	v.wants = &next
	g.previews.update(g)
	assert.Len(t, v.problems, 1)
	assert.True(t, g.previews.of(0).framed, "the scripts go on")
}

// A preview that uses Spawn starts over.
func TestTryInAPreviewWithoutUpdate(t *testing.T) {
	skipIfShort(t)
	g, v := previewed(t, "testdata/world")
	p := g.previews.of(0)
	v.ask("ideas", "flat")
	waitForPreview(t, g)
	running, first := p.game, p.first
	next := *v.wants
	next.Try = data.SetField{Table: "ideas", Key: "flat", Field: "Lasts", Value: api.Value{Kind: api.KindFloat, Float: 1}}
	v.wants = &next
	g.previews.update(g)
	assert.NotSame(t, running, p.game)
	assert.Equal(t, first, p.first, "the view stays")
	assert.Empty(t, v.problems)
}

func indexOf(g *game, table string) int {
	return slices.IndexFunc(g.scripts.Data(), func(t api.DataTable) bool { return t.Name == table })
}

func TestWhenAPreviewSendsPictures(t *testing.T) {
	picture := []byte{1}
	for name, test := range map[string]struct {
		p     previewer
		waits bool
	}{
		"nothing has changed":      {previewer{sent: picture}, true},
		"it plays":                 {previewer{sent: picture, passed: 1, wanted: editorlink.Preview{Speed: 1}}, true},
		"it has played for longer": {previewer{sent: picture, passed: 2, wanted: editorlink.Preview{Speed: 1}}, false},
		"it begins":                {previewer{passed: 1, wanted: editorlink.Preview{Speed: 1}}, false},
		"it has been paused":       {previewer{sent: picture, passed: 1}, false},
		"the user drags":           {previewer{sent: picture, moved: true, wanted: editorlink.Preview{Speed: 1}}, false},
	} {
		assert.Equal(t, test.waits, test.p.waits(), name)
	}
}
