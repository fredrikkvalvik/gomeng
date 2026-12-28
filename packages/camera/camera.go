// Package camera helps a script to move a camera. It only calculates: the script
// decides when to call what, and sets the position itself.
//
//	at := camera.Keep(hero.Position(), ctx.View(), camera.AreaOf(tiles))
//	ctx.SetPosition(camera.Snap(at, ctx.View()))
//
// The script on the camera should update after what it follows, or it is always
// one update behind.
package camera

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// Area is a part of the scene between two corners, in units.
type Area struct{ Min, Max script.Vec2 }

// AreaOf returns the area of a tile map whose entity is at 0, 0. It is that of its grid.
// If the map lies on a Projection, use what Entity.Covers returns for it.
func AreaOf(tiles script.Map) Area {
	columns, rows := tiles.Size()
	first, last := tiles.Center(script.Cell{}), tiles.Center(script.Cell{X: columns - 1, Y: rows - 1})
	// From the middle of a cell to its corner is half of the way to the next middle.
	next := tiles.Center(script.Cell{X: 1, Y: 1})
	half := script.Vec2{X: (next.X - first.X) / 2, Y: (next.Y - first.Y) / 2}
	return Area{
		Min: script.Vec2{X: first.X - half.X, Y: first.Y - half.Y},
		Max: script.Vec2{X: last.X + half.X, Y: last.Y + half.Y},
	}
}

// Follow moves from one place towards another: fast when it is far away, and
// slower as it comes closer. A higher haste is there sooner. The way is the same
// at any number of updates per second.
//
// Go on from the place that Follow returned last, not from one that Snap has
// changed. Steps of less than half a pixel would get lost, and the camera would
// stop too early.
func Follow(from, to script.Vec2, haste, dt float64) script.Vec2 {
	return script.MixVec2(from, to, 1-math.Exp(-haste*dt))
}

// Keep returns the closest place where the camera shows nothing outside of the
// area. If the area is smaller than the view, it is in the middle.
func Keep(at script.Vec2, view script.View, area Area) script.Vec2 {
	return script.Vec2{
		X: keep(at.X, view.Size.X/2, area.Min.X, area.Max.X),
		Y: keep(at.Y, view.Size.Y/2, area.Min.Y, area.Max.Y),
	}
}

func keep(at, half, least, most float64) float64 {
	if most-least < 2*half {
		return (least + most) / 2
	}
	return min(max(at, least+half), most-half)
}

// Snap returns the closest place where things that stand still are on whole pixels
// of a SmallScreen. Without it, they tremble against each other when the camera moves
// slowly. In a game without a SmallScreen, that does not happen, and at stays as it is.
func Snap(at script.Vec2, view script.View) script.Vec2 {
	if view.Pixel == 0 {
		return at
	}
	return script.Vec2{X: snap(at.X, view.Size.X/2, view.Pixel), Y: snap(at.Y, view.Size.Y/2, view.Pixel)}
}

// snap puts the edge of the screen on a whole pixel, because the middle is not on
// one if the size is odd.
func snap(at, half, pixel float64) float64 {
	return math.Floor((at-half)/pixel+0.5)*pixel + half
}
