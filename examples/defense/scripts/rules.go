package scripts

import (
	"fmt"

	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/random"
	"github.com/fredrikkvalvik/gomeng/packages/saves"
	"github.com/fredrikkvalvik/gomeng/packages/sound"
)

func init() {
	script.Register(func() script.Script { return &Rules{Lives: 10, Most: 3} })
}

// The names of what is stored for the next runs.
const (
	bestWave = "best-wave" // the most waves that were beaten in a run
	wins     = "wins"
)

// phase is what the player does now.
type phase string

const (
	building phase = "building"
	fighting phase = "fighting"
	choosing phase = "choosing"
	over     phase = "over"
)

// Rules owns the lives and the energy, and says how the run goes on. Nothing else
// can change these.
type Rules struct {
	Lives int             // how many lives the player has at the start of a run
	Most  int             // how much energy the player has at the start of a round
	Seed  int             // the same number gives the same run; 0 gives another run every time
	Horn  script.SoundRef // what the start of a wave sounds like

	state rulesState
}

type rulesState struct {
	Lives, Energy int
	Wave          int // counted from 1
	Phase         phase
}

func (r *Rules) ScriptName() string { return "Rules" }

func (r *Rules) Handlers() []script.Handler {
	return []script.Handler{
		script.On(r.Play), script.On(r.Pay), script.On(r.Gain), script.On(r.Tell),
		script.On(r.Fight), script.On(r.Suffer), script.On(r.Reward), script.On(r.GoOn),
	}
}

func (r *Rules) Start(ctx script.Context) {
	seed := r.Seed
	if seed == 0 {
		seed = random.NewSeed()
	}
	r.state.Lives = r.Lives
	ctx.Announce(RunStarted{Seed: seed})
	r.nextRound(ctx)
}

func (r *Rules) nextRound(ctx script.Context) {
	r.state.Wave++
	r.state.Energy = r.Most
	r.state.Phase = building
	ctx.Announce(RoundStarted{Wave: r.state.Wave})
	ctx.Announce(r.status())
}

func (r *Rules) status() StatusChanged {
	return StatusChanged{
		Lives: r.state.Lives, Energy: r.state.Energy, Most: r.Most,
		Wave: r.state.Wave, Waves: len(waves), Building: r.state.Phase == building,
	}
}

func (r *Rules) Tell(ctx script.Context, asked StatusAsked) { ctx.Send(asked.Who, r.status()) }

func (r *Rules) Play(ctx script.Context, asked PlayAsked) {
	if r.state.Phase != building || ctx.Speed() == 0 {
		return
	}
	if card := cardOf(asked.Kind); card.Cost > r.state.Energy {
		ctx.Announce(Refused{Why: fmt.Sprintf("%s costs %d energy, and you have %d", card.Name, card.Cost, r.state.Energy)})
		return
	}
	ctx.Announce(PlaceAsked{Card: asked}) // Played follows if there is room
}

// Pay takes the energy, and then lets the card do what it does.
func (r *Rules) Pay(ctx script.Context, played Played) {
	card := cardOf(played.Card.Kind)
	r.state.Energy -= card.Cost
	ctx.Announce(r.status())
	for _, effect := range card.Effects {
		effect.Play(ctx)
	}
}

func (r *Rules) Gain(ctx script.Context, gained EnergyGained) {
	r.state.Energy += gained.Amount
	ctx.Announce(r.status())
}

func (r *Rules) Fight(ctx script.Context, asked WaveAsked) {
	if r.state.Phase != building || ctx.Speed() == 0 {
		return
	}
	r.state.Phase = fighting
	sound.Play(ctx, r.Horn)
	ctx.Announce(WaveStarted{Wave: r.state.Wave})
	ctx.Announce(r.status())
}

// Suffer takes the lives that an enemy costs.
func (r *Rules) Suffer(ctx script.Context, gone EnemyGone) {
	if gone.Hurts == 0 || r.state.Phase != fighting {
		return
	}
	r.state.Lives = max(r.state.Lives-gone.Hurts, 0)
	if r.state.Lives == 0 {
		r.end(ctx, false)
	}
	ctx.Announce(r.status())
}

func (r *Rules) Reward(ctx script.Context, beaten WaveBeaten) {
	if r.state.Phase != fighting {
		return // the last enemy took the last life
	}
	best := 0
	saves.Recall(ctx, bestWave, &best)
	if r.state.Wave > best {
		saves.Store(ctx, bestWave, r.state.Wave)
	}
	if r.state.Wave == len(waves) {
		won := 0
		saves.Recall(ctx, wins, &won)
		saves.Store(ctx, wins, won+1)
		r.end(ctx, true)
		return
	}
	r.state.Phase = choosing
	ctx.Announce(CardOffered{Wave: r.state.Wave})
}

func (r *Rules) GoOn(ctx script.Context, chosen CardChosen) { r.nextRound(ctx) }

func (r *Rules) end(ctx script.Context, won bool) {
	r.state.Phase = over
	ctx.Announce(RunEnded{Won: won, Wave: r.state.Wave})
}

func (r *Rules) SaveState() ([]byte, error) { return script.Encode(r.state) }

func (r *Rules) LoadState(data []byte) error { return script.Decode(data, &r.state) }
