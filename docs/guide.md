# A guide to Gomeng

Gomeng is a small engine for making 2D games in Go, with a visual editor. You write a game's behaviour as short Go scripts, place things in a scene, and watch the game change as you edit it.

It is a hobby project at an early stage. Today it can show images, move them with scripts and edit them while the game runs. Input, sound, text and saving from the editor are still to come.

This guide explains the ideas first, then walks you through adding something to a game, and ends with how it works inside. You need to know a little Go.

## Try it

You need [mise](https://mise.jdx.dev), which installs the right version of Go and the other tools. In the project's folder:

```sh
mise install
mise run editor
```

Two windows open: the editor, and a small game with an orange square. The first start takes a while, because everything is being compiled.

1. Click **Square** in the editor. Its values appear on the right.
2. Click the **Play** button, the triangle at the top left. The square flies in a circle, and you can see its position change.
3. Set `Radius` to 60 and press Enter. The circle shrinks.
4. Click the **Stop** button next to it. The square goes back to where it started. Your new radius stays.

Then try changing the code. With the game playing, open `examples/mover/scripts/mover.go`, change `math.Sin(m.state.Angle)` to `math.Sin(m.state.Angle*2)`, and save. The square now flies in a figure eight.

## The ideas

**A scene** is everything in one part of a game, such as a level. It is stored in a text file.

**An entity** is one thing in a scene: a tower, a card, a button. By itself it has a name and a place: position, rotation and scale.

**Components** give an entity its abilities. There are two kinds so far: `Sprite` shows an image, and `Script` runs your code.

**A script** is a piece of Go code that controls the entity it is on. The engine calls it many times a second, and it decides what happens next.

An entity can have a **parent**. It then moves, turns and scales along with the parent, the way a turret follows its tank.

## What a game looks like

The example game in `examples/mover` has four parts:

| File or folder | What is in it |
|---|---|
| `main.go` | The window's title and size, and which scene to start with |
| `scenes/` | The scenes |
| `scripts/` | The scripts, one per file |
| `assets/` | Images, as PNG files |

This is its whole scene, `scenes/main.toml`:

```toml
format = 1

[[entity]]
id = "k3f9a2"
name = "Square"
position = [320.0, 240.0]

[[entity.component]]
type = "Sprite"
image = "assets/square.png"

[[entity.component]]
type = "Script"
name = "Mover"
fields = { Radius = 120.0, Speed = 2.0 }
```

There is one entity with two components. The position is in pixels from the top left corner, and Y grows downwards. `fields` holds the settings for the script.

## Add something of your own

Let's add a second square that goes back and forth.

### Write the script

Create `examples/mover/scripts/patrol.go`:

```go
package scripts

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Patrol{Speed: 1, Distance: 100} })
}

// Patrol moves its entity from side to side.
type Patrol struct {
	Speed    float64
	Distance float64 // pixels to each side

	state patrolState
}

type patrolState struct {
	Start script.Vec2
	Time  float64
}

func (p *Patrol) ScriptName() string { return "Patrol" }

func (p *Patrol) Start(ctx script.Context) { p.state.Start = ctx.Position() }

func (p *Patrol) Update(ctx script.Context, dt float64) {
	p.state.Time += dt
	ctx.SetPosition(script.Vec2{
		X: p.state.Start.X + math.Sin(p.state.Time*p.Speed)*p.Distance,
		Y: p.state.Start.Y,
	})
}

func (p *Patrol) SaveState() ([]byte, error) { return script.Encode(p.state) }

func (p *Patrol) LoadState(data []byte) error { return script.Decode(data, &p.state) }
```

From the top:

- **`Register`** tells the engine that the script exists. The values in it are the defaults.
- **`Speed` and `Distance`** start with a capital letter, so they are settings: they show up in the editor.
- **`state`** starts with a small letter, so it is the script's own business, and the editor leaves it alone.
- **`ScriptName`** is the name that scenes use.
- **`Start`** runs once, before the first update.
- **`Update`** runs 60 times a second. `dt` is the time since the last call, in seconds. Multiplying by it keeps the speed the same on every computer.
- **`SaveState` and `LoadState`** let the script pick up where it was after you change its code. Without them, `state` would start from zero each time you save the file.

Only `ScriptName` and `Update` are required.

### Put it in the scene

Add this at the end of `examples/mover/scenes/main.toml`:

```toml
[[entity]]
id = "patrol"
name = "Guard"
position = [320.0, 400.0]
scale = [0.5, 0.5]

[[entity.component]]
type = "Sprite"
image = "assets/square.png"

[[entity.component]]
type = "Script"
name = "Patrol"
fields = { Distance = 200.0 }
```

The `id` can be any text that no other entity uses. `Speed` is left out, so it gets its default.

Start the editor again with `mise run editor` and click **Play**. A small square now patrols below the big one. Select **Guard** to change its speed.

## Working in the editor

**What you change**

- Press Enter, or leave the field, to make an edit count. The game follows at once.
- Press Escape to cancel an edit.
- Tab goes to the next value. The up and down arrow keys change a number by 1, or by 10 if you hold Shift.
- Click a header, such as **Transform**, to fold what is below it.
- **Stop** puts the scene back the way you edited it. Whatever the scripts did is gone.
- Edits last until you close the editor. To keep one, write it in the scene file.

**What happens when you save a file**

| You save | What happens |
|---|---|
| A script | The game loads it within about a second and carries on. |
| Other Go code, such as `main.go` | A new version of the game takes over after a few seconds, with everything where it was. |
| Code with a mistake in it | The editor shows the error, and the game carries on with the old code. |
| A scene or an image | Restart the editor to see it. |

If a script crashes, only that script stops. Fix it and save, and it starts working again. If the whole game stops, click the round arrow at the top to run it again.

## Running without the editor

| Command | What it does |
|---|---|
| `mise run dev` | Runs the example by itself. Scripts still update when you save them. |
| `mise run release` | Runs it the way players would get it, with the scripts built in. |

## How it works inside

### Scripts run in two ways

While you develop, scripts are *interpreted*: a Go interpreter called [Yaegi](https://github.com/traefik/yaegi) reads the source files and runs them directly. That is why a change shows up without rebuilding the game.

In the version you give to players, the same files are compiled into the program like any other Go code. They run faster, and the interpreter is left out.

### Changing code without starting over

When you save a script, the engine loads all the scripts into a fresh interpreter in the background. If that works, it asks each running script for its settings and its saved state, hands them to the new version, and carries on from there. If it fails, the old scripts never notice.

Other Go code has to be compiled, so the editor builds a whole new game and starts it next to the old one. When the new game is ready, it receives the scene and the state of every script, and the old one closes.

### The editor and the game are two programs

The editor starts the game as a separate program, and the two talk over a network connection that never leaves your computer. If the game crashes, the editor keeps your scene and shows what went wrong.

The editor has a copy of the scene of its own. When you change a value, the change goes into that copy and to the running game. This is how Stop can bring your scene back after the scripts have moved everything around.

### Where the code is

| Folder | What it does |
|---|---|
| `engine` | Opens the window, runs the game and draws it |
| `engine/scene` | Scenes, entities, components and their files |
| `engine/script` | What you import to write a script |
| `engine/scripting` | Loads, runs and reloads scripts |
| `protocol` | The messages between editor and game |
| `editor` | The editor |
| `examples` | Games to try and learn from |

To work on the engine itself, continue with [architecture.md](architecture.md), which goes into detail.
