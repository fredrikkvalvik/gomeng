//go:build dev

package engine

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/editorlink"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/value"
	"github.com/fredrikkvalvik/gomeng/packages/particles"
)

// The preview of a package whose system draws: an effect plays again and again, and shows what
// the user changes while it does.
func TestPreviewOfParticles(t *testing.T) {
	skipIfShort(t)
	g, v := previewed(t, "../packages/particles/testdata/fair")
	v.ask("effects", "fresh")
	waitForPreview(t, g)
	b := &board{t, g, v, g.previews.of(0)}
	seen := func() *pictures { return &b.p.game.pictures }
	wait := func(updates int) {
		for range updates {
			g.previews.update(g)
		}
	}
	try := func(how func(e *particles.Effect)) {
		t.Helper()
		// That of a new effect, which the entry has nothing of its own for.
		part := particles.Part{AtOnce: 30, Lifetime: 1, Spread: 180, Speed: 100, Size: api.Vec2{X: 6, Y: 6}}
		e := particles.Effect{Parts: []particles.Part{part}}
		how(&e)
		v, err := value.Of(e.Parts)
		require.NoError(t, err)
		b.change(func(w *editorlink.Preview) {
			w.Try = data.SetField{Table: "effects", Key: "fresh", Field: "Parts", Value: v}
		})
	}
	wait(10)
	running := b.p.game
	require.Len(t, seen().flat, 30)
	assert.Greater(t, b.p.first.Screen.Max.X, 45*16., "there is room for all of it")
	age := seen().flat[0].Offset.Length()

	try(func(e *particles.Effect) { e.Parts[0].Glow, e.Parts[0].Size.X, e.Parts[0].Randomness = true, 12, 0 })
	wait(1)
	assert.InDelta(t, 2, seen().flat[0].Size.X/seen().flat[0].Size.Y, 1e-6, "those that are there have changed")
	assert.True(t, seen().flat[0].Glow)
	assert.Greater(t, seen().flat[0].Offset.Length(), age, "it goes on")
	try(func(e *particles.Effect) { e.Parts[0].AtOnce = 7 })
	wait(70)
	assert.Empty(t, seen().flat, "a short rest")
	wait(30)
	assert.Len(t, seen().flat, 7, "and again")

	types := g.scripts.Types().Data
	bench := types[slices.IndexFunc(types, func(d api.DataType) bool { return d.Name == "effects" })].Workbench
	require.NotNil(t, bench)
	done, err := g.scripts.RunTool(api.ToolCall{Tool: bench.ID, Key: "fresh", Act: api.ToolAct{Kind: api.ToolClick, ID: "Parts/Add"}})
	require.NoError(t, err)
	require.Len(t, done.Changed, 1)
	b.change(func(w *editorlink.Preview) {
		w.Try = data.SetField{Table: "effects", Key: "fresh", Field: "Parts", Value: done.Changed[0].Value}
	})
	wait(1)
	assert.Len(t, seen().flat, 7+30, "a part that the workbench adds can be seen at once")
	done, err = g.scripts.RunTool(api.ToolCall{
		Tool: bench.ID, Key: "fresh", Fields: done.Changed,
		Selected: []api.MarkName{"1", "Start/Tip"}, Act: api.ToolAct{Kind: api.ToolDrag, ID: "Part/Start/Tip", Places: []api.Vec3{{X: 100}}},
	})
	require.NoError(t, err)
	require.Len(t, done.Changed, 1)
	var parts []particles.Part
	require.NoError(t, value.Into(done.Changed[0].Value, &parts))
	require.Len(t, parts, 2)
	assert.InDelta(t, 100, parts[0].Speed, 1e-6)
	assert.Equal(t, api.Vec3{X: 1}, parts[1].Direction, "the gizmos work across the border of compiled code")

	// A few quick sparks do not make the rest small.
	wide := func(sparks particles.Part) float64 {
		sparks.Lifetime, sparks.Speed, sparks.Size = 1, 5000, api.Vec2{X: 2, Y: 2}
		try(func(e *particles.Effect) { e.Parts = append(e.Parts, sparks) })
		wait(1)
		return b.p.first.Screen.Max.X - b.p.first.Screen.Min.X
	}
	alone := wide(particles.Part{})
	assert.InDelta(t, alone, wide(particles.Part{AtOnce: 10}), 0.25*alone)
	assert.InDelta(t, alone, wide(particles.Part{PerSecond: 60, StopAfter: 0.05}), 0.25*alone, "only a few of these come")

	b.change(func(w *editorlink.Preview) {
		w.Try = data.SetField{Table: "effects", Key: "fresh", Field: "In3D", Value: api.Value{Kind: api.KindBool, Bool: true}}
	})
	wait(5)
	assert.Empty(t, seen().flat)
	assert.NotEmpty(t, seen().in3D)
	assert.NotNil(t, b.p.first.World)
	for range 600 {
		if len(seen().in3D) == 0 {
			break
		}
		wait(1)
	}
	require.Empty(t, seen().in3D, "a short rest")
	assert.NotNil(t, b.p.game.worldTo(b.p.game.lensOf(&scene.Eye{Distance: 10})), "gizmos have their places in the rest too")
	assert.Same(t, running, b.p.game, "it has never started over")
	assert.Empty(t, v.problems)
	assert.Empty(t, g.pictures.flat, "nothing of it is in the game")
}
