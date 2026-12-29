package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Crowd{Template: "walker", Count: 1000, PerRow: 40, Gap: 15} })
}

// Crowd makes many copies of a template, in rows from where it is.
type Crowd struct {
	Template string `file:"template"`
	Count    int
	PerRow   int
	Gap      float64 // pixels between two copies
}

func (c *Crowd) ScriptName() string { return "Crowd" }

func (c *Crowd) Start(ctx script.Context) {
	corner := ctx.Position()
	for i := range c.Count {
		ctx.Spawn(c.Template, script.Vec2{
			X: corner.X + float64(i%c.PerRow)*c.Gap,
			Y: corner.Y + float64(i/c.PerRow)*c.Gap,
		})
	}
}

func (c *Crowd) Update(ctx script.Context, dt float64) {}
