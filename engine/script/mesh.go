package script

import "github.com/fredrikkvalvik/gomeng/engine/api"

type (
	// Mesh is something in 3D that a script makes: points, and triangles between them. An
	// entity with a MeshShape shows it:
	//
	//	shape, _ := script.Get[script.MeshShape](ctx)
	//	shape.Show(mesh)
	//	script.Set(ctx, shape)
	Mesh = api.Mesh
	// MeshPoint is a corner of triangles in a Mesh.
	MeshPoint = api.MeshPoint
)
