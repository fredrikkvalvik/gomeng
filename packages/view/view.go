// Package view says what the player sees: what the camera shows, what is at a place, and where
// a place of one entity is for another.
//
//	for _, e := range view.At(ctx, input.Pointer(ctx).Position) {
//		...
//	}
//
// A position is as the entity has it: relative to its parent, or for something Fixed in pixels
// on the screen.
package view

import "github.com/fredrikkvalvik/gomeng/engine/script"

// Shown is the part of the scene that the 2D camera shows now.
func Shown(in script.InGame) script.View { return script.Loaded[script.Screen](in).View() }

// At returns everything that can be seen or touched at a position, the topmost first. The
// position is one that the entity itself could have. The 3D world is behind everything else.
func At(on script.Subject, position script.Vec2) []script.Entity {
	return script.Loaded[script.Screen](on).At(on.Ref(), position)
}

// Convert turns a position as one entity has it into the same place as another has it. The
// entities can have different parents, and one can be Fixed to the screen while the other is
// in the world. An empty reference stands for something without a parent, so that is how to get
// a position in the scene. It returns false if one of them is gone, or if something is flat, so
// that there is no answer.
//
// What is flat in the 3D world has a position as well: on its plane, where the camera sees it.
// There is no answer without a camera, or if it looks past the plane.
func Convert(in script.InGame, position script.Vec2, from, to script.EntityRef) (script.Vec2, bool) {
	return script.Loaded[script.Screen](in).Convert(position, from, to)
}

// Inside turns a position of an entity into the same place as its children have it, and its
// Map. So it says which cell was clicked. It returns false if the entity is flat.
func Inside(on script.Subject, position script.Vec2) (script.Vec2, bool) {
	return script.Loaded[script.Screen](on).Inside(on.Ref(), position)
}

// Convert3D turns a place as one 3D entity has it into the same place as another has it. An
// empty reference stands for something without a parent, so that is how to get a place in the
// world.
func Convert3D(in script.InGame, place script.Vec3, from, to script.EntityRef) (script.Vec3, bool) {
	return script.Loaded[script.Screen](in).Convert3D(place, from, to)
}

// OnScreen returns where a place in the 3D world is on the game's screen, in pixels as for
// something Fixed, but it can be beside the screen. It returns false for what is behind the
// camera, and without a camera that fills the screen.
func OnScreen(in script.InGame, place script.Vec3) (script.Vec2, bool) {
	return script.Loaded[script.Screen](in).OnScreen(place)
}

// Ray returns the line into the 3D world that is seen at a point on the game's screen, in
// pixels as for something Fixed. That of the mouse is in input.Pointer. It returns false
// without a camera that fills the screen.
func Ray(in script.InGame, at script.Vec2) (script.Ray, bool) {
	return script.Loaded[script.Screen](in).Ray(at)
}

// Hits returns everything in the 3D world that a line meets, the closest first. An entity
// counts with what it shows, and with its Area. What is hidden does not count.
func Hits(in script.InGame, ray script.Ray) []script.Hit {
	return script.Loaded[script.Screen](in).Hits(ray)
}
