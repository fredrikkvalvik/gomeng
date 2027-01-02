package api

// Mesh is something in 3D that code makes of colored triangles, to be seen with a MeshShape.
// It is only what something looks like: what it means is in the data of the game.
type Mesh struct {
	points   []MeshPoint
	corners  []uint32
	finished bool
}

// MeshPoint is a corner of triangles in a Mesh.
type MeshPoint struct {
	At     Vec3
	Normal Vec3 // where the surface looks, for the light
	Color  Color
}

// NewMesh returns a mesh without any triangles.
func NewMesh() *Mesh { return &Mesh{} }

// Triangle adds one between three places, which go counterclockwise as seen from its front. It
// cannot be seen from behind.
func (m *Mesh) Triangle(a, b, c Vec3, color Color) {
	m.add(b.Sub(a).Cross(c.Sub(a)), color, a, b, c)
}

// Box adds a box around a middle, with its width, height and depth.
func (m *Mesh) Box(middle, size Vec3, color Color) {
	x, y, z := Vec3{X: size.X / 2}, Vec3{Y: size.Y / 2}, Vec3{Z: size.Z / 2}
	for _, side := range [][3]Vec3{{x, y, z}, {y, z, x}, {z, x, y}} {
		out, across, up := side[0], side[1], side[2]
		m.side(middle.Add(out), across, up, color)
		m.side(middle.Sub(out), up, across, color)
	}
}

// side adds a rectangle around a middle. As seen from its front, up is to the left of across.
func (m *Mesh) side(middle, across, up Vec3, color Color) {
	low, high := middle.Sub(up), middle.Add(up)
	m.add(across.Cross(up), color, low.Sub(across), low.Add(across), high.Add(across), high.Sub(across))
}

// add makes triangles between places around a flat side, which looks along front. Nothing is
// added if it has no area.
func (m *Mesh) add(front Vec3, color Color, around ...Vec3) {
	m.change()
	length := front.Length()
	if length == 0 {
		return
	}
	first := uint32(len(m.points))
	for _, at := range around {
		m.points = append(m.points, MeshPoint{At: at, Normal: front.Mul(1 / length), Color: color})
	}
	for next := first + 1; next+1 < uint32(len(m.points)); next++ {
		m.corners = append(m.corners, first, next, next+1)
	}
}

// change must be called before anything is added.
func (m *Mesh) change() {
	if m.finished {
		panic("a mesh cannot change after Shape: make a new one")
	}
}

// Shape finishes the mesh and returns the component that shows it, for script.Set. To change
// what is seen, make a new mesh and set that. One mesh can be on many entities.
func (m *Mesh) Shape() MeshShape {
	m.finished = true
	return MeshShape{mesh: m}
}

// MeshShape shows a mesh that a script makes. It is empty until then, because files do not have
// the mesh.
type MeshShape struct{ mesh *Mesh }

// Mesh returns what is shown, or nil.
func (s MeshShape) Mesh() *Mesh { return s.mesh }

// Parts returns the points of a mesh, and three of them for each triangle, counterclockwise as
// seen from the front. They must not be changed.
func (m *Mesh) Parts() (points []MeshPoint, corners []uint32) { return m.points, m.corners }
