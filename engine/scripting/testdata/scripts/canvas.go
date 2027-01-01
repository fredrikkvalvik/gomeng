package scripts

import (
	"fmt"
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// canvas is an entry of data whose workbench has modes.
type canvas struct {
	Spots []script.Vec2
	Size  float64
}

func init() {
	script.RegisterData("canvases", func() canvas { return canvas{Size: 1} })
	script.RegisterPreview(func(script.Preview, script.Ref[canvas]) {})
	script.RegisterWorkbench("Canvas", func(w *script.Workbench[canvas]) {
		w.Mode("Move", moveSpots)
		w.Mode("Draw", drawSpots)
		w.Command("Double", script.Shortcut{Key: "d", Shift: true}, func(t *script.Tool, c *canvas) {
			if len(c.Spots) == 0 {
				panic("nothing to double")
			}
			c.Spots = append(slices.Clone(c.Spots), c.Spots...)
			t.Select(spotName(len(c.Spots) - 1))
		})
		w.Panel("Count", func(t *script.Tool, c *canvas) {
			t.Text(fmt.Sprint(len(c.Spots), " spots, selected ", t.Selected()))
			if t.Button("Select the last") {
				t.Select(spotName(len(c.Spots) - 1))
			}
			t.Field(&c.Size)
		})
	})
}

func spotName(i int) script.MarkName { return script.NewMarkName(fmt.Sprint(i)) }

func moveSpots(t *script.Tool, c *canvas) {
	var left []script.Vec2
	for i, at := range c.Spots {
		var grip script.Grip
		if i%2 == 0 {
			grip = t.Handle(spotName(i), at)
		} else { // on a plane that is twice as wide
			grip = t.HandleOn(spotName(i), script.Plane{X: script.Vec3{X: 2}, Y: script.Vec3{Y: 1}}, script.Vec2{X: at.X / 2, Y: at.Y}, true)
			grip.At.X *= 2
		}
		if !grip.Deleted {
			left = append(left, grip.At)
		}
	}
	c.Spots = left
}

func drawSpots(t *script.Tool, c *canvas) {
	for i, at := range c.Spots {
		t.Spot(spotName(i), at)
	}
	if s, ok := t.Stroke(); ok {
		t.Text(string(s.From + " to " + s.To))
		c.Spots = append(c.Spots, s.Way[len(s.Way)-1])
		if !s.Done {
			t.Line("Way", s.Way)
		}
	}
	t.Field(&c.Size)
	if t.Button("Clear") {
		c.Spots = nil
	}
	if t.Button("Break") {
		c.Spots = nil
		panic("it broke")
	}
}
