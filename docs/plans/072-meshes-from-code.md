# Plan 072: Meshes from code

Signed off by the owner on 2027-01-02, and again on the same day after the first version: see [the first version](#the-first-version).

## Why

A game can only show 3D shapes that the engine has, or models from files. Some things have to be made by code: ground, water, trails, ropes, or a shape that changes.

## What the user gets

An ordinary mesh, as Unity and Godot have it: points, and triangles between them. The engine knows nothing of what it is for.

```go
mesh := &script.Mesh{
	Points: []script.MeshPoint{
		{At: script.Vec3{}, Color: green},
		{At: script.Vec3{Z: 1}, Color: green},
		{At: script.Vec3{X: 1}, Color: green},
	},
	Triangles: []int{0, 1, 2},
}
shape, _ := script.Get[script.MeshShape](ctx)
shape.Show(mesh)
script.Set(ctx, shape)
```

- **A point** has a place, a normal, a color and a place in an image. Scripts and packages can read and change all of it.
- **What is left out is worked out:** a point without a normal gets that of its triangles, and a mesh without any colors is white.
- **`Smooth`** works out all normals again, after the points have moved. **`Flat`** gives every triangle points of its own, for hard edges. **`Add`** copies another mesh into this one.
- **The component `MeshShape`** shows a mesh, with an `Image` on it if one is chosen, and from `BothSides` if that is on. It has light and shadows, and can be pointed at, as a model.
- **`Show` takes the mesh as it is then.** A script can keep the mesh, change it and show it again. `shape.Mesh()` returns a copy of what is shown.
- **A mesh is not saved in the scene.** The code makes it again.

## Not in the engine

A grid of squares, terrain, noise and the like. A game makes what it needs of the points. If the same thing is needed again and again, it can become a package. Packages have the same access as a game.

## Not in this plan

Skeletons, shaders of a game's own, more data on a point, and reading the mesh of a model.

## Steps

1. The mesh and the component, in place of those of the first version, with tests.
2. The speed again, with the map of the first version.
3. The guide with an ordinary example, the architecture and the decisions.

## Try it

1. Follow "raise hills" in [the guide](../guide/17-3d.md#try-it-raise-hills), and draw a hill.
2. Drag the rock over it.
3. Change a color in the code while it is open.

## The first version

It followed the wish of one game, a tower defense, and had `Mesh.Grid` in the engine: squares with a height and walls between them. Points were hidden, every side was flat, and a wall had the color of the top. The owner had asked for something general, and sent it back before it was pushed.

The reason given for it was speed, and that was wrong. To fill ordinary lists for a map of 225 tiles takes an interpreted script 82 ms, and `Grid` took 81 ms. What had been slow was a call for each square.
