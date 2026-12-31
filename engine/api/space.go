package api

import "math"

// Transform3D places the entity in the 3D world. The Position, Rotation and Scale of its 2D
// Transform are then ignored. If it has a parent, the parent needs a Transform3D too.
type Transform3D struct {
	Position Vec3 // X to the right, Y up and Z to the front, from the parent if there is one; in meters
	// Rotation is the turn around each axis, in degrees. A larger X tilts a camera up, a
	// larger Y turns to the left, and a larger Z leans to the left. Z is applied first, then
	// X, then Y.
	Rotation Vec3
	Scale    Vec3 // the size along each axis; 1 is the original size, 2 is twice as large, below 0 is mirrored
}

// LookAt turns a camera or a light towards a place, counted like its Position.
func (t *Transform3D) LookAt(place Vec3) {
	way := place.Sub(t.Position)
	if way.Length() == 0 {
		return
	}
	flat := math.Hypot(way.X, way.Z)
	t.Rotation = Vec3{X: degrees(math.Atan2(way.Y, flat))}
	if flat > 0 {
		t.Rotation.Y = degrees(math.Atan2(-way.X, -way.Z))
	}
}

// TurnTo turns the front of a model towards a place, counted like its Position. It stays
// upright. The front of a model looks along Z, but a camera and a light look along -Z.
func (t *Transform3D) TurnTo(place Vec3) {
	if way := place.Sub(t.Position); way.X != 0 || way.Z != 0 {
		t.Rotation = Vec3{Y: degrees(math.Atan2(way.X, way.Z))}
	}
}

// Front returns the way a model looks, with a length of 1, as TurnTo sets it. A camera and
// a light look the other way: that is Front().Mul(-1).
func (t Transform3D) Front() Vec3 {
	up, flat := math.Sincos(radians(-t.Rotation.X))
	x, z := math.Sincos(radians(t.Rotation.Y))
	return Vec3{x * flat, up, z * flat}
}

// Facing turns 2D images and text on a 3D entity to the camera, or lays them on the ground.
// Without it, they turn with the entity.
type Facing struct {
	// Turn is how images and text are turned. With entity they turn with the entity, with
	// upright they face the camera but stay upright, with camera they face it fully, and with
	// ground they lie flat.
	Turn Turn
}

// Turn is how a Facing turns 2D images and text.
type Turn string

const (
	TurnEntity  Turn = "entity"  // with the entity
	TurnUpright Turn = "upright" // to the camera, but still upright, such as a standing figure
	TurnCamera  Turn = "camera"  // fully to the camera
	// TurnGround lays them flat on the ground of the entity. The 2D position x, y is then at
	// x, 0, y in 3D.
	TurnGround Turn = "ground"
)

// Choices are what a Turn can be.
func (t Turn) Choices() []string {
	return []string{string(TurnEntity), string(TurnUpright), string(TurnCamera), string(TurnGround)}
}

// Shape3D shows a box, a ball, a cylinder or a plane, centered on the entity.
type Shape3D struct {
	Form  Form     // the kind of shape; a cylinder stands upright, and a plane lies flat
	Size  Vec3     `least:"0"` // width, height and depth, in meters; a plane ignores the height
	Color HexColor // the color of the shape; if it is empty, the shape is not shown
}

// Form is the kind of shape that a Shape3D shows.
type Form string

const (
	FormBox      Form = "box"
	FormBall     Form = "ball"
	FormCylinder Form = "cylinder" // stands upright
	FormPlane    Form = "plane"    // lies flat
)

// Choices are what a Form can be.
func (f Form) Choices() []string {
	return []string{string(FormBox), string(FormBall), string(FormCylinder), string(FormPlane)}
}

// Light shines on the whole 3D world from one direction, like the sun, and casts shadows. It
// shines along the -Z axis of the entity, and its Position does not matter. If there are
// several, the first visible one is used.
type Light struct {
	Color    HexColor // the color of the light
	Strength float64  `least:"0"` // how bright the light is; 1 is as bright as the Color, 0 is no light
	Shadows  bool     // the light casts shadows
	Reach    float64  `least:"0"` // how far from the camera there are shadows, in meters; a smaller distance makes them sharper
}

// Shading sets whether a 3D entity and its children take light and cast shadows. A child can
// have a Shading of its own. Without any, both are on.
type Shading struct {
	Lit    bool // light and shadows fall on the entity; turn it off to always show its own colors
	Shadow bool // the entity casts a shadow
}

// Surroundings sets the sky, the light from all sides and the fog of the 3D world. If there
// are several, the first visible one is used.
type Surroundings struct {
	Sky      HexColor // the color of the sky; if it is transparent, a View3D shows the 2D entities behind it
	Light    HexColor // the color of the light from all sides, which also falls in the shadows
	Fog      HexColor // the color of the fog, which hides distant objects
	FogStart float64  // the distance from the camera at which the fog begins, in meters
	FogEnd   float64  // the distance from the camera at which the fog hides everything, in meters; 0 for no fog
}

// Camera3D shows the 3D world from the position of the entity. It looks along the -Z axis of
// the entity.
type Camera3D struct {
	// Angle is how much the camera sees from top to bottom, in degrees. With 0 there is no
	// perspective, and distant objects look as large as close ones.
	Angle  float64 `least:"0" most:"170"`
	Height float64 `above:"0"` // how much the camera sees from top to bottom if Angle is 0, in meters
	Far    float64 `above:"0"` // how far the camera sees, in meters; if Angle is 0, also behind it
	Screen bool    // the camera fills the screen, behind everything in 2D; only the first visible one with Screen on does
}

// Ray is a line that begins somewhere and goes on in one direction.
type Ray struct {
	From Vec3
	Way  Vec3 // with a length of 1
}

// At returns the place at a distance from the beginning.
func (r Ray) At(distance float64) Vec3 { return r.From.Add(r.Way.Mul(distance)) }

// Meets returns where the line goes through a plane, given by a place on it and the way it
// looks. That is up for a floor. It is false if they never meet.
func (r Ray) Meets(place, looks Vec3) (at Vec3, ok bool) {
	towards := r.Way.Dot(looks)
	distance := place.Sub(r.From).Dot(looks) / towards
	if towards == 0 || distance < 0 {
		return Vec3{}, false
	}
	return r.At(distance), true
}

// Hit is an entity that a line meets.
type Hit struct {
	Entity   Entity
	Place    Vec3    // where the line meets it first
	Distance float64 // from the beginning of the line
}

// Model shows a 3D model from a glTF file and plays its animations. The origin of the model is
// at the entity.
type Model struct {
	File ModelRef `optional:"true"` // a .glb or .gltf file; ignored if Animation is set

	Animation ModelAnimationRef `optional:"true"` // the animation to play, with the model it belongs to; empty to stand still
	Time      float64           // how far the animation has played, in seconds
	Rate      float64           // how fast the animation plays; 1 is normal, 2 is twice as fast, 0 stands still, below 0 is backward
	Once      bool              // the animation stops at its end; turn it off to repeat
}

// Shown returns the file of the model that shows, or none.
func (m *Model) Shown() ModelRef {
	if m.Animation.IsSet() {
		return m.Animation.Model()
	}
	return m.File
}

// Play starts an animation from its beginning, unless the model has it already. To start
// the same one over, set Time to 0. Setting the field Animation keeps the Time.
func (m *Model) Play(animation ModelAnimationRef) {
	if m.Animation != animation {
		m.Animation, m.Time = animation, 0
	}
}

// Advance plays dt seconds of the animation, which has this length.
func (m *Model) Advance(length, dt float64) {
	m.Time += dt * m.Rate
	switch {
	case !(length > 0):
		m.Time = 0
	case m.Once:
		m.Time = min(max(m.Time, 0), length)
	case m.Time < 0 || m.Time >= length:
		m.Time -= length * math.Floor(m.Time/length)
	}
}

// View3D shows the 3D world in a picture between the 2D entities, centered on the entity.
type View3D struct {
	Camera EntityRef `optional:"true"`       // the entity with the Camera3D to use; empty for the first visible one with Screen off
	Size   Vec2      `above:"0"`             // width and height, in pixels
	Pixels int       `least:"0" most:"4096"` // how many rows of pixels the picture has; few look like pixel art, 0 is as sharp as the screen
	NoSky  bool      // the sky is left out, and the 2D entities behind the picture show there
}
