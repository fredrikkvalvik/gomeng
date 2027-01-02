package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

// Mason shows a box that it makes, as large as Size.
type Mason struct {
	Size  float64
	Built float64
}

func (m *Mason) ScriptName() string { return "Mason" }

func (m *Mason) Update(ctx script.Context, dt float64) {
	if m.Size == m.Built {
		return
	}
	m.Built = m.Size
	mesh := script.NewMesh()
	mesh.Box(script.Vec3{}, script.Vec3{X: m.Size, Y: m.Size, Z: m.Size}, script.White())
	script.Set(ctx, mesh.Shape())
}
