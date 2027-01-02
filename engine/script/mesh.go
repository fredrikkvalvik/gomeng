package script

import "github.com/fredrikkvalvik/gomeng/engine/api"

// Mesh is something in 3D that a script makes of colored triangles.
type Mesh = api.Mesh

// NewMesh returns a mesh without any triangles. An entity with a MeshShape shows it:
//
//	mesh := script.NewMesh()
//	mesh.Box(script.Vec3{}, script.Vec3{X: 1, Y: 1, Z: 1}, script.White())
//	script.Set(entity, mesh.Shape())
func NewMesh() *Mesh { return api.NewMesh() }
