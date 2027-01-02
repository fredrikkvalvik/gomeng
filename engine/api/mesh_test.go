package api

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var moss = Color{G: 1, A: 1}

func TestBoxInAMesh(t *testing.T) {
	m := NewMesh()
	middle, size := Vec3{X: 1, Y: 2, Z: 3}, Vec3{X: 2, Y: 4, Z: 6}
	m.Box(middle, size, moss)
	points, corners := m.Parts()
	require.Len(t, corners, 3*12, "two triangles for each side")
	low, high := points[0].At, points[0].At
	for i := 0; i < len(corners); i += 3 {
		a, b, c := points[corners[i]], points[corners[i+1]], points[corners[i+2]]
		front := b.At.Sub(a.At).Cross(c.At.Sub(a.At)).Unit()
		assert.InDelta(t, 1, front.Dot(a.Normal), 1e-9, "the light comes from where it is seen")
		assert.Positive(t, front.Dot(a.At.Sub(middle)), "it is seen from outside")
	}
	for _, p := range points {
		assert.Equal(t, moss, p.Color)
		low = Vec3{min(low.X, p.At.X), min(low.Y, p.At.Y), min(low.Z, p.At.Z)}
		high = Vec3{max(high.X, p.At.X), max(high.Y, p.At.Y), max(high.Z, p.At.Z)}
	}
	assert.Equal(t, Vec3{}, low)
	assert.Equal(t, Vec3{X: 2, Y: 4, Z: 6}, high)
}

func TestTriangleInAMesh(t *testing.T) {
	m := NewMesh()
	m.Triangle(Vec3{}, Vec3{Z: 2}, Vec3{X: 2}, moss)
	m.Triangle(Vec3{}, Vec3{X: 1}, Vec3{X: 2}, moss) // a line
	points, corners := m.Parts()
	assert.Equal(t, []uint32{0, 1, 2}, corners)
	assert.Equal(t, Vec3{Y: 1}, points[0].Normal)
}

func TestAMeshIsFinished(t *testing.T) {
	m := NewMesh()
	assert.Same(t, m, m.Shape().Mesh())
	assert.Equal(t, m.Shape(), m.Shape())
	assert.PanicsWithValue(t, "a mesh cannot change after Shape: make a new one", func() { m.Box(Vec3{}, Vec3{X: 1, Y: 1, Z: 1}, moss) })
	assert.Nil(t, MeshShape{}.Mesh())
}
