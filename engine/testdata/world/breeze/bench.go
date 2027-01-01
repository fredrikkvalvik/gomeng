package breeze

import (
	"fmt"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// What the editor has for a Gust.
func init() {
	script.RegisterTool("Turn", func(t *script.Tool, p *Part) {
		if t.Button("Turn") {
			p.Way = p.Way.Mul(-1)
		}
	})
	script.RegisterWorkbench("Gust", func(w *script.Workbench[Gust]) {
		w.Mode("Pull", func(t *script.Tool, g *Gust) {
			for i := range g.Parts {
				if grip := t.Handle(script.NewMarkName(fmt.Sprint(i)), g.Parts[i].Way); grip.Moved {
					g.Parts[i].Way = grip.At
				}
			}
		})
		w.Panel("Parts", func(t *script.Tool, g *Gust) {
			if t.Button("Add") {
				g.Parts = append(g.Parts, Part{Seconds: *script.Remember(t, "Seconds", 1.)})
			}
			t.Text(fmt.Sprint("goes ", WayOf(GustRef{t.Entry[Gust]()})))
		})
	})
	script.RegisterPreview(func(p script.Preview, ref script.Ref[Gust]) {
		gust := GustRef{ref}
		g, _ := gust.Get()
		if g.Wrong {
			p.Announce(Blew{Gust: gust})
		}
		start := p.Handle("Start", script.Vec2{X: 3})
		p.Show("vane", g.On, start.Place(), Blew{Gust: gust})
		p.Animate("go", 0.1, nil, func(ctx script.Context, t float64) {
			if t == 1 {
				Carry(ctx, WayOf(gust))
			}
		})
		p.Update(func(float64) {})
	})
}
