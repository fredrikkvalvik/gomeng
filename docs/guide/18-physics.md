# Physics

The package `physics2d`, in `packages/physics2d`, lets things fall, bounce and push each other. It stops them at walls, and tells scripts what touches what. A game that has no use for it leaves it out.

The example `bird` is made with it: a bird falls, flaps when you press Space, and has to get through the gaps between pipes. Start it with `mise run dev bird`.

A game with physics has `physics2d` in the list in `scripts/scripts.go`. This one has sound as well:

```go
func Host() *script.Host {
	return script.NewHost(
		physics2d.New(physics2d.Settings{Gravity: 900, Meter: 32}),
		sound.New(),
	)
}
```

`Gravity` is how fast things fall: by how many [units](10-look.md#units) per second they get faster in a second. In a game that is seen from above, leave it out. `Meter` says how many units make a meter. It is about 32 if a unit is a pixel, and 1 if a unit is a tile.

## Three kinds of things

What an entity does depends on the components that you give it:

| Kind | Components | What it does |
|---|---|---|
| Fixed | `physics2d.Collider` | Stands still, like ground or a wall |
| Free | `physics2d.Collider` and `physics2d.Body` | Falls, bounces, and is pushed by others |
| Steered | The same, with `Steered` on | Goes where scripts move it. Nothing pushes it, and it pushes what is free. |

A **collider** is the shape that others touch. Its `Size` is in units, also if a unit is not one pixel, and a circle uses only the first number. A **body** is what moves. An entity with a body can have children with colliders, which then move as one thing. So the pipes in `bird` are one steered body with an upper and a lower collider.

These fields of a collider decide what it does to others:

- **`Sensor`**: it notices what touches it, but stops nothing. The gap between two pipes is one, and so is a coin.
- **`Ledge`**: it stops only what comes from above, so one can jump onto it from below.
- **`Through`**: a number. Everything with the same one goes through each other without noticing, such as a hero and what she throws. 0 goes through nothing.
- **`Bounce`** and **`Friction`**: how much it jumps back, and how much it brakes what slides along it.

And these are for a body:

- **`Velocity`** and **`Spin`**: how fast it moves, in units per second, and turns, in degrees per second. A steered body keeps to them by itself, so a lift that goes in one direction needs no script.
- **`Upright`**: it never turns.
- **`Weight`**: how hard it is to push. Heavy things do not fall faster.
- **`Gravity`**: how much of the game's gravity it feels. 0 makes it float, and 2 lets it fall twice as hard.
- **`Drag`**: how much it slows down by itself.

## Try it: a crate

1. Run `mise run editor bird`. Add an entity at 200, 40, and call it `Crate`.
2. Give it a **Sprite** with the **Image** `assets/bird.png`, a **physics2d.Collider** with the **Size** 60, 16, and a **physics2d.Body**.
3. Press **Play**. It falls, and stays on the ground.
4. Press Space to fly. The pipes push it away.
5. Press **Stop**. Set the **Bounce** of its collider to 0.8, and play again.

## Seeing what things touch

The shape of a collider need not fit its image, so it helps to see it. This goes on with the crate:

1. Select the **Crate**. A green line shows its collider.
2. Click the header **physics2d.Collider** on the right. The line has handles now, which change the **Size**. The dot in the middle changes the **Offset**: how far the shape is from the middle of the entity.
3. Choose **View > Overlays > Colliders**. All colliders have a line now: green for what stops others, and yellow for a **Sensor**. The outlines of a map with `physics2d.Tiles` are green too.
4. Press **Play**. The window of the game has the lines as well. The button **Overlays**, next to **Stop**, hides them.

There is more about overlays in [Seeing what players do not see](04-settings-and-overlays.md#seeing-what-players-do-not-see).

## Physics in scripts

Scripts call the functions of the package. The first argument is `ctx`, or another entity:

| Function | What it does |
|---|---|
| `Push(ctx, by)` | Changes the velocity of a free body, by less if it is heavy |
| `SetVelocity(ctx, velocity)`, `Velocity(ctx)` | Sets the velocity, or returns it |
| `Walk(ctx, by)` | Moves a steered body until something stops it, and says which of its sides hit something |
| `OnGround(ctx)` | Says if it stands on something |
| `Touching(ctx)` | Returns everything that touches it now |
| `Near(ctx, 5)` | Returns everything with a collider within 5 units, the closest first |
| `Ray(ctx, to)` | Returns the first thing in the way to a place |
| `InTiles(ctx, group)` | Says if it is in a tile of a [group](15-maps.md#kinds-of-tiles), such as water |
| `SetGravity(ctx, gravity)` | Changes the gravity of the game |

The first four, up to `Walk`, are for an entity with a body. For one without, the script stops.

When two things meet, the scripts of both get a `physics2d.Touched`, and when they no longer touch, a `physics2d.Parted`. `Other` is a reference to the other entity, which `ctx.Entity` finds if it is still there. `Way` points from the other one to this one, and is zero if one of the two is a sensor. This is how the bird notices that it flew into something:

```go
func (b *Bird) touch(ctx script.Context, touched physics2d.Touched) {
	if touched.Way == (script.Vec2{}) { // a sensor, such as a gap
		return
	}
	...
}
```

If the collider is on a child, its scripts get the message, and those on the entity with the body too.

## Walls from a map

The component `physics2d.Tiles` makes a [map](15-maps.md) solid. `Solid` is the group of [tiles](15-maps.md#kinds-of-tiles) that nothing gets into, and `Ledge` a group that one can jump onto from below. With `Left`, `Right`, `Top` and `Bottom`, nothing gets out at that side of the map. When a script changes a tile, the walls change with it.

## Try it: a walker

This goes on with the scene `field` of Coin Hunt, from [Painting](15-maps.md#painting) and [Plant a tree](15-maps.md#try-it-plant-a-tree).

1. A walker is steered: it walks as the player says, and nothing pushes it. Create `scripts/walker.go`:

```go
package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/input"
	"github.com/fredrikkvalvik/gomeng/packages/physics2d"
)

func init() {
	script.Register(func() script.Script { return &Walker{Speed: 200} })
	script.Register(func() script.Script { return &Shy{} })
}

// Walker walks with the arrow keys.
type Walker struct {
	Speed float64 // units per second
}

func (w *Walker) ScriptName() string { return "Walker" }

func (w *Walker) Update(ctx script.Context, dt float64) {
	way := input.Direction(ctx, script.ActionLeft, script.ActionRight, script.ActionUp, script.ActionDown)
	physics2d.Walk(ctx, way.Mul(w.Speed*dt))
}

// Shy goes away when something touches it.
type Shy struct{}

func (s *Shy) ScriptName() string { return "Shy" }

func (s *Shy) Handlers() []script.Handler { return []script.Handler{script.On(s.touch)} }

func (s *Shy) touch(ctx script.Context, _ physics2d.Touched) { ctx.Destroy(ctx.Ref()) }
```

2. Change `scripts/scripts.go` to this:

```go
// Package scripts holds the game's scripts, one per file.
package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/physics2d"
	"github.com/fredrikkvalvik/gomeng/packages/sound"
)

// Host is how the engine gets at the scripts in this package.
func Host() *script.Host {
	return script.NewHost(physics2d.New(physics2d.Settings{Meter: 32}), sound.New())
}
```

3. The package uses code that a new game does not have yet. This gets it, in the folder of the game:

```sh
go mod tidy
```

4. In the editor, open `field` and select **Map**. Click the grey rock among the tiles, and add `solid` to its **Groups**, so that they are `wall, solid`. Do the same for the water. Then add **physics2d.Tiles** to the map, and set its **Solid** to `solid`.
5. Select **Player**. Remove the script **Player** from it, and add **Script: Walker**, a **physics2d.Collider** with the **Size** 28, 28, and a **physics2d.Body** with **Steered** on.
6. Add another child to **Map**, called `Berry`, on the grass next to the player, and set its `Scale` to 0.5 and 0.5. Give it a **Sprite** with the `Image` `player.png`, a **physics2d.Collider** with **Sensor** on, and **Script: Shy**. Save.
7. Press **Play**, and walk with the arrow keys. Rocks and water stop you, and you slide along them. When you touch the berry, it is gone.

In a platformer, the script adds gravity to the speed itself, and sets the speed to 0 when `Walk` returns a `Hit` with `Bottom`. This is the `Update` of such a script. `Velocity` is a field with a `script.Vec2`:

```go
h.Velocity.X = input.Axis(ctx, script.ActionLeft, script.ActionRight) * h.Speed
h.Velocity.Y += h.Gravity * dt
if input.Held(ctx, script.ActionUp) && physics2d.OnGround(ctx) {
	h.Velocity.Y = -h.Jump
}
hit := physics2d.Walk(ctx, h.Velocity.Mul(dt))
if hit.Bottom || hit.Top {
	h.Velocity.Y = 0
}
```

When the hero stands on something steered, such as a lift, `Walk` takes it along.

## Doing it your own way

A game can have packages of its own, next to `scripts`. So if `physics2d` does almost what you need, make it yours:

1. Make a folder `physics2d` in Coin Hunt. Copy the Go files from `packages/physics2d` in [the folder of Gomeng](01-install.md#get-the-examples) to it, all but those that end in `_test.go`.
2. In `walker.go` and `scripts.go`, import `coin-hunt/physics2d` instead. `coin-hunt` is the name of the game's module, which is in `go.mod`.
3. Run `go mod tidy` in the folder of the game.
4. Change the copy however you like, and save.

You can also leave out any part of the engine. A game without a `Tilemap` or an `Area` never notices them. If a part does not do what you want, build your own from the same pieces: a button of your own needs `input.Pointer`, `view.At` and `KeyPressed`, and a row of your own needs `Children`, `Covers` and `SetPosition`.

Previous: [3D](17-3d.md) | Next: [Data](19-data.md)
