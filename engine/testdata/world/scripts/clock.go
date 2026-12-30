package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

// Clock counts its updates. A click on its entity sets the speed.
type Clock struct {
	Updates int
	Longest float64         // seconds in one update
	Speed   float64         // what a click sets
	Fade    bool            // fade out in a second
	Sound   script.SoundRef `optional:"true"` // to play in every update
}

func (c *Clock) ScriptName() string { return "Clock" }

func (c *Clock) Handlers() []script.Handler { return []script.Handler{script.On(c.click)} }

func (c *Clock) Update(ctx script.Context, dt float64) {
	c.Updates++
	c.Longest = max(c.Longest, dt)
	if c.Sound.IsSet() {
		ctx.Play(c.Sound)
	}
	if c.Fade {
		c.Fade = false
		ctx.Animate("fade", 1, script.Linear, func(ctx script.Context, t float64) {
			ctx.SetTint(script.White().Mix(script.Color{R: 1, G: 1, B: 1}, t))
		})
	}
}

func (c *Clock) click(ctx script.Context, clicked script.Clicked) { ctx.SetSpeed(c.Speed) }
