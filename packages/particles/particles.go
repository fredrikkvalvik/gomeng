// Package particles shows what is made of many small pictures, such as explosions, smoke and
// sparks, in 2D and in 3D. A game loads it in Host:
//
//	script.NewHost(particles.New())
//
// An Effect is an entry in data/effects.toml. A script has a field for one, and plays it:
//
//	particles.Play(ctx, b.Boom)
//
// The component Emitter makes one go on where its entity is, such as the flame of a torch.
//
// The particles stay behind when what made them moves, and live on when it is gone. They end
// with their scene.
package particles

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.RegisterData("effects", func() Effect { return Effect{Parts: []Part{firstPart(false)}} })
	script.RegisterComponent(func() Emitter { return Emitter{} })
	script.Compile(New, Play, PlayAt, PlayAt3D, Effect{}, Part{}, Turned(""), EffectRef{}, Emitter{})
}

// Effect is what particles look like and what they do.
type Effect struct {
	Parts []Part // what it is made of, such as fire and smoke; in 2D the later ones are in front
	In3D  bool   // it is for the 3D world, where a unit is a metre
	Layer int    // higher ones are in front; it is added to that of the entity
}

// Part is one kind of particles in an Effect.
type Part struct {
	Name string        // only for people
	Look script.Sprite // an image or an animation; empty for a plain rectangle

	Burst int     // how many there are at once at the start
	Rate  float64 // how many more come in a second
	Delay float64 // seconds until those of Rate begin to come
	Time  float64 // seconds that they keep coming; 0 for as long as there is an Emitter
	Life  float64 // seconds that each one is there

	Area   script.Vec3 // the size of the box that they begin in; zero for a point
	Way    script.Vec3 // the direction they go in, turned as the entity is; zero for all directions
	Spread float64     // how many degrees they can be off the Way, to every side

	Speed   float64 // units per second at the start
	Drag    float64 // how fast they lose their speed; 0 for never, and 5 for almost at once
	Gravity float64 // how much faster they fall every second; below 0 they rise

	Turned Turned  // how the picture is turned: upright, any way, or along its flight
	Spin   float64 // degrees that it turns in a second

	Size     script.Vec2  // in units
	Scale    script.Curve // what the Size is multiplied with during the Life; empty for always 1
	Color    string       // at the start, such as #ffcc00, or #ffcc0080 for half see-through; empty for white
	EndColor string       // at the end of the Life; empty for the same Color
	Glow     bool         // it adds light to what is behind it, as fire does
	Vary     float64      // how much less Speed, Life, Size and Spin some have: 0 for all the same, 1 for down to nothing
}

// Turned says how the pictures of particles are turned.
type Turned string

// The ways that there are.
const (
	TurnedUpright Turned = "upright"
	TurnedAny     Turned = "any"    // each one is turned another way
	TurnedFlight  Turned = "flight" // the right side of the picture is in front
)

// Choices are for the editor.
func (Turned) Choices() []string {
	return []string{string(TurnedUpright), string(TurnedAny), string(TurnedFlight)}
}

// firstPart is what a new Effect has, and what the workbench adds, so that there is something to
// see at once.
func firstPart(in3D bool) Part {
	p := Part{
		Name: "sparks", Burst: 30, Life: 1, Speed: 100, Drag: 2, Turned: TurnedAny,
		Size: script.Vec2{X: 6, Y: 6}, Color: "#ffcc00", EndColor: "#ff330000", Glow: true, Vary: 0.7,
	}
	if in3D { // where a unit is a metre
		p.Speed, p.Size = 8, script.Vec2{X: 0.3, Y: 0.3}
	}
	return p
}

// EffectRef is a field for an Effect.
type EffectRef struct{ script.Ref[Effect] }

// Emitter makes an Effect go on where its entity is. While that is hidden, nothing new comes.
type Emitter struct {
	Effect EffectRef // what goes on here
}

// New returns what a game gives to script.NewHost.
func New() script.Loader { return script.NewLoader(func() *Swarm { return newSwarm() }) }

// Play plays an effect once, where the entity is now. A part that would never end is left out:
// one with a Rate and no Time.
func Play(on script.Subject, effect EffectRef) {
	e, there := on.Game().Entity(on.Ref())
	if !there {
		return
	}
	swarmOf(on).play(e, effect, placeOf(e))
}

// PlayAt is Play at another position, which is one that the entity itself could have. turn is
// how far the effect is turned then, in degrees, instead of the Rotation of the entity.
func PlayAt(on script.Subject, effect EffectRef, at script.Vec2, turn float64) {
	e, there := on.Game().Entity(on.Ref())
	if !there {
		return
	}
	swarmOf(on).play(e, effect, placeAt(e, at, turn))
}

// PlayAt3D is Play at another place, which is one that the 3D entity itself could have. way is
// where the front of the effect goes, which is Z in its Parts: away from a wall that was hit,
// for example. If it is zero, the effect is not turned.
func PlayAt3D(on script.Subject, effect EffectRef, at, way script.Vec3) {
	e, there := on.Game().Entity(on.Ref())
	if !there {
		return
	}
	var turned script.Transform3D
	if way.Length() > 0 {
		turned.Rotation.X = -script.Vec2{X: math.Hypot(way.X, way.Z), Y: way.Y}.Angle()
		turned.Rotation.Y = script.Vec2{X: way.Z, Y: way.X}.Angle()
	}
	swarmOf(on).play(e, effect, placeAt3D(e, at, turned.Rotation))
}

func swarmOf(in script.InGame) *Swarm { return script.Loaded[*Swarm](in) }
