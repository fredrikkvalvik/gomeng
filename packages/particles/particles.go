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

	"github.com/fredrikkvalvik/gomeng/engine/icon"
	"github.com/fredrikkvalvik/gomeng/engine/script"
)

const effectTable script.TableName = "effects"

func init() {
	script.RegisterData(effectTable, func() Effect { return Effect{Parts: []Part{firstPart(false)}} })
	script.RegisterComponent(func() Emitter { return Emitter{} }, script.WithIcon(icon.Sparkles))
	script.Compile(New, Play, PlayAt, PlayAt3D, Effect{}, Part{}, FacingAny, EffectRef{}, Emitter{})
}

// Effect is what particles look like and what they do.
type Effect struct {
	Parts []Part // what it is made of, such as fire and smoke; in 2D the later ones are in front
	In3D  bool   // it is for the 3D world, where a unit is a metre
	Layer int    // higher ones are in front; it is added to that of the entity
}

// Part is one kind of particles in an Effect. Its fields are in the order of the workbench, and
// their comments are what a user reads there.
type Part struct {
	Name string // what you call it, such as smoke

	Image        script.Sprite   // the picture of each particle; empty for a plain rectangle
	Size         script.Vec2     `least:"0"` // how wide and high each particle is, in units
	SizeOverLife script.Curve    // how a particle grows or shrinks: 1 is its full Size; empty for always that
	Color        script.HexColor // the color it begins with; empty for white
	EndColor     script.HexColor // the color it has at the end; see-through lets it fade away, and empty keeps the first
	Glow         bool            // adds light to what is behind it, as fire does

	AtOnce    int     `least:"0"` // how many particles come together at the start, as in an explosion
	PerSecond float64 `least:"0"` // how many more come every second, as in a flame
	Lifetime  float64 `least:"0"` // how many seconds each particle can be seen

	Area      script.Vec3 `least:"0"` // how large the box is that they begin in; 0 for a single point
	Direction script.Vec3 // where they fly to; all 0 is to the right, and to the front in 3D
	Spread    float64     `least:"0" most:"180"` // how many degrees they fly beside the Direction: 0 for a straight line, 180 for all around
	Speed     float64     `least:"0"`            // how fast they are at the start, in units per second

	Slowdown float64 `least:"0" most:"10"` // how quickly they lose their speed: 0 for never, 5 for almost at once
	Gravity  float64 // how strongly they are pulled down; below 0 they rise, as smoke does
	Facing   Facing  // how each picture is turned: upright, in any way, or along its flight
	Spin     float64 // how many degrees each picture turns in a second; below 0 is the other way

	Randomness float64 `least:"0" most:"1"` // how different they are in Speed, Lifetime, Size and Spin: 0 for all the same
	StartAfter float64 `least:"0"`          // how many seconds to wait before those of Per Second come
	StopAfter  float64 `least:"0"`          // for how many seconds those of Per Second keep coming; 0 for as long as there is an Emitter
}

// Facing says how the pictures of particles are turned.
type Facing string

// The ways that there are.
const (
	FacingUpright Facing = "upright"
	FacingAny     Facing = "any"    // each one is turned another way
	FacingFlight  Facing = "flight" // the right side of the picture is in front
)

// Choices are for the editor.
func (Facing) Choices() []string {
	return []string{string(FacingUpright), string(FacingAny), string(FacingFlight)}
}

// The colors of a new part. It goes from yellow to a red that cannot be seen.
const (
	firstColor    script.HexColor = "#ffcc00"
	firstEndColor script.HexColor = "#ff330000"
)

// firstPart is what a new Effect has, and what the workbench adds, so that there is something to
// see at once.
func firstPart(in3D bool) Part {
	p := Part{
		Name: "sparks", Size: script.Vec2{X: 6, Y: 6}, Color: firstColor, EndColor: firstEndColor, Glow: true,
		AtOnce: 30, Lifetime: 1, Direction: script.Vec3{Y: -1}, Spread: 180, Speed: 100,
		Slowdown: 2, Facing: FacingAny, Randomness: 0.7,
	}
	if in3D { // where a unit is a metre, and up is the other way
		p.Speed, p.Size, p.Direction = 8, script.Vec2{X: 0.3, Y: 0.3}, script.Vec3{Y: 1}
	}
	return p
}

// EffectRef is a field for an Effect.
type EffectRef struct{ script.Ref[Effect] }

// Emitter shows a particle effect at the entity, such as fire or smoke. No new particles appear
// while the entity is hidden.
type Emitter struct {
	Effect EffectRef // the effect to show; if its In3D is on, the entity needs a Transform3D
}

// New returns what a game gives to script.NewHost.
func New() script.Loader { return script.NewLoader(func() *Swarm { return newSwarm() }) }

// Play plays an effect once, where the entity is now. A part that would never end is left out:
// one with a PerSecond and no StopAfter.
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
