package api

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	moss = Color{G: 1, A: 1}
	up   = Vec3{Y: 1}
)

// roof has two sides of 45 degrees, which share the points of the ridge along Z.
func roof() *Mesh {
	return &Mesh{
		Points: []MeshPoint{
			{At: Vec3{Y: 1}, Color: moss}, {At: Vec3{Y: 1, Z: 1}, Color: moss},
			{At: Vec3{X: -1}, Color: moss}, {At: Vec3{X: -1, Z: 1}, Color: moss},
			{At: Vec3{X: 1}, Color: moss}, {At: Vec3{X: 1, Z: 1}, Color: moss},
		},
		Triangles: []int{0, 2, 3, 0, 3, 1, 0, 1, 5, 0, 5, 4},
	}
}

func assertNear(t *testing.T, want, is Vec3) {
	t.Helper()
	assert.InDelta(t, 0, want.Sub(is).Length(), 1e-9, "%v is not %v", is, want)
}

func TestSmoothAndFlat(t *testing.T) {
	m := roof()
	m.Smooth()
	assertNear(t, up, m.Points[0].Normal)
	assertNear(t, Vec3{X: -1, Y: 1}.Unit(), m.Points[2].Normal)
	assertNear(t, Vec3{X: 1, Y: 1}.Unit(), m.Points[4].Normal)

	for i := range m.Points {
		m.Points[i].At.Y = 0
	}
	assertNear(t, Vec3{X: 1, Y: 1}.Unit(), m.Points[4].Normal)
	m.Smooth()
	assertNear(t, up, m.Points[4].Normal)

	m = roof()
	m.Flat()
	require.Len(t, m.Points, 12)
	require.Len(t, m.Triangles, 12)
	for i, p := range m.Points {
		side := Vec3{X: -1, Y: 1}
		if i >= 6 {
			side.X = 1
		}
		assertNear(t, side.Unit(), p.Normal)
		assert.Equal(t, moss, p.Color)
	}
}

func TestAddAMesh(t *testing.T) {
	m, other := roof(), roof()
	m.Add(other, Vec3{X: 5})
	require.Len(t, m.Points, 12)
	assert.Equal(t, Vec3{X: 5, Y: 1}, m.Points[6].At)
	assert.Equal(t, []int{6, 8, 9}, m.Triangles[12:15])
	assert.Equal(t, roof(), other, "it stays as it is")
	m.Add(m, Vec3{})
	assert.Len(t, m.Points, 24)
	assert.Equal(t, 12+6, m.Triangles[24+12])
}

func TestShowAMesh(t *testing.T) {
	var s MeshShape
	assert.Nil(t, s.Mesh())
	m := roof()
	m.Points[0].Normal = Vec3{X: 1}
	s.Show(m)
	shown := s.Mesh()
	assert.Equal(t, Vec3{X: 1}, shown.Points[0].Normal, "the script has chosen it")
	assertNear(t, up, shown.Points[1].Normal)
	assert.Equal(t, Vec3{}, m.Points[1].Normal, "the mesh of the script stays as it is")

	before := s
	m.Points[0].At.Y = 7
	shown.Points[0].At.Y = 8
	assert.Equal(t, 1., s.Mesh().Points[0].At.Y)
	s.Show(m)
	assert.Equal(t, 7., s.Mesh().Points[0].At.Y)
	assert.Equal(t, 1., before.Mesh().Points[0].At.Y, "a copy of the component has what it had")
}

func TestColorsOfAMesh(t *testing.T) {
	m := roof()
	m.Points[0].Color = Color{}
	var s MeshShape
	s.Show(m)
	assert.Equal(t, Color{}, s.Mesh().Points[0].Color, "that one is not seen")
	for i := range m.Points {
		m.Points[i].Color = Color{}
	}
	s.Show(m)
	assert.Equal(t, Color{1, 1, 1, 1}, s.Mesh().Points[0].Color)
}

func TestWrongMeshes(t *testing.T) {
	var s MeshShape
	for want, triangles := range map[string][]int{
		"the Triangles of a mesh are 4 numbers, but each triangle needs three": {0, 1, 2, 0},
		"triangle 1 of a mesh has the point 6, but there are 6 points":         {0, 1, 2, 0, 6, 1},
		"triangle 0 of a mesh has the point -1, but there are 6 points":        {0, -1, 2},
	} {
		m := roof()
		m.Triangles = triangles
		assert.PanicsWithValue(t, want, func() { s.Show(m) })
		assert.PanicsWithValue(t, want, m.Smooth)
		assert.PanicsWithValue(t, want, m.Flat)
	}
	assert.Nil(t, s.Mesh())
	s.Show(&Mesh{})
	assert.Empty(t, s.Mesh().Points)
}
