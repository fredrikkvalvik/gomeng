package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.RegisterData("ideas", func() Idea { return Idea{} })
	script.RegisterPreview(func(p script.Preview, key script.Ref[Idea]) {
		idea, _ := key.Get()
		if idea.Stuck {
			p.Spawn(idea.Template, script.Vec2{})
			p.Update(func(float64) { select {} })
			return
		}
		if idea.Helped {
			p.Add(&helper{template: idea.Template}, script.Vec2{X: 1})
			p.Add(&helper{template: idea.Template}, script.Vec2{X: 2})
			return
		}
		if idea.Herd {
			herd(p, idea.Template)
			return
		}
		if !idea.Solid {
			p.Spawn(idea.Template, script.Vec2{})
			return
		}
		crate := p.Spawn3D(idea.Template, script.Vec3{X: idea.Far})
		target := p.Handle3D("Target", script.Vec3{X: 6})
		p.Handle3D("Start", script.Vec3{})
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

// herd is a preview with three enemies, and as many more as the editor remembers.
func herd(p script.Preview, enemy script.TemplateRef) {
	for i := range 3 {
		p.Spawn(enemy, script.Vec2{X: 10 * float64(i)})
	}
	more := script.Remember(p, "more", 0)
	made := 0
	p.Update(func(float64) {
		for ; made < *more; made++ {
			p.Spawn(enemy, script.Vec2{})
		}
	})
}

// helper is only in a preview, so it is not registered. It adds one enemy where it is.
type helper struct{ template script.TemplateRef }

func (h *helper) ScriptName() string { return "helper" }

func (h *helper) Start(ctx script.Context) { ctx.Spawn(h.template, ctx.Position()) }

func (h *helper) Update(ctx script.Context, dt float64) {}

// Idea is data with a preview: something in 2D, or a crate in the 3D world.
type Idea struct {
	Template script.TemplateRef // what the preview shows
	Solid    bool               // that is in the 3D world
	Far      float64
	Lasts    float64 // seconds until the preview starts over; 0 for ever
	Herd     bool    // it is several enemies
	Helped   bool    // helpers add them
	Stuck    bool    // it waits for something that never comes
}
