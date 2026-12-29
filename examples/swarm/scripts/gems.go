package scripts

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/random"
)

func init() {
	script.Register(func() script.Script { return &Gems{Most: 80, Heart: 0.02} })
}

// Gems lets beaten enemies leave something, and brings it to a hero who is near.
type Gems struct {
	Most  int     // how many can lie around; more would only take time
	Heart float64 // how likely an enemy leaves a heart, from 0 to 1
	Seed  int     // as in Swarm

	state gemsState
}

type gemsState struct {
	Drops []drop
	Reach float64
	Dice  random.Source
}

// drop is a gem or a heart.
type drop struct {
	ID    string
	At    script.Vec2
	Worth int     // for the next level
	Heals float64 // health
	Speed float64 // units per second; above 0 when it is on its way to the hero
}

// heartHealth is how much a heart gives back.
const heartHealth = 20

func (g *Gems) ScriptName() string { return "Gems" }

func (g *Gems) Handlers() []script.Handler {
	return []script.Handler{script.On(g.Fall), script.On(g.Improve)}
}

func (g *Gems) Start(ctx script.Context) { g.state.Dice = diceOf(g.Seed, "gems") }

func (g *Gems) Improve(ctx script.Context, changed StatsChanged) { g.state.Reach = changed.Stats.Reach }

// Fall leaves something where an enemy was.
func (g *Gems) Fall(ctx script.Context, beaten Beaten) {
	if beaten.Worth == 0 {
		return
	}
	if !g.reuse(ctx, beaten) {
		g.add(ctx, templateFor(beaten.Worth), drop{At: beaten.At, Worth: beaten.Worth})
	}
	if g.state.Dice.Chance(g.Heart) || beaten.Heart > 0 && g.state.Dice.Chance(beaten.Heart) {
		g.add(ctx, "heart", drop{At: beaten.At.Add(script.Vec2{X: 0.5}), Heals: heartHealth})
	}
}

// reuse moves the oldest gem to where an enemy was, if enough lie around. It is
// then worth as much as both, so nothing is lost. Removing one and making
// another would take much longer.
func (g *Gems) reuse(ctx script.Context, beaten Beaten) bool {
	if len(g.state.Drops) < g.Most {
		return false
	}
	for i, d := range g.state.Drops {
		e, ok := ctx.Entity(d.ID)
		if !ok || d.Worth == 0 || d.Speed > 0 {
			continue
		}
		d.At, d.Worth = beaten.At, d.Worth+beaten.Worth
		e.SetPosition(d.At)
		sprite, _ := script.Get[script.Sprite](e)
		sprite.Sheet = script.SheetRef(templateFor(d.Worth))
		script.Set(e, sprite)
		g.state.Drops = append(append(g.state.Drops[:i], g.state.Drops[i+1:]...), d)
		return true
	}
	return false
}

func (g *Gems) add(ctx script.Context, template script.TemplateName, d drop) {
	d.ID = ctx.Spawn(template, d.At)
	g.state.Drops = append(g.state.Drops, d)
}

// templateFor returns the template of a gem, which has the name of its sheet.
func templateFor(worth int) script.TemplateName {
	switch {
	case worth >= 10:
		return "gem-large"
	case worth >= 3:
		return "gem-medium"
	}
	return "gem-small"
}

func (g *Gems) Update(ctx script.Context, dt float64) {
	hero, ok := ctx.Find("Hero")
	if !ok {
		return
	}
	to, worth, heals := hero.Position(), 0, 0.
	left := g.state.Drops[:0]
	for _, d := range g.state.Drops {
		x, y := to.X-d.At.X, to.Y-d.At.Y
		distance := math.Sqrt(x*x + y*y)
		if d.Speed == 0 && distance < g.state.Reach {
			d.Speed = 3.75
		}
		if d.Speed > 0 {
			d.Speed += 26 * dt // so that it always catches up
			step := d.Speed * dt
			if distance < step+heroRadius {
				worth, heals = worth+d.Worth, heals+d.Heals
				ctx.Destroy(d.ID)
				continue
			}
			d.At = script.Vec2{X: d.At.X + x/distance*step, Y: d.At.Y + y/distance*step}
			if e, ok := ctx.Entity(d.ID); ok {
				e.SetPosition(d.At)
			}
		}
		left = append(left, d)
	}
	g.state.Drops = left
	if heals > 0 {
		ctx.Play("assets/heal.wav")
		ctx.Announce(Healed{Health: heals})
	}
	if worth > 0 {
		ctx.Play("assets/gem.wav")
		ctx.Announce(GemsTaken{Worth: worth})
	}
}

func (g *Gems) SaveState() ([]byte, error) { return script.Encode(g.state) }

func (g *Gems) LoadState(data []byte) error { return script.Decode(data, &g.state) }
