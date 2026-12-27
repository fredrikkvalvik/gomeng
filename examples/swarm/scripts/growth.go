package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Growth{Gain: 1} })
}

// offered is how many upgrades there are to choose from.
const offered = 3

// Growth owns the level of the hero and what the player has chosen.
type Growth struct {
	Gain float64 // how many times their worth gems count, to try a run in less time
	Seed int     // as in Swarm

	state growthState
}

type growthState struct {
	Level    int
	Points   float64        // since the last level
	Taken    map[string]int // how often each thing was chosen
	Choosing bool
	Dice     dice
}

func (g *Growth) ScriptName() string { return "SwarmGrowth" }

func (g *Growth) Handlers() []script.Handler {
	return []script.Handler{script.On(g.Collect), script.On(g.Choose)}
}

func (g *Growth) Start(ctx script.Context) {
	g.state = growthState{Level: 1, Taken: map[string]int{}, Dice: newDice(g.Seed)}
	g.take(ctx, firstWeapon)
	g.tell(ctx)
}

func (g *Growth) Update(ctx script.Context, dt float64) {}

// needed is how many points the level after this one takes.
func needed(level int) float64 { return 3 + 3*float64(level) + 0.5*float64(level*level) }

func (g *Growth) Collect(ctx script.Context, taken GemsTaken) {
	g.state.Points += float64(taken.Worth) * g.Gain
	g.grow(ctx)
}

// grow begins the next level if there are enough points, unless the player is
// still choosing for the last one.
func (g *Growth) grow(ctx script.Context) {
	if need := needed(g.state.Level); !g.state.Choosing && g.state.Points >= need {
		g.state.Points -= need
		g.state.Level++
		g.state.Choosing = true
		ctx.Announce(LevelGained{Level: g.state.Level, Offers: g.draw()})
	}
	g.tell(ctx)
}

func (g *Growth) tell(ctx script.Context) {
	ctx.Announce(PointsChanged{Level: g.state.Level, Part: g.state.Points / needed(g.state.Level)})
}

// draw returns some of what can be chosen, each only once.
func (g *Growth) draw() []Offer {
	all := offersFor(g.state.Taken)
	var drawn []Offer
	for len(drawn) < offered && len(all) > 0 {
		i := g.state.Dice.upTo(len(all))
		drawn = append(drawn, all[i])
		all = append(all[:i], all[i+1:]...)
	}
	for len(drawn) < offered {
		drawn = append(drawn, rest)
	}
	return drawn
}

func (g *Growth) Choose(ctx script.Context, chosen Chosen) {
	g.state.Choosing = false
	if chosen.Name == rest.Name {
		ctx.Announce(Healed{Health: restHealth})
	} else {
		g.take(ctx, chosen.Name)
	}
	g.grow(ctx) // there can be points for another one
}

func (g *Growth) take(ctx script.Context, name string) {
	g.state.Taken[name]++
	if weaponNamed(name) != nil {
		ctx.Announce(Learned{Weapon: name, Level: g.state.Taken[name]})
	}
	ctx.Announce(StatsChanged{Stats: statsFor(g.state.Taken)})
}

func (g *Growth) SaveState() ([]byte, error) { return script.Encode(g.state) }

func (g *Growth) LoadState(data []byte) error { return script.Decode(data, &g.state) }
