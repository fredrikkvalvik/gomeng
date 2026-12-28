package scripts

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script {
		return &Boat{Pace: 6.5, Back: 1.8, Push: 4.5, Brake: 6, Turn: 100, Edge: 40, Hearts: 3, Safe: 2}
	})
}

// Boat is what the player steers. It bumps into isles, and breaks on rocks and whales.
type Boat struct {
	Pace   float64 // the highest speed ahead, in metres per second
	Back   float64 // and backwards
	Push   float64 // how fast it gets there, in metres per second per second
	Brake  float64
	Turn   float64 // degrees per second
	Edge   float64 // how far from the middle of the sea it can go
	Hearts int     // how often it can break
	Safe   float64 // seconds after that in which it cannot break again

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

func (b *Boat) Handlers() []script.Handler { return []script.Handler{script.On(b.Stop)} }

// Stop ends what the player can do.
func (b *Boat) Stop(ctx script.Context, over DayOver) { b.state.Over = true }

func (b *Boat) Update(ctx script.Context, dt float64) {
	place, _ := script.Get[script.Transform3D](ctx)
	at, heading := flat(place.Position), place.Rotation.Y
	ahead, side := 0.0, 0.0
	if !b.state.Over {
		ahead, side = steer(ctx, at, heading)
	}

	front := direction(heading)
	speed := b.state.Speed.X*front.X + b.state.Speed.Y*front.Y
	turn := side * b.Turn * limit(math.Abs(speed)/3, 0.3, 1)
	if speed < -0.2 {
		turn = -turn
	}
	heading += turn * dt
	front = direction(heading)
	speed = b.pace(speed, ahead, dt)
	// The water lets the boat slide to its side for a moment, when it has turned.
	slide := (b.state.Speed.X*front.Y - b.state.Speed.Y*front.X) * math.Exp(-3*dt)
	b.state.Speed = script.Vec2{X: front.X*speed + front.Y*slide, Y: front.Y*speed - front.X*slide}
	at.X += b.state.Speed.X * dt
	at.Y += b.state.Speed.Y * dt
	b.state.Safe = max(b.state.Safe-dt, 0)
	at = b.bump(ctx, at)

	place.Position, place.Rotation.Y = up(at, 0), math.Remainder(heading, 360)
	script.Set(ctx, place)
	b.sway(ctx, speed, turn, dt)
	b.foam(ctx, at, front, speed, dt)
	b.moor(ctx, at)
}

// direction returns the way that something looks which is turned so far.
func direction(heading float64) script.Vec2 {
	sin, cos := math.Sincos(heading * math.Pi / 180)
	return script.Vec2{X: sin, Y: cos}
}

// steer returns what the player wants: how much ahead, and how much to the left.
func steer(ctx script.Context, at script.Vec2, heading float64) (ahead, side float64) {
	held := func(keys ...script.Key) float64 {
		for _, key := range keys {
			if ctx.KeyHeld(key) {
				return 1
			}
		}
		return 0
	}
	ahead = held(script.KeyUp, "W") - held(script.KeyDown, "S")
	side = held(script.KeyLeft, "A") - held(script.KeyRight, "D")
	pointer := ctx.Pointer()
	if ahead != 0 || side != 0 || !pointer.Inside || !ctx.KeyHeld(script.MouseLeft) {
		return ahead, side
	}
	// With the mouse, the boat goes to where the pointer is on the water.
	there, ok := pointer.Ray.Meets(script.Vec3{}, script.Vec3{Y: 1})
	if !ok {
		return 0, 0
	}
	to := flat(there)
	off := math.Remainder(math.Atan2(to.X-at.X, to.Y-at.Y)*180/math.Pi-heading, 360)
	ahead = limit((distance(at, to)-1)/4, 0, 1)
	if math.Abs(off) > 60 {
		ahead = min(ahead, 0.35)
	}
	return ahead, limit(off/20, -1, 1)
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
	return speed + limit(want-speed, -change*dt, change*dt)
}

// bump keeps the boat out of everything that is in the way, and returns where it is then.
func (b *Boat) bump(ctx script.Context, at script.Vec2) script.Vec2 {
	for _, e := range ctx.Group("isle") {
		isle, _ := script.Data[Isle](keyOf(e))
		at = b.keepOut(ctx, at, flat(placeOf(ctx, e)), isle.Radius, false)
		from, to := jetty(ctx, e)
		at = b.keepOut(ctx, at, closest(from, to, at), 0.7, false)
	}
	for _, e := range ctx.Group("hard") {
		place, _ := script.Get[script.Transform3D](e)
		at = b.keepOut(ctx, at, flat(place.Position), 1.1*place.Scale.X, true)
	}
	if away := distance(at, script.Vec2{}); away > b.Edge {
		at = script.MixVec2(script.Vec2{}, at, b.Edge/away)
	}
	return at
}

// keepOut moves the boat out of a circle, and takes away the speed that led into it.
func (b *Boat) keepOut(ctx script.Context, at, middle script.Vec2, radius float64, hard bool) script.Vec2 {
	away := distance(at, middle)
	if away >= radius+size || away == 0 {
		return at
	}
	out := script.Vec2{X: (at.X - middle.X) / away, Y: (at.Y - middle.Y) / away}
	into := -(b.state.Speed.X*out.X + b.state.Speed.Y*out.Y)
	if into > 0 {
		b.state.Speed.X += out.X * into * 1.5
		b.state.Speed.Y += out.Y * into * 1.5
		switch {
		case hard && into > 1 && b.state.Safe == 0 && !b.state.Over:
			b.breaks(ctx)
		case into > 1:
			ctx.PlaySound(script.Sound{File: "assets/thud.wav", Volume: min(into/b.Pace, 1), Pitch: 1})
		}
	}
	return script.Vec2{X: middle.X + out.X*(radius+size), Y: middle.Y + out.Y*(radius+size)}
}

// breaks takes a heart.
func (b *Boat) breaks(ctx script.Context) {
	b.state.Lost++
	b.state.Safe = b.Safe
	ctx.Play("assets/crash.wav")
	ctx.Announce(HullChanged{Hearts: b.Hearts - b.state.Lost})
	hull, ok := ctx.Child("Hull")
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
	hull, ok := ctx.Child("Hull")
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
	place.Rotation = script.MixVec3(place.Rotation, lean, 1-math.Exp(-6*dt))
	script.Set(hull, place)
}

// foam leaves a trail on the water.
func (b *Boat) foam(ctx script.Context, at, front script.Vec2, speed, dt float64) {
	b.state.Foam -= dt
	if b.state.Foam > 0 || speed < 1 {
		return
	}
	b.state.Foam = 0.9 / speed
	ctx.Spawn3D("foam", up(script.Vec2{X: at.X - 1.5*front.X, Y: at.Y - 1.5*front.Y}, 0.08))
}

func (b *Boat) moor(ctx script.Context, at script.Vec2) {
	if b.state.Over || math.Hypot(b.state.Speed.X, b.state.Speed.Y) > slow {
		return
	}
	for _, e := range ctx.Group("isle") {
		from, to := jetty(ctx, e)
		if distance(at, closest(from, to, at)) < reach {
			ctx.Send(ctx.ID(), Moored{Isle: keyOf(e)})
			return
		}
	}
}

func (b *Boat) SaveState() ([]byte, error) { return script.Encode(b.state) }

func (b *Boat) LoadState(data []byte) error { return script.Decode(data, &b.state) }
