package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Patrol{Distance: 6, Speed: 1.5} })
}

// Patrol moves its entity to the right and back again.
type Patrol struct {
	Distance float64
	Speed    float64

	state patrolState
}

type patrolState struct {
	Gone float64 // how far it is from where it began
	Back bool
}

func (p *Patrol) ScriptName() string { return "LooksPatrol" }

func (p *Patrol) Update(ctx script.Context, dt float64) {
	step := p.Speed * dt
	if p.state.Back {
		step = -step
	}
	p.state.Gone += step
	at := ctx.Position()
	at.X += step
	ctx.SetPosition(at)
	if p.state.Gone >= p.Distance {
		p.state.Back = true
	} else if p.state.Gone <= 0 {
		p.state.Back = false
	}
}

func (p *Patrol) SaveState() ([]byte, error) { return script.Encode(p.state) }

func (p *Patrol) LoadState(data []byte) error { return script.Decode(data, &p.state) }
