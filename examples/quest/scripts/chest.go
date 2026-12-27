package scripts

import (
	"fmt"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Chest{} })
}

// Chest has something in it, once. Its ID is a fact in the story when it has
// been opened.
type Chest struct {
	Items []string // names of items
	Coins int

	Open bool
}

func (c *Chest) ScriptName() string { return "Chest" }

func (c *Chest) Handlers() []script.Handler {
	return []script.Handler{script.On(c.Follow), script.On(c.Use)}
}

func (c *Chest) Start(ctx script.Context) {
	stand(ctx, ctx.Position())
	ctx.Announce(StoryAsked{From: ctx.ID()})
}

func (c *Chest) Update(ctx script.Context, dt float64) {}

func (c *Chest) Follow(ctx script.Context, changed StoryChanged) {
	c.Open = changed.Tale.Knows(ctx.ID())
	sprite, _ := script.Get[script.Sprite](ctx)
	sprite.Frame = 0
	if c.Open {
		sprite.Frame = 1
	}
	script.Set(ctx, sprite)
}

func (c *Chest) Use(ctx script.Context, used Used) {
	if c.Open {
		ctx.Announce(SayAsked{Lines: []string{"It is empty."}})
		return
	}
	var lines []string
	for _, name := range c.Items {
		lines = append(lines, "You got the "+name+"! "+itemNamed(name).About)
	}
	if c.Coins > 0 {
		lines = append(lines, fmt.Sprintf("You found %d coins.", c.Coins))
	}
	ctx.Play("assets/found.wav")
	ctx.Announce(Happened{Learn: []string{ctx.ID()}, Give: c.Items, Coins: c.Coins})
	ctx.Announce(SayAsked{Lines: lines})
}
