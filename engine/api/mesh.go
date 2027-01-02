package api

import (
	"fmt"
	"slices"
)

// Mesh is something in 3D that code makes: points, and triangles between them. A MeshShape
// shows it.
type Mesh struct {
	Points []MeshPoint
	// Triangles has three numbers for each triangle, which say where in Points its corners are.
	// As seen from the front, they go counterclockwise.
	Triangles []int
}

// MeshPoint is a corner of triangles in a Mesh. Triangles that share one look like one smooth
// surface. For a hard edge between them, each needs a point of its own.
type MeshPoint struct {
	At     Vec3  // relative to the entity
	Normal Vec3  // where the surface looks, for the light; if it is zero, Show works it out
	Color  Color // if no point of the mesh has one, all are white
	From   Vec2  // the place in the image: 0, 0 is its left top corner, and 1, 1 its right bottom one; outside of that it repeats
}

// Smooth works out the normals of all points, each from the triangles that share it. Use it
// after the points have moved.
func (m *Mesh) Smooth() {
	m.check()
	for i := range m.Points {
		m.Points[i].Normal = Vec3{}
	}
	m.findNormals()
}

// findNormals gives a normal to the points that have none.
func (m *Mesh) findNormals() {
	missing := make([]bool, len(m.Points))
	for i, p := range m.Points {
		missing[i] = p.Normal == Vec3{}
	}
	if !slices.Contains(missing, true) {
		return
	}
	for i := 0; i < len(m.Triangles); i += 3 {
		corners := m.Triangles[i : i+3]
		normal := m.normal(corners)
		for _, c := range corners {
			if missing[c] {
				// It is longer for a larger triangle, which so counts for more.
				m.Points[c].Normal = m.Points[c].Normal.Add(normal)
			}
		}
	}
	for i := range m.Points {
		if missing[i] {
			m.Points[i].Normal = m.Points[i].Normal.Unit()
		}
	}
}

func (m *Mesh) normal(corners []int) Vec3 {
	a, b, c := m.Points[corners[0]].At, m.Points[corners[1]].At, m.Points[corners[2]].At
	return b.Sub(a).Cross(c.Sub(a))
}

// Flat gives every triangle three points of its own, whose normals are where the triangle looks.
// So all edges are hard.
func (m *Mesh) Flat() {
	m.check()
	points, triangles := make([]MeshPoint, 0, len(m.Triangles)), make([]int, 0, len(m.Triangles))
	for i := 0; i < len(m.Triangles); i += 3 {
		corners := m.Triangles[i : i+3]
		normal := m.normal(corners).Unit()
		for _, c := range corners {
			p := m.Points[c]
			p.Normal = normal
			triangles = append(triangles, len(points))
			points = append(points, p)
		}
	}
	m.Points, m.Triangles = points, triangles
}

// Add copies the points and triangles of another mesh into this one, moved by some distance.
func (m *Mesh) Add(other *Mesh, by Vec3) {
	first := len(m.Points)
	points, triangles := slices.Clone(other.Points), slices.Clone(other.Triangles)
	for i := range points {
		points[i].At = points[i].At.Add(by)
	}
	for i := range triangles {
		triangles[i] += first
	}
	m.Points, m.Triangles = append(m.Points, points...), append(m.Triangles, triangles...)
}

// check stops the script if the triangles do not fit the points.
func (m *Mesh) check() {
	if len(m.Triangles)%3 != 0 {
		panic(fmt.Sprintf("the Triangles of a mesh are %d numbers, but each triangle needs three", len(m.Triangles)))
	}
	for i, c := range m.Triangles {
		if c < 0 || c >= len(m.Points) {
			panic(fmt.Sprintf("triangle %d of a mesh has the point %d, but there are %d points", i/3, c, len(m.Points)))
		}
	}
}

// MeshShape shows a Mesh that a script makes. Files do not have the mesh, so nothing is seen
// until a script uses Show.
type MeshShape struct {
	Image     ImageRef `optional:"true"` // a PNG file that covers the mesh, multiplied with its colors; the points say where
	BothSides bool     // the triangles are seen from behind too

	drawn *Mesh // never changes, so that copies can share it
}

// Show sets what is seen to the mesh as it is now. To show a later change, call it again. As
// after every change of a component, give the shape to script.Set.
func (s *MeshShape) Show(mesh *Mesh) {
	mesh.check()
	drawn := &Mesh{slices.Clone(mesh.Points), slices.Clone(mesh.Triangles)}
	drawn.findNormals()
	if !slices.ContainsFunc(drawn.Points, func(p MeshPoint) bool { return p.Color != Color{} }) {
		for i := range drawn.Points {
			drawn.Points[i].Color = Color{1, 1, 1, 1}
		}
	}
	s.drawn = drawn
}

// Mesh returns a copy of what is shown, or nil.
func (s *MeshShape) Mesh() *Mesh {
	if s.drawn == nil {
		return nil
	}
	return &Mesh{slices.Clone(s.drawn.Points), slices.Clone(s.drawn.Triangles)}
}

// Drawn is Mesh for the engine: it is no copy, and must not be changed.
func (s *MeshShape) Drawn() *Mesh { return s.drawn }
