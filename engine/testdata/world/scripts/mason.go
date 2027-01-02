package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

// Mason shows a box that it makes, as large as Size, or a slope with that many squares.
type Mason struct {
	Size  float64
	Slope bool
	Fails bool // the function for the slope does
	Built float64
}

func (m *Mason) ScriptName() string { return "Mason" }

func (m *Mason) Update(ctx script.Context, dt float64) {
	if m.Size == m.Built {
		return
	}
	m.Built = m.Size
	mesh := script.NewMesh()
	if m.Slope {
		size := int(m.Size)
		mesh.Grid(script.Grid{Columns: size, Rows: size, Square: 1}, func(x, y int) (float64, script.Color) {
			if m.Fails {
				panic("no idea")
			}
			return float64(x), script.White()
		})
	} else {
		mesh.Box(script.Vec3{}, script.Vec3{X: m.Size, Y: m.Size, Z: m.Size}, script.White())
	}
	script.Set(ctx, mesh.Shape())
}
