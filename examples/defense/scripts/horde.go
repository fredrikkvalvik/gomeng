package scripts

import (
	"fmt"
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/random"
)

func init() {
	script.Register(func() script.Script { return &Horde{Pause: 1.3} })
}

// Horde is on the map. It sends the enemies of a wave, and knows where each of
// them is, so that it can tell the towers whom to shoot at.
type Horde struct {
	Pause  float64                 // seconds between two enemies
	Boss   script.Ref[EnemyKind]   // only the last wave has it
	Coming []script.Ref[EnemyKind] // the kinds in the next wave; picked at random if there are none

	state hordeState
}

type hordeState struct {
	Dice    random.Source
	Way     []script.Vec2
	Walkers []walker // everybody who has come in this wave
	Gone    int      // how many of them are not there any more
}

// walker is an enemy as the horde sees it.
type walker struct {
	Enemy script.EntityRef
	At    script.Vec2
	Left  float64 // units to the castle
	Gone  bool
}

func (h *Horde) ScriptName() string { return "Horde" }

func (h *Horde) Handlers() []script.Handler {
	return []script.Handler{
		script.On(h.Begin), script.On(h.Plan), script.On(h.Prepare), script.On(h.SetOut), script.On(h.Send),
		script.On(h.Watch), script.On(h.Aim), script.On(h.Burst), script.On(h.Lose),
	}
}

func (h *Horde) Update(ctx script.Context, dt float64) {}

func (h *Horde) Begin(ctx script.Context, started RunStarted) {
	h.state = hordeState{Dice: random.New(started.Seed, "horde")}
}

// Plan decides who comes, so that the player can prepare for it.
func (h *Horde) Plan(ctx script.Context, started RoundStarted) {
	if len(h.Coming) == 0 {
		h.Coming = comers(&h.state.Dice, started.Wave, h.Boss)
	}
	ctx.Announce(Forecast{Words: "Next: " + counted(h.Coming)})
}

func (h *Horde) Prepare(ctx script.Context, started WaveStarted) { ctx.Announce(WayAsked{}) }

func (h *Horde) SetOut(ctx script.Context, found WayFound) {
	h.state.Way, h.state.Walkers, h.state.Gone = found.Way, nil, 0
	ctx.Announce(EnemiesLeft{Count: len(h.Coming)})
	h.Send(ctx, EnemyDue{})
}

// Send lets the next enemy come. Each walks a little beside the others, so that
// they do not hide each other.
func (h *Horde) Send(ctx script.Context, due EnemyDue) {
	number := len(h.state.Walkers)
	beside := script.Vec2{X: float64(h.state.Dice.Int(7)-3) / unitPixels, Y: float64(h.state.Dice.Int(7)-3) / unitPixels}
	var way []script.Vec2
	for _, at := range h.state.Way {
		way = append(way, at.Add(beside))
	}
	start := way[0].Sub(script.Vec2{X: 1})
	kind := h.Coming[number]
	enemy := ctx.SpawnUnder(ctx.Ref(), enemyOf(kind).Template, start)
	ctx.Send(enemy, BeEnemy{Kind: kind, Number: number, Way: way})
	h.state.Walkers = append(h.state.Walkers, walker{Enemy: enemy, At: start, Left: math.MaxFloat64})
	if number+1 < len(h.Coming) { // or it would be due in the next round
		ctx.After(h.Pause, EnemyDue{})
	}
}

func (h *Horde) Watch(ctx script.Context, walked Walked) {
	if walked.Number < len(h.state.Walkers) {
		h.state.Walkers[walked.Number].At = walked.At
		h.state.Walkers[walked.Number].Left = walked.Left
	}
}

// Aim answers with the enemy in range that is closest to the castle.
func (h *Horde) Aim(ctx script.Context, asked AimAsked) {
	var first script.EntityRef
	left := math.Inf(1)
	for _, w := range h.state.Walkers {
		if !w.Gone && w.Left < left && near(w.At, asked.From, asked.Range) {
			first, left = w.Enemy, w.Left
		}
	}
	if first.IsSet() {
		ctx.Send(asked.Who, Aimed{Enemy: first})
	}
}

// Burst hurts everybody in an area.
func (h *Horde) Burst(ctx script.Context, blast Blast) {
	burst := ctx.SpawnUnder(ctx.Ref(), blast.Effect, blast.At)
	ctx.Send(burst, Grow{Radius: blast.Radius, Cold: blast.Hit.Slow > 0})
	for _, w := range h.state.Walkers {
		if !w.Gone && near(w.At, blast.At, blast.Radius) {
			ctx.Send(w.Enemy, blast.Hit)
		}
	}
}

// near says if two places are at most that far apart.
func near(a, b script.Vec2, distance float64) bool {
	x, y := a.X-b.X, a.Y-b.Y
	return x*x+y*y <= distance*distance
}

func (h *Horde) Lose(ctx script.Context, gone EnemyGone) {
	if gone.Number >= len(h.state.Walkers) || h.state.Walkers[gone.Number].Gone {
		return
	}
	h.state.Walkers[gone.Number].Gone = true
	h.state.Gone++
	ctx.Announce(EnemiesLeft{Count: len(h.Coming) - h.state.Gone})
	if h.state.Gone == len(h.Coming) {
		h.Coming, h.state.Walkers = nil, nil
		ctx.Announce(WaveBeaten{})
	}
}

func (h *Horde) SaveState() ([]byte, error) { return script.Encode(h.state) }

func (h *Horde) LoadState(data []byte) error { return script.Decode(data, &h.state) }

// leftWords says how many enemies there still are.
func leftWords(count int) string {
	if count == 1 {
		return "1 enemy left"
	}
	return fmt.Sprintf("%d enemies left", count)
}
