package scripts

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/input"
	"github.com/fredrikkvalvik/gomeng/packages/sound"
)

func init() {
	script.Register(func() script.Script {
		return &Boat{Pace: 6.5, Back: 1.8, Push: 4.5, Brake: 6, Turn: 100, Edge: 40, Hearts: 3, Safe: 2}
	})
}

// Boat is what the player steers. It bumps into isles, and breaks on rocks and whales.
type Boat struct {
	Pace   float64            // the highest speed ahead, in metres per second
	Back   float64            // the highest speed backwards, in metres per second
	Push   float64            // how fast it gets faster, in metres per second per second
	Brake  float64            // how fast it gets slower while the player steers back, in metres per second per second
	Turn   float64            // how fast it turns at most, in degrees per second
	Edge   float64            // how far from the middle of the sea it can go, in metres
	Hearts int                // how often it can crash until it sinks
	Safe   float64            // how long it cannot crash again after a crash, in seconds
	Foam   script.TemplateRef // what it leaves behind on the water
	Thud   script.SoundRef    // what it sounds like when it touches a shore
	Crash  script.SoundRef    // what it sounds like when it crashes into a rock
	Hull   script.EntityRef   // the entity with the model of the boat

	Ports []Port // the game sets these at the start

	state boatState
}

type boatState struct {
	Speed script.Vec2 // over the sea
	Lost  int         // hearts
	Safe  float64
	Foam  float64 // seconds until the next
	Time  float64
	Over  bool
}

// size is how far the boat reaches, and slow how fast it can be to moor.
const (
	size  = 0.85
	slow  = 1.7
	reach = 2.7 // how far from a jetty that can be
)

func (b *Boat) ScriptName() string { return "Boat" }

func (b *Boat) Start(ctx script.Context) { ctx.Announce(HullChanged{Hearts: b.Hearts - b.state.Lost}) }

func (b *Boat) Handlers() []script.Handler {
	return []script.Handler{script.On(b.Know), script.On(b.Stop)}
}

// Know keeps where the isles are.
func (b *Boat) Know(ctx script.Context, sea SeaKnown) { b.Ports = sea.Ports }

// Stop ends what the player can do.
func (b *Boat) Stop(ctx script.Context, over DayOver) { b.state.Over = true }

func (b *Boat) Update(ctx script.Context, dt float64) {
	place, _ := script.Get[script.Transform3D](ctx)
	at, heading := flat(place.Position), place.Rotation.Y
	ahead, side := 0.0, 0.0
	if !b.state.Over {
		ahead, side = steer(ctx, at, heading)
	}

	front := flat(place.Front())
	speed := b.state.Speed.Dot(front)
	turn := side * b.Turn * script.Clamp(math.Abs(speed)/3, 0.3, 1)
	if speed < -0.2 {
		turn = -turn
	}
	place.Rotation.Y = script.Wrap(heading+turn*dt, -180, 180)
	front = flat(place.Front())
	speed = b.pace(speed, ahead, dt)
	// The water lets the boat slide to its side for a moment, when it has turned.
	beside := front.Rotated(90)
	slide := b.state.Speed.Dot(beside) * math.Exp(-3*dt)
	b.state.Speed = front.Mul(speed).Add(beside.Mul(slide))
	at = at.Add(b.state.Speed.Mul(dt))
	b.state.Safe = max(b.state.Safe-dt, 0)
	at = b.bump(ctx, at)

	place.Position = up(at, 0)
	script.Set(ctx, place)
	b.sway(ctx, speed, turn, dt)
	b.foam(ctx, at, front, speed, dt)
	b.moor(ctx, at)
}

// steer returns what the player wants: how much ahead, and how much to the left.
func steer(ctx script.Context, at script.Vec2, heading float64) (ahead, side float64) {
	ahead, side = input.Axis(ctx, script.ActionDown, script.ActionUp), input.Axis(ctx, script.ActionRight, script.ActionLeft)
	pointer := input.Pointer(ctx)
	if ahead != 0 || side != 0 || !pointer.Inside || !input.KeyHeld(ctx, script.MouseLeft) {
		return ahead, side
	}
	// With the mouse, the boat goes to where the pointer is on the water.
	there, ok := pointer.Ray.Meets(script.Vec3{}, script.Vec3{Y: 1})
	if !ok {
		return 0, 0
	}
	want := script.Transform3D{Position: up(at, 0)}
	want.TurnTo(there)
	off := script.ShortestTurn(heading, want.Rotation.Y)
	ahead = script.Clamp((at.Distance(flat(there))-1)/4, 0, 1)
	if math.Abs(off) > 60 {
		ahead = min(ahead, 0.35)
	}
	return ahead, script.Clamp(off/20, -1, 1)
}

// pace returns the next speed for how much ahead the player wants.
func (b *Boat) pace(speed, ahead, dt float64) float64 {
	want, change := b.Pace*ahead, b.Push
	switch {
	case ahead < 0:
		want = b.Back * ahead
		if speed > 0 {
			change = b.Brake
		}
	case speed > want:
		change = 1.6 // the water stops it slowly
	}
	return script.Toward(speed, want, change*dt)
}

// bump keeps the boat out of everything that is in the way, and returns where it is then.
func (b *Boat) bump(ctx script.Context, at script.Vec2) script.Vec2 {
	for _, port := range b.Ports {
		isle, _ := port.Isle.Get()
		at = b.keepOut(ctx, at, onSea(ctx, port.Place), isle.Radius, false)
		from, to := jetty(ctx, port)
		at = b.keepOut(ctx, at, closest(from, to, at), 0.7, false)
	}
	for e := range script.All[Hard](ctx) {
		place, _ := script.Get[script.Transform3D](e)
		at = b.keepOut(ctx, at, flat(place.Position), 1.1*place.Scale.X, true)
	}
	return at.Limit(b.Edge)
}

// keepOut moves the boat out of a circle, and takes away the speed that led into it.
func (b *Boat) keepOut(ctx script.Context, at, middle script.Vec2, radius float64, hard bool) script.Vec2 {
	away := at.Distance(middle)
	if away >= radius+size || away == 0 {
		return at
	}
	out := at.Sub(middle).Unit()
	into := -b.state.Speed.Dot(out)
	if into > 0 {
		b.state.Speed = b.state.Speed.Add(out.Mul(into * 1.5))
		switch {
		case hard && into > 1 && b.state.Safe == 0 && !b.state.Over:
			b.breaks(ctx)
		case into > 1:
			sound.Start(ctx, sound.Sound{File: b.Thud, Volume: min(into/b.Pace, 1), Pitch: 1})
		}
	}
	return middle.Add(out.Mul(radius + size))
}

// breaks takes a heart.
func (b *Boat) breaks(ctx script.Context) {
	b.state.Lost++
	b.state.Safe = b.Safe
	sound.Play(ctx, b.Crash)
	ctx.Announce(HullChanged{Hearts: b.Hearts - b.state.Lost})
	hull, ok := ctx.Entity(b.Hull)
	if !ok {
		return
	}
	hurt := script.Color{R: 1, G: 0.35, B: 0.3, A: 1}
	ctx.Animate("hurt", b.Safe, script.Linear, func(ctx script.Context, t float64) {
		hull.SetTint(script.White())
		if t < 1 && int(t*10)%2 == 0 {
			hull.SetTint(hurt)
		}
	})
	if b.state.Lost < b.Hearts {
		return
	}
	b.state.Over = true
	ctx.Announce(Sunk{})
	from, _ := script.Get[script.Transform3D](hull)
	ctx.Animate("sink", 2.5, script.EaseIn, func(ctx script.Context, t float64) {
		place := from
		place.Position.Y = from.Position.Y - 2.6*t
		place.Rotation.X = 50 * t
		script.Set(hull, place)
	})
}

// sway moves the hull with the waves, and leans it into a turn.
func (b *Boat) sway(ctx script.Context, speed, turn, dt float64) {
	hull, ok := ctx.Entity(b.Hull)
	if !ok || b.state.Lost >= b.Hearts {
		return
	}
	b.state.Time += dt
	place, _ := script.Get[script.Transform3D](hull)
	place.Position.Y = 0.05 * math.Sin(b.state.Time*2.1)
	lean := script.Vec3{
		X: 1.5*math.Sin(b.state.Time*1.7) + 0.8*speed,
		Z: 2*math.Sin(b.state.Time*1.3) - turn*speed*0.012,
	}
	place.Rotation = place.Rotation.Mix(lean, script.Closer(6, dt))
	script.Set(hull, place)
}

// foam leaves a trail on the water.
func (b *Boat) foam(ctx script.Context, at, front script.Vec2, speed, dt float64) {
	b.state.Foam -= dt
	if b.state.Foam > 0 || speed < 1 {
		return
	}
	b.state.Foam = 0.9 / speed
	ctx.Spawn3D(b.Foam, up(at.Sub(front.Mul(1.5)), 0.08))
}

func (b *Boat) moor(ctx script.Context, at script.Vec2) {
	if b.state.Over || b.state.Speed.Length() > slow {
		return
	}
	for _, port := range b.Ports {
		from, to := jetty(ctx, port)
		if at.Distance(closest(from, to, at)) < reach {
			ctx.Send(ctx.Ref(), Moored{Port: port})
			return
		}
	}
}

func (b *Boat) SaveState() ([]byte, error) { return script.Encode(b.state) }

func (b *Boat) LoadState(data []byte) error { return script.Decode(data, &b.state) }
