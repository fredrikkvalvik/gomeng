package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

// Mason shows flat ground that it makes of Squares by Squares, with a Peak in the middle.
type Mason struct {
	Squares int
	Peak    float64
	Again   bool // make new ground when the Peak changes
	Wrong   bool // make a triangle that does not fit

	mesh *script.Mesh
	peak float64
}

func (m *Mason) ScriptName() string { return "Mason" }

func (m *Mason) Update(ctx script.Context, dt float64) {
	if m.Squares == 0 || m.mesh != nil && m.peak == m.Peak {
		return
	}
	if m.mesh == nil || m.Again {
		m.mesh = ground(m.Squares)
	}
	m.peak = m.Peak
	m.mesh.Points[len(m.mesh.Points)/2].At.Y = m.Peak
	m.mesh.Smooth()
	if m.Wrong {
		m.mesh.Triangles[0] = 99
	}
	shape, _ := script.Get[script.MeshShape](ctx)
	shape.Show(m.mesh)
	script.Set(ctx, shape)
}

func ground(squares int) *script.Mesh {
	var points []script.MeshPoint
	var triangles []int
	for z := range squares + 1 {
		for x := range squares + 1 {
			points = append(points, script.MeshPoint{At: script.Vec3{X: float64(x), Z: float64(z)}, Color: script.White()})
			if x < squares && z < squares {
				at, below := len(points)-1, len(points)+squares
				triangles = append(triangles, at, below, below+1, at, below+1, at+1)
			}
		}
	}
	return &script.Mesh{Points: points, Triangles: triangles}
}
