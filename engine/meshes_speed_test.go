package engine

import (
	"fmt"
	"image"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/graphics"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/window"
)

// BenchmarkGround has 15 by 15 pieces of ground, each with 16 by 16 boxes. Script is how long
// a script takes to make one piece, which is longer in a dev build. Picture draws all of them,
// Change draws them after one was replaced, and Point finds the place under the pointer.
func BenchmarkGround(b *testing.B) {
	if testing.Short() {
		b.Skip("it needs a window")
	}
	const wide, squares = 15, 16
	square := meshBox(1./squares, api.Color{G: 1, A: 1})
	ground := func(from int) scene.MeshShape {
		m := &api.Mesh{}
		for z := range squares {
			for x := range squares {
				at := api.Vec3{X: float64(x)/squares - 0.5, Y: float64((from+x*7+z*13)%5) / 20, Z: float64(z)/squares - 0.5}
				m.Add(square, at) // with walls, as the map of a game with blocks has them
			}
		}
		var shape scene.MeshShape
		shape.Show(m)
		return shape
	}
	entities := []scene.EntityData{
		part(b, "eye", "", &scene.Transform3D{Position: api.Vec3{Y: 12, Z: 12}, Rotation: api.Vec3{X: -45}, Scale: api.Vec3{X: 1, Y: 1, Z: 1}}, &scene.Camera3D{Angle: 60, Far: 100, Screen: true}),
		part(b, "sun", "", &scene.Transform3D{Rotation: api.Vec3{X: -50, Y: 20}, Scale: api.Vec3{X: 1, Y: 1, Z: 1}}, &scene.Light{Color: "#ffffff", Strength: 0.7, Shadows: true, Reach: 40}),
		withScript(part(b, "mason", "", in3D(0, 0, 0), &scene.MeshShape{}), "Mason"),
	}
	id := func(i int) api.EntityID { return api.MustEntityID(fmt.Sprint("ground-", i)) }
	for i := range wide * wide {
		entities = append(entities, part(b, id(i), "", in3D(float64(i%wide-wide/2), 0, float64(i/wide-wide/2)), &scene.MeshShape{}))
	}
	h := newHand(b, entities...)
	show := func(i, from int) { *scene.ComponentsOf[scene.MeshShape](h.g.Entity(id(i)))[0] = ground(from) }
	for i := range wide * wide {
		show(i, i)
	}

	b.Run("Script", func(b *testing.B) {
		h.sets("mason", "Squares", api.Value{Kind: api.KindInt, Int: squares})
		peak := 1.
		for b.Loop() {
			peak += 1e-3
			h.sets("mason", "Again", api.Value{Kind: api.KindBool, Bool: true})
			h.sets("mason", "Peak", api.Value{Kind: api.KindFloat, Float: peak})
			h.g.step(1. / 60)
		}
	})
	screen := image.Rect(0, 0, 1280, 720)
	picture := func(b *testing.B, before func()) {
		pixels := make([]byte, 4*screen.Dx()*screen.Dy())
		require.True(b, window.Do(func() {
			target := graphics.NewTarget(screen.Size())
			defer target.Free()
			for b.Loop() {
				before()
				h.g.render(target, screen)
				target.Read(pixels) // waits for the graphics card
			}
		}))
	}
	b.Run("Picture", func(b *testing.B) { picture(b, func() {}) })
	changes := 0
	b.Run("Change", func(b *testing.B) {
		picture(b, func() { changes++; show(wide*wide/2, changes) })
	})
	above := &scene.Eye{Distance: 20, Tilt: 50}
	b.Run("Point", func(b *testing.B) {
		for b.Loop() {
			require.Len(b, h.g.Surface("mason", []api.Vec2{{X: 90, Y: 60}}, above), 1)
		}
	})
}
