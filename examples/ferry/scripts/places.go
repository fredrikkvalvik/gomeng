package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/view"
)

// Places on the sea are a Vec2 with the X and the Z of the 3D world, because the game is
// flat: height only counts for the eye.

// flat returns the place on the sea below one in the world.
func flat(at script.Vec3) script.Vec2 { return script.Vec2{X: at.X, Y: at.Z} }

// up returns the place that is so high above one on the sea.
func up(at script.Vec2, height float64) script.Vec3 {
	return script.Vec3{X: at.X, Y: height, Z: at.Y}
}

// placeOf returns where an entity is in the world.
func placeOf(ctx script.Context, e script.Entity) script.Vec3 {
	place, _ := script.Get[script.Transform3D](e)
	at, _ := view.Convert3D(ctx, place.Position, e.Ref(), script.EntityRef{})
	return at
}

// onSea returns the place on the sea of what a field points to.
func onSea(ctx script.Context, ref script.EntityRef) script.Vec2 {
	e, ok := ctx.Entity(ref)
	if !ok {
		return script.Vec2{}
	}
	return flat(placeOf(ctx, e))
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
func jetty(ctx script.Context, port Port) (from, to script.Vec2) {
	e, ok := ctx.Entity(port.Jetty)
	if !ok {
		return onSea(ctx, port.Place), onSea(ctx, port.Place)
	}
	// An isle is never turned, so what its jetty goes to is turned as the jetty is.
	place, _ := script.Get[script.Transform3D](e)
	from = flat(placeOf(ctx, e))
	return from, from.Add(flat(place.Front()).Mul(long))
}

// closest returns the place on a line between two others that is closest to a third.
func closest(from, to, at script.Vec2) script.Vec2 {
	way := to.Sub(from)
	square := way.Dot(way)
	if square == 0 {
		return from
	}
	return from.Mix(to, script.Clamp(at.Sub(from).Dot(way)/square, 0, 1))
}
