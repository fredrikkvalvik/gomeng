package api

import "math"

// Transform3D puts the entity in the 3D world. Its position, rotation and scale in 2D do
// not count then. It can only move with another entity that is in the 3D world too.
type Transform3D struct {
	Position Vec3 // relative to the parent, if the entity has one
	// Rotation is in degrees around each axis. A larger Y turns to the left, a larger X
	// tilts up what looks along -Z, and a larger Z leans to the left. Y counts after X,
	// and X after Z.
	Rotation Vec3
	Scale    Vec3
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

// Facing says how the picture of a 3D entity is turned: everything that is 2D on it.
// Without one, it is turned as the entity is.
type Facing struct {
	Turn Turn
}

// Turn is what a Facing turns a picture to.
type Turn string

const (
	TurnEntity  Turn = "entity"  // as its entity is turned
	TurnUpright Turn = "upright" // to the camera, but upright: for figures that stand
	TurnCamera  Turn = "camera"  // fully to the camera
	// TurnGround lays it on the ground of its entity, so that the place x, y in 2D is x,
	// 0, y there.
	TurnGround Turn = "ground"
)

// Choices are what a Turn can be.
func (t Turn) Choices() []string {
	return []string{string(TurnEntity), string(TurnUpright), string(TurnCamera), string(TurnGround)}
}

// Shape3D is a simple solid, centred on its 3D entity. Scripts know it as Shape.
type Shape3D struct {
	Form  Form
	Size  Vec3   `least:"0"` // from side to side. A plane is as thin as nothing, whatever its Y is
	Color string // written like that of a Text
}

// Form is what a Shape3D looks like.
type Form string

const (
	FormBox      Form = "box"
	FormBall     Form = "ball"
	FormCylinder Form = "cylinder" // it stands
	FormPlane    Form = "plane"    // it lies on the ground
)

// Choices are what a Form can be.
func (f Form) Choices() []string {
	return []string{string(FormBox), string(FormBall), string(FormCylinder), string(FormPlane)}
}

// Light is the sun: it shines everywhere, along the -Z of its entity. Its place does not
// matter. The first one counts.
type Light struct {
	Color    string
	Strength float64 `least:"0"` // 1 is as bright as the Color says
	Shadows  bool
	Reach    float64 `least:"0"` // how far from the camera there are shadows. The less, the sharper they are
}

// Shading says what light does with the entity, and with everything that moves with it and
// has no Shading of its own. Without one, it takes light and throws a shadow.
type Shading struct {
	Lit    bool // it takes light; or else its colors stay as they are
	Shadow bool // it throws a shadow
}

// Surroundings are what is around everything in 3D. The first one counts.
type Surroundings struct {
	Sky   string // the color behind everything; with some of it see-through, what is there shows
	Light string // the light that comes from all sides
	// Fog hides what is far away. It begins at a distance, and at another nothing else can
	// be seen. There is none if FogEnd is 0.
	Fog      string
	FogStart float64
	FogEnd   float64
}

// Camera3D looks along the -Z of its entity.
type Camera3D struct {
	// Angle is how much it sees from top to bottom, in degrees. With 0 there is no
	// perspective: what is far away is as large as what is close. At 180 there would be no
	// picture.
	Angle  float64 `least:"0" most:"170"`
	Height float64 `above:"0"` // how much it sees from top to bottom without perspective, in metres
	Far    float64 `above:"0"` // how far it sees; without perspective also behind it
	// Screen says that what it sees fills the screen, behind everything that is 2D. The
	// first camera with it does.
	Screen bool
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

// Model shows a 3D model from a glTF file, with its own origin at the entity.
type Model struct {
	File ModelRef `optional:"true"` // path of a .glb or .gltf file in the game's directory

	// Animation is the one that plays. If it is set, File does not count, because it has a
	// model of its own. Without it, the model stands still. Play starts one from its
	// beginning; setting it here keeps the Time.
	Animation ModelAnimationRef `optional:"true"`
	Time      float64           // how long the animation has played, in seconds
	Rate      float64           // how fast it plays: 1 as it was made, 0 not at all
	Once      bool              // it stops at the end, instead of beginning again
}

// Shown returns the file of the model that shows, or none.
func (m *Model) Shown() ModelRef {
	if m.Animation.IsSet() {
		return m.Animation.Model()
	}
	return m.File
}

// Play starts an animation from its beginning, unless the model has it already. To start
// the same one over, set Time to 0.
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

// View3D is a picture of the 3D world, centred on something 2D.
type View3D struct {
	Camera EntityRef `optional:"true"` // whose Camera3D is used; empty for the first that does not fill the screen
	Size   Vec2      `above:"0"`       // in pixels, as that of an image
	// Pixels is how many the picture has from top to bottom. With few of them, 3D looks
	// like pixel art. With 0 it is as sharp as the screen.
	Pixels int  `least:"0" most:"4096"`
	NoSky  bool // what is behind shows where there would be sky
}
