# Maps

A map is a grid of small images, called **tiles**, such as grass, a road and a river. The component is `Tilemap`:

- **`Sheet`** has the tiles. It is an entry in `data/sheets.toml`, as for [images that move](14-images-that-move.md#a-sheet-and-its-animations), and each of its frames is a tile.
- **`CellSize`** is how far it is from one cell of the grid to the next, in pixels.
- **`Size`** is how many columns and rows the map has. If you make it smaller, the tiles outside are gone.

The entity is at the top left corner of its map.

The number of a tile is that of its frame plus 1, because 0 is an empty cell. So frame 0 is tile 1.

## Images for the exercises

The exercises of this chapter and the next go on with [Coin Hunt](05-first-own-game.md), and need some tiles. This small program draws them. Save it as `draw/main.go` in the folder of the game:

```go
// Draw makes the images of the chapters about maps, and puts them in the folder assets.
package main

import (
	"image"
	"image/color"
	"image/png"
	"log"
	"math"
	"os"
)

var (
	green = color.RGBA{99, 155, 71, 255}
	brown = color.RGBA{166, 124, 82, 255}
	blue  = color.RGBA{65, 125, 190, 255}
	gray  = color.RGBA{139, 147, 160, 255}
	dark  = color.RGBA{90, 98, 112, 255}
	none  = color.RGBA{}
)

func main() {
	save("tiles.png", 128, 32, func(x, y int) color.RGBA {
		return []color.RGBA{green, brown, blue, gray}[x/32]
	})
	save("trees.png", 48, 64, func(x, y int) color.RGBA {
		switch {
		case math.Hypot(float64(x)-23.5, float64(y)-23.5) < 22:
			return color.RGBA{50, 105, 60, 255}
		case y > 40 && x >= 20 && x < 28:
			return brown
		}
		return none
	})
	save("slanted.png", 132, 65, func(x, y int) color.RGBA {
		block, side := x/66, math.Abs(float64(x%66)-32.5)/2
		from := func(middle float64) float64 { return math.Abs(float64(y)-middle) + side }
		switch {
		case block == 0 && from(48) <= 16.5:
			return green
		case block == 1 && from(16) <= 16.5:
			return gray
		case block == 1 && y > 16 && float64(y) <= 64.5-side:
			return dark
		}
		return none
	})
}

// save makes an image, and asks for the color of each pixel.
func save(name string, width, height int, at func(x, y int) color.RGBA) {
	picture := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width {
			picture.Set(x, y, at(x, y))
		}
	}
	file, err := os.Create("assets/" + name)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	if err := png.Encode(file, picture); err != nil {
		log.Fatal(err)
	}
}
```

Run it in the folder of the game:

```sh
go run ./draw
```

Now `assets` has three more images: `tiles.png` with grass, a road, water and a rock, `trees.png` with a tree, and `slanted.png` for the [next chapter](16-isometric.md). Create `data/tilegroups.toml`, with the [kinds of tiles](#kinds-of-tiles) that there are:

```toml
format = 1

[[entry]]
key = "road"

[[entry]]
key = "water"

[[entry]]
key = "wall"
```

And create `data/sheets.toml`, which says how large the tiles are, and of which kind:

```toml
format = 1

[[entry]]
key = "tiles"
image = "assets/tiles.png"
frameSize = [32.0, 32.0]
groups = [
  { group = "road", frames = [1] },
  { group = "water", frames = [2] },
  { group = "wall", frames = [3] },
]

[[entry]]
key = "trees"
image = "assets/trees.png"
frameSize = [48.0, 64.0]

[[entry]]
key = "slanted"
image = "assets/slanted.png"
frameSize = [66.0, 65.0]
```

## Painting

1. In the project, make a new scene called `field`. Add an entity called `Map`, and set its `Position` to 0 and 0.
2. Add a **Tilemap** to it. Set its `Sheet` to `tiles`, and its `CellSize` to 32 and 32.
3. The tiles are on the right, below the map's values. Click the green one, which is grass.
4. Paint in the scene: hold the mouse button and move. Everything until you let go is one step for undo. Then paint a road from left to right, some water, and a wall of rocks.
5. To see the rest of a large map, hold Space and drag. Pinch, or turn the mouse wheel, to zoom. Cmd+0 goes back to the game's screen.

The eraser empties cells, and you can see through those. The arrow next to it, or Escape, puts the brush away, so that a click selects again.

## Kinds of tiles

Tiles that have something in common, such as being a wall or water, are in a **group**. You choose which groups there are, and scripts give them a meaning. A tile can be in several.

While you have a tile to paint with, `Groups` below the tiles shows the ones it is in. Type others there, with commas between them, to change that. A group that is new gets an entry in the table **tilegroups**, under **Data** in the project. There you can also rename it, and all sheets and scripts that use it follow.

Which tiles are in a group is up to the sheet, so the change counts for every map that uses it. In `data/sheets.toml`, it looks like this:

```toml
groups = [
  { group = "road", frames = [1] },
  { group = "water", frames = [2] },
]
```

A script that needs a group has a field for it, of the type `script.TileGroupRef`, and you choose the group in the editor.

## Tiles that move

If an animation of the sheet begins with the frame of a tile, the tile plays it. For moving water, draw its frames next to each other, and add this to the sheet:

```toml
animations = [
  { name = "water", first = 32, frames = 4, rate = 3.0 },
]
```

Every tile 33 then moves, and all of them in step. Among the tiles to choose from, a dot marks those that move. Animations with `once` do not play in a map.

## Tiles that are taller than a cell

A tile can be larger than a cell. It then stands on the lower edge of its cell, in the middle, and reaches over the cells above and beside it. That is how you make trees and pillars: give them a sheet of their own, with a larger `frameSize`, and a map of their own with the same `CellSize` as the ground.

Only the cell that a tile stands in counts as its place. A tree is in the way at its trunk, and a figure can walk behind its crown. For the figure to be drawn behind it too, see [what is on top](08-text-camera-and-input.md#further-down-is-in-front).

## Try it: plant a tree

1. In the scene `field`, right-click **Map** in the list and choose **Add Child**. Call the new entity `Trees`, and give it a **Tilemap** with the `Sheet` `trees` and the `CellSize` 32 and 32. It is a map of its own, on top of the ground.
2. Click the tree on the right, and then a few places in the scene.
3. Add another child to **Map**, called `Player`, on the grass right above the trunk of a tree. Give it a **Sprite** with the `Image` `player.png`, and **Script: Player**. The square is in front of the tree.
4. Select **Map**, and add the component **DepthSort**. Now the square is behind the tree.
5. Press **Play**, and walk around the tree with the arrow keys. In front of it, you see all of the square.

Nothing stops the player yet, not even water. The chapter about physics [changes that](18-physics.md#try-it-a-walker).

## Reading and changing a map

A script on the same entity gets the map with `ctx.Map()`. It works with **cells**: the one in the corner is `script.Cell{X: 0, Y: 0}`. Here, `Water` is a field of the script with a group:

```go
tiles, ok := ctx.Map()
cell := tiles.CellAt(ctx.Position())   // from a position to a cell
middle := tiles.Center(cell)           // and back
if tiles.InGroup(cell, s.Water) { … }
tiles.SetTile(cell, 3)                 // 0 empties it
```

Positions are seen from the map. They are right for its children, so make what walks on a map a child of it. `SpawnUnder` does that.

## Finding a way

`Path` returns the cells to walk through, one after the other, or `false` if there is no way:

```go
cells, ok := tiles.Path(from, to, script.PathRules{
	Walls: []script.TileGroupRef{d.Rocks, d.Water},
	Costs: map[script.TileGroupRef]float64{d.Grass: 3},
})
```

It finds the cheapest way. A step costs 1, unless `Costs` says something else for the group of the tile. Here, grass costs three times as much as the road, so walkers take the road if that is not too far around. Nothing enters a group in `Walls`. `Blocked` has single cells to avoid, and `Diagonal` allows slanted steps.

If there is another map on top, such as one with trees, add it with `Maps: []script.Map{trees}`. Both need cells of the same size, and the same corner. A step then costs the most that one of them says, and a wall in one of them is a wall.

`tiles.Reach(from, 5, rules)` returns every cell that costs 5 or less to get to, for example to show where a figure can move.

## Try it: build a wall while you play

A dog runs to the player, and you put rocks in its way.

1. Create `scripts/builder.go`:

```go
package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Builder{Tile: 4} })
	script.Register(func() script.Script { return &Dog{Speed: 120} })
}

// Builder changes the tile that is clicked.
type Builder struct{ Tile int }

func (b *Builder) ScriptName() string { return "Builder" }

func (b *Builder) Handlers() []script.Handler { return []script.Handler{script.On(b.Build)} }

func (b *Builder) Build(ctx script.Context, clicked script.Clicked) {
	if tiles, ok := ctx.Map(); ok {
		tiles.SetTile(tiles.CellAt(clicked.Position), b.Tile)
	}
}

// Dog runs to somebody, from the middle of one cell to the next.
type Dog struct {
	Friend       script.EntityRef
	Speed        float64             // units per second
	Rocks, Water script.TileGroupRef // it runs around these

	state dogState
}

type dogState struct{ To script.Vec2 }

func (d *Dog) ScriptName() string { return "Dog" }

func (d *Dog) Start(ctx script.Context) { d.state.To = ctx.Position() }

func (d *Dog) Update(ctx script.Context, dt float64) {
	if ctx.Position() == d.state.To {
		d.choose(ctx)
	}
	ctx.SetPosition(ctx.Position().Toward(d.state.To, d.Speed*dt))
}

// choose finds the next cell on the way.
func (d *Dog) choose(ctx script.Context) {
	ground, ok := ctx.Parent()
	friend, there := ctx.Entity(d.Friend)
	if !ok || !there {
		return
	}
	tiles, ok := ground.Map()
	if !ok {
		return
	}
	from, to := tiles.CellAt(ctx.Position()), tiles.CellAt(friend.Position())
	way, ok := tiles.Path(from, to, script.PathRules{Walls: []script.TileGroupRef{d.Rocks, d.Water}})
	if ok && len(way) > 0 {
		d.state.To = tiles.Center(way[0])
	}
}

func (d *Dog) SaveState() ([]byte, error) { return script.Encode(d.state) }

func (d *Dog) LoadState(data []byte) error { return script.Decode(data, &d.state) }
```

2. In the scene `field`, select **Map**. Add an [**Area**](08-text-camera-and-input.md#reacting-to-the-mouse), so that it notices clicks, and **Script: Builder**.
3. Add a child called `Dog` to **Map**, far away from the player. Set its `Scale` to 0.5 and 0.5. Give it a **Sprite** with the `Image` `player.png`, and **Script: Dog**. Drag **Player** from the list onto its `Friend`, and choose `wall` for its `Rocks` and `water` for its `Water`.
4. Press **Play**. The dog comes to the player, around rocks and water. Walk away, and it follows. Click on the grass in front of it: a rock appears, and the dog runs around it.

Previous: [Images that move](14-images-that-move.md) | Next: [Isometric and other slanted views](16-isometric.md)
