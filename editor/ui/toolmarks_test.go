package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

func TestHandlesOfATool(t *testing.T) {
	editortest.Run(t, planted, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Trail", func(trail *editortest.Entity) {
			way := func() (now []script.Vec2) {
				trail.Field("Way", func(way *editortest.Field) { require.NoError(t, value.Into(way.InGame().(api.Value), &now)) })
				return now
			}
			start := way()
			trail.Tool("Walk", func(walk *editortest.Tool) {
				walk.Drag(walk.Handle("Place 2"), walk.At(80, 40, 0))
				assert.Equal(t, []script.Vec2{{}, {X: 80, Y: 40}}, way())
				e.Press("cmd+z")
				assert.Equal(t, start, way(), "a drag is one step")

				walk.Hold(walk.Handle("Place 2"), func(d *editortest.Drag) {
					d.To(walk.At(80, 40, 0))
					assert.NotEqual(t, start, way(), "the game shows it at once")
					e.Press("escape")
					assert.Equal(t, start, way())
				})

				walk.DoubleClick(walk.At(25, 0, 0))
				assert.Equal(t, []script.Vec2{{}, {X: 50}, {X: 25}}, way())
				e.Press("backspace")
				assert.Equal(t, start, way(), "the new place was selected")
				assert.True(t, trail.IsSelected(), "it deleted the entity")
			})
		})
	})
}

func TestPaintWithATool(t *testing.T) {
	editortest.Run(t, planted, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Trail", func(trail *editortest.Entity) {
			trail.Tool("Plant", func(plant *editortest.Tool) {
				before := len(e.Game.Entities())
				plant.Drag(plant.At(0, 20, 0), plant.At(100, 20, 0))
				painted := len(e.Game.Entities()) - before
				assert.InDelta(t, 9, painted, 2, "they are about 10 apart")
				e.Press("cmd+z")
				assert.Len(t, e.Game.Entities(), before, "a stroke is one step")

				plant.Hold(plant.At(0, 20, 0), func(d *editortest.Drag) {
					d.To(plant.At(100, 20, 0))
					e.Press("escape")
				})
				assert.Len(t, e.Game.Entities(), before)
				e.Press("escape")
				plant.Drag(plant.At(0, 20, 0), plant.At(100, 20, 0))
				assert.Len(t, e.Game.Entities(), before, "the second time closes the tool")
			})
		})
	})
}

func TestPaintInThe3DWorld(t *testing.T) {
	editortest.Run(t, grown, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Trail", func(trail *editortest.Entity) {
			trail.Tool("Plant", func(plant *editortest.Tool) {
				plant.Click(plant.At(1, 0, 1))
			})
		})
		e.Entity("Rock", func(rock *editortest.Entity) {
			at := rock.Place3D()
			require.InDelta(t, 3, at.X, 0.02)
			assert.InDelta(t, 1, at.Z, 0.02)
		})
	})
}

func TestAHandleInAPreview(t *testing.T) {
	editortest.Run(t, deck, func(t *testing.T, e *editortest.Editor) {
		e.Table("towers", func(towers *editortest.Table) {
			towers.Entry("archer", func(archer *editortest.Entry) {
				archer.Tool("Aim", func(aim *editortest.Tool) {
					aim.Drag(aim.Handle("Reach"), aim.At(4, 1, 0))
					assert.Equal(t, 4.0, archer.InGame("Range"))
					e.Press("cmd+z")
					assert.Equal(t, 2.5, archer.InGame("Range"))
				})
			})
		})
	})
}
