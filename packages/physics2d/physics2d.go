// Package physics2d moves things, notices what touches, and stops things from getting into each
// other. A game loads it in Host:
//
//	script.NewHost(physics2d.New(physics2d.Settings{Gravity: 900, Meter: 32}))
//
// There are three kinds of things:
//
//   - Fixed ones never move, such as ground and walls. They have only a Collider or Tiles.
//   - Free ones are moved by physics, such as a crate. They have a Body.
//   - Steered ones are moved by scripts, and nothing pushes them, such as a lift or a hero.
//     Their Body has Steered on.
//
// Positions, sizes and speeds are in the units of the game. Those of an entity with a parent
// count from the parent, as its Position does.
package physics2d

import (
	"fmt"
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/icon"
	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.RegisterComponent(func() Collider {
		return Collider{Shape: ShapeBox, Size: script.Vec2{X: 16, Y: 16}, Friction: 0.6}
	}, script.WithIcon(icon.BrickWall))
	script.RegisterComponent(func() Body { return Body{Weight: 1, Gravity: 1} }, script.WithIcon(icon.Weight))
	script.RegisterComponent(func() Tiles { return Tiles{} }, script.WithIcon(icon.Blocks))
	script.Compile(
		New, SetGravity, Velocity, SetVelocity, Push, Walk, OnGround, Touching, Near, InTiles, Ray,
		Settings{}, Collider{}, Body{}, Tiles{}, Shape(""), Hit{}, RayHit{}, Touched{}, Parted{},
	)
}

// Settings are for the whole game.
type Settings struct {
	// Gravity makes things fall, in units per second per second. In a game that is seen from
	// above, it is 0.
	Gravity float64
	// Meter is how many units make a meter: about 32 if a unit is a pixel, and 1 if it is a
	// tile. Physics works best when most things are between 0.1 and 10 meters large.
	Meter float64
}

// Shape is the form of a Collider.
type Shape string

// The shapes that there are.
const (
	ShapeBox    Shape = "box"
	ShapeCircle Shape = "circle"
)

// Choices are for the editor.
func (Shape) Choices() []string { return []string{string(ShapeBox), string(ShapeCircle)} }

// Collider makes the entity something that others bump into or notice, such as a wall or a coin.
// It belongs to the closest Body, on its entity or on a parent. Without one, it never moves.
type Collider struct {
	Shape  Shape
	Size   script.Vec2 `above:"0" gizmo:"size" around:"Offset"` // from side to side, in units; a circle uses only X
	Offset script.Vec2 `gizmo:"point"`                          // how far the middle of the collider is from the entity, in units
	Sensor bool        // it notices what touches it, but stops nothing: a coin, a goal
	Ledge  bool        // it stops only what comes from above
	// Through lets all with the same number go through each other, without noticing: a hero and
	// what she throws. With 0, it goes through nothing.
	Through  int     `least:"0"`
	Bounce   float64 `least:"0" most:"1"` // how much of its speed is left after it hits something: 0 none, 1 all
	Friction float64 `least:"0"`          // how hard it is for things to slide along it: 0 is like ice
}

// Body lets the entity move among things that it can bump into: it falls and is pushed, or a
// script steers it. The Collider on the entity or its children is the form that it has.
type Body struct {
	Steered  bool        // only scripts move it: nothing pushes it, and it does not fall
	Velocity script.Vec2 // how fast it moves, in units per second
	Spin     float64     // how fast it turns, in degrees per second, clockwise
	Upright  bool        // it never turns, whatever hits it
	Weight   float64     `above:"0"` // how hard it is to push; heavy things do not fall faster
	Gravity  float64     // how much it falls: 1 as the game says, 0 not at all, below 0 upwards
	Drag     float64     `least:"0"` // how much the air slows it down; with 0 it does not
}

// Tiles makes the Tilemap of its entity solid, for ground and walls. Solid and Ledge are groups
// of tiles.
type Tiles struct {
	Solid script.TileGroupRef `optional:"true"` // nothing gets into the tiles of this group
	Ledge script.TileGroupRef `optional:"true"` // the tiles of this group stop only what comes from above
	// Nothing gets out of the map on this side.
	Left, Right, Top, Bottom bool
}

// Touched goes to the scripts of both when two things meet: those on the entity of the
// Collider, and those on that of its Body.
type Touched struct {
	Other script.EntityRef // the one with the other Collider
	Way   script.Vec2      // from the other to this one, of length 1; zero if one is a sensor
	Speed float64          // how fast they met, in units per second
}

// Parted goes to both when they no longer touch, also when the other is gone.
type Parted struct{ Other script.EntityRef }

// Hit is what Walk ran into, by the side of what walked.
type Hit struct {
	Left, Right, Top, Bottom bool
	On                       script.Entity // what it stands on, or nil
}

// RayHit is what a Ray met first.
type RayHit struct {
	Entity script.Entity
	At     script.Vec2
	Normal script.Vec2 // which way the side that was hit faces, of length 1
}

// New returns what a game gives to script.NewHost.
func New(settings Settings) script.Loader {
	if !(settings.Meter > 0) || math.IsInf(settings.Meter, 1) {
		panic(fmt.Sprintf("physics2d: Settings.Meter must be more than 0, not %v", settings.Meter))
	}
	check("the Gravity of the Settings", settings.Gravity)
	return script.NewLoader(func() *World { return newWorld(settings) })
}

// SetGravity changes the gravity of the game.
func SetGravity(in script.InGame, gravity float64) {
	check("gravity", gravity)
	script.Loaded[*World](in).setGravity(gravity)
}

// Velocity returns the velocity of a Body. That of a steered body is what it goes by itself,
// without the moves of scripts.
func Velocity(of script.Subject) script.Vec2 {
	script.Loaded[*World](of)
	_, body := bodyOf(of, "Velocity")
	return body.Velocity
}

// SetVelocity changes the velocity of a Body.
func SetVelocity(of script.Subject, velocity script.Vec2) {
	script.Loaded[*World](of)
	checkVector("the velocity", velocity)
	e, body := bodyOf(of, "SetVelocity")
	body.Velocity = velocity
	script.Set(e, body)
}

// Push changes the velocity of a Body at once, by less if it is heavy. For a steady push, give
// by.Mul(dt) in every update. Nothing pushes what is steered.
func Push(on script.Subject, by script.Vec2) {
	script.Loaded[*World](on)
	checkVector("the push", by)
	if e, body := bodyOf(on, "Push"); !body.Steered {
		body.Velocity = body.Velocity.Add(by.Mul(1 / body.Weight))
		script.Set(e, body)
	}
}

// Walk moves a steered body until something stops it: first sideways and then up or down, so
// that it slides along walls. What it is in already does not stop it. When it stands on
// something steered, such as a lift, it moves along.
func Walk(on script.Subject, by script.Vec2) Hit {
	w := script.Loaded[*World](on)
	checkVector("the way", by)
	e, body := bodyOf(on, "Walk")
	if !body.Steered {
		panic("physics2d: Walk needs a Body with Steered on")
	}
	return w.walk(e, by)
}

// OnGround says if something stands on something else. A steered body does if its last Walk
// went down onto something.
func OnGround(on script.Subject) bool { return script.Loaded[*World](on).onGround(on) }

// Touching returns what touches something now, as in the message Touched.
func Touching(on script.Subject) []script.Entity { return script.Loaded[*World](on).touching(on) }

// Near returns every entity with a Collider that is within a distance of the position of
// something, the closest first. What is part of the same Body does not count.
func Near(on script.Subject, radius float64) []script.Entity {
	check("the distance", radius)
	return script.Loaded[*World](on).near(on, radius)
}

// InTiles says if a Collider of something is in a tile of a group, such as spikes or water.
// The map needs the component Tiles.
func InTiles(on script.Subject, group script.TileGroupRef) bool {
	return script.Loaded[*World](on).inTiles(on, group)
}

// Ray looks from the position of something to another place, and returns the first thing in
// the way that is no sensor.
func Ray(on script.Subject, to script.Vec2) (RayHit, bool) {
	checkVector("the place", to)
	return script.Loaded[*World](on).ray(on, to)
}

// bodyOf returns the Body of something, and its entity. It stops the script that calls a
// function for something without one.
func bodyOf(on script.Subject, function string) (script.Entity, Body) {
	if e, ok := on.Game().Entity(on.Ref()); ok {
		if body, ok := script.Get[Body](e); ok {
			return e, body
		}
	}
	panic(fmt.Sprintf("physics2d: %s needs a Body", function))
}

// check stops the script that gives something that is no number.
func check(what string, number float64) {
	if math.IsNaN(number) || math.IsInf(number, 0) {
		panic(fmt.Sprintf("physics2d: %s is %v", what, number))
	}
}

func checkVector(what string, v script.Vec2) {
	check(what, v.X)
	check(what, v.Y)
}
