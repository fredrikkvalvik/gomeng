package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Tower{} })
}

// lookAgain is how many seconds a tower waits if nobody is in range.
const lookAgain = 0.1

// Tower is what a card builds. It shoots at the first enemy in range, or just
// stands there if it is a wall.
type Tower struct {
	Card string // the name of its card

	state towerState
}

type towerState struct{ Wait float64 } // seconds until it can shoot

func (t *Tower) ScriptName() string { return "DefenseTower" }

func (t *Tower) Handlers() []script.Handler {
	return []script.Handler{script.On(t.Become), script.On(t.Shoot)}
}

// Start is for a tower that a scene begins with.
func (t *Tower) Start(ctx script.Context) {
	if t.Card != "" {
		t.Become(ctx, BeTower{Card: t.Card})
	}
}

func (t *Tower) Become(ctx script.Context, be BeTower) {
	t.Card = be.Card
	show(ctx, cardNamed(t.Card).Look)
}

func (t *Tower) Update(ctx script.Context, dt float64) {
	if t.state.Wait -= dt; t.state.Wait > 0 {
		return
	}
	t.state.Wait = lookAgain
	if card := cardNamed(t.Card); card.Range > 0 {
		ctx.Announce(AimAsked{Who: ctx.ID(), From: ctx.Position(), Range: card.Range})
	}
}

func (t *Tower) Shoot(ctx script.Context, aimed Aimed) {
	ground, ok := ctx.Find("Map")
	if !ok {
		return
	}
	t.state.Wait = cardNamed(t.Card).Pause
	ctx.Play("assets/shot.wav")
	shot := ctx.SpawnUnder(ground.ID(), "shot", ctx.Position())
	ctx.Send(shot, Fly{Card: t.Card, Enemy: aimed.Enemy})
}

func (t *Tower) SaveState() ([]byte, error) { return script.Encode(t.state) }

func (t *Tower) LoadState(data []byte) error { return script.Decode(data, &t.state) }
