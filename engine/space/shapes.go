package space

import (
	"math"
	"sync"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/graphics"
)

// around is how many sides something round has.
const around = 32

// Shape returns the mesh of a Form, which is 1 large in each direction and white.
func Shape(form api.Form) *graphics.Mesh {
	switch form {
	case api.FormBall:
		return ball()
	case api.FormCylinder:
		return cylinder()
	case api.FormPlane:
		return plane()
	case api.FormBox:
	}
	return box()
}

var plane = sync.OnceValue(func() *graphics.Mesh {
	m := &graphics.Mesh{}
	addSquare(m, api.Vec3{}, api.Vec3{X: 1}, api.Vec3{Z: -1})
	return m
})

var box = sync.OnceValue(func() *graphics.Mesh {
	m := &graphics.Mesh{}
	x, y, z := api.Vec3{X: 1}, api.Vec3{Y: 1}, api.Vec3{Z: 1}
	for _, side := range [][3]api.Vec3{{x, y, z}, {y, z, x}, {z, x, y}} {
		out := side[0]
		addSquare(m, out.Mul(0.5), side[1], side[2])
		addSquare(m, out.Mul(-0.5), side[2], side[1])
	}
	return m
})

// addSquare adds one around a middle. As seen from its front, up is to the left of across.
func addSquare(m *graphics.Mesh, middle, across, up api.Vec3) {
	normal := across.Cross(up)
	first := uint32(len(m.Points))
	for _, at := range []api.Vec2{{X: -0.5, Y: -0.5}, {X: 0.5, Y: -0.5}, {X: 0.5, Y: 0.5}, {X: -0.5, Y: 0.5}} {
		m.Points = append(m.Points, graphics.Point{
			At: middle.Add(across.Mul(at.X)).Add(up.Mul(at.Y)), Normal: normal, Tint: graphics.White,
			From: api.Vec2{X: at.X + 0.5, Y: 0.5 - at.Y},
		})
	}
	m.Corners = append(m.Corners, first, first+1, first+2, first, first+2, first+3)
}

var ball = sync.OnceValue(func() *graphics.Mesh {
	m := &graphics.Mesh{}
	const rows = around / 2
	for row := range rows + 1 {
		sinRow, cosRow := math.Sincos(math.Pi * float64(row) / rows)
		for i := range around + 1 {
			sin, cos := math.Sincos(2 * math.Pi * float64(i) / around)
			out := api.Vec3{X: sin * sinRow, Y: cosRow, Z: cos * sinRow}
			m.Points = append(m.Points, graphics.Point{At: out.Mul(0.5), Normal: out, Tint: graphics.White, From: api.Vec2{X: float64(i) / around, Y: float64(row) / rows}})
		}
	}
	for row := range uint32(rows) {
		for i := range uint32(around) {
			at := row*(around+1) + i
			m.Corners = append(m.Corners, at, at+around+1, at+1, at+1, at+around+1, at+around+2)
		}
	}
	return m
})

var cylinder = sync.OnceValue(func() *graphics.Mesh {
	m := &graphics.Mesh{}
	add := func(at, normal api.Vec3) uint32 {
		m.Points = append(m.Points, graphics.Point{At: at, Normal: normal, Tint: graphics.White})
		return uint32(len(m.Points) - 1)
	}
	up := api.Vec3{Y: 1}
	top, bottom := add(up.Mul(0.5), up), add(up.Mul(-0.5), up.Mul(-1))
	for i := range around {
		var side [2]api.Vec3
		for j := range side {
			sin, cos := math.Sincos(2 * math.Pi * float64(i+j) / around)
			side[j] = api.Vec3{X: sin, Z: cos}
		}
		low, high := up.Mul(-0.5), up.Mul(0.5)
		a, b := side[0].Mul(0.5), side[1].Mul(0.5)
		p, q := add(a.Add(low), side[0]), add(b.Add(low), side[1])
		r, s := add(b.Add(high), side[1]), add(a.Add(high), side[0])
		m.Corners = append(m.Corners, p, q, r, p, r, s,
			top, add(a.Add(high), up), add(b.Add(high), up),
			bottom, add(b.Add(low), up.Mul(-1)), add(a.Add(low), up.Mul(-1)))
	}
	return m
})
