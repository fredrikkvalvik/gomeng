package scripts

import (
	"math/rand/v2"

	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/physics2d"
)

func init() {
	script.Register(func() script.Script { return &Pipeline{Pause: 1.7, Apart: 70} })
	script.Register(func() script.Script { return &Pipes{Speed: 90, End: -30} })
	script.Register(func() script.Script { return &Gap{} })
}

// Pipeline makes pipes where it is, from the first flap to the crash.
type Pipeline struct {
	Template script.TemplateRef // the pipes to make copies of
	Pause    float64            // the time between two pairs of pipes, in seconds
	Apart    float64            // how far up or down from here the pipes can be, in units

	state pipelineState
}

type pipelineState struct{ Stopped bool }

func (p *Pipeline) ScriptName() string { return "Pipeline" }

func (p *Pipeline) Handlers() []script.Handler {
	return []script.Handler{script.On(p.start), script.On(p.next), script.On(p.stop)}
}

func (p *Pipeline) start(ctx script.Context, _ Started) { p.next(ctx, PipesDue{}) }

func (p *Pipeline) next(ctx script.Context, _ PipesDue) {
	if p.state.Stopped {
		return
	}
	ctx.Spawn(p.Template, ctx.Position().Add(script.Vec2{Y: (rand.Float64()*2 - 1) * p.Apart}))
	ctx.After(p.Pause, PipesDue{})
}

func (p *Pipeline) stop(ctx script.Context, _ Crashed) { p.state.Stopped = true }

func (p *Pipeline) SaveState() ([]byte, error)  { return script.Encode(p.state) }
func (p *Pipeline) LoadState(data []byte) error { return script.Decode(data, &p.state) }

// Pipes go to the left until they are out of sight, or the bird has crashed.
type Pipes struct {
	Speed float64 // how fast the pipes go to the left, in units per second
	End   float64 // the pipes are gone when their X is below this
}

func (p *Pipes) ScriptName() string { return "Pipes" }

func (p *Pipes) Handlers() []script.Handler { return []script.Handler{script.On(p.stop)} }

func (p *Pipes) Start(ctx script.Context) { physics2d.SetVelocity(ctx, script.Vec2{X: -p.Speed}) }

func (p *Pipes) Update(ctx script.Context, dt float64) {
	if ctx.Position().X < p.End {
		ctx.Destroy(ctx.Ref())
	}
}

func (p *Pipes) stop(ctx script.Context, _ Crashed) { physics2d.SetVelocity(ctx, script.Vec2{}) }

// Gap is between two pipes. Its Collider is a sensor.
type Gap struct{}

func (g *Gap) ScriptName() string { return "Gap" }

func (g *Gap) Handlers() []script.Handler { return []script.Handler{script.On(g.touch)} }

func (g *Gap) touch(ctx script.Context, _ physics2d.Touched) { ctx.Announce(Passed{}) }
