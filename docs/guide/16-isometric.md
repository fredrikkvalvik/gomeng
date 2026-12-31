# Isometric and other slanted views

In an isometric game, you look at the world from above at an angle: squares on the ground look like diamonds, and you see two sides of every wall. The sections below explain how such a scene is made, and at the end you [make one](#try-it-a-mason).

## Laying a scene on a slant

Give the entity with the map of the ground the component `Projection`. Its two values say where things go on the picture:

| Value | Isometric | What it means |
|---|---|---|
| `Right` | 1, 0.5 | A step to the right on the map goes right on the picture, and half as far down |
| `Down` | -1, 0.5 | A step down on the map goes left on the picture, and half as far down |

A new `Projection` has these values. Others give other angles, and each scene can have its own.

- **Positions stay on a square grid.** They count along the rows and columns of the map, as in a flat scene. So speeds, distances, [ways](15-maps.md#finding-a-way) and [walls](18-physics.md#walls-from-a-map) work as always.
- **Images are not slanted.** You draw them the way they should look.
- **It counts for the children of the entity.** What is a child of a child is placed on the picture again: a health bar at 0, -20 below a hero is straight above their head.
- **A map passes it on.** If the entity with the `Projection` has a child with a `Tilemap`, such as one with trees, the children of that are on the same grid. If a child is only there to hold others together, give it a `Projection` too.

Make everything in the world a child of the ground, and give the ground a [`DepthSort`](08-text-camera-and-input.md#further-down-is-in-front) as well. Then figures walk behind walls and in front of them.

## Drawing the tiles

`CellSize` is still the size of a square on the map. With the values above, a cell of 16 by 16 is a diamond of 32 by 16 on the picture. A tile stands in the middle of the lower edge of the box around that diamond:

- **Ground** is a diamond that fills the box. Draw it one pixel larger at the top, the left and the right, so 34 by 17. Otherwise thin gaps can show between the tiles.
- **Walls and trees** are higher. The diamond at the bottom of the image is where they stand.
- **Slabs** show their sides below their top, such as at the edge of an island. Set `drawOffset` in their [sheet](14-images-that-move.md#a-sheet-and-its-animations), so that the top is still where it should be: `[0.0, 8.0]` for sides of 8 pixels.

A figure should have its feet at its position. Set `origin = "bottom"` in its sheet.

## Scripts that know what the player sees

Two things are about the screen and not about the map. A script has to translate between them.

**Walking.** When the player holds the right arrow, the hero should go right on the screen. So its script asks where a place beside it on the screen is on the map. It uses the [camera](08-text-camera-and-input.md#the-camera), whose positions are those of the picture:

```go
way := input.Direction(ctx, script.ActionLeft, script.ActionRight, script.ActionUp, script.ActionDown)
eye, found := script.Find[script.Camera](ctx)
if !found || way == (script.Vec2{}) {
	return
}
seen, _ := view.Convert(ctx, ctx.Position(), ctx.Ref(), eye.Ref())
there, ok := view.Convert(ctx, seen.Add(way), eye.Ref(), ctx.Ref())
if ok {
	to := there.Sub(ctx.Position()).Unit()
	ctx.SetPosition(ctx.Position().Add(to.Mul(h.Speed * dt)))
}
```

The way from `ctx.Position()` to `there` is the direction to walk in.

**Following.** The camera is not a child of the ground, so it needs the position of the hero as the camera has it:

```go
at, ok := view.Convert(ctx, target.Position(), target.Ref(), ctx.Ref())
```

To keep the camera close to the map, use the corners that `Covers` returns for the ground. In a corner of the screen, you can still see past the edge of the map.

Both also work in a flat scene, so a game can have the same scripts for flat and slanted scenes.

## Try it: a mason

This makes an isometric scene in Coin Hunt, and lets you build walls in it. It needs [the images](15-maps.md#images-for-the-exercises) of the chapter before.

A script on the ground itself is not on the grid, only its children are. `view.Inside` turns a position of the entity, such as that of a click, into one on its grid.

1. Create `scripts/mason.go`:

```go
package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/view"
)

func init() {
	script.Register(func() script.Script { return &Mason{Tile: 2} })
}

// Mason builds a wall in the cell that is clicked, or takes it away.
type Mason struct {
	Walls script.EntityRef // with a Tilemap
	Tile  int
}

func (m *Mason) ScriptName() string { return "Mason" }

func (m *Mason) Handlers() []script.Handler { return []script.Handler{script.On(m.Build)} }

func (m *Mason) Build(ctx script.Context, clicked script.Clicked) {
	walls, ok := ctx.Entity(m.Walls)
	if !ok {
		return
	}
	tiles, isMap := walls.Map()
	at, there := view.Inside(ctx, clicked.Position)
	if !isMap || !there {
		return
	}
	cell := tiles.CellAt(at)
	if tiles.Tile(cell) == 0 {
		tiles.SetTile(cell, m.Tile)
	} else {
		tiles.SetTile(cell, 0)
	}
}
```

2. Make a new scene called `slant`. Add an entity called `Ground` at 320, 60. Give it a **Tilemap** with the `Sheet` `slanted`, the `CellSize` 32 and 32, and the `Size` 8 and 8.
3. Add the components **Projection**, **DepthSort**, **Area** and **Script: Mason** to it. Then click the green tile on the right, and paint the whole map.
4. Add a child called `Walls` to **Ground**, with a **Tilemap** that has the same `Sheet`, `CellSize` and `Size`. Paint a few walls with the gray tile. Then select **Ground**, and drag **Walls** from the list onto the field `Walls` of its script.
5. Add another child called `Player` at 112, 80, with a **Sprite** and **Script: Player**. Its `Image` is `player.png`.
6. Press **Play**. Walk behind a wall, and it hides the player. The arrow keys go along the rows and columns of the map. To let them go along the screen, use the code for walking from [above](#scripts-that-know-what-the-player-sees).
7. Click on the grass, and a wall appears. Click on the lower part of the wall, and it is gone.

Previous: [Maps](15-maps.md) | Next: [3D](17-3d.md)
