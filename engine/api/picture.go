package api

// Picture is something that a system lets the player see. It is seen as a Sprite on a new
// child of Under would be, but it is no entity: it cannot be clicked, found or saved. A system
// returns a list of them from Pictures. Those of a layer are drawn after all entities of that
// layer, the last one on top.
type Picture struct {
	// Under is what the picture moves with, and what it is hidden and tinted with. If it is
	// empty, that is the scene, and if it is gone, the picture is not seen.
	Under EntityRef
	// Position is as a child of Under has it. Under a DepthSort, it also says what the picture
	// is in front of.
	Position Vec2
	Offset   Vec2    // moves only what is seen
	Rotation float64 // degrees, clockwise
	Size     Vec2    // in units; zero for that of the image
	Sprite   Sprite  // empty for a plain rectangle, which needs a Size
	Tint     Color   // white shows the image as it is, and an empty one shows nothing
	Glow     bool    // it adds light instead of covering what is behind it
	Layer    int     // added to that of Under
}

// Picture3D is a Picture in the 3D world, which is always turned to the camera. What is in front
// of it hides it. It takes no light and throws no shadow. A system returns a list of them from
// Pictures3D.
type Picture3D struct {
	Under    EntityRef // a 3D entity, or empty for the scene
	Position Vec3      // as a 3D child of Under has it
	Offset   Vec2      // as the camera sees it, with Y down; moves only what is seen
	// Along is a direction in the world that the right side of the picture points in, as the
	// camera sees it. If it is zero, the picture is upright.
	Along    Vec3
	Rotation float64 // degrees, clockwise, from there
	Size     Vec2    // in units; zero for that of the image
	Sprite   Sprite  // empty for a plain rectangle, which needs a Size
	Tint     Color   // white shows the image as it is, and an empty one shows nothing
	Glow     bool    // it adds light instead of covering what is behind it
	Layer    int     // added to that of Under
}
