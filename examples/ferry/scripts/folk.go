package scripts

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Folk{Notice: 9} })
}

// Folk is somebody on a jetty: who waits for the boat, or who has just got off.
type Folk struct {
	Notice float64 // how close the boat is when it waves
	Hop    script.SoundRef
	Arrive script.SoundRef

	Trip  script.Ref[Trip]
	Waits bool
}

// waitingAt is the group of all who wait on an isle.
func waitingAt(isle string) string { return "waiting-" + isle }

// waiting is the group of all who wait anywhere.
const waiting = "waiting"

func (f *Folk) ScriptName() string { return "Folk" }

func (f *Folk) Handlers() []script.Handler {
	return []script.Handler{script.On(f.Come), script.On(f.Board), script.On(f.Land)}
}

func (f *Folk) Update(ctx script.Context, dt float64) {
	if !f.Waits {
		return
	}
	boat, ok := ctx.Find("Boat")
	if ok && flat(placeOf(ctx, boat)).Distance(flat(placeOf(ctx, ctx))) < f.Notice {
		f.show(ctx, "wave")
	} else {
		f.show(ctx, "stand")
	}
}

func (f *Folk) show(ctx script.Context, animation string) {
	trip, _ := f.Trip.Get()
	if body, ok := ctx.Child("Body"); ok {
		dress(body, trip.Look, animation)
	}
}

// dress gives a picture the look of somebody, who does something.
func dress(body script.Entity, look int, animation string) {
	sprite, _ := script.Get[script.Sprite](body)
	sprite.Direction = look
	sprite.Play(animation)
	script.Set(body, sprite)
}

// spot returns a place on the jetty of an isle, counted from its end.
func spot(ctx script.Context, key string, back float64) script.Vec3 {
	for _, e := range ctx.Group("isle") {
		if keyOf(e) == key {
			from, to := jetty(ctx, e)
			return up(to.Mix(from, back/long), 0.45)
		}
	}
	return script.Vec3{}
}

func (f *Folk) Come(ctx script.Context, come Come) {
	f.Trip, f.Waits = come.Trip, true
	trip, _ := f.Trip.Get()
	from := trip.From.String()
	put(ctx, spot(ctx, from, 0.4+1.1*float64(len(ctx.Group(waitingAt(from))))))
	ctx.JoinGroup(waiting)
	ctx.JoinGroup(waitingAt(from))
	if bubble, ok := ctx.Child("Bubble"); ok {
		sprite, _ := script.Get[script.Sprite](bubble)
		sprite.Frame = iconOf(f.Trip)
		script.Set(bubble, sprite)
		bubble.SetHidden(false)
	}
	f.show(ctx, "stand")
}

func (f *Folk) Board(ctx script.Context, asked GoOnBoard) {
	trip, _ := f.Trip.Get()
	f.Waits = false
	ctx.LeaveGroup(waiting)
	ctx.LeaveGroup(waitingAt(trip.From.String()))
	if bubble, ok := ctx.Child("Bubble"); ok {
		bubble.SetHidden(true)
	}
	f.show(ctx, "stand")
	f.hop(ctx, func(ctx script.Context) script.Vec3 {
		if boat, ok := ctx.Find("Boat"); ok {
			return placeOf(ctx, boat).Add(script.Vec3{Y: 0.5})
		}
		return placeOf(ctx, ctx)
	}, func(ctx script.Context) {
		ctx.Announce(Boarded{Trip: f.Trip})
		ctx.Destroy(ctx.Ref())
	})
}

// Land gets off the boat, and walks away over the jetty.
func (f *Folk) Land(ctx script.Context, asked GoAshore) {
	f.Trip = asked.Trip
	trip, _ := f.Trip.Get()
	f.show(ctx, "stand")
	to, home := spot(ctx, trip.To.String(), 1), spot(ctx, trip.To.String(), 4.5)
	f.hop(ctx, func(ctx script.Context) script.Vec3 { return to }, func(ctx script.Context) {
		ctx.Announce(Landed{})
		ctx.Play(f.Arrive)
		f.show(ctx, "wave")
		ctx.Animate("home", 2.2, script.EaseIn, func(ctx script.Context, t float64) {
			put(ctx, to.Mix(home, t))
			ctx.SetTint(script.Color{R: 1, G: 1, B: 1, A: script.Clamp(4*(1-t), 0, 1)})
			if t == 1 {
				ctx.Destroy(ctx.Ref())
			}
		})
	})
}

// hop jumps to a place that can move meanwhile.
func (f *Folk) hop(ctx script.Context, to func(ctx script.Context) script.Vec3, then func(ctx script.Context)) {
	from := placeOf(ctx, ctx)
	ctx.Play(f.Hop)
	ctx.Animate("hop", 0.45, script.Linear, func(ctx script.Context, t float64) {
		at := from.Mix(to(ctx), t)
		at.Y += 1.2 * math.Sin(math.Pi*t)
		put(ctx, at)
		if t == 1 {
			then(ctx)
		}
	})
}
