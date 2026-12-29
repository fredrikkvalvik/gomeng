package scripts

import (
	"fmt"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// chart is a type of data with tools.
type chart struct {
	Seed, Size int
	Rough      limits
	Tiles      [][]int
	Waves      []wave
}

type limits struct{ Low, High float64 }

type wave struct {
	Enemy string
	Count int
}

// Digger is a script with a tool, and a field whose type has one.
type Digger struct {
	Depth int
	Reach limits
}

func (d *Digger) ScriptName() string { return "Digger" }

func (d *Digger) Update(ctx script.Context, dt float64) {}

func init() {
	script.RegisterData("charts", func() chart { return chart{Seed: 4, Size: 2} })
	script.Register(func() script.Script { return &Digger{Depth: 3} })
	script.RegisterTool("Generate", generate)
	script.RegisterTool("Waves", editWaves)
	script.RegisterTool("Copy", func(t *script.Tool, c *chart) {
		if t.Button("Copy") {
			script.SetData(t, "copy", *c)
		}
	})
	script.RegisterTool("Panics", func(t *script.Tool, c *chart) { panic("oops") })
	script.RegisterTool("Twice", func(t *script.Tool, c *chart) { t.Field(&c.Seed); t.Field(&c.Seed) })
	script.RegisterTool("Elsewhere", func(t *script.Tool, c *chart) { other := *c; t.Field(&other.Seed) })
	script.RegisterTool("Deepen", func(t *script.Tool, d *Digger) {
		d.Reach.High = 99 // counts only after a click
		if t.Button("Deeper") {
			d.Depth++
		}
	})
	script.RegisterTool("Swap", func(t *script.Tool, l *limits) {
		if t.Button("Swap") {
			l.Low, l.High = l.High, l.Low
		}
	})
}

func generate(t *script.Tool, c *chart) {
	t.Field(&c.Seed)
	t.Field(&c.Rough.Low)
	most := t.Slider("Kinds", 3, 1, 9)
	zero := t.Switch("From zero", true)
	order := t.Choice("Order", "rows", "columns")
	if t.Button("Generate") {
		c.Tiles = nil
		for y := 0; y < c.Size; y++ {
			var row []int
			for x := 0; x < c.Size; x++ {
				tile := (x + 2*y + c.Seed) % int(most)
				if order == "columns" {
					tile = (2*x + y + c.Seed) % int(most)
				}
				if !zero {
					tile++
				}
				row = append(row, tile)
			}
			c.Tiles = append(c.Tiles, row)
		}
	}
	t.Text(fmt.Sprint(len(c.Tiles), " rows"))
}

func editWaves(t *script.Tool, c *chart) {
	gone := -1
	for i := range c.Waves {
		t.Group(fmt.Sprint("Wave ", i+1), func() {
			t.Field(&c.Waves[i].Count)
			if t.Button("Remove") {
				gone = i
			}
		})
	}
	if gone >= 0 {
		c.Waves = append(c.Waves[:gone], c.Waves[gone+1:]...)
	}
	if t.Button("Add") {
		c.Waves = append(c.Waves, wave{Enemy: "bat", Count: 1})
	}
}
