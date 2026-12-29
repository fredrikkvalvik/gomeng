package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.RegisterData("ideas", func() Idea { return Idea{} })
	script.RegisterPreview(func(p script.Preview, key script.Ref[Idea]) {
		idea, _ := key.Get()
		if !idea.Solid {
			p.Spawn("enemy", script.Vec2{})
			return
		}
		crate := p.Spawn3D("crate", script.Vec3{X: idea.Far})
		target := p.Handle3D("Target", script.Vec3{X: 6})
		p.Between3D(p.Handle3D("Start", script.Vec3{}), target)
		passed := 0.0
		p.Update(func(dt float64) {
			idea, _ := key.Get()
			if e, ok := p.Entity(crate); ok {
				at, _ := script.Get[script.Transform3D](e)
				at.Position = script.Vec3{X: idea.Far, Z: target.Place().X}
				e.SetComponent(at)
			}
			if passed += dt; idea.Lasts > 0 && passed > idea.Lasts {
				p.StartOver()
			}
		})
	})
}

// Idea is data with a preview: something in 2D, or a crate in the 3D world.
type Idea struct {
	Solid bool
	Far   float64
	Lasts float64 // seconds until the preview starts over; 0 for ever
}
