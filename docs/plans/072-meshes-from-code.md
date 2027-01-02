# Plan 072: Meshes from code

Signed off by the owner on 2027-01-02.

## Why

A game can only show 3D shapes that the engine has, or models from files. One that makes its world from rules, such as the ground of a map, has to put it together from models. Then every detail stops at the edge of a model.

## What the user gets

A script builds a mesh and shows it on an entity. It has light and shadows, hides what is behind it and can be pointed at, as a model. It works in the game, in previews and in workbenches.

```go
mesh := script.NewMesh()
mesh.Grid(script.Grid{Columns: 16, Rows: 16, Square: 1.0 / 16, Bottom: -1}, func(x, y int) (height float64, color script.Color) {
	return heightAt(x, y), colorAt(x, y)
})
script.Get[script.MeshShape](tile).Show(mesh) // tile is a 3D entity
```

- **`Triangle`** adds one triangle, and **`Box`** a box.
- **`Grid`** asks a function for the height and the color of each square. It makes a flat top for each, and walls where heights differ. A square without a color is a hole.
- **`Add`** copies another mesh into this one.
- A mesh that is shown is finished. To change what is seen, a script builds a new one and shows that. Changing a finished one is an error that says so.
- A mesh is not saved in the scene. The code makes it again.

## How

- Scripts describe, and compiled code makes the triangles. Building each square in an interpreted script took 640 ms for a map of 225 tiles with 16 by 16 squares. With a function that is asked for each square it took 81 ms.
- A large surface is many meshes next to each other, and a change replaces one of them. There is no way to change a part of a mesh. Finding what is under the pointer takes 0.05 ms in 225 pieces, and 1.9 ms in one.
- `Grid` also asks for the squares just outside of its edge, so that it knows which walls it needs there. If a square at the edge changes, the piece next to it has to be built again too.
- A mesh is colored triangles and nothing else. What a square means is in the data of the game.
- `solidsOf` in `engine/space.go` gets one more kind of component. Drawing, pointing and the editor then know it.

## Steps

1. `Mesh` with `Triangle` and `Box`, and the component `MeshShape`. Tests for light, shadows, pointing and a reload.
2. `Grid` and `Add`, with tests for holes and for pieces that meet.
3. A speed test at the size of a real map: one piece built again for each move of the pointer, and a handle that is dragged over the hills.
4. A page in the guide with a small example, the architecture and the decisions.

## Not in this plan

Textures, smooth slopes in `Grid`, moving single points, physics, and anything that knows about terrain or tiles.

## Try it

1. Open the example of the guide, and paint a hill in its workbench.
2. Drag something over the hill.
3. Change a color in the code while it is open.

## Outcome

**All four steps, 2027-01-02.** Built as planned, but for how a mesh is shown. It waits for the owner's review.

- A script shows a mesh with `script.Set(tile, mesh.Shape())`, because that is how it changes every other component. `Shape` is also the moment when the mesh is finished.
- A box made by code gives exactly the same picture as a `Shape`, with its light and its shadow. A mesh stays over a reload of the scripts.
- A wall belongs to the piece that has the higher square, so no wall is there twice. Four pieces have the same triangles as one large grid.
- Measured with `BenchmarkGround`, in a dev build on an M1 Max: a script makes one piece of 16 by 16 squares in 0.6 ms. 225 of them are drawn in 6 ms at 1280 by 720 with shadows, also right after one was replaced. The place under the pointer takes 0.2 ms.
- The example of the guide builds its whole island again for each new hill, which takes up to 23 ms with about ten hills. Most of that is its own rule, which looks at every hill for every square.
- The example was tried through the engine: its tool, its preview, the rock on a hill and a stroke. It was not clicked through by hand in the editor.
- All sides of a square have its color. Grass with earth on its sides is not possible with `Grid` yet.
