package scripts

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script {
		return &Hero{Pace: 110, Push: 900, Jump: 300, Gravity: 800, Fall: 300, Late: 0.09, Early: 0.12}
	})
}

// Hero is who the player moves. It runs, jumps, and bumps into the map, and
// tells things that it touches them. They decide what that does.
type Hero struct {
	Pace    float64 // the highest speed on foot, in pixels per second
	Push    float64 // how fast it gets there, in pixels per second per second
	Jump    float64 // the speed at the start of a jump
	Gravity float64
	Fall    float64 // the highest speed down
	Late    float64 // seconds after an edge in which it can still jump
	Early   float64 // seconds before landing in which a jump already counts

	state heroState
}

type heroState struct {
	Speed    script.Vec2
	Air      float64 // seconds since it last stood on something
	Asked    float64 // seconds in which a pressed jump still counts
	KeyDown  bool    // the key to jump was down in the last update
	Rising   bool    // it goes up by a jump, which ends when the key is let go
	Lift     string  // the ID of the lift it stands on, or empty
	LiftAt   script.Vec2
	Home     script.Vec2 // where it comes back
	Dead     bool
	Finished bool
}

// body is what bumps into the map, and heart what spikes can hurt. The heart is
// smaller, so that a close call is not a death.
var (
	body  = box{Side: 5, Top: 6, Bottom: 8}
	heart = box{Side: 2, Top: 0, Bottom: 2}
)

// thing is a kind of entity that wants to be told when it is touched.
type thing struct {
	Name string
	Box  box
}

var things = []thing{
	{Name: "Coin", Box: box{Side: 7, Top: 7, Bottom: 11}},
	{Name: "Spring", Box: box{Side: 5, Top: 1, Bottom: 8}},
	{Name: "Goblin", Box: box{Side: 5, Top: 4, Bottom: 8}},
	{Name: "Urchin", Box: box{Side: 5, Top: 5, Bottom: 5}},
	{Name: "Checkpoint", Box: box{Side: 6, Top: 24, Bottom: 8}},
	{Name: "Goal", Box: box{Side: 4, Top: 24, Bottom: 8}},
}

// liftBox is the size of a lift.
var liftBox = box{Side: 24, Top: 4, Bottom: 4}

// soft is how far below the top of a lift the feet can be and still land on it.
const soft = 4

func (h *Hero) ScriptName() string { return "ClimbHero" }

func (h *Hero) Handlers() []script.Handler {
	return []script.Handler{
		script.On(h.Suffer), script.On(h.Bounce), script.On(h.Remember), script.On(h.Finish), script.On(h.Return),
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
	at := h.ride(ctx, tiles)
	h.run(ctx, dt)
	h.jump(ctx, dt)
	at = h.move(ctx, tiles, at, dt)
	ctx.SetPosition(at)
	h.look(ctx)

	_, rows := tiles.Size()
	if inSpikes(tiles, heart, at) || tiles.CellAt(at).Y > rows {
		h.Suffer(ctx, Hurt{})
		return
	}
	h.touch(ctx, at)
}

// ride moves the hero along with the lift it stands on. Lifts are before the
// hero in the scene, so they have moved already.
func (h *Hero) ride(ctx script.Context, tiles script.Map) script.Vec2 {
	at := ctx.Position()
	if h.state.Lift == "" {
		return at
	}
	lift, ok := ctx.Entity(h.state.Lift)
	if !ok {
		h.state.Lift = ""
		return at
	}
	now := lift.Position()
	at, _ = across(tiles, body, at, now.X-h.state.LiftAt.X)
	at, _ = along(tiles, body, at, now.Y-h.state.LiftAt.Y)
	h.state.LiftAt = now
	return at
}

// run speeds up and slows down.
func (h *Hero) run(ctx script.Context, dt float64) {
	want := 0.0
	if !h.state.Finished {
		if ctx.KeyHeld(script.KeyLeft) || ctx.KeyHeld("A") {
			want -= h.Pace
		}
		if ctx.KeyHeld(script.KeyRight) || ctx.KeyHeld("D") {
			want += h.Pace
		}
	}
	if want != 0 {
		face(ctx, math.Copysign(1, want))
	}
	push := h.Push
	if want*h.state.Speed.X <= 0 {
		push *= 1.5 // stopping and turning are quicker than getting going
	}
	change := want - h.state.Speed.X
	h.state.Speed.X += min(max(change, -push*dt), push*dt)
}

// jump asks for the keys itself. KeyPressed arrives after the update, so the
// hero would leave the ground one update later.
func (h *Hero) jump(ctx script.Context, dt float64) {
	down := ctx.KeyHeld(script.KeySpace) || ctx.KeyHeld(script.KeyUp) || ctx.KeyHeld("W")
	if down && !h.state.KeyDown {
		h.state.Asked = h.Early
	} else {
		h.state.Asked -= dt
	}
	h.state.KeyDown = down
	h.state.Air += dt
	if h.state.Asked > 0 && h.state.Air <= h.Late && !h.state.Finished {
		h.state.Speed.Y = -h.Jump
		h.state.Asked, h.state.Air, h.state.Lift = 0, h.Late, ""
		h.state.Rising = true
		ctx.Play("assets/jump.wav")
	}
	if h.state.Speed.Y >= 0 {
		h.state.Rising = false
	}
}

// move lets the hero fall and bumps it into the map and the lifts.
func (h *Hero) move(ctx script.Context, tiles script.Map, at script.Vec2, dt float64) script.Vec2 {
	at, hit := across(tiles, body, at, h.state.Speed.X*dt)
	if hit {
		h.state.Speed.X = 0
	}
	gravity := h.Gravity
	if h.state.Rising && !h.state.KeyDown {
		gravity *= 3 // the key was let go, so the jump is a small one
	}
	before := h.state.Speed.Y
	h.state.Speed.Y = min(before+gravity*dt, h.Fall)
	fall := (before + h.state.Speed.Y) / 2 * dt // so that a jump is as high at any rate of updates
	from := at.Y
	at, hit = along(tiles, body, at, fall)
	if hit && fall < 0 {
		h.state.Speed.Y = 0
		return at
	}
	h.state.Lift = ""
	if h.state.Speed.Y < 0 {
		return at
	}
	for _, lift := range ctx.FindAll("Lift") {
		there := lift.Position()
		top := there.Y - liftBox.Top - body.Bottom
		if math.Abs(at.X-there.X) < liftBox.Side+body.Side && from <= top+soft && at.Y >= top {
			at.Y, hit = top, true
			h.state.Lift, h.state.LiftAt = lift.ID(), there
		}
	}
	if hit {
		h.state.Speed.Y, h.state.Air = 0, 0
	}
	return at
}

// look shows what the hero is doing.
func (h *Hero) look(ctx script.Context) {
	switch {
	case h.state.Air > 0 && h.state.Speed.Y < 0:
		show(ctx, 6, 1, 0)
	case h.state.Air > 0:
		show(ctx, 7, 1, 0)
	case math.Abs(h.state.Speed.X) > 10:
		show(ctx, 2, 4, 12)
	default:
		show(ctx, 0, 2, 2)
	}
}

// touch tells things that the hero touches them.
func (h *Hero) touch(ctx script.Context, at script.Vec2) {
	if h.state.Finished {
		return
	}
	falling := h.state.Speed.Y >= 0
	for _, kind := range things {
		for _, e := range ctx.FindAll(kind.Name) {
			there := e.Position()
			if body.touches(at, kind.Box, there) {
				onTop := h.state.Speed.Y > 0 && at.Y < there.Y-4
				ctx.Send(e.ID(), Touched{Hero: ctx.ID(), Falling: falling, OnTop: onTop})
			}
		}
	}
}

func (h *Hero) Suffer(ctx script.Context, hurt Hurt) {
	if h.state.Dead || h.state.Finished {
		return
	}
	h.state.Dead, h.state.Lift = true, ""
	h.state.Speed = script.Vec2{Y: -200}
	show(ctx, 8, 1, 0)
	ctx.Play("assets/hurt.wav")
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
	h.state.Lift, h.state.Rising = "", false
}

func (h *Hero) Remember(ctx script.Context, reached CheckpointReached) { h.state.Home = reached.At }

func (h *Hero) Finish(ctx script.Context, reached GoalReached) { h.state.Finished = true }

func (h *Hero) Return(ctx script.Context, returned HeroReturned) {
	h.state = heroState{Home: h.state.Home, KeyDown: h.state.KeyDown, Air: h.Late}
	ctx.SetPosition(h.state.Home)
}

func (h *Hero) SaveState() ([]byte, error) { return script.Encode(h.state) }

func (h *Hero) LoadState(data []byte) error { return script.Decode(data, &h.state) }
