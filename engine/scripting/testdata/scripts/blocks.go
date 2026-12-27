package scripts

import (
	"fmt"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// effect is what a block of a spell can be.
type effect interface{ Cast(ctx script.Context) }

type summon struct {
	Monster script.Ref[monster]
	Count   int
}

func (s summon) Cast(ctx script.Context) { ctx.Announce(Summoned{Count: s.Count}) }

type repeat struct {
	Words []string
	Then  []effect // blocks can hold blocks
}

func (r repeat) Cast(ctx script.Context) {
	for _, word := range r.Words {
		ctx.Log(word)
		for _, e := range r.Then {
			e.Cast(ctx)
		}
	}
}

// stray fits no field.
type stray struct{ Number int }

// Summoned is announced by a block.
type Summoned struct{ Count int }

type spell struct {
	Title   string
	Effects []effect
	Last    effect
}

func init() {
	script.RegisterBlock("summon", func() summon { return summon{Count: 1} })
	script.RegisterBlock("repeat", func() repeat { return repeat{Words: []string{"once"}} })
	script.RegisterBlock("stray", func() stray { return stray{} })
	script.RegisterData("spells", func() spell { return spell{Last: summon{Count: 7}} })
	script.Register(func() script.Script { return &Caster{} })
}

// Caster logs what a spell has, and casts it.
type Caster struct{ Spell script.Ref[spell] }

func (c *Caster) ScriptName() string { return "Caster" }

func (c *Caster) Handlers() []script.Handler { return []script.Handler{script.On(c.Count)} }

func (c *Caster) Count(ctx script.Context, s Summoned) { ctx.Log(fmt.Sprint("summoned ", s.Count)) }

func (c *Caster) Update(ctx script.Context, dt float64) {
	s, _ := c.Spell.Get()
	ctx.Log(fmt.Sprintf("%+v last %+v", s.Effects, s.Last))
	for _, e := range s.Effects {
		e.Cast(ctx)
	}
	// It is a copy at every depth.
	for _, e := range s.Effects {
		if r, ok := e.(repeat); ok && len(r.Then) > 0 {
			r.Words[0] = "changed"
			r.Then[0] = summon{Count: 99}
		}
	}
	again, _ := c.Spell.Get()
	ctx.Log(fmt.Sprintf("again %+v", again.Effects))
}
