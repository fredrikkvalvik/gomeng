package scripts

import (
	"fmt"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// canvas is an entry of data whose workbench has modes.
type canvas struct {
	Spots []script.Vec2
	Size  float64
}

func init() {
	script.RegisterData("canvases", func() canvas { return canvas{Size: 1} })
	script.RegisterWorkbench("Canvas", func(w *script.Workbench[canvas]) {
		w.Mode("Move", moveSpots)
		w.Mode("Draw", drawSpots)
		w.Panel("Count", func(t *script.Tool, c *canvas) {
			t.Text(fmt.Sprint(len(c.Spots), " spots"))
			t.Field(&c.Size)
		})
	})
}

func moveSpots(t *script.Tool, c *canvas) {
	for i := range c.Spots {
		c.Spots[i] = t.Handle(fmt.Sprint(i), c.Spots[i]).At
	}
}

func drawSpots(t *script.Tool, c *canvas) {
	t.Field(&c.Size)
	if t.Button("Clear") {
		c.Spots = nil
	}
	if t.Button("Break") {
		c.Spots = nil
		panic("it broke")
	}
}
