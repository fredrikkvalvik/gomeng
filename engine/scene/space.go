package scene

import (
	"errors"
	"fmt"
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// An entity with a Transform3D is in the 3D world, and so is everything that moves with it.
// What is 2D there is flat, on a plane at the place of the closest 3D entity.

// Is3D says if the entity itself has a place in the 3D world.
func (e *Entity) Is3D() bool { return Has[Transform3D](e) }

// Space returns the closest 3D entity, from the entity itself up. It is nil for what is on
// the screen.
func (e *Entity) Space() *Entity {
	for ; e != nil; e = e.parent {
		if e.Is3D() {
			return e
		}
	}
	return nil
}

// World3D returns the matrix from the space of a 3D entity to the 3D world.
func (e *Entity) World3D() Matrix3D {
	m := Unmoved()
	for ; e != nil; e = e.parent {
		m = e.Beside3D().Mul(m)
	}
	return m
}

// Eye is where the editor looks at the 3D world from, whatever the cameras of the scene
// do. It looks at the middle from a distance.
type Eye struct {
	Middle   api.Vec3
	Turn     float64 // around the middle, in degrees; from the front with 0
	Tilt     float64 // how far above the ground, in degrees; from straight above with 90
	Distance float64
}

// Place returns the matrix of a camera that is there.
func (e Eye) Place() Matrix3D {
	return MoveTo(e.Middle).Mul(Turn(api.Vec3{X: -e.Tilt, Y: e.Turn})).Mul(MoveTo(api.Vec3{Z: e.Distance}))
}

// Farthest is how far from its middle an Eye can be, in metres.
const Farthest = 1000

// Seeing returns the eye with everything in a box in view, from the same side.
func (e Eye) Seeing(b Box) Eye {
	return e.SeeingBall(b.Min.Add(b.Max).Mul(0.5), b.Max.Sub(b.Min).Length()/2)
}

// SeeingBall is Seeing for everything that is not farther from a place than radius.
func (e Eye) SeeingBall(middle api.Vec3, radius float64) Eye {
	const away, closest = 2.8, 2 // just more than what shows all of a ball
	e.Middle, e.Distance = middle, min(max(away*radius, closest), Farthest)
	return e
}

// Outline is where the editor shows that something in the 3D world is selected.
type Outline struct {
	Lines  [][]api.Vec2 // around what it shows, on the game's screen
	Seen   bool         // the camera sees where it is
	At     api.Vec2     // where that is on the game's screen
	Middle api.Vec3     // of what it shows, in the world
	Size   float64      // from the middle to the farthest of that
	Plane  Projective   // from pixels relative to the entity to the game's screen, for what is flat
	// Beside goes from the positions that the entity could have in 2D to the game's screen.
	// For one with a Transform3D, those are positions relative to it.
	Beside Projective
	Frame  *Frame // to move it with; nil if it has no Transform3D of its own or cannot be seen
}

// NeedsSpace says if a component is only for entities with a Transform3D. Those are all of
// the engine.
func NeedsSpace(component api.ComponentName) bool {
	c, err := EngineTypes().New(component)
	return err == nil && c.checkSpace(false, false) != nil
}

// Beside3D returns the matrix from the space of a 3D entity to that of its parent.
func (e *Entity) Beside3D() Matrix3D {
	if t := ComponentsOf[Transform3D](e); len(t) > 0 {
		return matrixOf(*t[0])
	}
	return Unmoved()
}

func matrixOf(t Transform3D) Matrix3D {
	return MoveTo(t.Position).Mul(Turn(t.Rotation)).Mul(Stretch(t.Scale))
}

// placed3D returns t changed so that an entity with this parent ends up at world, or close
// to it as with Transform.placed.
func placed3D(t Transform3D, world Matrix3D, parent *Entity) Transform3D {
	local := world
	if parent != nil {
		inverse, ok := parent.World3D().Inverse()
		if !ok {
			return t // the parent is flat, so nothing can be placed in it
		}
		local = inverse.Mul(world)
	}
	at := local.Origin()
	t.Position = api.Vec3{X: tidy(at.X), Y: tidy(at.Y), Z: tidy(at.Z)}
	x, y, z := local.Axis(0), local.Axis(1), local.Axis(2)
	scale := api.Vec3{X: x.Length(), Y: y.Length(), Z: z.Length()}
	if scale.X == 0 || scale.Y == 0 || scale.Z == 0 {
		return t
	}
	if local.Volume() < 0 {
		scale.X = -scale.X
	}
	x, y, z = x.Mul(1/scale.X), y.Mul(1/scale.Y), z.Mul(1/scale.Z)
	// These undo Turn.
	turn := api.Vec3{X: math.Asin(max(-1, min(1, -z.Y)))}
	if math.Abs(z.Y) < 1-1e-9 {
		turn.Y, turn.Z = math.Atan2(z.X, z.Z), math.Atan2(x.Y, y.Y)
	} else {
		turn.Y = math.Atan2(-x.Z, x.X) // looking straight up or down, the two are one
	}
	turn = turn.Mul(180 / math.Pi)
	t.Rotation = api.Vec3{X: tidy(turn.X), Y: tidy(turn.Y), Z: tidy(turn.Z)}
	t.Scale = api.Vec3{X: tidy(scale.X), Y: tidy(scale.Y), Z: tidy(scale.Z)}
	return t
}

// checkSpace says what is wrong with where an entity is: some components only make sense
// in the 3D world, and others only on the screen.
func (e *Entity) checkSpace() error {
	places := len(ComponentsOf[Transform3D](e))
	if places > 1 {
		return fmt.Errorf("entity %s: an entity can only have one Transform3D", e)
	}
	if places == 1 && e.parent != nil && !e.parent.Is3D() {
		return fmt.Errorf("entity %s is in the 3D world, so it cannot move with %s, which is 2D: that needs a Transform3D too", e, e.parent)
	}
	space := e.Space()
	for _, c := range e.Components {
		if err := c.checkSpace(places == 1, space != nil); err != nil {
			return fmt.Errorf("entity %s: %w", e, err)
		}
	}
	return nil
}

func (c *Component) checkSpace(is3D, inSpace bool) error {
	switch c.Data.(type) {
	case *Fixed, *Window, *Menu, *Camera:
		if inSpace {
			return fmt.Errorf("a %s is for what is on the screen, not in the 3D world", c.Type)
		}
	case *Facing, *Shape, *Model, *MeshShape, *Light, *Shading, *Camera3D:
		if !is3D {
			return fmt.Errorf("a %s needs a Transform3D on the same entity", c.Type)
		}
	case *Anchor:
		if is3D {
			return errors.New("an Anchor is for what is on the screen or in something 2D, not for a 3D entity")
		}
	}
	return nil
}

// checkSpaces is checkSpace for some entities, and all that move with them.
func (s *Scene) checkSpaces(entities ...*Entity) error {
	for _, e := range entities {
		family, _ := s.family(e)
		for _, member := range family {
			if err := member.checkSpace(); err != nil {
				return err
			}
		}
	}
	return nil
}
