package engine

import (
	"fmt"
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

func (h *hand) placement(id api.EntityID) *protocol.Placement {
	e := h.g.Entity(id)
	return protocol.PlacementOf(e, h.g.View(e), h.g.Look(e), h.g.Areas(e))
}

// Dragging has to work whatever the parents do to the entity.
func TestGizmoGeometry(t *testing.T) {
	for _, unit := range []float64{0, 16} {
		for name, change := range map[string]func(parent *scene.Transform, e *scene.Transform){
			"plain":    func(p, e *scene.Transform) {},
			"own":      func(p, e *scene.Transform) { e.Rotation, e.Scale = 40, api.Vec2{X: 3, Y: 0.5} },
			"parent":   func(p, e *scene.Transform) { p.Rotation, p.Scale = 30, api.Vec2{X: 2, Y: 2} },
			"mirrored": func(p, e *scene.Transform) { p.Scale = api.Vec2{X: -1, Y: 1}; e.Scale = api.Vec2{X: 1, Y: -2} },
			"uneven":   func(p, e *scene.Transform) { p.Rotation, p.Scale = 30, api.Vec2{X: 2, Y: 1}; e.Rotation = 20 },
		} {
			for _, grid := range []bool{false, true} {
				t.Run(fmt.Sprint(name, unit, grid), func(t *testing.T) {
					var with []any
					if grid {
						with = append(with, isometric())
					}
					parent := placed(part(t, "world", "", with...), 5, 3)
					child := placed(part(t, "it", "world", panel(16, 16)), 2, 1)
					change(&parent.Transform, &child.Transform)
					h := newMapper(t, parent, child, placed(part(t, "cam", "", &scene.Camera{Zoom: 2}), 1, 1),
						placed(part(t, "next", "world"), 0, 0))
					was := h.g.settings.UnitPixels // tests share the game
					h.g.settings.UnitPixels = unit
					t.Cleanup(func() { h.g.settings.UnitPixels = was })
					p, e := h.placement("it"), h.g.Entity("it")
					// Beside is where a sibling with that position is.
					h.g.Entity("next").Transform.Position = api.Vec2{X: 2 + 2.6, Y: 1 - 1.5}
					beside, at := p.Beside(api.Vec2{X: 2.6, Y: -1.5}), h.shownAt("next")
					assert.InDelta(t, at.X, beside.X, 1e-9)
					assert.InDelta(t, at.Y, beside.Y, 1e-9)
					// Inside is where a child with that position is.
					inside := h.placement("world").Inside().Apply(api.Vec2{X: 2 + 2.6, Y: 1 - 1.5})
					assert.InDelta(t, at.X, inside.X, 1e-9)
					assert.InDelta(t, at.Y, inside.Y, 1e-9)
					offset, ok := p.Offset(beside)
					require.True(t, ok)
					assert.InDelta(t, 2.6, offset.X, 1e-9)
					assert.InDelta(t, -1.5, offset.Y, 1e-9)

					// What was under the pointer stays in the direction of it.
					grab := api.Vec2{X: 5, Y: -8}
					from := p.Look.Apply(grab)
					middle := p.Look.Apply(api.Vec2{})
					to := api.Vec2{X: middle.X + 40, Y: middle.Y + 13}
					before := e.Transform
					e.Transform.Rotation, ok = p.Turned(from, to)
					require.True(t, ok)
					got := h.placement("it").Look.Apply(grab)
					assert.InDelta(t, 0, math.Remainder(math.Atan2(got.Y-middle.Y, got.X-middle.X)-math.Atan2(to.Y-middle.Y, to.X-middle.X), 2*math.Pi), 1e-9)

					// The corner ends up under the pointer.
					e.Transform = before
					corner := p.Areas[0].Max
					in, ok := p.Within(to)
					require.True(t, ok)
					e.Transform.Scale = p.Scaled(corner, in)
					got = h.placement("it").Look.Apply(corner)
					assert.InDelta(t, to.X, got.X, 1e-9)
					assert.InDelta(t, to.Y, got.Y, 1e-9)
				})
			}
		}
	}
}
