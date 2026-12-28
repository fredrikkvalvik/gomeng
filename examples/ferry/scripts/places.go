package scripts

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// Places on the sea are a Vec2 with the X and the Z of the 3D world, because the game is
// flat: height only counts for the eye.

// flat returns the place on the sea below one in the world.
func flat(at script.Vec3) script.Vec2 { return script.Vec2{X: at.X, Y: at.Z} }

// up returns the place that is so high above one on the sea.
func up(at script.Vec2, height float64) script.Vec3 {
	return script.Vec3{X: at.X, Y: height, Z: at.Y}
}

func distance(a, b script.Vec2) float64 { return math.Hypot(a.X-b.X, a.Y-b.Y) }

// placeOf returns where an entity is in the world.
func placeOf(ctx script.Context, e script.Entity) script.Vec3 {
	place, _ := script.Get[script.Transform3D](e)
	at, _ := ctx.Convert3D(place.Position, e.ID(), "")
	return at
}

// put moves an entity.
func put(e script.Entity, at script.Vec3) {
	place, _ := script.Get[script.Transform3D](e)
	place.Position = at
	script.Set(e, place)
}

// long is how far a jetty goes, which only its model knows besides this.
const long = 4

// jetty returns where the jetty of an isle begins and ends.
func jetty(ctx script.Context, isle script.Entity) (from, to script.Vec2) {
	e, ok := isle.Child("Jetty")
	if !ok {
		return flat(placeOf(ctx, isle)), flat(placeOf(ctx, isle))
	}
	// An isle is never turned, so what its jetty goes to is turned as the jetty is.
	place, _ := script.Get[script.Transform3D](e)
	from = flat(placeOf(ctx, e))
	way := direction(place.Rotation.Y)
	return from, script.Vec2{X: from.X + long*way.X, Y: from.Y + long*way.Y}
}

// closest returns the place on a line between two others that is closest to a third.
func closest(from, to, at script.Vec2) script.Vec2 {
	way := script.Vec2{X: to.X - from.X, Y: to.Y - from.Y}
	square := way.X*way.X + way.Y*way.Y
	if square == 0 {
		return from
	}
	part := ((at.X-from.X)*way.X + (at.Y-from.Y)*way.Y) / square
	return script.MixVec2(from, to, min(max(part, 0), 1))
}

// limit keeps a number between two others.
func limit(v, least, most float64) float64 { return min(max(v, least), most) }
