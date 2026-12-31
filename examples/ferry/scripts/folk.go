package scripts

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/sound"
)

func init() {
	script.Register(func() script.Script { return &Folk{Notice: 9} })
}

// Folk is somebody on a jetty: who waits for the boat, or who has just got off.
type Folk struct {
	Notice float64             // how close the boat is when somebody waves, in metres
	Hop    script.SoundRef     // what going on board sounds like
	Arrive script.SoundRef     // what it sounds like when somebody is where they wanted to be
	Body   script.EntityRef    // the entity with the picture of the figure
	Bubble script.EntityRef    // the entity that shows where somebody wants to go
	Stand  script.AnimationRef // what the figure looks like while the boat is far away
	Wave   script.AnimationRef // what the figure looks like while the boat is close

	Trip  script.Ref[Trip] `optional:"true"` // the game sets this when somebody comes
	Waits bool             // the game sets this while somebody waits for the boat
}

func (f *Folk) ScriptName() string { return "Folk" }

func (f *Folk) Handlers() []script.Handler {
	return []script.Handler{script.On(f.Come), script.On(f.Board), script.On(f.Land)}
}

func (f *Folk) Update(ctx script.Context, dt float64) {
	if !f.Waits {
		return
	}
	boat, ok := script.Find[Boat](ctx)
	if ok && flat(placeOf(ctx, boat)).Distance(flat(placeOf(ctx, ctx))) < f.Notice {
		f.show(ctx, f.Wave)
	} else {
		f.show(ctx, f.Stand)
	}
}

func (f *Folk) show(ctx script.Context, animation script.AnimationRef) {
	trip, _ := f.Trip.Get()
	if body, ok := ctx.Entity(f.Body); ok {
		dress(body, trip.Look, animation)
	}
}

// dress gives a picture the look of somebody, who does something.
func dress(body script.Entity, look int, animation script.AnimationRef) {
	sprite, _ := script.Get[script.Sprite](body)
	sprite.Direction = look
	sprite.Play(animation)
	script.Set(body, sprite)
}

// spot returns a place on the jetty of an isle, counted from its end.
func spot(ctx script.Context, port Port, back float64) script.Vec3 {
	from, to := jetty(ctx, port)
	return up(to.Mix(from, back/long), 0.45)
}

func (f *Folk) Come(ctx script.Context, come Come) {
	f.Trip, f.Waits = come.Trip, true
	put(ctx, spot(ctx, come.Port, 0.4+1.1*float64(come.Ahead)))
	frame(ctx, f.Bubble, iconOf(f.Trip))
	if bubble, ok := ctx.Entity(f.Bubble); ok {
		bubble.SetHidden(false)
	}
	f.show(ctx, f.Stand)
}

func (f *Folk) Board(ctx script.Context, asked GoOnBoard) {
	f.Waits = false
	if bubble, ok := ctx.Entity(f.Bubble); ok {
		bubble.SetHidden(true)
	}
	f.show(ctx, f.Stand)
	f.hop(ctx, func(ctx script.Context) script.Vec3 {
		if boat, ok := script.Find[Boat](ctx); ok {
			return placeOf(ctx, boat).Add(script.Vec3{Y: 0.5})
		}
		return placeOf(ctx, ctx)
	}, func(ctx script.Context) {
		ctx.Announce(Boarded{Trip: f.Trip, Who: ctx.Ref()})
		ctx.Destroy(ctx.Ref())
	})
}

// Land gets off the boat, and walks away over the jetty.
func (f *Folk) Land(ctx script.Context, asked GoAshore) {
	f.Trip = asked.Trip
	f.show(ctx, f.Stand)
	to, home := spot(ctx, asked.Port, 1), spot(ctx, asked.Port, 4.5)
	f.hop(ctx, func(ctx script.Context) script.Vec3 { return to }, func(ctx script.Context) {
		ctx.Announce(Landed{})
		sound.Play(ctx, f.Arrive)
		f.show(ctx, f.Wave)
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
	sound.Play(ctx, f.Hop)
	ctx.Animate("hop", 0.45, script.Linear, func(ctx script.Context, t float64) {
		at := from.Mix(to(ctx), t)
		at.Y += 1.2 * math.Sin(math.Pi*t)
		put(ctx, at)
		if t == 1 {
			then(ctx)
		}
	})
}
