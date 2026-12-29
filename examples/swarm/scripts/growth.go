package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/random"
)

func init() {
	script.Register(func() script.Script { return &Growth{Gain: 1, First: "bolt"} })
}

// offered is how many upgrades there are to choose from.
const offered = 3

// Growth owns the level of the hero and what the player has chosen.
type Growth struct {
	Gain float64 // how many times their worth gems count, to try a run in less time
	Seed int     // as in Swarm
	// First is the weapon that the hero begins with.
	First script.Ref[Weapon]

	state growthState
}

type growthState struct {
	Level    int
	Points   float64 // since the last level
	Taken    taken
	Choosing bool
	Dice     random.Source
}

func (g *Growth) ScriptName() string { return "Growth" }

func (g *Growth) Handlers() []script.Handler {
	return []script.Handler{script.On(g.Collect), script.On(g.Choose)}
}

func (g *Growth) Start(ctx script.Context) {
	g.state = growthState{Level: 1, Taken: taken{Weapons: map[string]int{}, Upgrades: map[string]int{}}, Dice: diceOf(g.Seed, "growth")}
	g.take(ctx, Offer{Weapon: g.First})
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
	all := g.state.Taken.offers()
	var drawn []Offer
	for len(drawn) < offered && len(all) > 0 {
		i := g.state.Dice.Int(len(all))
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
	if chosen.Offer.Weapon == "" && chosen.Offer.Upgrade == "" {
		ctx.Announce(Healed{Health: restHealth})
	} else {
		g.take(ctx, chosen.Offer)
	}
	g.grow(ctx) // there can be points for another one
}

func (g *Growth) take(ctx script.Context, chosen Offer) {
	if key := string(chosen.Weapon); key != "" {
		g.state.Taken.Weapons[key]++
		ctx.Announce(Learned{Weapon: chosen.Weapon, Level: g.state.Taken.Weapons[key]})
	} else {
		g.state.Taken.Upgrades[string(chosen.Upgrade)]++
	}
	ctx.Announce(StatsChanged{Stats: g.state.Taken.stats()})
}

func (g *Growth) SaveState() ([]byte, error) { return script.Encode(g.state) }

func (g *Growth) LoadState(data []byte) error { return script.Decode(data, &g.state) }
