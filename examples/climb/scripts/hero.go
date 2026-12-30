package scripts

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/physics2d"
)

func init() {
	script.Register(func() script.Script {
		return &Hero{Pace: 6.875, Push: 56.25, Jump: 18.75, Gravity: 50, Fall: 18.75, Late: 0.09, Early: 0.12}
	})
}

// Hero is who the player moves. It runs, jumps, and bumps into the map, and
// tells things that it touches them. They decide what that does.
type Hero struct {
	Pace    float64 // the highest speed on foot, in units per second
	Push    float64 // how fast it gets there, in units per second per second
	Jump    float64 // the speed at the start of a jump
	Gravity float64
	Fall    float64 // the highest speed down
	Late    float64 // seconds after an edge in which it can still jump
	Early   float64 // seconds before landing in which a jump already counts

	JumpSound script.SoundRef
	HurtSound script.SoundRef

	state heroState
}

type heroState struct {
	Speed    script.Vec2
	Air      float64     // seconds since it last stood on something
	Asked    float64     // seconds in which a pressed jump still counts
	Rising   bool        // it goes up by a jump, and the key is still down
	Thrown   bool        // something else threw it up, so the key does not matter
	Home     script.Vec2 // where it comes back
	Here     bool        // it has moved since it came back, so what it touches is here too
	Dead     bool
	Finished bool
}

// touchable is the group of what wants to be told when the hero touches it.
const touchable = "touchable"

func (h *Hero) ScriptName() string { return "Hero" }

func (h *Hero) Handlers() []script.Handler {
	return []script.Handler{
		script.On(h.Suffer), script.On(h.Bounce), script.On(h.Remember), script.On(h.Finish), script.On(h.Return),
		script.On(h.Press),
	}
}

func (h *Hero) Start(ctx script.Context) {
	h.state.Home = ctx.Position()
	h.state.Air = h.Late
}

func (h *Hero) Update(ctx script.Context, dt float64) {
	ground, ok := ctx.Find("Map")
	if !ok {
		return
	}
	tiles, ok := ground.Map()
	if !ok {
		return
	}
	if h.state.Dead {
		h.tumble(ctx, dt)
		return
	}
	h.touch(ctx)
	h.run(ctx, dt)
	h.jump(ctx, dt)
	h.move(ctx, dt)
	h.look(ctx)

	_, rows := tiles.Size()
	if h.inSpikes(ctx) || tiles.CellAt(ctx.Position()).Y > rows {
		h.Suffer(ctx, Hurt{})
	}
}

// inSpikes goes by the heart, which is smaller than what bumps into the map. So a close
// call is not a death.
func (h *Hero) inSpikes(ctx script.Context) bool {
	heart, ok := ctx.Child("Heart")
	return ok && physics2d.InTiles(heart, spikes)
}

// run speeds up and slows down.
func (h *Hero) run(ctx script.Context, dt float64) {
	want := 0.0
	if !h.state.Finished {
		want = ctx.Axis("left", "right") * h.Pace
	}
	if want != 0 {
		face(ctx, math.Copysign(1, want))
	}
	push := h.Push
	if want*h.state.Speed.X <= 0 {
		push *= 1.5 // stopping and turning are quicker than getting going
	}
	h.state.Speed.X = script.Toward(h.state.Speed.X, want, push*dt)
}

// Press remembers for a moment that the player wants to jump.
func (h *Hero) Press(ctx script.Context, pressed script.KeyPressed) {
	if ctx.Speed() > 0 && pressed.Is("jump") {
		h.state.Asked = h.Early
	}
}

func (h *Hero) jump(ctx script.Context, dt float64) {
	h.state.Air += dt
	if h.state.Asked > 0 && h.state.Air <= h.Late && !h.state.Finished {
		h.state.Speed.Y = -h.Jump
		h.state.Asked, h.state.Air = 0, h.Late
		h.state.Rising, h.state.Thrown = true, false
		ctx.Play(h.JumpSound)
	}
	h.state.Asked -= dt
	if h.state.Speed.Y >= 0 || !ctx.Held("jump") {
		h.state.Rising = false
	}
}

// move lets the hero fall and bumps it into the map and the lifts.
func (h *Hero) move(ctx script.Context, dt float64) {
	gravity := h.Gravity
	if h.state.Speed.Y < 0 && !h.state.Rising && !h.state.Thrown {
		gravity *= 3 // the key was let go, so the jump is a small one
	}
	before := h.state.Speed.Y
	h.state.Speed.Y = min(before+gravity*dt, h.Fall)
	fall := (before + h.state.Speed.Y) / 2 * dt // so that a jump is as high at any rate of updates
	hit := physics2d.Walk(ctx, script.Vec2{X: h.state.Speed.X * dt, Y: fall})
	h.state.Here = true
	if hit.Left || hit.Right {
		h.state.Speed.X = 0
	}
	if hit.Top || hit.Bottom {
		h.state.Speed.Y = 0
	}
	if hit.Bottom {
		h.state.Air = 0
	}
}

// look shows what the hero is doing.
func (h *Hero) look(ctx script.Context) {
	switch {
	case h.state.Air > 0 && h.state.Speed.Y < 0:
		show(ctx, "jump")
	case h.state.Air > 0:
		show(ctx, "fall")
	case math.Abs(h.state.Speed.X) > 0.6:
		show(ctx, "run")
	default:
		show(ctx, "stand")
	}
}

// touch tells things that the hero touches them, where it is after its last move.
func (h *Hero) touch(ctx script.Context) {
	if h.state.Finished || !h.state.Here {
		return
	}
	falling := h.state.Speed.Y >= 0
	for _, e := range physics2d.Touching(ctx) {
		if e.InGroup(touchable) {
			onTop := h.state.Speed.Y > 0 && ctx.Position().Y < e.Position().Y-0.25
			ctx.Send(e.ID(), Touched{Hero: ctx.ID(), Falling: falling, OnTop: onTop})
		}
	}
}

func (h *Hero) Suffer(ctx script.Context, hurt Hurt) {
	if h.state.Dead || h.state.Finished {
		return
	}
	h.state.Dead = true
	h.state.Speed = script.Vec2{Y: -12.5}
	show(ctx, "die")
	ctx.Play(h.HurtSound)
	ctx.Announce(HeroDied{})
}

// tumble lets a dead hero fall off the screen, through everything.
func (h *Hero) tumble(ctx script.Context, dt float64) {
	at := ctx.Position()
	at.Y += h.state.Speed.Y * dt
	h.state.Speed.Y += h.Gravity * dt
	ctx.SetPosition(at)
}

func (h *Hero) Bounce(ctx script.Context, bounced Bounced) {
	if h.state.Dead {
		return
	}
	h.state.Speed.Y, h.state.Air = -bounced.Speed, h.Late
	h.state.Rising, h.state.Thrown = false, true
}

func (h *Hero) Remember(ctx script.Context, reached CheckpointReached) { h.state.Home = reached.At }

func (h *Hero) Finish(ctx script.Context, reached GoalReached) { h.state.Finished = true }

func (h *Hero) Return(ctx script.Context, returned HeroReturned) {
	h.state = heroState{Home: h.state.Home, Air: h.Late}
	ctx.SetPosition(h.state.Home)
}

func (h *Hero) SaveState() ([]byte, error) { return script.Encode(h.state) }

func (h *Hero) LoadState(data []byte) error { return script.Decode(data, &h.state) }
