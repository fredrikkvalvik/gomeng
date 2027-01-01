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
	Way   []script.Vec2
	Hole  script.TemplateRef
}

func (d *Digger) ScriptName() string { return "Digger" }

// poster has fields of types that are not in the scripts.
type poster struct {
	Size int
	Art  script.Sprite
	At   script.Vec2
	Fade script.Curve
}

func init() {
	script.RegisterData("posters", func() poster { return poster{} })
	script.RegisterTool("Hang", func(t *script.Tool, p *poster) {
		t.Field(&p.Art)
		t.Field(&p.Art.Frame)
		t.Field(&p.At)
		t.Field(&p.Fade)
		t.Field(script.Remember(t, "Spare", script.Vec2{X: 1}))
	})
	script.RegisterData("charts", func() chart { return chart{Seed: 4, Size: 2} })
	script.Register(func() script.Script { return &Digger{Depth: 3} })
	script.RegisterTool("Generate", generate)
	script.RegisterTool("Waves", editWaves)
	script.RegisterTool("Pick", func(t *script.Tool, c *chart) {
		t.Group("Waves", func() {
			for i, w := range c.Waves {
				if t.Row(script.NewMarkName(fmt.Sprint(i)), w.Enemy) {
					t.Field(&c.Waves[i].Count)
				}
			}
		})
	})
	script.RegisterTool("Sections", func(t *script.Tool, c *chart) {
		at := []script.Vec2{{X: 1}}
		t.Group("Seed", func() {
			t.Field(&c.Seed)
			t.Handle("Grain", at[0])
			t.Dots(at)
		})
		t.FoldedGroup("More", func() {
			t.Field(&c.Size)
			t.Line("Edge", at)
		})
		t.Dots(at)
	})
	script.RegisterTool("Copy", func(t *script.Tool, c *chart) {
		if t.Button("Copy") {
			t.SetData("copy", *c)
		}
	})
	script.RegisterTool("Remembers", func(t *script.Tool, c *chart) {
		charts := script.AllData[chart]()
		of := script.Remember(t, "Of", charts[0])
		rough := script.Remember(t, "Rough", limits{Low: 1, High: 2})
		t.Field(of)
		t.Field(&rough.High)
		if t.Button("Higher") {
			rough.High++
			*script.Remember(t, "Of", script.Ref[chart]{}) = charts[1]
		}
	})
	script.RegisterTool("Confuses", func(t *script.Tool, c *chart) {
		script.Remember(t, "Of", 1)
		script.Remember(t, "Of", 1.5)
	})
	script.RegisterTool("Panics", func(t *script.Tool, c *chart) { panic("oops") })
	script.RegisterTool("Waits", func(t *script.Tool, c *chart) { <-make(chan int) })
	script.RegisterTool("Loops", func(t *script.Tool, c *chart) {
		for {
		}
	})
	script.RegisterTool("Twice", func(t *script.Tool, c *chart) { t.Field(&c.Seed); t.Field(&c.Seed) })
	script.RegisterTool("Elsewhere", func(t *script.Tool, c *chart) { other := *c; t.Field(&other.Seed) })
	script.RegisterTool("Deepen", func(t *script.Tool, d *Digger) {
		d.Reach.High = 99 // counts only after a click
		if t.Button("Deeper") {
			d.Depth++
		}
	})
	script.RegisterWorkbench("Chart", func(w *script.Workbench[chart]) {
		w.Panel("Size", func(t *script.Tool, c *chart) {
			t.Field(&c.Size)
			if t.Button("Double") {
				c.Size *= 2
			}
			if t.Button("Break") {
				c.Size = 0
				panic("it broke")
			}
		})
		w.Panel("Broken", func(t *script.Tool, c *chart) {
			t.Text(t.Entry[chart]().String())
			panic("oops")
		})
		w.Panel("Both", func(t *script.Tool, c *chart) {
			t.Text(fmt.Sprint("Size ", c.Size))
			t.Button("Double")
			seed, _ := t.HandleAlong("Seed", script.Vec3{Y: 1}, script.Vec3{X: 3, Y: 4}, float64(c.Seed))
			c.Seed = int(seed)
		})
	})
	script.RegisterTool("Dig", dig)
	script.RegisterTool("Swap", func(t *script.Tool, l *limits) {
		if t.Button("Swap") {
			l.Low, l.High = l.High, l.Low
		}
	})
}

// dig is a tool that works in the scene.
func dig(t *script.Tool, d *Digger) {
	to, gone := script.Plane{X: script.Vec3{X: 10}, Y: script.Vec3{Y: -1}}, -1
	var way []script.Vec2
	for i, at := range d.Way {
		grip := t.HandleOn(script.NewMarkName(fmt.Sprint("Point ", i)), to, at, i == 0)
		if grip.Moved {
			at = grip.At
		}
		if grip.Deleted {
			gone = i
		}
		if grip.Selected {
			t.Text(fmt.Sprint("selected ", i))
		}
		way = append(way, at)
	}
	d.Way = way
	if gone >= 0 {
		d.Way = append(way[:gone], way[gone+1:]...)
	}
	if at, ok := t.Line("Way", d.Way); ok {
		t.Select(script.NewMarkName(fmt.Sprint("Point ", len(d.Way))))
		d.Way = append(d.Way, at)
	}
	t.Dots(d.Way)
	if stroke, ok := t.Brush(t.Slider("Size", 3, 1, 20)); ok {
		for _, at := range stroke {
			t.Spawn(d.Hole, at)
		}
	}
	if t.Button("Tidy") {
		for i, c := range t.Children() {
			if i == 0 {
				t.Move(c.ID, script.Vec3{X: 1})
			} else {
				t.Remove(c.ID)
			}
		}
	}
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
