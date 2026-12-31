package api

// Overlay is something that only who makes the game sees, such as the outlines of all
// colliders. The user of the editor turns it on, and it lies over the picture of the game.
type Overlay struct {
	// Name is what the editor calls it.
	Name string
	// For has the components that it is for, each as a value of its type, such as Collider{}.
	// The editor has a switch for it at each of them, and always shows what it draws About the
	// selected entity. Without any, it is only in the menu.
	For []any
	// Draw draws it once for the whole game. It is called while the overlay is seen, also
	// before the game plays, and cannot change anything.
	Draw func(game Game, lines Lines)
}

// Lines is what an overlay draws with. Lines are equally thin however close the camera is, and
// nothing covers them.
type Lines interface {
	// About says which entity the lines from now on are about. Their places then count from
	// where its Position does. Before the first call, they are places in the scene. It is
	// false if nobody looks at that entity now, so that the overlay can go on with the next one.
	About(e Subject) bool
	// Color changes the color of the lines from now on.
	Color(c Color)

	// Path draws a line through places.
	Path(through ...Vec2)
	// Loop is a Path that ends where it begins.
	Loop(around ...Vec2)
	Circle(middle Vec2, radius float64)

	// These draw in the 3D world. axis is the direction from which one sees the circle round.
	Path3D(through ...Vec3)
	Loop3D(around ...Vec3)
	Circle3D(middle, axis Vec3, radius float64)
}

// OverlayType is an Overlay for the editor.
type OverlayType struct {
	Name       string
	Components []string // the types of components that it is for
	Script     bool     // it is for the script with its name
}

// OnlyDraws is what stops an overlay that wants to change the game.
const OnlyDraws = "an overlay only draws: it cannot change the game"
