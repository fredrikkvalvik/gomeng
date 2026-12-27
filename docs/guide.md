# A guide to Gomeng

Gomeng is a small engine for making 2D games in Go, with a visual editor. You write a game's behaviour as short Go scripts, place things in a scene, and watch the game change as you edit it.

It is a hobby project at an early stage. Today it can show images, move them with scripts and edit them while the game runs. Input, sound and text are still to come.

This guide explains the ideas first, then walks you through adding something to a game, and ends with how it works inside. You need to know a little Go.

## Try it

You need [mise](https://mise.jdx.dev), which installs the right version of Go and the other tools. In the project's folder:

```sh
mise install
mise run editor
```

The editor opens with a small game: an orange square on black. The first start takes a while, because everything is being compiled.

1. Click the square. Its values appear on the right.
2. Drag it to another place. Its `Position` follows.
3. Click the **Play** button, the triangle at the top left. The game opens in a window of its own, and the square flies in a circle.
4. In the editor, set `Radius` to 60 and press Enter. The circle shrinks.
5. Click the **Stop** button next to Play. The game's window closes, and the square goes back to where you put it. Your new radius stays.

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

Open the editor with `mise run editor`, or go back to it if it is still open.

1. Click **+** above the list on the left. A new entity appears, already selected.
2. On the right, set its `Name` to `Guard`, and its `Scale` to 0.5 and 0.5.
3. Click **Add component** and choose **Sprite**. Set its `Image` to `assets/square.png`. A small square appears in the top left corner of the scene: that is position 0, 0.
4. Drag it to the middle, below the big square.
5. Click **Add component** again and choose **Script: Patrol**. Set its `Distance` to 200.
6. Click **Play**. The small square now patrols below the big one.
7. Press Cmd+S to save the scene. If you look in `examples/mover/scenes/main.toml`, you will find your guard at the end.

If something goes wrong on the way, press Cmd+Z to go back a step.

### Add a second scene

Most games have more than one scene: a menu, a map, a level. The button above the list of entities shows which one is open.

1. Click it, choose **New Scene…**, and call it `menu`.
2. The new scene is empty. Add entities to it as before, and save.
3. Click the button again and choose `main.toml` to go back.

Every scene is a file in the `scenes` folder. Players start in the one that `main.go` names.

## Working in the editor

**Projects**

- **File > Open Project…** (Cmd+O) opens a game: choose the folder that has its `main.go`. **File > Open Recent** has the last ones.
- `mise run editor` opens the example. To open the last project instead, run `go run .` in the `editor` folder.

Shortcuts are written for a Mac. On other systems, use Ctrl where it says Cmd.

**Entities**

- The list on the left shows the scene. An entity with a parent is listed under it.
- The buttons above the list add, duplicate and delete. A right click on an entity offers the same, and **Add Child**, which makes a new entity with this one as its parent.
- Drag an entity onto another to make that its parent, or between two others to move it there. It stays where it is on the screen.
- Entities further down the list are drawn on top of those above.
- Deleting, duplicating and moving an entity include its children.

**The scene**

The middle of the editor shows the running game. You can work in it while the game is paused:

- Click an image to select its entity. If several are on top of each other, you get the one in front. Click an empty place to select nothing.
- Drag it to move it. The whole drag is one step for undo, and Escape takes you back to before it.
- The arrow keys move the selected entity by 1 pixel, or by 10 if you hold Shift.
- An entity without an image has nothing to click on. Select it in the list, and a small diamond shows where it is. You can drag that.

Moving an entity moves its children too.

**Playing**

- **Play** opens the game in its own window, where the mouse and keyboard are the game's. **Pause** and **Stop** hide that window again, and so does closing it, which pauses.
- The editor keeps showing the game while it plays, and you can still select entities there and change their values. To drag them, pause first: while the game plays, the scripts decide where things are.
- **Stop** puts the scene back the way you edited it. Whatever the scripts did is gone.

**Components**

- **Add component** lists images and all of the game's scripts.
- The cross on a component's header removes it.

**Values**

- Press Enter, or leave the field, to make an edit count. The game follows at once.
- Press Escape to cancel an edit.
- Tab goes to the next value. The up and down arrow keys change a number by 1, or by 10 if you hold Shift.
- Click a header, such as **Transform**, to fold what is below it.

**The log**

- Click **Log** in the bottom right corner to see what the game reports: messages, warnings and errors. The button counts the errors.
- To write a message of your own, call `ctx.Log("hello")` in a script. The line shows which script it is from, and a click on it selects the entity.
- What the game prints, for example with `fmt.Println`, shows up too.
- If the game crashes, Go's report of what happened is here.
- **Only problems** leaves out everything but warnings and errors.

**Undo and save**

| Shortcut | What it does |
|---|---|
| Cmd+Z | Undoes your last edit. While you type in a field, it undoes typing. |
| Shift+Cmd+Z | Makes the edit again |
| Cmd+S | Saves the scene |
| Cmd+N | Adds an entity |
| Shift+Cmd+N | Adds a child to the selected entity |
| Cmd+D | Duplicates the selected entity |
| Backspace | Deletes the selected entity, when you last clicked in the list or the scene |

Only your own edits are saved, never what the scripts did. The window's title says when there is something to save, and the editor asks before it closes without saving. Saving rewrites the whole scene file, so comments in it are lost.

**What happens when you save a file**

| You save | What happens |
|---|---|
| A script | The game loads it within about a second and carries on. |
| Other Go code, such as `main.go` | A new version of the game takes over after a few seconds, with everything where it was. |
| Code with a mistake in it | The editor shows the error, and the game carries on with the old code. |
| The scene | The editor loads it. If you have edits that are not saved, it asks which of the two to keep when you save. |
| An image | Restart the editor to see it. |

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

The editor has a copy of the scene of its own. Everything you change is a small message, such as "set Radius to 60" or "remove this entity". It is carried out on that copy and sent to the running game, which carries it out too. Each change has an opposite, and that is what undo uses. This is how Stop can bring your scene back after the scripts have moved everything around.

What you see in the editor is a picture of the running game. The game draws the scene the way it draws it for players, and sends the picture over the same connection, up to 60 times a second while things move. The editor adds only the outline around what you have selected. When you click, it asks the game what is at that point.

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
