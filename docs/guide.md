# A guide to Gomeng

Gomeng is a small engine for making games in Go, in 2D, in 3D or in a mix of both, with a visual editor. You write a game's behaviour as short Go scripts, place things in a scene, and watch the game change as you edit it.

It is a hobby project at an early stage. Today it can show images, bring them to life with scripts, react to the mouse and keyboard, show menus and windows, play sound, find ways through a map, show a scene at an angle, mix 2D with 3D models, light and shadows, save, and change while it runs.

This guide explains the ideas first, then walks you through adding something to a game, and ends with how it works inside. You need to know a little Go.

## Install it

Gomeng is one program, called `gomeng`, that you use in a terminal. The editor is in it. To install it, you need:

- [Go](https://go.dev/dl) 1.27 or newer.
- [Git](https://git-scm.com).
- On a Mac and on Linux, a C compiler. A Mac gets it with `xcode-select --install`. On Debian 13, this installs it, together with what the editor's window needs: `sudo apt install gcc pkg-config libgtk-4-dev libwebkitgtk-6.0-dev`.

With these in place, install it:

```sh
go install github.com/fredrikkvalvik/gomeng/cmd/gomeng@main
```

The first time takes a few minutes. On a Mac, warnings that begin with `ld: warning` are harmless.

```sh
gomeng
```

This lists what it can do. If the terminal does not find it, add the folder where Go puts programs to your `PATH`. That is what `go env GOBIN` says, or if it says nothing, the folder `bin` in the one of `go env GOPATH`.

`gomeng help edit` explains one command, here `edit`. `gomeng help completion` tells how your terminal can complete the names of commands when you press Tab.

## Try it

```sh
gomeng new my-game
cd my-game
gomeng edit
```

The first command makes a small game in a folder of its own. The last one opens it in the editor: an orange square on black. The first start takes a while, because the game is being compiled.

1. Click the square. Its values appear on the right.
2. Drag it to another place. Its `Position` follows.
3. Click the **Play** button, the triangle at the top left. The game opens in a window of its own. Move the square with the arrow keys.
4. In the editor, set `Speed` to 50 and press Enter. The square is slow now.
5. Click the **Stop** button next to Play. The game's window closes, and the square goes back to where you put it. Your new speed stays.

Then try changing the code. With the game playing, open `scripts/player.go` in the folder of the game, change `way.Mul(p.Speed * dt)` to `way.Mul(-p.Speed * dt)`, and save. The square now goes the wrong way.

You can also play without the editor. Close it, and type this in the folder of the game or in any folder inside of it:

```sh
gomeng run
```

It ends when you close the window of the game, or press Ctrl+C in the terminal.

## Get the examples

Gomeng comes with a few [games to try and learn from](#the-examples). This makes a new game that is a copy of one, here of `bird`, and starts it:

```sh
gomeng new my-bird --example bird
cd my-bird
gomeng run
```

The copy is a game of your own. Open it with `gomeng edit`, and change whatever you like.

Many chapters of this guide use an example in the folder of Gomeng itself. To follow them, get that folder. You also need [mise](https://mise.jdx.dev), which installs the right version of Go and runs the commands of the project:

```sh
git clone https://github.com/fredrikkvalvik/gomeng
cd gomeng
mise trust
mise install
mise run editor
```

`mise trust` allows the commands of this project, and is needed once. The last one opens the editor with the example `mover`, a square that flies in a circle when you play it. With a name behind it, it opens another example, such as `mise run editor bird`.

`mise run install`, in this folder, installs `gomeng` from it.

## The words

A game is made of these. They mean the same in the editor, in the files and in code.

| Word | What it is |
|---|---|
| **Entity** | One thing in the game: a tower, a button, the camera. By itself it has a name and a place. |
| **Component** | One ability of an entity. `Sprite` shows an image, and `Text` shows words. [All of them](#the-components) are listed further down. |
| **Script** | A component that you write, in Go. The engine calls it many times a second, and it decides what its entity does. |
| **Template** | A saved entity that can be placed many times. It is what something is made of. |
| **Scene** | A place with entities in it, such as a level or a menu |
| **Entry** | The facts about one kind of thing: an archer costs 3 and shoots 4 units far |
| **Table** | A list of entries of one type, such as all towers. It is to entries what a scene is to entities. |
| **Asset** | A file made elsewhere: an image, a sound, a model |

*Data* is the word for all tables together.

An entity can have a **parent**. It then moves, turns and scales along with the parent, the way a turret follows its tank.

In the editor, you open a place, which is a scene, a template or a table. You select a thing in it, an entity or an entry, and the **Inspector** on the right shows it. Every entry also has a **workbench**: a window of its own, for working on it at length.

### Making a kind of thing

Say your game has gems, some red and some small. Three pieces make them, and each answers one question:

| Question | Answer |
|---|---|
| What is a gem made of? | A template, with a sprite and a script |
| Which kinds are there? | A table, with an entry for each |
| Which kind is this one? | A field in the script, called `Kind`, that refers to an entry |

The script has the type of the entries and the field:

```go
package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.RegisterData("gems", func() GemKind { return GemKind{Size: 0.5, Color: "#ffffff"} })
	script.Register(func() script.Script { return &Gem{} })
}

// GemKind is what all gems of one kind have in common.
type GemKind struct {
	Size  float64
	Color script.HexColor
}

// Gem makes its entity look like its kind.
type Gem struct{ Kind script.Ref[GemKind] }

func (g *Gem) ScriptName() string { return "Gem" }

func (g *Gem) Start(ctx script.Context) {
	if kind, ok := g.Kind.Get(); ok {
		ctx.SetTint(kind.Color.Color())
		ctx.SetScale(script.Vec2{X: kind.Size, Y: kind.Size})
	}
}
```

To try it, save this as `examples/mover/scripts/gem.go`, and open that game with `mise run editor`. The next chapters explain each step, so come back later if one is unclear.

1. In the editor, click the arrow above the list. This leads to the project, which has all scenes, templates and tables.
2. Click **gems** under **Data**, then the plus above the table. In the inspector, set its `Key` to `ruby`, click the small box of its `Color`, and pick a red. Add another one with the key `pearl` and the `Size` 0.3.
3. Go back to the project. Click the plus above the list, choose **New Template**, and call it `gem`. Click its entity in the list. With **Add component** on the right, give it a **Sprite** with the `Image` `square.png`, and **Script: Gem**. Press Cmd+S.
4. Go back to the scene `main`. In the panel **Files**, choose **Templates** in the menu, and drag `gem` into the scene, twice.
5. Select each one, and choose its `Kind` in the inspector.
6. Click **Play**. Each gem looks like its kind.

To make all rubies larger, change the `Size` of that entry. To add a third kind, add an entry.

In a real game, scripts make most of the things. A script that makes one tells it in a [message](#sending-messages) which kind it is. `examples/defense/scripts/tower.go` does both: its `Start` is for a tower that you put in the scene, and `Become` for one that a card builds.

## What a game looks like

The example game in `examples/mover` has these parts:

| File or folder | What is in it |
|---|---|
| `game.toml` | The [settings of the game](#the-settings-of-a-game): its title and size, and which scene to start with |
| `main.go` | Starts the game. You never have to change it |
| `scenes/` | The scenes |
| `scripts/` | The scripts, one per file |
| `assets/` | Images, models, sounds and fonts, in folders of your own if you like |

A game can also have a `templates/` folder, which the chapter [Scripts that work together](#scripts-that-work-together) explains, and a `data/` folder. In there are the frames of [images that move](#images-that-move), and the [numbers](#data) of things such as enemies and cards.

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

There is one entity with two components. The position counts from the top left corner, and Y grows downwards. It is in [units](#units), and in this game a unit is one pixel. `fields` holds the settings for the script.

## Add something of your own

Let's add a second square that goes back and forth.

### Write the script

`gomeng` can make the file for it:

```sh
cd examples/mover
gomeng generate script Patrol
```

That is `scripts/patrol.go`. In it is a script that does nothing yet. Open it in your code editor, and replace what is in it with this:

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
	Distance float64 // how far it goes to each side, in units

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

Only `ScriptName` is required.

### Put it in the scene

Open the editor with `mise run editor`, or go back to it if it is still open.

1. The images of the game are under the scene. Drag `square.png` from there into the scene, below the big square. A new entity appears there, already selected.
2. On the right, set its `Name` to `Guard`, and its `Scale` to 0.5 and 0.5.
3. Click **Add component** and choose **Script: Patrol**. Set its `Distance` to 200.
4. Click **Play**. The small square now patrols below the big one.
5. Press Cmd+S to save the scene. If you look in `examples/mover/scenes/main.toml`, you will find your guard at the end.

If something goes wrong on the way, press Cmd+Z to go back a step.

### Say what a setting means

Rest the mouse on the name `Distance` in the editor, and a small window says "how far it goes to each side, in units". That is the comment behind the field in `patrol.go`. `Speed` has none, so nothing shows there.

1. Write a comment behind `Speed` too, and save the file:

   ```go
   Speed    float64 // how fast it goes: at 1, there and back takes about 6 seconds
   ```

2. After a moment, rest the mouse on the name `Speed` in the editor.

A name of several words has spaces in the editor: a field called `JumpHeight` reads as **Jump Height** there.

A longer comment can be on lines of its own above the field. This works for everything that you fill in: settings of scripts, [data](#data), the engine's own [components](#the-components), and those of [packages](#components-and-systems-of-a-package). Say what the field does and what it is counted in, such as units or seconds, because its name rarely says that.

### Show a setting in the scene

Some settings are easier to see than to read. A distance is one: is 60 far? A *gizmo* draws such a setting around the selected entity in the editor, and you can drag it to change it. Players never see it.

To ask for one, write a tag after the field:

```go
Reach float64 `gizmo:"radius"`
```

| Tag | For | What you see |
|---|---|---|
| `gizmo:"radius"` | a `float64` | A circle around the entity. Drag it anywhere to make it larger or smaller. |
| `gizmo:"box"` | a `script.Vec2` | A rectangle that reaches this far to each side. Drag a side or a corner. |
| `gizmo:"point"` | a `script.Vec2` | A place next to the entity, counted from the entity. Drag the dot. |
| `gizmo:"size"` | a `script.Vec2` | A rectangle that is this wide and high, and that grows and turns with the entity. Drag a side or a corner. |

The rectangle of a size is around the entity. For one around another place, name the setting that has the place:

```go
Door script.Vec2
Hole script.Vec2 `gizmo:"size" around:"Door"`
```

You see the gizmos of everything on the entity, and those of one component have handles to drag. A click on the header of a component, or on one of its fields, chooses it, and its header is then a little bluer. Until you choose one, it is the first, with the place and size of the entity itself.

A setting can also refer to something else in the game, such as a sound: `Hit script.SoundRef`. Such a setting is a **reference**, and its type says to what:

| Type | What it refers to | What takes it |
|---|---|---|
| `script.SoundRef` | A sound in `assets/` | [`sound.Play`](#sound) |
| `script.ImageRef`, `script.ModelRef`, `script.FontRef` | An image, a [model](#models) or a font in `assets/` | Components such as `Sprite` and `Text` |
| `script.TemplateRef` | A [template](#making-and-removing-entities) | `ctx.Spawn` |
| `script.SceneRef` | A [scene](#going-to-another-scene) | `ctx.SwitchScene` |
| `script.EntityRef` | Another [entity](#finding-entities) in the same scene or template | `ctx.Entity` |
| `script.ActionRef` | An [action](#reacting-to-the-keyboard) of the player, such as a jump | `input.Held` |
| `script.SheetRef`, `script.AnimationRef` | A [sheet](#images-that-move) of frames, or an animation in one | `Sprite` |
| `script.ModelAnimationRef` | An animation in the file of a [model](#models) | `Model` |
| `script.TileGroupRef` | A [kind of tiles](#kinds-of-tiles), such as walls | `tiles.InGroup` |
| `script.Ref[T]` | An entry of your own [data](#data), whose type is `T` | Its method `Get` |

In the editor, such a field is a button with the name of what it refers to. Click it to see what the game has of that kind, and [choose something else](#working-in-the-editor). New files in `assets/` show up there by themselves.

Your script never has the name of a thing in it. It passes the field on, as in `sound.Play(ctx, l.Hit)`. So you can give an entity, an entry or an animation of a sheet another name in the editor, and everything that refers to it follows.

An empty field has a mark in the editor, and so has one whose file or entity is gone. The log says so too when the game plays. If the script can do without, say that with a tag, and ask `IsSet` where it matters:

```go
Miss script.SoundRef `optional:"true"` // for a hit that does nothing
```

Only settings can have a gizmo, so the name of the field must start with a capital letter. If a tag is misspelled, or does not fit its field, the log says so. The values of data can have gizmos as well, see [See and drag a value in the preview](#see-and-drag-a-value-in-the-preview).

Try it with a lamp that lights up while the square is near. Create `examples/mover/scripts/lamp.go`:

```go
package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Lamp{Reach: 90} })
}

// Lamp lights up while something is near.
type Lamp struct {
	For   script.EntityRef
	Reach float64 `gizmo:"radius"`
}

func (l *Lamp) ScriptName() string { return "Lamp" }

func (l *Lamp) Update(ctx script.Context, dt float64) {
	guest, ok := ctx.Entity(l.For)
	if !ok {
		return
	}
	light := script.Color{R: 0.3, G: 0.3, B: 0.3, A: 1}
	if ctx.Position().Distance(guest.Position()) < l.Reach {
		light = script.White()
	}
	ctx.SetTint(light)
}
```

1. Add an entity called `Lamp`, with the `Position` 320 and 60, and the `Scale` 0.5 and 0.5.
2. Add a **Sprite** with the `Image` `square.png`, and **Script: Lamp**. A circle appears around the lamp.
3. The field `For` is still empty, and has a mark. Drag **Square** from the list on the left onto it.
4. Click **Play**. The lamp lights up whenever the square passes through the circle.
5. Click the header **Lamp** on the right. The circle is brighter now.
6. Drag it while the game plays. The larger it is, the longer the lamp stays on.
7. Press Cmd+Z to undo that.

### Try it: a moon that goes around

A gizmo is always around its own entity, and moves along with it. So put a setting on the entity that is in the middle of it. For something that flies in a circle, that is not the thing that flies: it is the place it flies around. Make that place an entity too, and the parent of what moves.

Create `examples/mover/scripts/orbit.go`:

```go
package scripts

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Orbit{Speed: 2, Radius: 60} })
}

// Orbit moves the children of its entity in a circle around it.
type Orbit struct {
	Speed  float64 // radians per second
	Radius float64 `gizmo:"radius"`

	state orbitState
}

type orbitState struct{ Angle float64 }

func (o *Orbit) ScriptName() string { return "Orbit" }

func (o *Orbit) Update(ctx script.Context, dt float64) {
	o.state.Angle += o.Speed * dt
	for _, child := range ctx.Children() {
		child.SetPosition(script.Vec2{
			X: math.Cos(o.state.Angle) * o.Radius,
			Y: math.Sin(o.state.Angle) * o.Radius,
		})
	}
}

func (o *Orbit) SaveState() ([]byte, error) { return script.Encode(o.state) }

func (o *Orbit) LoadState(data []byte) error { return script.Decode(data, &o.state) }
```

The position of a child counts from its parent, so the script does not need to know where the middle is.

1. Add an entity called `Planet`, with the `Position` 500 and 120, and **Script: Orbit**. It has no image, so the scene shows a small diamond in the middle of the circle.
2. Add another entity called `Moon`, with the `Scale` 0.3 and 0.3, and a **Sprite** with the `Image` `square.png`.
3. In the list on the left, drag **Moon** onto **Planet**.
4. Click **Play**, and then **Planet** in the editor's list. The moon follows the circle.
5. Click the header **Orbit** on the right, and drag the circle while the game plays. The moon flies closer or further away.

The same works for an area that enemies guard: the area is an entity with a radius, and the enemies are its children. You can then move an enemy without moving the area, and move the area with all its enemies.

### Seeing what players do not see

Why does the hero stop here, and what is it that catches my click? The answer is often something that has no image. An *overlay* draws such a thing with lines, over the picture of the game, for you alone. You see it in the editor and in the window of the game that you play from there, and an exported game has none.

Every game has these two:

| Overlay | What it shows |
|---|---|
| **Areas** | Where things react to the mouse, such as buttons |
| **Hidden** | Where things are that are hidden now |

Packages bring more, such as [the colliders](#seeing-what-things-touch) of `physics2d`, and so can your scripts.

- **View > Overlays** lists them all. Choose the ones you want to see. You can choose as many as you like.
- The button **Overlays**, next to **Play**, **Pause** and **Stop**, shows and hides all that you have chosen. Use it while you play, too.
- A component with an overlay has a button in its header that chooses the same one.
- **View > Overlays > Hide Pictures** leaves out the game's own pictures, so that only the lines are left.
- An entity that you have selected shows the overlays of its own components in the editor, even if they are off.

The editor remembers all this for each game, on this computer.

A script has an overlay if it has the method `Overlay`. The engine calls it for each entity with the script, and the overlay has the name of the script. This one is for [the lamp](#show-a-setting-in-the-scene), and shows whom it waits for. Add it to `lamp.go`:

```go
// Overlay shows whom the lamp waits for.
func (l *Lamp) Overlay(ctx script.Context, lines script.Lines) {
	guest, ok := ctx.Entity(l.For)
	if !ok {
		return
	}
	if ctx.Position().Distance(guest.Position()) < l.Reach {
		lines.Color(script.Color{R: 0.3, G: 0.9, B: 0.4, A: 1})
	}
	lines.Path(ctx.Position(), guest.Position())
}
```

1. Save the file, choose **View > Overlays > Lamp**, and click **Play**. A line goes from the lamp to the square.
2. Watch it turn green whenever the square is near enough.
3. Click the button **Overlays**, and the line is gone from the game's window. The editor keeps it as long as the lamp is selected.

These draw, and all places count from where the `Position` of the entity does:

| Method | What it draws |
|---|---|
| `lines.Color(color)` | Nothing. It is the color of all that comes after it. |
| `lines.Path(a, b, c)` | A line through places, as many as you like |
| `lines.Loop(a, b, c)` | The same, and back to the first |
| `lines.Circle(middle, radius)` | A circle |
| `lines.Path3D`, `lines.Loop3D` | The same in the [3D world](#3d), with places that are a `script.Vec3` |
| `lines.Circle3D(middle, axis, radius)` | A circle there. `axis` is the direction from which it looks round: with `script.Vec3{Y: 1}`, it lies on the ground. |

An overlay only draws. It is also called while the game is paused or has not started, so it cannot rely on `Start`. If it tries to change an entity, the log says so, and it stays off until you save a script.

### Add a second scene

Most games have more than one scene: a menu, a map, a level. The arrow above the list of entities leads out of the open scene, to the project: a list of all its scenes, templates and data. A scene called `main` is the file `scenes/main.toml`.

1. Click the arrow, then the plus above the list. Choose **New Scene**, type `menu`, and press Enter.
2. The new scene is empty. Add entities to it as before, and save. For one in 3D, see [that chapter](#3d).
3. Click the arrow again and then `main` to go back.

Every scene is a file in the `scenes` folder. Players start in the one with the house in the list. To let them start in another, right-click that and choose **Start with This Scene**. The first one is then a scene like all others, and you can delete it.

### The settings of a game

At the top of the project is **Game settings**. Click it, and the panel on the right shows what counts for the whole game: its title, the size of its screen, and the scene that it starts with. Cmd+Z and Cmd+S work there too. The file is `game.toml`, in the folder of the game. This is the one of `examples/bird`:

```toml
format = 1
title = "Bird"
width = 288
height = 320
start = "main"
```

What the file leaves out has its usual value, which the editor shows in grey.

| Setting | See |
|---|---|
| **Title** | The text at the top of the window |
| **Version** | [What to do before you export](#before-you-export) |
| **Width**, **Height**, **Unit Pixels**, **Filter**, **Small Screen**, **Whole Steps** | [Choosing a look](#choosing-a-look) |
| **Start** | The scene that players start in |
| **Global** | [The global scene](#going-to-another-scene), if the game has one |

When you change one of these, the game starts over with the scene that you have open.

## Your first own game

This chapter makes a small game from nothing: the player collects coins. In the end you have a file that you can give to somebody.

Many of the later chapters add something to this game. They need only its player, so to begin with one of those, just [make the game](#make-it).

### Make it

You can make a game in the terminal, as in [Try it](#try-it), or in the editor:

1. Open the editor with `gomeng edit`. Outside of a game, it opens the last one that you had open. Choose **File > New Project…**.
2. Type `Coin Hunt`. The line below shows the folder that it will get. Click **Choose…** to put it somewhere else.
3. Click **Create**. Getting the engine takes a moment, the first time longer. Then the game opens.
4. Click **Play**, and move the square with the arrow keys. Click **Stop**.

You also find it under **File > Open Recent**.

The folder has the parts from [What a game looks like](#what-a-game-looks-like), and these:

| File | What is in it |
|---|---|
| `main_test.go` | A [test](#testing-a-game) that plays the game |
| `data/actions.toml` | Which [keys](#reacting-to-the-keyboard) do what |
| `go.mod`, `go.sum` | Which version of the engine the game uses |
| `mise.toml` | For those who use [mise](https://mise.jdx.dev): the version of Go, and the tasks `dev`, `test` and `export`, which are `gomeng run`, `gomeng test` and `gomeng export` |

Look into its [settings](#the-settings-of-a-game): they have more choices, such as a small screen for pixel art.

### Add a coin

A coin needs an image and a script.

1. Put a small PNG image in the folder `assets`, and call it `coin.png`. If you have none, copy `player.png`.
2. In the editor, drag `coin.png` from the panel below the scene to a place next to the player. Set the `Name` of the new entity to `Coin`, and its `Scale` to 0.5 and 0.5.
3. Click **Add component** and choose **New Script…**, the last one in the list. Type `Coin` and press Enter. The entity gets a new script, and its file `scripts/coin.go` opens in your code editor. The first time, Gomeng [asks for the command](#working-in-the-editor) that opens it.
4. Replace what is in the file with this, and save it:

```go
package scripts

import (
	"math/rand"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Coin{Reach: 24} })
}

// Coin jumps to another place when the player comes close.
type Coin struct {
	Reach float64 `gizmo:"radius"` // units
	Found int
}

func (c *Coin) ScriptName() string { return "Coin" }

func (c *Coin) Update(ctx script.Context, dt float64) {
	player, ok := script.Find[Player](ctx)
	if !ok {
		return
	}
	if ctx.Position().Distance(player.Position()) > c.Reach {
		return
	}
	c.Found++
	ctx.SetPosition(script.Vec2{X: 20 + 600*rand.Float64(), Y: 20 + 320*rand.Float64()})
}
```

`Find` returns the entity that has the script in the square brackets, here `Player`. `Distance` is how far away it is. `Found` counts the coins.

5. Back in the editor, the script has its values now. The circle around the coin is its `Reach`. Click the header **Coin** on the right, and you can drag it.
6. Click **Play** and collect some. While the coin is selected in the editor, `Found` counts up.
7. Click **Stop**, and press Cmd+S.

### Give it to somebody

Choose **File > Export…**, or run `gomeng export` in the folder of the game. The folder `build` then has a file for Windows and one for Linux. [Giving the game to players](#giving-the-game-to-players) has the details.

### Get a newer engine

A new game gets the engine that belongs to your `gomeng`, and keeps it until you say otherwise. To get a newer one, install the program again, and then run `gomeng update` in the folder of the game:

```sh
go install github.com/fredrikkvalvik/gomeng/cmd/gomeng@main
gomeng update
gomeng test
```

The last command shows whether the game still works. `gomeng update` never gives a game an older engine than it has.

The program and the engine of a game talk to each other, so they have to fit. If they do not, `gomeng edit` and `gomeng export` say so, and what to do. The examples in the folder of Gomeng always have the engine that is in there too, so there is nothing to update.

## Scripts that work together

So far, every script minds its own entity. In this chapter, enemies come into [Coin Hunt](#your-first-own-game): they walk across the screen, the player beats those that come close, and each one gives gold.

Create `scripts/enemies.go` in the folder of the game. The next sections explain what is in it:

```go
package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Spawner{Count: 5, Pause: 1} })
	script.Register(func() script.Script { return &Enemy{Speed: 80, Health: 1, Reward: 1} })
	script.Register(func() script.Script { return &Sword{Reach: 60, Strength: 3} })
}

// EnemyDue tells the spawner that it is time for the next enemy.
type EnemyDue struct{}

// Damage hurts the entity it is sent to.
type Damage struct{ Amount float64 }

// EnemyDied is announced by an enemy that has no health left.
type EnemyDied struct{ Reward int }

// Spawner makes a wave of enemies, and goes to a scene when all of them are beaten.
type Spawner struct {
	Template script.TemplateRef
	Count    int
	Pause    float64         // seconds between two enemies
	Next     script.SceneRef `optional:"true"`

	Made, Died int // how far the wave is
}

func (s *Spawner) ScriptName() string { return "Spawner" }

func (s *Spawner) Handlers() []script.Handler {
	return []script.Handler{script.On(s.Make), script.On(s.CountDead)}
}

func (s *Spawner) Start(ctx script.Context) { s.Make(ctx, EnemyDue{}) }

func (s *Spawner) Make(ctx script.Context, due EnemyDue) {
	if s.Made == s.Count {
		return
	}
	s.Made++
	ctx.Spawn(s.Template, ctx.Position())
	ctx.After(s.Pause, EnemyDue{})
}

func (s *Spawner) CountDead(ctx script.Context, died EnemyDied) {
	s.Died++
	if s.Died == s.Count && s.Next.IsSet() {
		ctx.SwitchScene(s.Next)
	}
}

// Enemy walks to the left, and comes in again on the right.
type Enemy struct {
	Speed  float64 // units per second
	Health float64
	Reward int
}

func (e *Enemy) ScriptName() string { return "Enemy" }

func (e *Enemy) Handlers() []script.Handler { return []script.Handler{script.On(e.TakeDamage)} }

func (e *Enemy) Update(ctx script.Context, dt float64) {
	at := ctx.Position()
	at.X = script.Wrap(at.X-e.Speed*dt, -20, 660)
	ctx.SetPosition(at)
}

func (e *Enemy) TakeDamage(ctx script.Context, damage Damage) {
	if e.Health <= 0 {
		return
	}
	e.Health -= damage.Amount
	if e.Health <= 0 {
		ctx.Announce(EnemyDied{Reward: e.Reward})
		ctx.Destroy(ctx.Ref())
	}
}

// Sword hurts every enemy that is close to its entity.
type Sword struct {
	Reach    float64 `gizmo:"radius"`
	Strength float64 // damage per second
}

func (s *Sword) ScriptName() string { return "Sword" }

func (s *Sword) Update(ctx script.Context, dt float64) {
	for enemy := range script.All[Enemy](ctx) {
		if enemy.Position().Distance(ctx.Position()) < s.Reach {
			ctx.Send(enemy.Ref(), Damage{Amount: s.Strength * dt})
		}
	}
}
```

Then, in the editor:

1. Click the arrow above the list and then the plus. Choose **New Template**, type `enemy`, and press Enter. The template opens with one entity.
2. Set its `Position` to 320 and 180, and its `Tint` to `#ff6060`. Add a **Sprite** with the `Image` `player.png`, and **Script: Enemy**. Press Cmd+S.
3. Go back to the scene `main`. Add an entity called `Spawner` at 660, 180, just outside of the screen. Give it the **Script: Spawner**, and choose `enemy` for its `Template`.
4. Select **Player**, and add **Script: Sword**.
5. Press **Play**. Five red squares come in, one after the other. Those that come close to the player are gone.

While it plays, entities that scripts make show up at the end of the list, under **Made by scripts**. They are grouped by name, with a count. Click the arrow next to a group to open it, and select an entity to see its values, which can only be read. The button with two arrows, at the top right of the list, closes everything that is open, or opens everything if nothing is. **Stop** removes all of them.

### Making and removing entities

The enemies are copies of a **template**: an entity stored in a file of its own, with everything it needs. The project has the templates below the scenes.

A script makes a copy with `Spawn`, and says where it goes. `Spawner` makes each enemy where it is itself:

```go
ctx.Spawn(s.Template, ctx.Position())
```

`Destroy` removes an entity, here the one that the script is on:

```go
ctx.Destroy(ctx.Ref())
```

`Ref` returns a reference to an entity, a `script.EntityRef`. It is the same as in a [setting](#show-a-setting-in-the-scene) that you choose in the editor, and never changes. `Spawn` returns the one of the copy. The copy can also move along with another entity: `ctx.SpawnUnder` takes the reference to its parent first.

A new entity appears once all scripts have updated, and one that is destroyed goes away at the end. [When things happen](#when-things-happen) has the exact order.

### Finding entities

With a reference, `ctx.Entity` gives you the entity itself, so that you can read or change its position, rotation, scale, layer, tint and text, or hide it. It also says if there is one, because an enemy can be gone from one moment to the next. This is for a shot that follows an enemy, which it has in its field `Target`:

```go
target, ok := ctx.Entity(s.Target)
if !ok {
	ctx.Destroy(ctx.Ref()) // another shot was faster
	return
}
```

Keep the reference from one update to the next, and not the entity.

Where does a script get the reference from? There are four ways:

- **You choose it in the editor.** Give the script a field of the type `script.EntityRef`, and drag the entity from the list onto it. This is for what is in the same scene or template, such as the picture and the text of a card.
- **Another script tells it,** in a [message](#sending-messages).
- **`script.Find[Player](ctx)`** returns the entity with the script `Player`. It is for what there is one of.
- **`script.All[Enemy](ctx)`** goes through all entities with the script `Enemy`. That is how `Sword` looks for those that are close:

```go
for enemy := range script.All[Enemy](ctx) {
	if enemy.Position().Distance(ctx.Position()) < s.Reach {
		// …
	}
}
```

`Find` and `All` also take a [component](#the-components), such as `script.Find[script.Camera](ctx)`. `All` then has the component too: `for lamp, light := range script.All[script.Light](ctx)`.

`ctx.Children()` returns the children of the script's own entity, and `ctx.Parent()` its parent. Other entities have these two methods as well.

### Reading and changing components

A script can read and change the components of its own entity and of others. `script.Get` returns a copy of a component. Change the copy, and hand it to `script.Set`:

```go
if eye, ok := script.Get[script.Camera](entity); ok {
	eye.Zoom = 2
	script.Set(entity, eye)
}
```

In the square brackets is the type of the component. It is called the same as in [the list of components](#the-components), and its fields are the values that you see in the editor. `ok` is false if the entity has no such component. If you set something that cannot be, such as an image that does not exist, everything stays as it was and the log says why.

Two components are different: a `Tilemap` is read and changed [as a map](#reading-and-changing-a-map), and to change something in another script, [send it a message](#sending-messages).

### Sending messages

The sword has to hurt the enemies that are close. It does that with a **message**, which can be any Go type of your own:

```go
// Damage hurts the entity it is sent to.
type Damage struct{ Amount float64 }

// EnemyDied is announced by an enemy that has no health left.
type EnemyDied struct{ Reward int }
```

There are two ways to pass one on. `Send` gives it to one entity:

```go
ctx.Send(enemy.Ref(), Damage{Amount: s.Strength * dt})
```

`Announce` gives it to every script that wants to know:

```go
ctx.Announce(EnemyDied{Reward: e.Reward})
```

A script that wants messages has a method for each type, and lists those methods in `Handlers`. This is how an enemy takes damage:

```go
func (e *Enemy) Handlers() []script.Handler {
	return []script.Handler{script.On(e.TakeDamage)}
}

func (e *Enemy) TakeDamage(ctx script.Context, damage Damage) {
	// …
}
```

The type of the last argument, `Damage`, decides which messages the method gets. The sword does not know what an enemy is, so it could hurt anything that takes `Damage`.

A script can also send a message to itself, some time later. That is how `Spawner` waits between two enemies, see [Waiting](#waiting).

If no script handles a message, the log says so.

### Going to another scene

When the whole wave is beaten, the spawner goes to the scene in its field `Next`:

```go
ctx.SwitchScene(s.Next)
```

It can be the one that is open. Choose `main` for **Next**, and the next wave comes when the last enemy is beaten.

`ctx.Quit()` ends the game, for a button in your menu. While you play in the editor, it does what closing the game's window does: the game pauses.

A scene always starts from the beginning. That raises a question: where does the gold stay?

In the **global scene**, which is always there while the others come and go. It is a scene like any other, and has a globe in the list of the project. A right click on a scene and **Make Global** gives it this role. In the [settings of the game](#the-settings-of-a-game), the field **Global** says which one it is, and **None** there means that the game has no such scene.

One script, `Bank`, has the gold, and another one, `Purse`, shows it. Create `scripts/gold.go`:

```go
package scripts

import (
	"fmt"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Bank{} })
	script.Register(func() script.Script { return &Purse{} })
}

// GoldChanged is announced by the bank, and GoldAsked by those who want to know.
type (
	GoldChanged struct{ Gold int }
	GoldAsked   struct{}
)

// Bank is in the global scene, and owns the gold of the player.
type Bank struct{ Gold int }

func (b *Bank) ScriptName() string { return "Bank" }

func (b *Bank) Handlers() []script.Handler {
	return []script.Handler{script.On(b.TakeReward), script.On(b.Tell)}
}

func (b *Bank) TakeReward(ctx script.Context, died EnemyDied) {
	b.Gold += died.Reward
	ctx.Announce(GoldChanged{Gold: b.Gold})
}

func (b *Bank) Tell(ctx script.Context, asked GoldAsked) {
	ctx.Announce(GoldChanged{Gold: b.Gold})
}

// Purse shows the gold in the Text of its entity.
type Purse struct{}

func (p *Purse) ScriptName() string { return "Purse" }

func (p *Purse) Handlers() []script.Handler { return []script.Handler{script.On(p.Show)} }

func (p *Purse) Start(ctx script.Context) { ctx.Announce(GoldAsked{}) }

func (p *Purse) Show(ctx script.Context, changed GoldChanged) {
	ctx.SetText(fmt.Sprintf("Gold: %d", changed.Gold))
}
```

1. In the project, make a new scene called `global`. Add an entity called `Bank` to it, with **Script: Bank**, and save.
2. Click the arrow above the list, right-click `global`, and choose **Make Global**.
3. In `main`, add an entity called `Gold` at 60, 20, with a **Text** and **Script: Purse**. Save.
4. Press **Play**. Every enemy that you beat gives gold, and it is still there in the next wave.

No other script can change the gold, so if the number is ever wrong, there is only one file to look in.

**Asking the global scene.** When a scene begins, `Purse` does not know yet how much gold there is. So it asks in its `Start`, with `GoldAsked`. The answer is the message that it listens for anyway, `GoldChanged`. It arrives in the same update. If only the one who asks should get it, put its reference into the question, such as `GoldAsked{By: ctx.Ref()}`, and answer with `ctx.Send(asked.By, …)`. [What keeps what](#what-keeps-what) has an example.

### Try it: a boss

1. Click the arrow above the list and then the plus. Choose **New Template**, type `boss`, and press Enter. The template opens with one entity.
2. Set its `Position` to 320 and 180, so that you can see it, and its `Scale` to 2 and 2. A copy goes where the script puts it, so the position is only for you.
3. Add a **Sprite** with the `Image` `player.png`.
4. Add the script **Enemy**, so that the sword hurts it. Set its `Health` to 5 and its `Reward` to 5.
5. Press Cmd+S, and go back to `main`.
6. Select **Spawner** in the list. Set its `Template` to `boss` and its `Count` to 1.
7. Press **Play**. One large enemy appears. Stay close to it until it is beaten, and it gives five gold.

### Placing a template many times

A template can also be placed in a scene by hand, as often as you like. Every placed one stays **linked** to the template: when the template changes, they all change with it. The rocks in the sea of the example `examples/ferry` are made that way:

```sh
mise run editor ferry
```

1. Click the arrow above the list, choose the scene `day`, and type `rock` in **Search**. Rocks have the icon of a template in front of their name.
2. Select one. Next to **Template** is the name of its template, and an arrow that opens it. Click the arrow.
3. Set the three numbers of `Scale` to 1, and press Cmd+S.
4. Go back to `day`. The rocks are smaller now, all but one: the last in the list is still huge, because it has a `Scale` of its own.

To place one more, choose **Templates** in the menu of the [files panel](#working-in-the-editor), and drag `rock` into the scene.

A placed template follows its template in everything until you set a value on it. From then on it keeps that value, and an arrow next to the value says so. Click the arrow to follow the template again. The position and the rotation are always its own.

The template also decides which entities and components there are. You can put more entities under a placed one, such as a flag on a tower, but to change what comes from the template, open that. The line **Template** has three buttons:

| Button | What it does |
|---|---|
| Curved arrow | Everything follows the template again, except the place |
| Broken chain | Unlinks it: it becomes ordinary entities that you can change as you like |
| Arrow to the right | Opens the template |

To make a template of something that is in a scene already, select it and click **Make a template of it** above the list, or right-click it and choose **Make Template**. Type a name for the template and press Enter. The entity and everything under it move to the template, and a linked one takes their place.

Templates can hold other templates, but not themselves. Copies that a script makes with `Spawn` are not linked: they are made from the template as it is at that moment.

### Organising a larger game

Begin with all scripts in the folder `scripts`, which is one Go package, and one file for each thing in the game. For a tower, the file `tower.go` has everything about towers: the type of its [data](#data), its script, and the [preview and tools](#making-your-own-tools) for it. If towers have a workbench of their own, that goes in a file beside it, such as `towerworkbench.go`.

When a part of the game stands on its own, give it a package. Name that after its subject, such as `enemies` or `towers`, so that what belongs together stays together. A folder in front of the name of a script does that:

```sh
gomeng generate script enemies/Boss
```

This makes `scripts/enemies/boss.go`. If the package is new, it also adds this line to the imports in `scripts/scripts.go`:

```go
_ "my-game/scripts/enemies"
```

The game has only the scripts of packages that are imported there. `my-game` is the name of the game's module, which is in `go.mod`. **New Script…** in the editor takes names with a folder too.

- All packages of the game load again when you save a file in one of them.
- Every script in the game needs a name of its own, also when they are in different packages.
- Two packages cannot import each other. What both of them need, such as the [messages](#sending-messages) between enemies and towers, goes in a third one, such as `scripts/messages`. As `scripts` imports the others, they cannot import `scripts` either.

### The packages of the engine

A script imports `engine/script` for everything about itself, about entities and about the scene. The rest is in packages of their own, in the folder `packages`:

| Package | What it is for |
|---|---|
| [`input`](#reacting-to-the-keyboard) | What the player holds down, and where the mouse is |
| [`view`](#the-camera) | What the camera shows, and what is where on the screen |
| [`camera`](#the-camera) | Where a camera goes |
| [`sound`](#sound) | Sounds and music |
| [`saves`](#saving) | What is still there when the game is started again |
| [`random`](#luck) | Luck that can be repeated |
| [`physics2d`](#physics) | Things that fall, bounce and stop each other |
| [`trajectory`](#draw-how-something-flies) | How something flies from one place to another |
| [`particles`](#explosions-fire-and-smoke) | Explosions, fire, smoke and sparks |

Import a package at the top of the script that uses it:

```go
import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/input"
)
```

Most functions of these packages take `ctx` first, so that they know which entity is asking: `input.Held(ctx, p.Jump)`.

`sound` and `physics2d` also keep something for the whole game, such as what can be heard now. Such a package has a **system**, and a game lists its systems in `scripts/scripts.go`. A new game has the one for sound:

```go
func Host() *script.Host { return script.NewHost(sound.New()) }
```

[Making your own tools](#components-and-systems-of-a-package) shows how to write such a package.

## Text, the camera and the mouse

This chapter is about what the player sees, and how the game notices what the player does. The exercises go on with [Coin Hunt](#your-first-own-game).

### Showing text

A `Text` component shows words. Its `Size` is in pixels, and its `Color` is written as on web pages: `#ff0000` is red. You can also click the small box in front of it, and [pick a color](#picking-a-color). `Align` is `left`, `center` or `right`, and says which part of the text is at the entity's position. If you set a `Width`, longer lines wrap onto the next. To use a font of your own, put the TTF file in `assets` and its path in `Font`.

A script changes the text of its entity with `SetText`:

```go
ctx.SetText(fmt.Sprintf("Gold: %d", changed.Gold))
```

### What is on top

Every entity has a **layer**, a whole number. Higher layers are drawn on top of lower ones. Within a layer, the last in the list is on top. A layer is added to the one of the parent, so what is printed on a card comes along when the card is raised.

### Further down is in front

In a scene that is seen from above at a slant, a hero below a tree stands in front of it, and one above it is behind it. Give the entity that they are children of the component `DepthSort`. Everything that moves with it is then drawn by how far down the screen it is.

- Often, that entity is the map with the ground. The ground itself is drawn first, below everything that stands on it.
- What counts is the position of each child of that entity. What moves with a child, such as the sword of a hero, stays together with it.
- A map among the children is sorted row by row, or by its diagonals in an [isometric scene](#isometric-and-other-slanted-views). So a hero can walk between two rows of trees.
- Layers still count first. Leave the layers of everything that is to be sorted at 0, and use a higher one for something that is always on top, such as a speech bubble.

The position of a sprite is in its middle. If you have figures of different heights, sort them by their feet: set `origin = "bottom"` in their [sheet](#a-sheet-and-its-animations), and the lower edge of the image is at the position.

### The camera

Without a camera, you see the scene from its top left corner. If an entity has a `Camera` component, the screen centres on that entity instead. Move it, and you look at another part of the scene. Set its `Zoom` to 2, and everything is twice as large.

Cards and buttons should stay put when the camera moves. For that, give them the component `Fixed`. It also counts for everything that has them as a parent. Positions then start at the top left corner of the screen, and are in its pixels.

A script can move the camera like any other entity. `view.Shown(ctx)` says what it shows: `Center` and `Size` are in units, and `Pixel` is how large one pixel of a [small screen](#a-small-screen) is, or 0 if the game has none.

The package `camera` has the usual calculations.

| Function | What it returns |
|---|---|
| `Follow(from, to, haste, dt)` | A place on the way to another: far away it goes fast, and close by slowly |
| `Keep(at, view, area)` | The closest place from which nothing outside of the area can be seen |
| `AreaOf(tiles)` | The area of a [map](#maps) that is seen straight from above |
| `Snap(at, view)` | The closest place on a whole pixel of a [small screen](#a-small-screen), so that nothing trembles |

This moves a camera to the place `at`, but never past the edge of a map. `tiles` is the [map](#reading-and-changing-a-map):

```go
eye.SetPosition(camera.Keep(at, view.Shown(ctx), camera.AreaOf(tiles)))
```

And this is a script for a camera that follows something:

```go
package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/camera"
	"github.com/fredrikkvalvik/gomeng/packages/view"
)

func init() {
	script.Register(func() script.Script { return &Follow{Haste: 6} })
}

// Follow keeps the camera at another entity.
type Follow struct {
	Target script.EntityRef
	Haste  float64 // how soon it is there

	state followState
}

type followState struct{ At script.Vec2 }

func (f *Follow) ScriptName() string { return "Follow" }

func (f *Follow) Start(ctx script.Context) { f.state.At = ctx.Position() }

func (f *Follow) Update(ctx script.Context, dt float64) {
	if target, ok := ctx.Entity(f.Target); ok {
		f.state.At = camera.Follow(f.state.At, target.Position(), f.Haste, dt)
		ctx.SetPosition(camera.Snap(f.state.At, view.Shown(ctx)))
	}
}

func (f *Follow) SaveState() ([]byte, error) { return script.Encode(f.state) }

func (f *Follow) LoadState(data []byte) error { return script.Decode(data, &f.state) }
```

To try it, save it as `scripts/follow.go`, and add an entity at 320, 180 with a **Camera** and **Script: Follow**. Drag **Player** from the list onto its `Target`. Two things matter here:

- The camera comes after the player in the list of entities. Scripts update in that order, so it follows where the player is now.
- The script keeps the exact place in a field of its own, and calls `Snap` only for `SetPosition`. `Follow` goes on from the exact place. Otherwise its smallest steps would be rounded away.

### From one place to another

The position of an entity counts from its parent, or from the corner of the screen if it is `Fixed`. To compare two that do not count from the same place, let the package `view` convert one:

```go
at, ok := view.Convert(ctx, dragged.Position, ctx.Ref(), marker.Ref())
```

This takes a position as the script's own entity has it, and returns it as `marker` would have it. If you give `at` to `marker.SetPosition`, the marker is where the pointer is. In `examples/defense`, a card is `Fixed` and the towers are on the map, so this is how a card finds out where it was dropped.

`ok` is false if there is no answer, for example because one of the two entities is gone.

### Reacting to the mouse

An entity reacts to the mouse if it has an `Area` component. Leave its `Size` at 0 and 0, and it is as large as what the entity shows.

What the user does arrives as messages, which scripts handle like [any other](#sending-messages):

| Message | When it comes |
|---|---|
| `PointerEntered`, `PointerLeft` | The pointer comes onto the entity, or goes away |
| `Clicked` | The button was pressed and released on it |
| `DragStarted` | The user begins to drag it |
| `Dragged` | It is being dragged, and the pointer has moved |
| `DragEnded` | The button was released after a drag |
| `Dropped` | Another entity was dropped on this one |

Only the topmost area under the pointer gets the message. What is behind it hears nothing, so a click in a window never presses a button that the window covers.

The engine does not move anything by itself. This is how a card in a card game follows the pointer:

```go
func (c *Card) Follow(ctx script.Context, dragged script.Dragged) {
	ctx.SetPosition(ctx.Position().Add(dragged.Move))
}
```

### Reacting to the keyboard

An **action** is something that the player can do, such as `jump`. It has a list of keys. Scripts ask for the action, so you can change the keys without touching the code.

A game lists its actions in `data/actions.toml`:

```toml
format = 1

[[entry]]
key = "jump"
inputs = ["Space", "W"]
```

The editor shows this table under **Data**. There you type the keys of an action with commas between them: `Space, W`. A change counts at once, also while the game plays.

Six actions are in every game, even if the file does not have them. Scripts have a name for each of these:

| Action | In a script | Keys |
|---|---|---|
| `left`, `right`, `up`, `down` | `script.ActionLeft`, `script.ActionRight`, `script.ActionUp`, `script.ActionDown` | The arrow keys, and A, D, W and S |
| `confirm` | `script.ActionConfirm` | Enter and Space |
| `back` | `script.ActionBack` | Escape |

An entry with `inputs` gives one of them other keys. `inputs = []` takes all of its keys away.

To walk around, ask the package `input` for a direction in `Update`:

```go
way := input.Direction(ctx, script.ActionLeft, script.ActionRight, script.ActionUp, script.ActionDown)
ctx.SetPosition(ctx.Position().Add(way.Mul(p.Speed * dt)))
```

Its length is 1, or 0 if the player holds nothing, so walking at a slant is as fast as walking straight. Left and right together cancel out. For one line only, `input.Axis(ctx, script.ActionLeft, script.ActionRight)` returns -1, 0 or 1.

For an action of your own, the script has a field, and you choose the action in the editor:

```go
type Player struct {
	Speed float64
	Jump  script.ActionRef
}
```

`input.Held(ctx, p.Jump)` says if the player holds a key of it right now. For something that happens once per press, such as a jump or opening a menu, handle the message `KeyPressed`, and ask it with `Is`. It also arrives while the game is paused:

```go
func (p *Player) Press(ctx script.Context, pressed script.KeyPressed) {
	if pressed.Is(p.Jump) {
		p.jump(ctx)
	}
}
```

One key can belong to several actions, such as Escape to `back` and to one of yours that opens a menu. It is still one message, so look at everything that a press can mean in the same place:

```go
switch {
case ctx.Hidden() && pressed.Is(p.Pause):
	p.open(ctx)
case !ctx.Hidden() && pressed.Is(script.ActionBack):
	p.close(ctx)
}
```

While a [window](#panels-and-windows) is open, only its own scripts hear about keys. In a [menu](#using-a-menu-with-the-keyboard), the keys that move between the buttons and press them belong to the menu.

**The names of keys.** Letters are `A` to `Z`, digits `Digit0` to `Digit9`, and others are `Space`, `Enter`, `Escape`, `Tab`, `Shift`, `ArrowLeft` and so on. Capital letters matter. A key is named by its place on an American keyboard, so W, A, S and D are next to each other for everyone. The buttons of the mouse are keys too: `MouseLeft`, `MouseRight` and `MouseMiddle`.

A script can also ask for a certain key: `input.KeyHeld(ctx, script.KeyShift)`, and `pressed.Key` in the message. If `KeyHeld` gets a name that no key has, the script stops.

### Try it: another key to fly

1. Run `mise run editor bird`, and click **Play**. Space, the up arrow and the left button of the mouse make the bird fly.
2. In the editor, click the arrow above the list of entities, and then **actions** under **Data**.
3. Click the row **flap**. In the panel on the right, change **Inputs** to `Space, ArrowUp, MouseLeft, J`, and press Enter.
4. Go back to the game, and press J.

### Asking where the mouse is

`input.Pointer(ctx)` says where the mouse is, at any time and without an `Area`:

- **`Position`** counts from the same place as `ctx.Position()`, so you can compare the two.
- **`Inside`** says if the mouse is on the game's screen.
- **`Over`** refers to the entity whose `Area` or `Button` the mouse is on. `Over.IsSet()` is false if there is none.

The buttons of the mouse are keys, so an [action](#reacting-to-the-keyboard) can have them, and `script.MouseLeft`, `script.MouseRight` and `script.MouseMiddle` work with `input.KeyHeld` and `pressed.Key`. When the player turns the wheel, scripts get the message `Scrolled`; its `Move.Y` is above 0 for down.

A click on a `Button` is no action: with `MouseLeft` for `shoot`, clicking **Pause** does not shoot. `KeyHeld` and `pressed.Key` tell you about every click, so look at `Over` first if you use those.

`view.At(ctx, position)` returns everything that can be seen or touched at a position, the topmost first.

### Try it: a tower that you aim

This goes on with the [enemies](#scripts-that-work-together) in Coin Hunt.

1. Create `scripts/gunner.go`:

```go
package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/input"
)

func init() {
	script.Register(func() script.Script { return &Gunner{Strength: 4} })
}

// Gunner turns towards the mouse, and hurts the enemy under it.
type Gunner struct {
	Strength float64 // damage per second
}

func (g *Gunner) ScriptName() string { return "Gunner" }

func (g *Gunner) Update(ctx script.Context, dt float64) {
	mouse := input.Pointer(ctx)
	if !mouse.Inside {
		return
	}
	ctx.SetRotation(mouse.Position.Sub(ctx.Position()).Angle())
	if !input.KeyHeld(ctx, script.MouseLeft) {
		return
	}
	for enemy := range script.All[Enemy](ctx) {
		if enemy.Ref() == mouse.Over {
			ctx.Send(mouse.Over, Damage{Amount: g.Strength * dt})
		}
	}
}
```

2. Open the template `enemy`, add an **Area** to it, so that it notices the mouse, and save.
3. In `main`, add an entity called `Tower` at 320, 320. Give it a **Panel** with the `Size` 32 and 32 and the `Color` `#5a6988`, and **Script: Gunner**.
4. Right-click **Tower** in the list and choose **Add Child**. Call the new entity `Barrel`, and set its `Position` to 24 and 0. Add a **Panel** to it, with the `Size` 24 and 8 and the `Color` `#8b9bb4`.
5. Press **Play**. The barrel follows the mouse. Hold the button on an enemy for a moment, and it is beaten.

The barrel turns with the tower, because it is its child.

### Try it: a button that counts

Create `scripts/clicks.go` in the folder of Coin Hunt:

```go
package scripts

import (
	"fmt"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Clicks{} })
}

// Clicks shows how often its entity was clicked.
type Clicks struct{ Count int }

func (c *Clicks) ScriptName() string { return "Clicks" }

func (c *Clicks) Handlers() []script.Handler {
	return []script.Handler{script.On(c.Click)}
}

func (c *Clicks) Click(ctx script.Context, clicked script.Clicked) {
	c.Count++
	ctx.SetText(fmt.Sprintf("Clicked: %d", c.Count))
}
```

Then, in the editor:

1. Press **Stop** if the game is playing, and add an entity to `main`. Call it `Counter`, and set its `Layer` to 10, so that it is above everything else.
2. Add the components **Text**, **Area**, **Fixed** and **Script: Clicks**. Set the `Text` to `Click me`.
3. Set its `Position` to 160 and 60.
4. Press **Play**, and click the text in the game's window.

## Moving, aiming and luck

A place and a direction are both a `script.Vec2`, with an `X` and a `Y`. These methods calculate with them, so that a script says what it wants:

| You want | Write |
|---|---|
| The way from one place to another | `to.Sub(at)` |
| How far that is | `at.Distance(to)` |
| Only its direction, with a length of 1 | `to.Sub(at).Unit()` |
| To go on in a direction | `at.Add(way.Mul(speed * dt))` |
| To go a step towards a place, and stop there | `at.Toward(to, speed*dt)` |
| To slow down as you come closer | `at.Mix(to, script.Closer(5, dt))` |
| To be no faster than something | `speed.Limit(most)` |

`Toward` returns exactly the place it goes to once it is there, so `at == to` tells you that something has arrived. The 5 in `Closer` is its haste: with a higher one, it is there sooner.

In 3D, a place is a `script.Vec3`, which has these methods as well.

### Angles

Angles are in degrees, clockwise, and 0 is to the right. That is how the `Rotation` of an entity works, so this turns something towards a target:

```go
ctx.SetRotation(target.Sub(ctx.Position()).Angle())
```

- **`script.FromAngle(30)`** is the other way around: the direction of an angle.
- **`way.Rotated(15)`** turns a direction a little, such as for shots that fan out.
- **`script.RotateToward(angle, to, step)`** turns by a step, and takes the short way: from 350 to 10 is 20 degrees, not 340.
- **`script.ShortestTurn(from, to)`** says how far that is, and is below 0 to the left.

In 3D, `Front()` of a `Transform3D` is the way a model looks. A camera looks the other way.

### Numbers

`script.Clamp(health, 0, 100)` keeps a number between two others. `script.Wrap(choice+1, 0, 4)` begins again at 0 when it gets to 4, as in a menu. `script.Toward` goes to a number in steps, and `script.Part(20, 80, x)` says how far `x` is on the way from 20 to 80, from 0 to 1.

### Luck

Go's `math/rand` makes random numbers, and is all you need for a coin that jumps somewhere else. In a card game you want more: the same start should deal the same cards, and the deck should go on with the same luck after a change to a script. The package `random`, in `packages/random`, does that:

```go
func (d *Deck) Start(ctx script.Context) {
	d.state.Luck = random.New(d.Seed, "deck")
	d.state.Cards = d.state.Luck.Shuffle(d.state.Cards)
}
```

- A **seed** is a number that decides all luck to come: the same one gives the same game. `random.NewSeed()` returns another one every time. Take one at the start of a game, and use it everywhere.
- **`"deck"`** is what this luck is for. Give the rewards another name, and drawing one more card does not change them.
- Keep what `New` returns in what your script [saves](#saving), here `d.state`. To hand it to a function, pass a pointer: a copy would give the same numbers again.

| Method | What it returns |
|---|---|
| `Int(6)` | A whole number from 0 to 5 |
| `Between(2, 5)` | Any number from 2 to 5 |
| `Chance(0.2)` | `true` one time out of five |
| `Pick(list)` | One thing of a list |
| `PickWeighted(list, weight)` | One thing of a list, where a function says how likely each is |
| `Shuffle(list)` | The same things in another order |

### Try it: a moth

1. Create `examples/mover/scripts/moth.go`:

```go
package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/random"
)

func init() {
	script.Register(func() script.Script { return &Moth{Speed: 150, Turn: 240, Seed: 1} })
}

// Moth flies from one place to another, and cannot turn at once.
type Moth struct {
	Speed float64 // units per second
	Turn  float64 // degrees per second
	Seed  int

	state mothState
}

type mothState struct {
	Luck  random.Source
	To    script.Vec2
	Angle float64
}

func (m *Moth) ScriptName() string { return "Moth" }

func (m *Moth) Start(ctx script.Context) {
	m.state.Luck = random.New(m.Seed, "moth")
	m.choose()
}

// choose picks the next place.
func (m *Moth) choose() {
	m.state.To = script.Vec2{X: m.state.Luck.Between(40, 600), Y: m.state.Luck.Between(40, 440)}
}

func (m *Moth) Update(ctx script.Context, dt float64) {
	at := ctx.Position()
	if at.Distance(m.state.To) < 50 {
		m.choose()
	}
	want := m.state.To.Sub(at).Angle()
	m.state.Angle = script.RotateToward(m.state.Angle, want, m.Turn*dt)
	ctx.SetPosition(at.Add(script.FromAngle(m.state.Angle).Mul(m.Speed * dt)))
	ctx.SetRotation(m.state.Angle)
}

func (m *Moth) SaveState() ([]byte, error) { return script.Encode(m.state) }

func (m *Moth) LoadState(data []byte) error { return script.Decode(data, &m.state) }
```

2. Run `mise run editor`, and add an entity called `Moth` in the middle, with the `Scale` 0.4 and 0.2. Add a **Sprite** with the `Image` `square.png`, and **Script: Moth**.
3. Press **Play**. The moth flies around in curves. Press **Stop** and then **Play**, and it flies the same way again.
4. Stop, change its `Seed`, and play again: now it flies another way.
5. While it plays, set `Turn` to 90. It needs much wider curves, and can miss a place and circle around it.

## Choosing a look

What a game looks like comes from a few of its [settings](#the-settings-of-a-game). The example `bird` is made of pixel art, and good for trying them. Open it:

```sh
mise run editor bird
```

Click the arrow above the list, and then **Game settings**. These decide the look:

| Setting | In `bird` |
|---|---|
| **Width**, **Height** | 288 and 320 |
| **Unit Pixels** | 1: a pixel is one unit |
| **Filter** | `crisp` |
| **Small Screen** | off |
| **Whole Steps** | off |

The last four have the values here that they have in a new game. With those, pixel art keeps its square pixels, while everything moves, turns and zooms smoothly.

### How much fits on the screen

`Width` and `Height` are the size of the game's screen. The window can have any size: the engine enlarges the game to fill it, and what is left over is black. A new window is as large as fits well on your display.

A tile of 16 by 16 pixels on a screen of 320 by 180 takes a twentieth of the width, however large the window is. So choose the size together with your art:

| Art | `Width` and `Height` | A tile, for example |
|---|---|---|
| Pixel art | 320 and 180 | 16 by 16 pixels |
| Detailed pixel art | 640 and 360 | 32 by 32 pixels |
| Painted pictures | 1280 and 720 | 64 by 64 pixels |

### How images are enlarged

`Filter` says what happens to the pixels of an image when it is larger on the display than in its file:

- `crisp` keeps them as squares with clean edges. This is for pixel art.
- `smooth` blends them into each other. This is for painted pictures and photos. If they look blurred in a large window, draw them larger, and make them smaller again with the `Scale` of their entity.

A [sheet](#a-sheet-and-its-animations) can have its own `Filter`. So characters in pixel art can stand in front of a painted background. A sheet can also be a single image, if you leave out its `FrameSize`.

A `Panel` or `Button` that has only a color and a border is always sharp.

### A small screen

With **Small Screen**, the game is drawn on a screen that really has only `Width` by `Height` pixels, like that of an old console. That is then enlarged. Things move from one large pixel to the next, and an image that is turned gets stairs along its edges.

**Whole Steps** enlarges the game only by whole numbers, such as 4 times in a window of 1280 by 720. Every pixel is then exactly as large as all others, and there is more black around the game. Use both for the strictest look of an old game.

A camera that moves slowly over a small screen can make things tremble. `camera.Snap` prevents that, see [the camera](#text-the-camera-and-the-mouse). On any other screen it changes nothing, so a script can always use it.

### Fonts

The engine comes with two fonts. Texts have a plain one, unless their `Font` is `pixel`: then they have one that is made of pixels. To use it in the whole game, set the `Font` of the [`Theme`](#one-look-for-everything) in the global scene. Its letters are 8 and 10 pixels high, so sizes such as 8, 10, 16 and 20 look best. On a small screen, other sizes are rounded to one of these.

`Font` can also be the path of your own TTF or OTF file.

### Units

Positions in a scene are in **units**. A unit is as large as you want. Say your game has tiles of 16 by 16 pixels. Set **Unit Pixels** in its settings to 16, and a tile is one unit.

A goblin with a speed of 1.9 then walks about two tiles per second, and the tile in column 5 and row 3 has its middle at 5.5 and 3.5. If you draw all images twice as large one day, set **Unit Pixels** to 32, and the game plays the same. In a new game, a unit is one pixel.

Two things are in pixels:

- **Sizes in components**, such as the `Size` of a text or the `CellSize` of a map. They belong to the images.
- **Positions on the screen**: those of entities with `Fixed`, or with an `Anchor` and no parent, and of everything below them.

### Try it: an old console

1. Open `bird` in the editor, select **Bird**, and set its **Rotation** to 20. Look closely at it: its pixels are slanted squares.
2. Click the arrow above the list, then **Game settings**. Switch on **Small Screen** and **Whole Steps**.
3. The bird now has stairs along its edges. Press **Play**, and everything moves from pixel to pixel.
4. Switch both off again, and choose `smooth` next to **Filter**. Now the pictures are blurred: this art is too small for it.

### Try it: see more of the world

1. In the same place, set **Filter** back to `crisp`, and **Width** to 400.
2. There is more room on the right now. The sky ends there, and when you play, you see the pipes appear.
3. The score is no longer in the middle, because it has a fixed place. In `main`, select **Score**, and add an [**Anchor**](#placing-things) with the **Side** `top` and the **Offset** 0 and 20. Now it is in the middle at any width.

## Menus and windows

A menu is made of ordinary entities, with a few components that are made for this. The next sections explain them, and then you [make one](#try-it-a-menu-for-a-break).

### Buttons

A `Button` changes its look when the pointer is on it and when it is held down. Add a `Text` to the same entity to write something on it.

When the player clicks a button, the engine sends the message `Pressed`, with a reference to the button. If no script on the button handles it, it goes to the button's parent, and so on upwards. One script on the menu can therefore handle all of its buttons. It has a field for each, and compares:

```go
type PauseMenu struct{ Resume, Quit script.EntityRef }

func (p *PauseMenu) Press(ctx script.Context, pressed script.Pressed) {
	switch pressed.Entity {
	case p.Resume:
		ctx.SetSpeed(1)
		ctx.SetHidden(true)
	case p.Quit:
		ctx.Quit()
	}
}
```

In the editor, you drag each button from the list onto its field. What a button is called and what is written on it can then change at any time.

A button with `Disabled` switched on looks faint and cannot be pressed. Scripts switch it with `SetDisabled`.

### Placing things

A `Stack` places the children of its entity in a column or a row, with a `Gap` between them. Add a child, and the others make room.

An `Anchor` keeps an entity at a side of its parent, such as `top right` or `center`. An entity without a parent is placed on the screen, and stays there when the camera moves. `Offset` moves it from there.

You cannot drag what these two place. To change the order in a stack, drag the entities in the list.

### Panels and windows

A `Panel` is the background of a menu or a window. If it has a `Size` of 0 and 0, and there is a `Stack` on the same entity, it is as large as the stack.

Its `Image` can be tiny, such as 12 by 12 pixels. Only the middle is stretched to the size of the panel. The outer pixels, as many as `Edge` says, keep their size, so borders and corners stay sharp. Buttons work the same way.

To make the game darker behind a window, use two panels: one as large as the screen, in a colour you can see through, and the window as its child.

While a window is open, nothing behind it should react. That is what the component `Window` is for. As long as the entity is shown, keys and the mouse reach only it and its children. If several windows are open, the topmost gets everything. A `Window` does not pause the game; a script does that with [`ctx.SetSpeed(0)`](#pausing-and-going-faster).

A window is **hidden** until it is needed. Every entity has the switch `Hidden`, below its position. It hides the children too, but their scripts keep running, so that the window can wait for the message that opens it:

```go
func (h *Help) Open(ctx script.Context, asked HelpAsked) { ctx.SetHidden(false) }
```

`HelpAsked` is a message of the game's own. The window can also [fade in](#fading-and-colouring).

To work on a hidden window in the editor, switch `Hidden` off for a while.

A script changes a panel like [any other component](#reading-and-changing-components). The size of a panel that is as large as its stack reads as 0 and 0. To know how much room something takes up, ask `entity.Covers()`. It returns the top left and the bottom right corner of what the entity shows, counted like its position.

### Using a menu with the keyboard

Add a `Menu` component to an entity, and the player can use all buttons below it with the keyboard, without any code:

- The first button is selected when the menu is shown. It looks as if the pointer were on it.
- The arrow keys select the next button in that direction, by where it is on the screen. Tab goes through all of them in turn, and Shift+Tab backwards. The keys of the actions `left`, `right`, `up` and `down` do the same as the arrow keys.
- Enter presses the selected button, and so do the keys of the action `confirm`. Your script gets the same `Pressed` message as after a click.
- Buttons that are hidden or disabled are left out.
- Moving the mouse onto a button selects it too, so there is never more than one that stands out.

A window that opens over the game usually has both a `Window` and a `Menu`. A main menu, with nothing behind it, needs only the `Menu`.

Closing a window is up to its script, because only your game knows what that means:

```go
func (h *Help) Type(ctx script.Context, pressed script.KeyPressed) {
	if pressed.Is(script.ActionBack) {
		ctx.SetHidden(true)
	}
}
```

While no window is open, a key press goes to all scripts, and to those of hidden windows too. That lets the pause menu open itself. If a key should only do something while the window is open, look at `ctx.Hidden()` first.

When another button is selected, the menu's script gets the message `Selected`, with a reference to the button. A bag can use that to describe the item. `button.SelectButton()` selects a button, for example the one that the player used last.

### One look for everything

Your buttons need not say what they look like. A `Theme` does that for them: a component with the images for panels and buttons, and the font, size and colour of text. It counts for its entity and everything below it. A theme in the [global scene](#going-to-another-scene) counts for the whole game.

What a button, panel or text says about itself comes before the theme. So a single button can have an image of its own.

### Try it: a menu for a break

In [Coin Hunt](#your-first-own-game), Escape stops the game and opens a menu.

1. Create `scripts/pausemenu.go`:

```go
package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &PauseMenu{} })
}

// PauseMenu stops the game while its entity is shown.
type PauseMenu struct{ Resume, Quit script.EntityRef }

func (p *PauseMenu) ScriptName() string { return "PauseMenu" }

func (p *PauseMenu) Handlers() []script.Handler {
	return []script.Handler{script.On(p.Type), script.On(p.Press)}
}

func (p *PauseMenu) Type(ctx script.Context, pressed script.KeyPressed) {
	switch {
	case ctx.Hidden() && pressed.Is(script.ActionBack):
		p.open(ctx)
	case !ctx.Hidden() && pressed.Is(script.ActionBack):
		p.close(ctx)
	}
}

func (p *PauseMenu) Press(ctx script.Context, pressed script.Pressed) {
	switch pressed.Entity {
	case p.Resume:
		p.close(ctx)
	case p.Quit:
		ctx.Quit()
	}
}

func (p *PauseMenu) open(ctx script.Context) {
	ctx.SetSpeed(0)
	ctx.SetHidden(false)
	clear := script.Color{R: 1, G: 1, B: 1, A: 0}
	ctx.Animate("fade", 0.2, script.Linear, func(ctx script.Context, t float64) {
		ctx.SetTint(clear.Mix(script.White(), t))
	})
}

func (p *PauseMenu) close(ctx script.Context) {
	ctx.SetSpeed(1)
	ctx.SetHidden(true)
}
```

The next chapter explains [`SetSpeed`](#pausing-and-going-faster) and [`Animate`](#changing-something-bit-by-bit).

2. In `main`, add an entity called `Pause`, and set its `Layer` to 20. Add the components **Anchor**, **Panel**, **Stack**, **Window**, **Menu**, **Realtime** and **Script: PauseMenu**. Set the `Size` of the panel to 0 and 0, and its `Color` to `#262b44`.
3. Right-click **Pause** in the list and choose **Add Child**. Call the new entity `Title`, and add a **Text** that says `Pause`.
4. Add another child to **Pause**, called `Resume`. Give it a **Button** with the `Size` 100 and 28, and a **Text** that says `Resume`.
5. Press Cmd+D to make a copy of that button. Set its `Name` and its `Text` to `Quit`. The panel grows to fit it.
6. Select **Pause**. Drag the two buttons from the list onto the fields `Resume` and `Quit` of the script. Switch on `Hidden`, and save.
7. Press **Play**, and then Escape in the game's window. Everything stands still, and you can choose a button with the mouse or the arrow keys. Escape also closes the menu.

### Try it: one more button

1. Switch off `Hidden` on **Pause** for a while, so that you see the menu. Select **Resume** in the list, and press Cmd+D.
2. Set the `Name` and the `Text` of the copy to `Restart`.
3. In `scripts/pausemenu.go`, give the script a field for the button, one for the scene to start, and one for the title, which comes later:

```go
type PauseMenu struct {
	Resume, Restart, Quit script.EntityRef

	Title script.EntityRef
	Again script.SceneRef
}
```

4. Add a case to `Press`:

```go
case p.Restart:
	ctx.SwitchScene(p.Again)
```

5. Save it. In the editor, select **Pause**. Drag **Restart** and **Title** from the list onto their fields, choose `main` for **Again**, and switch `Hidden` on again.
6. Press **Play**, walk away from the middle, open the menu and click your button. The player is back in the middle.

To see the buttons tell what they are, let the title follow the selection. Add this to `pausemenu.go`, and `script.On(p.Describe)` to the list in `Handlers`:

```go
func (p *PauseMenu) Describe(ctx script.Context, selected script.Selected) {
	title, ok := ctx.Entity(p.Title)
	button, there := ctx.Entity(selected.Entity)
	if ok && there {
		title.SetText(button.Text())
	}
}
```

Play again, and go through the menu with the arrow keys.

To give all buttons another look, add a **Theme** to **Pause**, and set its `ButtonImage` to `player.png`.

### Try it: a health bar

A health bar is two panels: a dark one, and a red one in it that gets shorter.

1. Create `scripts/health.go` in the folder of Coin Hunt:

```go
package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Health{Now: 10, Most: 10, Width: 60} })
}

// Health shows how much health is left. A click takes some away.
type Health struct {
	Fill      script.EntityRef // the red part
	Width     float64          // of that when nothing is missing, in pixels
	Now, Most int
}

func (h *Health) ScriptName() string { return "Health" }

func (h *Health) Handlers() []script.Handler { return []script.Handler{script.On(h.Hurt)} }

func (h *Health) Hurt(ctx script.Context, clicked script.Clicked) {
	h.Now = max(h.Now-1, 0)
	if fill, ok := ctx.Entity(h.Fill); ok {
		panel, _ := script.Get[script.Panel](fill)
		panel.Size.X = h.Width * float64(h.Now) / float64(h.Most)
		script.Set(fill, panel)
	}
}
```

2. In the editor, press **Stop** if the game is playing, and open `main`. Add an entity, and call it `Health bar`. Set its `Position` to 560 and 20, and its `Layer` to 10.
3. Add the components **Panel**, **Area**, **Fixed** and **Script: Health**. Set the `Size` of the panel to 62 and 8, and its `Color` to `#181425`.
4. Right-click **Health bar** in the list and choose **Add Child**. Call the new entity `Fill`.
5. Add the components **Panel** and **Anchor** to it. Set the `Size` of the panel to 60 and 6, and its `Color` to `#e43b44`. Set the `Side` of the anchor to `left`, and its `Offset` to 1 and 0.
6. Select **Health bar**, and drag **Fill** from the list onto the field `Fill` of its script.
7. Press **Play**, and click the bar in the game's window. It empties towards the left, because the anchor keeps the left side in its place.

In a real game, something else takes the health away, and tells the bar with a [message](#sending-messages). To use an image, set it on the panel: its borders stay sharp at any width.

## Time

Things in a game take time: a card glides to its place, a tower reloads, a window fades in.

### Waiting

`After` sends a message to the script itself when some seconds have passed. This is how a tower reloads after a shot:

```go
t.loading = true
ctx.After(t.Pause, Loaded{})
```

`Loaded` is a type of the game's own, and it arrives like any other message:

```go
func (t *Tower) Load(ctx script.Context, loaded Loaded) { t.loading = false }
```

The method must be in the script's `Handlers`.

`ctx.Cancel(Loaded{})` forgets all messages of that type that the script is waiting for. That is useful when something starts over. In `examples/defense`, a line of text says for a few seconds why a card cannot be played. If another reason comes in the meantime, that one should stay for its full time:

```go
ctx.Cancel(HintOver{})
ctx.After(h.Seconds, HintOver{})
```

### Changing something bit by bit

`Animate` calls a function on every update for as long as you say. This moves a card to the place `to`:

```go
from := ctx.Position()
ctx.Animate("glide", seconds, script.EaseOut, func(ctx script.Context, t float64) {
	ctx.SetPosition(from.Mix(to, t))
})
```

- **`t`** says how far the animation is. It goes from 0 to 1, and with the curves below the last call always gets exactly 1.
- **`from.Mix(to, t)`** returns the position that is a part `t` of the way. Colours have a `Mix` too, and for numbers there is `script.Mix(from, to, t)`.
- **`EaseOut`** is a curve: it makes the card slow down before it arrives. The others are `Linear`, `EaseIn`, `EaseInOut` and `Overshoot`. A curve is a function from a number to a number, so you can write your own, or [draw one](#drawing-a-change).
- **`"glide"`** is the name of the animation. Starting another one with the same name on the same script stops the first, so a card that is on its way up can turn around at any moment. `ctx.StopAnimation("glide")` stops it where it is.

The function can change anything a script can change, and several things at once.

### Fading and colouring

Every entity has a `Tint`, a colour that everything it shows is multiplied with, and its children too. White changes nothing. A red one makes things red, for example an enemy that has just been hit. The last part of a colour says how much there is to see, so changing that from 0 to 1 fades something in:

```go
clear := script.Color{R: 1, G: 1, B: 1, A: 0}
ctx.Animate("fade", 0.2, script.Linear, func(ctx script.Context, t float64) {
	ctx.SetTint(clear.Mix(script.White(), t))
})
```

You can set a tint in the editor as well. There it is written like other colours, such as `#ff8080`, or `#ffffff80` for half see-through.

### Picking a color

In the inspector, a color is a small box, and its code next to it. A line across the box says that no color is set.

- **Click the box** to pick another color. In the square, a color gets stronger to the right and darker towards the bottom. The strips below it are for the hue, and for how solid the color is. The scene shows the color while you drag.
- **Below that** are the code and four numbers. The menu chooses what the numbers are. `RGBA` is how much red, green and blue there is, up to 255. `HSLA` is the hue in degrees, and in percent how strong and how light the color is. The last number is always how solid it is, in percent. The editor remembers your choice for each game.
- **None** takes the color away.
- **Escape** closes the picker, and so does a click next to it. During a drag, Escape gives you the old color back.
- **In a table,** double-click the cell with the color.

The settings of your own scripts and [data](#data) can have colors too. Their type is `script.HexColor`, and `Color()` makes a `script.Color` out of one, for functions such as `SetTint`:

```go
type Lamp struct{ Glow script.HexColor }

func (l *Lamp) ScriptName() string { return "Lamp" }

func (l *Lamp) Start(ctx script.Context) {
	ctx.SetTint(l.Glow.Color())
}
```

Without a color, `Color()` is white. The other way round, `script.Color{R: 1, A: 1}.Hex()` is `#ff0000`.

### Pausing, and going faster

`ctx.SetSpeed(0)` pauses the game: scripts do not update, and everything they wait for or animate stands still. Buttons and messages go on working, so a menu can call `ctx.SetSpeed(1)` to continue. `ctx.SetSpeed(2)` makes the game twice as fast. Going to another scene sets the speed back to 1.

The [menu for a break](#try-it-a-menu-for-a-break) fades in while the game is paused. It can do so because it has a `Realtime` component, which makes an entity and its children ignore the speed.

### Try it: a square that beats like a heart

1. Create `scripts/pulse.go` in the folder of [Coin Hunt](#your-first-own-game):

```go
package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Pulse{Size: 1.3, Seconds: 1} })
}

// Pulse makes its entity grow and shrink like a beating heart.
type Pulse struct {
	Size    float64 // how large it gets
	Seconds float64 // from one beat to the next
}

// Beat is when the next beat is due.
type Beat struct{}

func (p *Pulse) ScriptName() string { return "Pulse" }

func (p *Pulse) Handlers() []script.Handler { return []script.Handler{script.On(p.Grow)} }

func (p *Pulse) Start(ctx script.Context) { p.Grow(ctx, Beat{}) }

func (p *Pulse) Grow(ctx script.Context, due Beat) {
	ctx.Animate("pulse", p.Seconds, script.EaseOut, func(ctx script.Context, t float64) {
		size := script.Mix(p.Size, 1, t)
		ctx.SetScale(script.Vec2{X: size, Y: size})
	})
	ctx.After(p.Seconds, Beat{})
}
```

2. In the editor, select **Player**, and add the script **Pulse**.
3. Press **Play**. While it beats, change `script.EaseOut` to `script.Overshoot` and save.

When you save a script, animations that are running jump to their end, while everything that waits goes on waiting. That is why the next beat comes from `After`.

### Drawing a change

A `script.Curve` is a setting that you draw in the editor. It says what a value is at each moment, from the time 0, when something begins, to the time 1, when it is over. `curve.At(t)` returns the value at a time. Take a number that shows how much a hit has hurt: it rises, and is gone after a moment. Its script has two curves:

```go
type Number struct {
	Seconds float64
	Rise    float64      // units
	Size    script.Curve // how large it is meanwhile; 1 is normal
	Fade    script.Curve // how much of it there is to see, from 0 to 1
}
```

Its animation asks both for their value on every update:

```go
from := ctx.Position()
to := from.Sub(script.Vec2{Y: n.Rise})
ctx.Animate("rise", n.Seconds, script.Linear, func(ctx script.Context, t float64) {
	ctx.SetPosition(from.Mix(to, script.EaseOut(t)))
	size := n.Size.At(t)
	ctx.SetScale(script.Vec2{X: size, Y: size})
	ctx.SetTint(script.Color{R: 1, G: 1, B: 1, A: n.Fade.At(t)})
	if t == 1 {
		ctx.Destroy(ctx.Ref())
	}
})
```

- **In the inspector,** a curve is a small picture. Click it to open it large. Drag its points, double-click to add one, and press Backspace to delete the selected one.
- **The line is smooth,** and stays between the two points that it goes between. To make a point a sharp corner, select it and click the button with the line below the picture. Two points at the same time make the value jump.
- **Values can be anything,** also below 0 or above 1. The picture always fits all points.
- **The button with the shapes** has curves to begin with, such as `EaseOut`. They go from the first value of your curve to its last.
- **A curve without points** goes straight from 0 to 1. To start with something else, list the points in the function that makes the script, in the order of their time: `script.Curve{{At: 0, Value: 1}, {At: 1, Value: 0}}`.

`Animate` takes a curve too, as `n.Size.At`. Its function then gets the values of the curve, and ends with the last one.

Data can have curves as well, see [Data](#data).

### Try it: draw a heartbeat

A real heart beats twice, and then rests. This goes on from [the square above](#try-it-a-square-that-beats-like-a-heart).

1. In `pulse.go`, replace the field `Size` by a curve:

```go
	Size    script.Curve // how large it is during a beat; 1 is normal
```

2. Give it two beats to start with:

```go
	script.Register(func() script.Script {
		return &Pulse{Seconds: 1, Size: script.Curve{
			{At: 0, Value: 1}, {At: 0.1, Value: 1.3}, {At: 0.2, Value: 1},
			{At: 0.3, Value: 1.2}, {At: 0.5, Value: 1},
		}}
	})
```

3. In `Grow`, use it for the animation. Its values are the sizes, so the line with `script.Mix` goes:

```go
	ctx.Animate("pulse", p.Seconds, p.Size.At, func(ctx script.Context, size float64) {
		ctx.SetScale(script.Vec2{X: size, Y: size})
	})
```

4. Save. In the editor, select **Player** and click the picture next to **Size**. Press **Play**, and drag the points while it beats.

## Sound

The package `sound` plays sounds and music. A game that uses it has `sound.New()` in the list in `scripts/scripts.go`, as every new game does:

```go
func Host() *script.Host { return script.NewHost(sound.New()) }
```

`sound.Play` plays a sound once. The sound is a WAV or OGG file in `assets/`, and the script has a [setting](#show-a-setting-in-the-scene) for it. This is from the script of `examples/bird`:

```go
type Bird struct {
	Wings script.SoundRef
	// …
}
```

In the editor, **Wings** is set to `jump.wav`. In the code, the bird plays what was chosen:

```go
sound.Play(ctx, b.Wings)
```

When many things happen at once, some of the same sounds are left out, so that they do not become noise.

**Music** is the component `sound.Music`. Its `File` plays over and over while the scene runs, as loud as `Volume` says, from 0 to 1. If the next scene has the same music, it plays on; otherwise one fades into the other. Put it in the [global scene](#going-to-another-scene), and all scenes have it.

When a script changes the `sound.Music` of an entity, the old fades into the new. An empty `File` ends it. Here, `Cave` is a field of the script with the type `script.SoundRef`:

```go
script.Set(ctx, sound.Music{File: p.Cave, Volume: 0.6})
```

Only one music plays at a time: the one in the current scene, or else the one in the global scene.

**Buttons** get their sound from the component `sound.Buttons`. It counts for its entity and everything below it, and one in the global scene counts for the whole game. So all of them click without a script.

`sound.SetVolume(ctx, 0.5, 0)` sets how loud the whole game is: first the sounds, then the music. `sound.Volume(ctx)` returns both. This is for the settings of the player, and is still there when the game is started again.

### Sounds that you can change

`sound.Start` plays a sound with settings, and returns its ID:

```go
rain := sound.Start(ctx, sound.Sound{File: w.Rain, Volume: 0.4, Loop: true, Fade: 2})
```

| Setting | What it does |
|---|---|
| `Volume` | From 0 to 1. It has to be there: without it, the sound is silent |
| `Pitch` | 2 is twice as high and as fast, and 0.5 half. From 0.25 to 4; if you leave it out, the sound is as in the file |
| `Pan` | From -1, only on the left, to 1, only on the right |
| `Loop` | Plays the sound over and over |
| `Fade` | How many seconds the sound takes to come in, and to go away when it is stopped |
| `From` | How many seconds into the file it begins |
| `LoopFrom` | How many seconds into the file a loop starts over. What is before is an introduction, heard only once |
| `Music` | It is music, so it is as loud as the player wants the music |

With the ID, you can change the sound while it plays, and stop it:

```go
if playing, ok := sound.Get(ctx, rain); ok {
	playing.Pitch = 1.2
	sound.Set(ctx, rain, playing)
}
sound.Stop(ctx, rain)
```

`ok` is false when the sound is over. `File`, `Loop`, `From` and `LoopFrom` stay as they were at the start. You hear a change after one to three tenths of a second.

A sound that loops belongs to the entity whose script started it. It fades out when that entity or its scene goes, and stands still when the game's speed is 0. Give the entity a `Realtime` component to let it go on in a pause. Other sounds always play to their end.

Sounds go on where they were after a change to a script. For that, keep the ID in an exported field, such as `Playing string`: other fields are forgotten, and the script could no longer stop its sound.

**A little variation** keeps a sound that is heard often from getting dull. Give each one a slightly different `Pitch`:

```go
sound.Start(ctx, sound.Sound{File: h.Hit, Volume: 1, Pitch: 0.9 + 0.2*rand.Float64()})
```

**Your own music.** Loops that start in the same update stay exactly in time. So you can start a tune and its drums together, the drums with the `Volume` 0, and let them be heard when a fight begins. Set `Music: true` on both, so that the player's setting for music counts for them.

### Try it: an instrument

In `bird`, make an instrument that you play with the mouse: left and right move the sound to that side, and up and down change how high it is.

1. Create `examples/bird/scripts/instrument.go`:

```go
package scripts

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/input"
	"github.com/fredrikkvalvik/gomeng/packages/sound"
	"github.com/fredrikkvalvik/gomeng/packages/view"
)

func init() {
	script.Register(func() script.Script { return &Instrument{} })
}

// Instrument plays a tone while the left button of the mouse is down.
type Instrument struct {
	Tone    script.SoundRef
	Playing string // the ID of the tone
}

func (i *Instrument) ScriptName() string { return "Instrument" }

func (i *Instrument) Update(ctx script.Context, dt float64) {
	mouse, seen := input.Pointer(ctx), view.Shown(ctx)
	if !mouse.Inside || !input.KeyHeld(ctx, script.MouseLeft) {
		if i.Playing != "" {
			sound.Stop(ctx, i.Playing)
			i.Playing = ""
		}
		return
	}
	if i.Playing == "" {
		i.Playing = sound.Start(ctx, sound.Sound{File: i.Tone, Volume: 0.5, Loop: true, Fade: 0.2})
	}
	if tone, ok := sound.Get(ctx, i.Playing); ok {
		// Both go from -1 to 1.
		right := (mouse.Position.X - seen.Center.X) / (seen.Size.X / 2)
		up := (seen.Center.Y - mouse.Position.Y) / (seen.Size.Y / 2)
		tone.Pan, tone.Pitch = right, math.Pow(2, up)
		sound.Set(ctx, i.Playing, tone)
	}
}
```

2. Run `mise run editor bird`. Click the arrow above the list of entities and then the plus. Choose **New Scene**, type `band`, and press Enter.
3. Click **+** to add an entity, and add the script **Instrument** to it. Choose `coin.wav` for its **Tone**.
4. Press **Play**, hold the mouse button on the game, and move the mouse. The coin rings over and over, and follows the mouse.

In the editor, you hear the game only while it plays. **Pause** and **Stop** silence it.

## Maps

A map is a grid of small images, called **tiles**, such as grass, a road and a river. The component is `Tilemap`:

- **`Sheet`** has the tiles. It is an entry in `data/sheets.toml`, as for [images that move](#a-sheet-and-its-animations), and each of its frames is a tile.
- **`CellSize`** is how far it is from one cell of the grid to the next, in pixels.
- **`Size`** is how many columns and rows the map has. If you make it smaller, the tiles outside are gone.

The entity is at the top left corner of its map.

The number of a tile is that of its frame plus 1, because 0 is an empty cell. So frame 0 is tile 1.

### Images for the exercises

The exercises of this chapter and the next go on with [Coin Hunt](#your-first-own-game), and need some tiles. This small program draws them. Save it as `draw/main.go` in the folder of the game:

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
	grey  = color.RGBA{139, 147, 160, 255}
	dark  = color.RGBA{90, 98, 112, 255}
	none  = color.RGBA{}
)

func main() {
	save("tiles.png", 128, 32, func(x, y int) color.RGBA {
		return []color.RGBA{green, brown, blue, grey}[x/32]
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
			return grey
		case block == 1 && y > 16 && float64(y) <= 64.5-side:
			return dark
		}
		return none
	})
}

// save makes an image, and asks for the colour of each pixel.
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

Now `assets` has three more images: `tiles.png` with grass, a road, water and a rock, `trees.png` with a tree, and `slanted.png` for the [next chapter](#isometric-and-other-slanted-views). Create `data/tilegroups.toml`, with the [kinds of tiles](#kinds-of-tiles) that there are:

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

### Painting

1. In the project, make a new scene called `field`. Add an entity called `Map`, and set its `Position` to 0 and 0.
2. Add a **Tilemap** to it. Set its `Sheet` to `tiles`, and its `CellSize` to 32 and 32.
3. The tiles are on the right, below the map's values. Click the green one, which is grass.
4. Paint in the scene: hold the mouse button and move. Everything until you let go is one step for undo. Then paint a road from left to right, some water, and a wall of rocks.
5. To see the rest of a large map, hold Space and drag. Pinch, or turn the mouse wheel, to zoom. Cmd+0 goes back to the game's screen.

The eraser empties cells, and you can see through those. The arrow next to it, or Escape, puts the brush away, so that a click selects again.

### Kinds of tiles

Tiles that have something in common, such as being a wall or water, are in a **group**. You choose which groups there are, and scripts give them a meaning. A tile can be in several.

While you have a tile to paint with, `Groups` shows the ones it is in. Type others there, with commas between them, to change that. A group that is new gets an entry in the table **tilegroups**, under **Data** in the project. There you can also rename it, and all sheets and scripts that use it follow.

Which tiles are in a group is up to the sheet, so the change counts for every map that uses it. In `data/sheets.toml`, it looks like this:

```toml
groups = [
  { group = "road", frames = [1] },
  { group = "water", frames = [2] },
]
```

A script that needs a group has a field for it, of the type `script.TileGroupRef`, and you choose the group in the editor.

### Tiles that move

If an animation of the sheet begins with the frame of a tile, the tile plays it. For moving water, draw its frames next to each other, and add this to the sheet:

```toml
animations = [
  { name = "water", first = 32, frames = 4, rate = 3.0 },
]
```

Every tile 33 then moves, and all of them in step. Among the tiles to choose from, a dot marks those that move. Animations with `once` do not play in a map.

### Tiles that are taller than a cell

A tile can be larger than a cell. It then stands on the lower edge of its cell, in the middle, and reaches over the cells above and beside it. That is how you make trees and pillars: give them a sheet of their own, with a larger `frameSize`, and a map of their own with the same `CellSize` as the ground.

Only the cell that a tile stands in counts as its place. A tree is in the way at its trunk, and a figure can walk behind its crown. For the figure to be drawn behind it too, see [what is on top](#further-down-is-in-front).

### Try it: plant a tree

1. In the scene `field`, right-click **Map** in the list and choose **Add Child**. Call the new entity `Trees`, and give it a **Tilemap** with the `Sheet` `trees` and the `CellSize` 32 and 32. It is a map of its own, on top of the ground.
2. Click the tree on the right, and then a few places in the scene.
3. Add another child to **Map**, called `Player`, on the grass right above the trunk of a tree. Give it a **Sprite** with the `Image` `player.png`, and **Script: Player**. The square is in front of the tree.
4. Select **Map**, and add the component **DepthSort**. Now the square is behind the tree.
5. Press **Play**, and walk around the tree with the arrow keys. In front of it, you see all of the square.

Nothing stops the player yet, not even water. The chapter about physics [changes that](#try-it-a-walker).

### Reading and changing a map

A script on the same entity gets the map with `ctx.Map()`. It works with **cells**: the one in the corner is `script.Cell{X: 0, Y: 0}`. Here, `Water` is a field of the script with a group:

```go
tiles, ok := ctx.Map()
cell := tiles.CellAt(ctx.Position())   // from a position to a cell
middle := tiles.Center(cell)           // and back
if tiles.InGroup(cell, s.Water) { … }
tiles.SetTile(cell, 3)                 // 0 empties it
```

Positions are seen from the map. They are right for its children, so make what walks on a map a child of it. `SpawnUnder` does that.

### Finding a way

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

### Try it: build a wall while you play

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

2. In the scene `field`, select **Map**. Add an [**Area**](#reacting-to-the-mouse), so that it notices clicks, and **Script: Builder**.
3. Add a child called `Dog` to **Map**, far away from the player. Set its `Scale` to 0.5 and 0.5. Give it a **Sprite** with the `Image` `player.png`, and **Script: Dog**. Drag **Player** from the list onto its `Friend`, and choose `wall` for its `Rocks` and `water` for its `Water`.
4. Press **Play**. The dog comes to the player, around rocks and water. Walk away, and it follows. Click on the grass in front of it: a rock appears, and the dog runs around it.

## Isometric and other slanted views

In an isometric game, you look at the world from above at an angle: squares on the ground look like diamonds, and you see two sides of every wall. The sections below explain how such a scene is made, and at the end you [make one](#try-it-a-mason).

### Laying a scene on a slant

Give the entity with the map of the ground the component `Projection`. Its two values say where things go on the picture:

| Value | Isometric | What it means |
|---|---|---|
| `Right` | 1, 0.5 | A step to the right on the map goes right on the picture, and half as far down |
| `Down` | -1, 0.5 | A step down on the map goes left on the picture, and half as far down |

A new `Projection` has these values. Others give other angles, and each scene can have its own.

- **Positions stay on a square grid.** They count along the rows and columns of the map, as in a flat scene. So speeds, distances, [ways](#finding-a-way) and [walls](#walls-from-a-map) work as always.
- **Images are not slanted.** You draw them the way they should look.
- **It counts for the children of the entity.** What is a child of a child is placed on the picture again: a health bar at 0, -20 below a hero is straight above their head.
- **A map passes it on.** If the entity with the `Projection` has a child with a `Tilemap`, such as one with trees, the children of that are on the same grid. If a child is only there to hold others together, give it a `Projection` too.

Make everything in the world a child of the ground, and give the ground a [`DepthSort`](#further-down-is-in-front) as well. Then figures walk behind walls and in front of them.

### Drawing the tiles

`CellSize` is still the size of a square on the map. With the values above, a cell of 16 by 16 is a diamond of 32 by 16 on the picture. A tile stands in the middle of the lower edge of the box around that diamond:

- **Ground** is a diamond that fills the box. Draw it one pixel larger at the top, the left and the right, so 34 by 17. Otherwise thin gaps can show between the tiles.
- **Walls and trees** are higher. The diamond at the bottom of the image is where they stand.
- **Slabs** show their sides below their top, such as at the edge of an island. Set `drawOffset` in their [sheet](#a-sheet-and-its-animations), so that the top is still where it should be: `[0.0, 8.0]` for sides of 8 pixels.

A figure should have its feet at its position. Set `origin = "bottom"` in its sheet.

### Scripts that know what the player sees

Two things are about the screen and not about the map. A script has to translate between them.

**Walking.** When the player holds the right arrow, the hero should go right on the screen. So its script asks where a place beside it on the screen is on the map. It uses the [camera](#the-camera), whose positions are those of the picture:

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

### Try it: a mason

This makes an isometric scene in Coin Hunt, and lets you build walls in it. It needs [the images](#images-for-the-exercises) of the chapter before.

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
4. Add a child called `Walls` to **Ground**, with a **Tilemap** that has the same `Sheet`, `CellSize` and `Size`. Paint a few walls with the grey tile. Then select **Ground**, and drag **Walls** from the list onto the field `Walls` of its script.
5. Add another child called `Player` at 112, 80, with a **Sprite** and **Script: Player**. Its `Image` is `player.png`.
6. Press **Play**. Walk behind a wall, and it hides the player. The arrow keys go along the rows and columns of the map. To let them go along the screen, use the code for walking from [above](#scripts-that-know-what-the-player-sees).
7. Click on the grass, and a wall appears. Click on the lower part of the wall, and it is gone.

## 3D

A scene can have a 3D world in it. It is seen through a 3D camera and lit by a sun, and it can mix with everything from the chapters before. The game `ferry` does that: people in pixel art stand on jetties in a world of 3D models.

There are three ways to mix:

- **2D over 3D.** The 3D world fills the screen, and what is 2D comes on top of it: points, buttons, menus.
- **2D inside 3D.** A sprite, a text, a map or a panel can be in the 3D world, like a cardboard figure on a stage. It is hidden by what is in front of it, and throws a shadow.
- **3D inside 2D.** A `View3D` shows the 3D world in a picture, anywhere on the screen. A menu can have a turning model in it that way.

### Places in 3D

An entity is in the 3D world if it has the component `Transform3D`. That has its position, rotation and scale, with three numbers each. The numbers of the ordinary **Transform** for those do not count then, and the editor hides them.

- **X** goes to the right, **Y** up, and **Z** towards you. On the map of a flat world, X and Z are the two directions of the ground.
- One unit is one metre.
- `Rotation` is in degrees around each of the three. For something that stands on the ground, you mostly need Y.

A 3D entity can move with another 3D entity, but not with a 2D one. What is 2D can move with a 3D entity: then it is in the 3D world too.

### What there is to see

| Component | What it is |
|---|---|
| `Camera3D` | Where you see the world from. With an `Angle` of 45, far things look smaller. With 0 they do not, which gives the look of a drawing at a slant; `Height` then says how many metres fit on the screen. |
| `Light` | The sun. The rotation of its entity says where it shines. The place does not matter. |
| `Surroundings` | The color of the sky, the light that comes from everywhere, and fog. If shadows are too dark, make its `Light` brighter. |
| `Shape` | A box, a ball, a cylinder or a plane, with a color |
| `Model` | A 3D model from a file |

A camera looks to where its Z gets smaller, and so does the sun. If you give one a rotation of -50 around X, it looks down.

`Reach` of the `Light` says how far from the camera there are shadows. A small number makes them sharper.

To keep the light off something, or to let it have no shadow, give it the component `Shading`. That also counts for everything that moves with it.

### Try it: a walk on the beach

1. Open `ferry` with `mise run editor ferry`. Click the arrow above the list of entities and then the plus. Choose **New Scene in 3D**, type `beach`, and press Enter. It begins with a camera, a sun and a ground.
2. You see a box on a meadow. Drag in the picture to look at it from another side, and turn the mouse wheel to come closer.
3. Add an entity, and call it `Walker`. Add the component `Facing`: it brings a `Transform3D` with it. Set the X of its `Position` to 2.
4. Add a `Sprite`, and choose the animation `folk/stand`. Somebody with a hat stands next to the box.
5. Add another entity, `Boat`, with the component `Model`. Click the button next to `File` and choose `boat.glb`. Give it the position -3, 0, 0 and the rotation 0, 60, 0.
6. Create `examples/ferry/scripts/stroll.go`:

```go
package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Stroll{Pace: 3} })
}

// Stroll lets somebody walk to where the ground is clicked.
type Stroll struct {
	Who  script.EntityRef
	Pace float64 // metres per second
}

func (s *Stroll) ScriptName() string { return "Stroll" }

func (s *Stroll) Handlers() []script.Handler { return []script.Handler{script.On(s.Walk)} }

func (s *Stroll) Walk(ctx script.Context, clicked script.Clicked) {
	walker, ok := ctx.Entity(s.Who)
	if !ok {
		return
	}
	place, _ := script.Get[script.Transform3D](walker)
	from, to := place.Position, clicked.Place
	seconds := to.Sub(from).Length() / s.Pace
	ctx.Animate("walk", seconds, script.Linear, func(ctx script.Context, t float64) {
		place.Position = from.Mix(to, t)
		script.Set(walker, place)
	})
}
```

7. Select **Ground**. Add an `Area`, so that it hears of the mouse, and the script **Stroll**. Drag **Walker** from the list onto its `Who`.
8. Press **Play**, and click on the ground. The figure walks there, and always turns to the camera.

### Flat things in the 3D world

`Facing` says how a flat picture on a 3D entity is turned:

| Turn | What it is for |
|---|---|
| `upright` | People and trees. It turns to the camera, but does not lean. |
| `camera` | Signs and speech bubbles. It always looks straight at the camera. |
| `ground` | A floor, a road, a trail of foam. It lies on the ground. A `Tilemap` can be the ground itself. |
| `entity` | A poster on a wall. It is turned as its entity is, and so is a picture without a `Facing`. |

- **Unit Pixels** in the [settings of the game](#the-settings-of-a-game) says how many pixels of an image are one metre, see [units](#units). With 16, a figure 24 pixels high is as large as a wall of 1.5 metres.
- Everything 2D that is on one 3D entity is one picture. In there, the order of [What is on top](#what-is-on-top) decides, and in the rest of the world, what is closer.
- Set the origin of a figure to `bottom` in its [sheet](#a-sheet-and-its-animations), so that it stands on its feet.
- A `Text` can be there as well. For what belongs to the screen, such as `Fixed`, `Window` and `Menu`, the 3D world is the wrong place, and the engine refuses them.
- `Layer` counts too: a higher one is seen in front of everything lower, wherever it is.

### Models

A `Model` shows a file in the format glTF, which programs such as Blender can write. A `.glb` file has everything in it. A `.gltf` file needs others beside it, and `check` and [export](#before-you-export) tell you if one is missing.

Many models have animations, such as walking. Click the button next to `Animation`, and choose from those that the models of the game have. It shows as `whale.glb:swim`: the file, and the name that your 3D program gave the animation. The file comes with it, so `File` can stay empty. `File` is for a model that stands still.

`Rate` makes it faster or slower, and with `Once` it stops at its end.

A script that starts an animation has a field for it:

```go
type Whale struct{ Dive script.ModelAnimationRef }
```

And this plays it from the beginning:

```go
model, _ := script.Get[script.Model](ctx)
model.Play(w.Dive)
script.Set(ctx, model)
```

To give an animation another name, change it in your 3D program. What plays the old one then has a mark, and you choose again.

A model that should look ahead has its front towards Z.

### A picture of the 3D world

A `View3D` shows what a second camera sees. In `ferry`, the chart in the corner is one: it looks at the sea from above.

1. Add an entity with a `Camera3D`, and switch its `Screen` off, so that it does not fill the screen.
2. Add a `View3D` to something 2D, and choose the camera's entity in its `Camera`.

`Size` is in pixels, like that of an image. `Pixels` says of how many rows of pixels the picture is made: with 40, the 3D world in there looks like pixel art, while the text next to it stays sharp. `NoSky` leaves the sky out, so that you see a model without a background.

To make the whole game look like that, use [a small screen](#a-small-screen). `ferry` does.

### 3D in scripts

`script.Transform3D` has the place of an entity. Get it, change it, and set it, like any [component](#reading-and-changing-components):

```go
place, _ := script.Get[script.Transform3D](ctx)
place.Position.Y += 2 * dt
script.Set(ctx, place)
```

`place.TurnTo(there)` turns the front of a model to a place, and `place.LookAt(there)` turns a camera.

A place is a `script.Vec3`, with `X`, `Y` and `Z`. `Add`, `Sub`, `Mul` and `Length` calculate with them, and `Mix` finds one between two others.

| Function | What it does |
|---|---|
| `ctx.Spawn3D(template, place)` | Makes a copy of a template that has a `Transform3D`, see [making entities](#making-and-removing-entities) |
| `view.Convert3D(ctx, place, from, to)` | Turns the place of one entity into that of another. With `script.EntityRef{}` as the last one, you get the place in the world. |
| `view.OnScreen(ctx, place)` | Says where a place is on the screen, for example to put a sign there |
| `view.Ray(ctx, at)` | Returns the line from the camera through a point on the screen |
| `view.Hits(ctx, ray)` | Returns everything that such a line meets, the closest first |

An entity with an `Area` gets the [messages of the mouse](#reacting-to-the-mouse) in 3D too. They have a `Place`, which is where in the world it was. What is 2D and on the screen comes first, and then what is closest.

`input.Pointer(ctx).Ray` is the line through the mouse. This is where it meets the ground, which is a plane through 0, 0, 0 that looks up:

```go
at, ok := input.Pointer(ctx).Ray.Meets(script.Vec3{}, script.Vec3{Y: 1})
```

### A game in 2D and 3D: ferry

In `ferry` you steer a small boat between five islands. People wait on the jetties, and a bubble shows where each of them wants to go. Bring all twelve home before the sun sets. Rocks and whales break the boat, and the third time it sinks.

Start it with `mise run dev ferry`. Steer with the arrow keys or W, A, S and D, or hold the mouse button where you want to go. Slow down next to a jetty, and people get on and off by themselves. Q and E turn the view.

This is how the game mixes 2D and 3D. Open `day` in the editor to see each part:

| What | How it is made |
|---|---|
| Islands, whales and the boat | Entities with a `Model`. The mill turns and the whales swim with the animations of their files. |
| The rocks | The template `rock`, [placed many times](#placing-a-template-many-times) |
| The people | The template `folk`: a `Sprite` in the 3D world, with a `Facing` |
| The bubble over somebody | A 3D entity that moves with the person. Its `Shading` keeps the evening light off it. |
| The sea | A `Tilemap` that lies on the ground, with animated tiles |
| The hearts, the sun's way and the number of people | Ordinary 2D, see [placing things](#placing-things) |
| The chart | A `View3D` with a camera high above, and icons on top of it. `chart.go` puts them in the right places. |
| The boat in the window at the end | A `View3D` as well |
| The evening | `sun.go` changes the `Light` and the `Surroundings` as time passes |

Nothing in the engine knows of water, so `boat.go` does that. The game is flat: the script calculates with X and Z only, and Y is just for the eye.

The camera has an `Angle` of 0, and is as high as 270 pixels of the pixel art. So one pixel of a figure is one pixel of the small screen, and a model has the same pixels as the figures next to it. `chase.go` moves the camera by whole pixels, and nothing trembles.

### Try it: a buoy that rings

1. Create `examples/ferry/scripts/buoy.go`:

```go
package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/sound"
)

func init() {
	script.Register(func() script.Script { return &Buoy{Near: 4} })
}

// Buoy rings when the boat comes close.
type Buoy struct {
	Near float64 // metres
	Bell script.SoundRef
	Rung bool
}

func (b *Buoy) ScriptName() string { return "Buoy" }

func (b *Buoy) Update(ctx script.Context, dt float64) {
	boat, ok := script.Find[Boat](ctx)
	if !ok {
		return
	}
	near := flat(placeOf(ctx, boat)).Distance(flat(placeOf(ctx, ctx))) < b.Near
	if near && !b.Rung {
		sound.Play(ctx, b.Bell)
	}
	b.Rung = near
}
```

`flat` and `placeOf` are functions of the game, in `places.go`.

2. In the editor, open the scene `day` and add an entity with a `Shape`. Set its `Form` to `cylinder`, its `Size` to 0.8, 1.5, 0.8 and its `Color` to `#e0524f`. Its place is 7, 0, 15.
3. Add the scripts **Bob**, which lets it move with the waves, and **Buoy**. Choose `arrive.wav` for its **Bell**.
4. Press **Play**, and steer the boat down and to the right. The buoy rings when you pass.

To let more people wait, add entries to `trips`, under **Data** in the project. `Comes` is when somebody appears, in seconds after the start.

## Physics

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

`Gravity` is how fast things fall: by how many [units](#units) per second they get faster in a second. In a game that is seen from above, leave it out. `Meter` says how many units make a meter. It is about 32 if a unit is a pixel, and 1 if a unit is a tile.

### Three kinds of things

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

### Try it: a crate

1. Run `mise run editor bird`. Add an entity at 200, 40, and call it `Crate`.
2. Give it a **Sprite** with the **Image** `assets/bird.png`, a **physics2d.Collider** with the **Size** 60, 16, and a **physics2d.Body**.
3. Press **Play**. It falls, and stays on the ground.
4. Press Space to fly. The pipes push it away.
5. Press **Stop**. Set the **Bounce** of its collider to 0.8, and play again.

### Seeing what things touch

The shape of a collider need not fit its image, so it helps to see it. This goes on with the crate:

1. Select the **Crate**. A green line shows its collider.
2. Click the header **physics2d.Collider** on the right. The line has handles now, which change the **Size**. The dot in the middle changes the **Offset**: how far the shape is from the middle of the entity.
3. Choose **View > Overlays > Colliders**. All colliders have a line now: green for what stops others, and yellow for a **Sensor**. The outlines of a map with `physics2d.Tiles` are green too.
4. Press **Play**. The window of the game has the lines as well. The button **Overlays**, next to **Stop**, hides them.

There is more about overlays in [Seeing what players do not see](#seeing-what-players-do-not-see).

### Physics in scripts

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
| `InTiles(ctx, group)` | Says if it is in a tile of a [group](#kinds-of-tiles), such as water |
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

### Walls from a map

The component `physics2d.Tiles` makes a [map](#maps) solid. `Solid` is the group of [tiles](#kinds-of-tiles) that nothing gets into, and `Ledge` a group that one can jump onto from below. With `Left`, `Right`, `Top` and `Bottom`, nothing gets out at that side of the map. When a script changes a tile, the walls change with it.

### Try it: a walker

This goes on with the scene `field` of Coin Hunt, from [Painting](#painting) and [Plant a tree](#try-it-plant-a-tree).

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

### Doing it your own way

A game can have packages of its own, next to `scripts`. So if `physics2d` does almost what you need, make it yours:

1. Make a folder `physics2d` in Coin Hunt. Copy the Go files from `packages/physics2d` in [the folder of Gomeng](#get-the-examples) to it, all but those that end in `_test.go`.
2. In `walker.go` and `scripts.go`, import `coin-hunt/physics2d` instead. `coin-hunt` is the name of the game's module, which is in `go.mod`.
3. Run `go mod tidy` in the folder of the game.
4. Change the copy however you like, and save.

You can also leave out any part of the engine. A game without a `Tilemap` or an `Area` never notices them. If a part does not do what you want, build your own from the same pieces: a button of your own needs `input.Pointer`, `view.At` and `KeyPressed`, and a row of your own needs `Children`, `Covers` and `SetPosition`.

## Images that move

An image can hold many pictures of the same size, side by side and in rows. Each is a **frame**, and the image with all of them is a **sheet**. Showing one frame after another makes things move: that is an **animation**.

### A sheet and its animations

The file `data/sheets.toml` says where the frames are in each sheet, and which of them belong together. This is for a goblin, with the four steps of a walk in `assets/goblin.png`:

```toml
format = 1

[[entry]]
key = "goblin"
image = "assets/goblin.png"
frameSize = [16.0, 16.0]
animations = [
  { name = "walk", first = 0, frames = 4, rate = 8.0 },
]
```

The `key` is what the sheet is called in the editor and in other files. Add as many entries as you have sheets.

- **`frameSize`** is how wide and how high a frame is, in pixels.
- **`offset`** is where the first frame begins, for an image with a border, and **`gap`** is the space between two frames. Leave them out if there is none.
- **`filter`** is `"crisp"` or `"smooth"`, and says [how the image is enlarged](#how-images-are-enlarged). Leave it out to use the choice of the game.
- **`origin`** says which part of a frame is at the position of the entity: `"center"`, or `"bottom"` for the middle of the lower edge, where a figure has its feet. Without it, it is the center.
- **`drawOffset`** moves the image on the screen, in pixels, without moving the entity. Leave it out for most images.
- **`groups`** say what frames have in common, for sheets that are used as [the tiles of a map](#kinds-of-tiles).

Frames are counted from 0, from left to right and then row by row. An animation has these fields, and you can leave out those that you do not need:

- **`name`** is what it is called in its sheet. Everywhere else, the sheet comes first: `goblin/walk`.
- **`first`** is the frame it begins with, and **`frames`** how many there are.
- **`rate`** is how many frames there are per second. Without it, the first one stays.
- **`once`** stays on the last frame, instead of starting over.
- **`directions`** is for a figure that can be seen from several sides, see [below](#one-animation-seen-from-several-sides).

### Showing it

A `Sprite` shows one of these three:

- **`Animation`**: it plays from the start. If one is chosen, the other two do not count.
- **`Sheet`**: one frame of it, and nothing moves. So a sheet can also hold cards, icons or the two sides of a door.
- **`Image`**: all of an image, which is what you want for a background.

**`Frame`** is the frame to show. It is counted from the first one of the animation or of the sheet.

A script changes them, for example to let a hero walk. It has a field for the animation, and you choose that in the editor:

```go
type Hero struct {
	Walk script.AnimationRef
}
```

```go
sprite, _ := script.Get[script.Sprite](ctx)
sprite.Play(h.Walk)
script.Set(ctx, sprite)
```

`Play` begins with the first frame. If the sprite plays that animation already, it does nothing, so you can call it in every update. To start the same one over, also set `sprite.Frame = 0`.

If you set `sprite.Animation` yourself, the frame stays. Say the walk is in the sheet a second time, all in white. Whoever is hit can then change to that one for a moment, and does not miss a step.

### One animation, seen from several sides

In a game that is seen from above, a hero can walk in four directions. The sheet has a row for each, one below the other, and the animations say so with `directions`:

```toml
animations = [
  { directions = 4, first = 0, frames = 1, name = "stand" },
  { directions = 4, first = 0, frames = 4, name = "walk", rate = 8.0 },
]
```

`Direction` in the sprite chooses the row, counted from 0. Which number is which side is up to you: here, 0 is down, 1 up, 2 right and 3 left. When the hero turns, the walk goes on with the same step. A direction that is not there shows the first row.

### Changing a sheet while you play

While you develop, a sheet or an image that you save counts at once, and whatever plays goes on. So you can let the hero run and try out how fast its legs should move.

If a sprite has a sheet or an animation that is not there any more, you see nothing in its place, and the log says what is missing. It comes back when you put that right. A script that asks for something that is not there changes nothing.

When you give an animation another name in the editor, all scenes, templates and data that play it follow. One that something plays cannot be deleted.

Scripts can read a sheet too, for example to know how large its frames are. A script with a field of the type `script.SheetRef` gets it with `script.SheetOf(h.Sheet)`, and `h.Walk.Sheet()` is the sheet that an animation is in.

### In the editor

The editor shows the frames, so you do not have to count them. Open a game, for example with `mise run editor bird`, click the arrow above the list of entities, and then **sheets** under **Data**. Then click a sheet.

- Below the table is the image, with a border around each frame and its number. If the borders do not fit the picture, change `FrameSize`, `Offset` and `Gap` in the panel on the right.
- Above the image are the animations of the sheet. Click one, and its frames are marked. It also plays next to the image.
- Drag over frames in the image to choose those of the selected animation.
- To change its name, its rate or anything else, double-click the cell.

At the top of a `Sprite` in a scene is **Picture**, which shows what it looks like. Click it to choose from the animations and frames of all sheets. If there are many, type a part of a name into the search, such as `hero`.

### Try it: a bird that flutters

The bird of `examples/bird` has one animation, `fly`. Here it gets another one. That needs no new picture: it uses two of the three frames that are there.

1. Open the game with `mise run editor bird`. Click the arrow above the list, then **sheets** under **Data**, and then the sheet `bird`.
2. Press the plus next to **Animations**, name the new one `flutter`, drag over the frames 1 and 2, and set its **Rate** to `6`.
3. In `examples/bird/scripts/bird.go`, add a field to `Bird`:

```go
	Fly, Flutter script.AnimationRef
```

4. Add this below it, and `"github.com/fredrikkvalvik/gomeng/packages/input"` to the imports at the top. Save the file:

```go
func (b *Bird) Update(ctx script.Context, dt float64) {
	sprite, _ := script.Get[script.Sprite](ctx)
	if input.KeyHeld(ctx, "C") {
		sprite.Play(b.Flutter)
	} else {
		sprite.Play(b.Fly)
	}
	script.Set(ctx, sprite)
}
```

5. In the editor, go to the scene `main` and select **Bird**. Choose `bird/fly` for its `Fly`, and `bird/flutter` for its `Flutter`.
6. Press **Play**. Hold C, and look at the wings.
7. Go back to the sheet, and set the **Rate** to 30. The game goes on meanwhile. Hold C again.

To draw frames of your own, add them at the right end of `assets/bird.png`, 22 pixels wide each. The first new one is frame 3.

## Data

Most games have sets of things that work alike: enemies, weapons, cards. **Data** keeps their numbers in files, one entry for each thing, so that you can add an enemy or change a price without touching code.

### A type and its file

A script file says what an entry consists of:

```go
package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.RegisterData("potions", func() Potion { return Potion{Price: 5} })
}

// Potion is what the shop sells.
type Potion struct {
	Name  string
	Price int
	Heals int // how much health it gives back
}
```

`"potions"` is the name of the file, `data/potions.toml`. You can choose any name but `sheets`, which is for [images that move](#images-that-move), `tilegroups`, for [kinds of tiles](#kinds-of-tiles), and `actions`, for [keys](#reacting-to-the-keyboard). The function returns what an entry has where the file says nothing, so here a potion costs 5. The struct cannot have a field called `Key`, because every entry in the file has a `key` already.

```toml
format = 1

[[entry]]
key = "small"
name = "Small potion"
heals = 10

[[entry]]
key = "large"
name = "Large potion"
price = 12
heals = 40
```

Every entry has a **key** of its own, which scenes and other entries use to refer to it. It can have the letters a to z, digits, `-` and `_`. When you rename one in the editor, everything that refers to it follows. Saved games do not, so keep the keys once players have the game. What the player reads belongs in a field such as `name`.

Fields can be numbers, text, `true` or `false`, a `script.Vec2`, other structs, and lists of all of these. The comment of a field shows in the editor [when the mouse rests on its name](#say-what-a-setting-means), also at the top of its column in the table.

### Using it in a script

A script has a field that refers to an entry, and you choose the entry in the editor:

```go
type Bottle struct{ Holds script.Ref[Potion] }
```

`Get` returns the potion itself:

```go
potion, ok := b.Holds.Get()
```

`ok` is false if the field is empty or the entry is gone. What you get is a copy: changing it changes nothing else.

`script.AllData[Potion]()` returns references to all entries, in the order of the file. A shop goes through them to show what it has.

Data is ready when the first script starts. Asking for it earlier, in `init` or in a variable outside of a function, is an error.

### Pointing at another entry

An entry can refer to another one in the same way:

```go
type Monster struct {
	Name  string
	Drops script.Ref[Potion] `optional:"true"`
}
```

In the file, that is `drops = "small"`. Without the [tag](#show-a-setting-in-the-scene), every monster would have to drop something. A script asks it like its own fields:

```go
if potion, ok := monster.Drops.Get(); ok {
	ctx.Log("dropped " + potion.Name)
}
```

A `Ref` is also good for what a script remembers and for messages: it is small, and `Get` always returns the numbers as they are now.

An entry can refer to everything that a script can, such as sounds and templates, but not to an entity: it has no scene. Let the entity refer to the entry instead.

### What goes inside an entry

An entry can hold structs and lists of them. This is a weapon that gets better with every level:

```go
type Weapon struct {
	Name   string
	Levels []WeaponLevel
	// …
}

type WeaponLevel struct {
	Words  string
	Damage float64
	// …
}
```

In the file, each level is in braces:

```toml
levels = [
  { damage = 6.0, words = "Flies at the closest enemy" },
  { damage = 10.0, words = "More damage" },
]
```

What a struct in a list does not say is 0, empty or `false`.

There are three ways to put things together:

- **What belongs to one entry goes inside it.** The levels of a bolt are of no use to anything else.
- **What several entries share is an entry of its own**, and they refer to it with a `script.Ref`. Two monsters can drop the same potion, and a change to it counts for both.
- **Things of different kinds, each with its own fields, are [blocks](#things-that-each-have-their-own-fields).**

### A choice between a few words

Give the words a type with a method `Choices`:

```go
type Rarity string

func (r Rarity) Choices() []string { return []string{"common", "rare"} }
```

A field of the type `Rarity` can then be one of these, and the editor has a menu for it. For anything else in a file, you get a warning.

### A picture out of a sheet

A field of the type `script.Sprite` says what something looks like. It has the same fields as the component: an animation, or a sheet and a frame of it. In `examples/defense`, each tower and each card has one:

```go
type TowerKind struct {
	Look script.Sprite
	// …
}
```

A script gives it to an entity as it is, with `script.Set(ctx, tower.Look)`.

In a file, it looks like this: `look = { sheet = "things", frame = 6 }`. In the editor, the field shows the picture, and a click lets you choose another one from all [sheets](#images-that-move).

### Things that each have their own fields

Some cards draw cards, others give energy, and some do both. Such effects need different numbers: how many cards, or how much energy. For this, an entry can have a list of **blocks**. A block is a small group of values with a kind, and the kind decides which fields it has:

```toml
effects = [
  { kind = "draw", count = 1 },
  { kind = "energy", amount = 1 },
]
```

In Go, you write an interface that says what all the kinds can do, and a struct for each kind:

```go
type CardEffect interface{ Play(ctx script.Context) }

type DrawCards struct{ Count int }

func (d DrawCards) Play(ctx script.Context) { ctx.Announce(DrawAsked{Count: d.Count}) }

func init() {
	script.RegisterBlock("draw", func() DrawCards { return DrawCards{Count: 1} })
}
```

`script.RegisterBlock` gives the kind its name in files, and the values that a new block starts with. The struct cannot have a field called `Kind`.

The field of the entry has the type of the interface, `Effects []CardEffect`, and a script goes through the list:

```go
for _, effect := range card.Effects {
	effect.Play(ctx)
}
```

Every kind with the methods of the interface can be in that list, in any order and as often as you like. A field can also hold a single block: `Effect CardEffect`. It is `nil` if the file has none, so check that before you use it.

If a file has a kind that the game does not know, you get a warning, and the game goes on without that block.

Blocks are for data files. The fields of a script and what it remembers cannot have them. Let those hold a `Ref` to the entry.

### Changing data while you play

While you develop, a saved data file counts at once. Scripts get the new numbers the next time they ask, so ask when you need them instead of keeping a copy.

If a file cannot be read, the game keeps the data it has and says which line is wrong. A field that the type does not have, a number where text belongs, or a `Ref` to nothing gives a warning in the log. The rest of the entry still counts.

### Try it: a new tower and its card

In `examples/defense`, the towers, the cards and the enemies are data. Start the game with `mise run dev defense`, and begin a new game.

First, make the Archer much stronger. In `examples/defense/data/towers.toml`, change its damage from 2 to 20 and save. The next arrow already hits that hard. Change it back when you have seen enough.

Now add a tower at the end of the same file:

```toml
[[entry]]
key = "sniper"
look = { sheet = "things", frame = 6 }
does = "shoots"
template = "tower"
range = 8
pause = 3
projectile = "shot"
shot = { sheet = "shots", frame = 3 }
effect = "burst"
damage = 25
```

`look` and `shot` choose a picture: a frame of a sheet. This tower borrows those of the Ballista. `template`, `projectile` and `effect` are the [templates](#making-and-removing-entities) of the tower, its shots, and what shows where they hit.

Then add its card at the end of `examples/defense/data/cards.toml`:

```toml
[[entry]]
key = "sniper"
name = "Sniper"
words = "Hits hard from very far away"
look = { sheet = "things", frame = 6 }
template = "card"
cost = 2
tower = "sniper"
copies = 10
```

With 10 copies in the deck, you soon draw one. The deck is made when a game begins, so go to the main menu and start a new one. The card is also among those that you can choose after a wave.

### Try it: the same in the editor

The editor shows data as tables. If you have just done the exercise above, first take the two sniper entries out of the files again.

1. Open the game with `mise run editor defense`. Click the arrow above the list of entities. Under **Data** are **cards**, **enemies** and **towers**, and the sheets with the images.
2. Click **towers**. The table takes the place of the game, with a row for each entry and a column for each field.
3. Double-click the number under **Damage** in the row of the archer, type `20` and press Enter. Press Cmd+Z to take that back.
4. Click the row of the ballista and then the **Duplicate** button above the table. The copy, `ballista-2`, is selected, and the panel on the right shows its values.
5. In that panel, change **Key** to `sniper`, **Range** to `8`, **Pause** to `3` and **Damage** to `25`. Press Enter after each.
6. Click **cards**, then the row of the ballista, and duplicate that too. Change its **Key** to `sniper`, **Name** to `Sniper`, **Words** to `Hits hard from very far away` and **Copies** to `10`.
7. Click the button next to **Tower** and choose **sniper**. All entries of `towers` are there, so your new one is too.
8. Press Cmd+S. Both files now have the new entry.

Press **Play**, start a new game, and the card is in your deck.

Now go back to **towers** and try to delete the sniper. The editor refuses, and shows that the card uses it.

### Try it: one more level for a weapon

This is a weapon with [levels](#what-goes-inside-an-entry), in a game of your own such as [Coin Hunt](#your-first-own-game).

1. Create `scripts/weapons.go`. The script `Shelf` shows what the levels are:

```go
package scripts

import (
	"fmt"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.RegisterData("weapons", func() Weapon { return Weapon{} })
	script.Register(func() script.Script { return &Shelf{} })
}

// Weapon gets better with every level.
type Weapon struct {
	Name   string
	Levels []WeaponLevel
}

// WeaponLevel is what a weapon can do at one level.
type WeaponLevel struct {
	Words  string
	Damage float64
}

// Shelf shows the levels of a weapon in the Text of its entity.
type Shelf struct{ Weapon script.Ref[Weapon] }

func (s *Shelf) ScriptName() string { return "Shelf" }

func (s *Shelf) Update(ctx script.Context, dt float64) {
	weapon, ok := s.Weapon.Get()
	if !ok {
		return
	}
	lines := []string{weapon.Name}
	for i, level := range weapon.Levels {
		lines = append(lines, fmt.Sprintf("%d: %s, %g damage", i+1, level.Words, level.Damage))
	}
	ctx.SetText(strings.Join(lines, "\n"))
}
```

2. Create `data/weapons.toml`:

```toml
format = 1

[[entry]]
key = "bow"
name = "Bow"
levels = [
  { damage = 6.0, words = "Light arrows" },
  { damage = 10.0, words = "Heavy arrows" },
]
```

3. In the editor, make a scene called `shelf`. Add an entity in the middle with a **Text** and **Script: Shelf**, choose `bow` for its **Weapon**, and press **Play**. The game shows both levels.
4. Click the arrow above the list, then **weapons** under **Data**, and click the row of the bow. The panel on the right shows its levels as a small table.
5. Click the plus above that table. The new row, 3, is a copy of the last one.
6. In that row, double-click the cell under **Words**, type `Burning arrows` and press Enter. In the same way, change **Damage** to `15`. Drag the edge of the panel to make it wider if you do not see the cell.

The game shows the third level as soon as it is there. Press Cmd+S to keep it, or Cmd+Z until it is gone.

### Try it: a card that heals

The effects of the cards in `examples/defense` are blocks. This adds a kind that gives lives back.

1. Open the game with `mise run editor defense`, click the arrow above the list, then **cards** under **Data**, and click the row of the archer. The panel on the right has a line **Effects** with a button **Add**. Its menu offers **draw** and **energy**.
2. Leave the editor open, and make the file `examples/defense/scripts/cardheal.go`:

   ```go
   package scripts

   import "github.com/fredrikkvalvik/gomeng/engine/script"

   func init() {
   	script.RegisterBlock("heal", func() Heal { return Heal{Lives: 1} })
   }

   // Heal gives lives back.
   type Heal struct{ Lives int }

   func (h Heal) Play(ctx script.Context) { ctx.Announce(Healed{Lives: h.Lives}) }

   // Healed is announced when the player gets lives.
   type Healed struct{ Lives int }
   ```

3. The script `Rules` owns the lives, so it has to listen. In `examples/defense/scripts/rules.go`, add this method:

   ```go
   func (r *Rules) Heal(ctx script.Context, healed Healed) {
   	r.state.Lives += healed.Lives
   	ctx.Announce(r.status())
   }
   ```

   Then add `script.On(r.Heal),` to the list in `Handlers`, and save.
4. Go back to the editor. The menu of **Add** now has **heal** too. Choose it, change **Lives** to `2` and press Enter.
5. Press Cmd+S, then **Play**, and start a new game. You begin with 10 lives. Drag an Archer onto the map, and you have 12.

To undo all of it, press Cmd+Z until the effect is gone, save, delete `cardheal.go`, and take the two changes out of `rules.go`.

### Seeing an entry while you edit it

The numbers and names of a card say little about how it looks. The editor can show a **preview** of the selected entry, above its values: a small scene that has only that entry in it. Your game makes the scene, so you say what belongs in it. This is how `examples/defense` does that for its enemies:

```go
func init() {
	script.RegisterPreview(func(p script.Preview, enemy script.Ref[EnemyKind]) {
		kind, _ := enemy.Get()
		p.Show("enemy", kind.Template, script.Vec2{}, BeEnemy{Kind: enemy})
	})
}
```

`enemy` is the selected entry, and `Template` a field of it: the template that the game makes such an enemy from. `Show` says what there is to see, with four things:

- **an ID** of your choice, which each thing in the preview has for itself,
- **the template** that it is a copy of,
- **the place**: `script.Vec2{}` is the middle,
- **a message** that the copy gets, here the one that says which enemy it is, as in the game. Without one, write `nil`.

The scripts on the copy do the rest. You can show several things, and a template with a ground or a wall gives them surroundings.

The function runs again whenever the entry changes, also while you drag a value. What has the same ID stays the same entity, and gets the message again. What the function does not show any more goes away.

- Look around in it as in [the scene](#working-in-the-editor): pinch or turn the wheel to zoom, and drag to move. The view stays as you left it, also when you select another entry. Cmd+0 goes back to the first view, and Shift+F shows everything.
- The buttons at the top pause it, slow it down and start it over. It also starts over whenever you save a script, and when nothing is left to see.
- Drag the edge below it to make it higher. To see it in a panel of its own, click the name at the top of one, such as **Files** at the bottom, and choose **Preview**.
- Its scripts run, also while the game is paused. An enemy walks on the spot, for example.
- Nothing else of your game is there: no map, no player, and no scripts of the global scene. Only its `Theme` counts. A message that nobody gets is therefore fine here, but a script that cannot go on without another entity stops.
- If a script stops, if there is any warning or if there is nothing to see, the reason is shown instead of the picture.
- There is no sound, `p.Store` forgets everything afterwards, and the preview cannot go to another scene.

A preview is in 3D as soon as something in it is. It has a light, unless you put one there. Dragging then turns the view around the middle. The isles of `examples/ferry` have such a preview, made with `p.Show3D`.

`p.Dark()` makes everything behind the preview black, in 2D and in 3D. That is good for what gives light, such as a fire.

Something that is laid out in pixels, such as a card with a text and a picture on it, needs the component `Fixed` on its topmost entity. If it is a child of something fixed in your game, it does not need that there, but in a preview it is alone.

### A preview of something that happens

A tower that shoots is more than a picture: something happens, one step after the other. For that, make the entities with `Spawn`, which works as in [any script](#making-and-removing-entities). `p` can do everything that the `ctx` of a script can, for an entity in the middle of an empty scene. A preview that uses `Spawn` starts over when the entry changes. It has either `Show` or `Spawn`, not both.

### Try it: a wounded enemy

In `examples/defense`, an enemy has a small bar for its health, which shows only when it has been hit. Let the preview hit it.

1. Open the game with `mise run editor defense`, click the arrow above the list, then **enemies** under **Data**, and click the row of the ogre. It walks in the picture on the right.
2. Leave the editor open. In `examples/defense/scripts/enemies.go`, change the preview to this, and save:

   ```go
   script.RegisterPreview(func(p script.Preview, enemy script.Ref[EnemyKind]) {
   	kind, _ := enemy.Get()
   	walker := p.Spawn(kind.Template, script.Vec2{})
   	p.Send(walker, BeEnemy{Kind: enemy})
   	p.Send(walker, Hit{Damage: kind.Health / 2})
   })
   ```

3. After a moment, the ogre has a bar over its head that is half full.
4. Next to **Walk**, choose **wolf/walk**. The picture changes at once. Press Cmd+Z to get the ogre back.

### Trying things out in a preview

Some things only make sense together with something else: a shot needs a target. A **handle** is a place in the preview that you can drag, to try things out. It is not part of your data, but the editor remembers where you put it until you close the game.

`p.Handle("Place", script.Vec2{X: 1})` makes one with a name and the place where it begins. Its method `Place` says where it is now. In 3D, use `p.Handle3D`. A preview made with `Show` runs again when a handle moves, so it can show something at `place.Place()`.

With `Spawn`, look at the handle in every update: `p.Update` takes a function that is called then, with the seconds that have passed. `p.StartOver()` begins the preview again, for example when a shot has landed.

To try it, go on with the wounded enemy, and add this at the end of the function:

```go
place := p.Handle("Place", script.Vec2{X: 1})
p.Update(func(dt float64) {
	if e, ok := p.Entity(walker); ok {
		e.SetPosition(place.Place())
	}
})
```

The enemy is on a small circle now. Drag that, and the enemy comes along.

### Changing a value while the preview runs

A preview made with `Show` follows by itself. One with `Spawn` starts over with every step of a drag, unless it has `p.Update`: then read the entry inside that function, with `enemy.Get()`, and the change shows while you drag.

### See and drag a value in the preview

A [gizmo](#show-a-setting-in-the-scene) works for data too, in the preview. The tags are the same, and they can also be on the fields of a block. In `examples/defense`, this is how far a tower shoots:

```go
Range float64 `gizmo:"radius"` // how far it shoots, in units
```

The shape is drawn around the origin of the preview. In 3D, it lies on the ground.

- Click into the field, and the preview zooms out until its shape fits, unless you have moved the view yourself. Shift+F in the preview shows all shapes at once.
- Drag the shape to change the value. The preview shows it at once, and the rest of the game gets the new value when you let go. Escape cancels, and Cmd+Z takes it back afterwards.
- A dashed shape is a value that is not in the file: it is what an entry starts with. Dragging it puts it in the file.
- The preview has only the values of the entry itself. For those of an entry that it refers to, click the arrow next to that value.
- A circle is always round here, also if your game shows it as an oval because of a `Projection`.

### More scripts in a preview

Some things need more than a target. A tower of `examples/defense` asks who is in range, and the script `Horde` of the game answers: it sends the enemies, and knows where they are. An empty scene has no `Horde`, so the preview of a tower adds one. `p.Add` makes an entity with a script, straight from code:

```go
horde := &Horde{Coming: []script.Ref[EnemyKind]{enemy}}
p.Send(p.Add(horde, script.Vec2{}), WayFound{Way: []script.Vec2{from, {}}})
```

It takes the script with its fields filled in and a place, and returns the reference to the new entity. Here, one enemy is to come, and the message tells the horde which way it walks: from `from` to the middle, where the tower is.

The tower, the shot, the enemy and the horde are the ones of the game, so what you see is what the player gets. You can also add a script that only previews need: write it like any other, but do not `Register` it, and the editor does not offer it for entities. All of this preview is in `examples/defense/scripts/range.go`.

### Try it: how far a fireball reaches

A fireball hurts everything around it. How far is the value **Splash**.

1. Open the game with `mise run editor defense`, click the arrow above the list, then **towers** under **Data**, and click the row of the fireball.
2. Leave the editor open. In `examples/defense/scripts/towers.go`, add the tag to the field `Splash`, and save:

   ```go
   Splash float64 `gizmo:"radius"` // units around the hit in which everything is hurt, or 0
   ```

3. After a moment, there is a circle around the fireball. Click into the field **Splash** to see all of it. The dashed circle is its **Range**, which a fireball does not use.
4. Drag the inner circle. The number next to the pointer is the new value.
5. Press Cmd+Z to get the old one back.

### Draw how something flies

A **trajectory** says how something gets from one place to another: an arrow, a cannon ball, a coin that goes to the counter. It has a shape, which you draw in the preview, a speed, and a pace, which says when it is fast. It comes from the package `trajectory`, in `packages/trajectory`, which scripts import like any other. This is the field of the towers in `examples/defense`:

```go
import "github.com/fredrikkvalvik/gomeng/packages/trajectory"

type TowerKind struct {
	Flight trajectory.Trajectory
	// …
}
```

It fits any two places, so a script asks it where to be:

```go
takes := kind.Flight.Time(from, to) // in seconds
part := s.Flown / takes             // how much of that has passed, from 0 to 1
ctx.SetPosition(kind.Flight.At(part, from, to))
ctx.SetRotation(kind.Flight.Heading(part, from, to).Angle())
```

`Heading` is the direction in which it goes at that moment. `Time` divides the straight distance by the speed, so a high arc takes as long as a straight way. Without a speed it is 0, and the thing is there at once. You can also decide yourself how long it takes, such as half a second for every coin, and leave the speed empty. `to` can be another place each time, so a shot can follow an enemy that walks: ask for the time once, when it sets out. In 3D, use `Time3D`, `At3D` and `Heading3D`. An empty trajectory goes straight.

To see and draw it, the entry needs a [preview](#seeing-an-entry-while-you-edit-it) with two places to go between. `trajectory.Ends` puts two handles there:

```go
from, to := trajectory.Ends(p, script.Vec2{}, script.Vec2{X: 2})
```

In 3D, that is `trajectory.Ends3D`. If what shoots is always in the middle of the preview, `target := trajectory.Target(p, script.Vec2{X: 2})` makes only the second one. In the inspector, click **Way** next to the field. The preview then has a line, with a dot at equal times: where they are far apart, it is fast.

- Double-click on the line to add a point, and drag a point to move it. The preview shows it while you drag, and Escape cancels.
- Click a point to select it. Its place is then in the inspector too, with a switch that makes it a **Corner**, as where something bounces. Delete removes it.
- **Shape** has ready-made shapes.
- **Sideways** is for a game that is seen from above: the arc turns with the direction. Without it, an arc always goes up.
- **Fixed** makes an arc as high for a short way as for a long one. Its points then count in units, and otherwise in parts of the distance.
- **Speed** is in units per second, for a script that uses `Time`.
- **Pace** is a [curve](#drawing-a-change). It says how far along the way it is, and has to begin with 0 and end with 1. Steep is fast.

### Try it: an arrow in an arc

The towers in `examples/defense` have a trajectory, `Flight`. The balls of the cannon fly in an arc, and the arrows of the archer straight.

1. Open the game with `mise run editor defense`, click the arrow above the list, then **towers** under **Data**, and click the row of the cannon. It shoots at a goblin, and whenever that is beaten, the next one comes. Click the turtle in the preview to see it more slowly.
2. Click **Way** next to **Flight**, and drag the point at the top of the arc. The next balls take the new way.
3. Click the row of the archer. Its line is straight. Click **Shape**, and choose **Arc**. The arrow points ahead all the way.
4. Click the line next to **Pace**, and double-click in the middle of the large picture. Drag the new point down. The dots on the way are now close together at the start, and the arrow gets faster and faster.
5. Change **Speed** to 4, and the arrow takes almost three times as long.
6. Drag the handle on the goblin. The arc gets larger with the distance. Outside of the circle, the goblin is too far away, and the archer waits.
7. Press Cmd+Z until the line is straight again.

### The workbench of an entry

A preview above the values is small, and it goes away when you select something else. So every entry also has a **workbench**: a window for working on that one entry, next to the main window of the editor. To open it, select the entry and click the button with a small window on it, to the right of the name of its table in the inspector, or press Cmd+E. That also works in [Go to anything](#working-in-the-editor), without selecting the entry first.

In the middle of a workbench is its **surface**, which shows the preview, large. Around it are **panels**. One of them is the **Inspector**, with the values and tools of the entry. If the table has no preview, the inspector is in the middle. A game can have [panels of its own](#making-a-workbench) for a type of data. The towers of `examples/defense` do.

- While the workbench is open, you change the entry there. The main window shows every change at once, but its fields for that entry are locked. The button there brings the workbench to the front.
- The workbench also gets the entries that only this one refers to, and every other entry that you change in it.
- Cmd+Z takes back what you did in the window that you are in, but not the making of the entry itself. After you close a window, the main one can take back what was done there.
- Cmd+S saves the whole project, from any window.
- Cmd+W closes a workbench. Closing the main window, or opening another project, closes them all.
- A new key for the entry can only be typed in the main window, while the entry is not open elsewhere.

### Try it: aim the cannon in a large picture

1. Open the game with `mise run editor defense`, click the arrow above the list, then **towers** under **Data**, and click the row of the cannon.
2. Click the button on the right of the line **towers** in the inspector. Its workbench opens, with the cannon in the middle.
3. Click **Way** next to **Flight** in the panel **Parts** there, and drag the point at the top of the arc.
4. Click the main window. The row of the cannon is faded and its values cannot be changed. Select the archer, and drag the number next to **Range**.
5. Go back to the workbench of the cannon and press Cmd+Z. The arc is as it was, and the archer keeps its new range. Press Cmd+Z in the main window, and that is as before too.
6. Close the workbench of the cannon with Cmd+W. Its values can be changed in the main window again.

## Explosions, fire and smoke

An explosion is made of many small pictures that fly apart and fade away. Each of them is a **particle**. The package `packages/particles` shows them, in 2D and in 3D.

What an explosion looks like is an **effect**, an entry of [data](#data). It consists of **parts**: one for the sparks and one for the smoke, for example. A part says how many particles there are, where they go, and how they look at the start and at the end. You make an effect by looking at it while it plays again and again in the editor.

### Try it: an explosion

This is for [Coin Hunt](#your-first-own-game). It needs only its player.

1. A game lists the packages with a [system](#components-and-systems-of-a-package) that it uses in `Host`. Change `scripts/scripts.go` to this. If there are other systems in the list already, keep them, with commas between them:

```go
// Package scripts holds the game's scripts, one per file.
package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/particles"
	"github.com/fredrikkvalvik/gomeng/packages/sound"
)

// Host is how the engine gets at the scripts in this package, and at the systems that the game
// uses.
func Host() *script.Host { return script.NewHost(sound.New(), particles.New()) }
```

2. Create `scripts/bomb.go`:

```go
package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/particles"
)

func init() {
	script.Register(func() script.Script { return &Bomb{} })
}

// Bomb goes off when the player presses Enter or Space.
type Bomb struct {
	Boom particles.EffectRef // what is seen then
}

func (b *Bomb) ScriptName() string { return "Bomb" }

func (b *Bomb) Handlers() []script.Handler { return []script.Handler{script.On(b.press)} }

func (b *Bomb) press(ctx script.Context, pressed script.KeyPressed) {
	if pressed.Is(script.ActionConfirm) {
		particles.Play(ctx, b.Boom)
	}
}
```

3. In the editor, click the arrow above the list, then **effects** under **Data**, and then the plus above the table. Change the **Key** of the new entry to `boom`, and press Enter. The preview shows sparks, again and again.
4. Click the button with the small window, on the right of the line **effects** in the inspector. The [workbench](#the-workbench-of-an-entry) of the effect opens. On the left are its parts, and on the right are the values of the selected one, in sections.
5. Click the title of the section **Start**. In the middle, a circle shows how far the sparks fly. Drag the point at its top further out, and the **Speed** goes up: make it about 150. Then set **Gravity**, in the section **Movement**, to 200. The sparks fall now.
6. Click **Add** on the left. There is one more part, which looks like the first one did, and it is selected. Change its **Name** to `smoke`. Set **At Once** to 12, **Lifetime** to 2, **Speed** to 60, **Gravity** to -30, and both numbers of **Size** to 40. Set **Color** to `#808080` and **End Color** to `#40404000`, and turn **Glow** off.
7. The smoke covers the sparks, because later parts are in front. Choose **Effect > Move Up** in the menu bar.
8. Close the window with Cmd+W. Go to the scene `main`, select the player, and add the **Script: Bomb**. Choose `boom` as its **Boom**.
9. Press **Play**, and then Space. Walk away: the smoke stays behind. Leave the game open, change a color of the effect, and press Space again.

### What a part can do

Rest the mouse on the name of a field to see what it means. The panel has them in five sections:

| Section | Fields | What they are for |
|---|---|---|
| **Look** | **Image** | An image, or an [animation](#images-that-move). Without one, a particle is a rectangle. |
| | **Size**, **Size over Life** | How large they are, and a curve for how that changes while they are there |
| | **Color**, **End Color** | They go from one color to the other. Two more digits say how solid it is: `#ffcc0080` is half see-through, and one that ends with `00` fades away. |
| | **Glow** | They add light to what is behind them. Many on top of each other get bright, as fire does. |
| **Amount** | **At Once** | How many come together at the start, as in an explosion |
| | **Per Second** | How many more come every second, as in a flame |
| | **Lifetime** | How many seconds each one is there |
| **Start** | **Area** | How large the box is that they begin in |
| | **Direction**, **Spread** | Where they go, and how many degrees to each side of that. With a **Spread** of 180, they go everywhere. |
| | **Speed** | How fast they are at first |
| **Movement** | **Slowdown**, **Gravity** | How quickly they get slower, and how strongly they are pulled down. With a **Gravity** below 0 they rise, as smoke does. |
| | **Facing**, **Spin** | How the pictures are turned, and how fast they go on turning |
| **More** | **Randomness** | How different they are. With 0.3, each has between 70 and 100 percent of the **Speed**, **Lifetime**, **Size** and **Spin**. |
| | **Start After**, **Stop After** | When those of **Per Second** begin to come, and for how long they do |

**More** is closed at first. The small arrow in its title opens it.

You can also shape **Start** with the mouse. A box is as large as the **Area**, and a cone shows where the particles go. This is how it works in 2D, and [explosions in 3D](#explosions-in-3d) are a bit different:

- Drag a corner of the box to change the **Area**. While that is 0, all four corners are in the middle.
- Drag the point at the tip of the cone to change the **Direction** and the **Speed** together.
- Drag one of the points at its sides to change the **Spread**. At 180, the cone is a full circle. The closer you drag to the middle, the larger the steps, as when you [turn an entity](#working-in-the-editor), and the same circles show them.

The cone ends where a particle gets to in its **Lifetime**, if there is no **Gravity**. If the tip is out of sight, zoom out.

Soft round images look best for fire and smoke: white, and see-through towards the edge. **Color** gives them their color. Make them about as large as they are shown, because large images take longer to draw.

In the menu **Effect** of the workbench, **Duplicate** copies the selected part, and **Delete** removes it, as the key Delete does. After a click on a point of the box or the cone, nothing is deleted until you click the part on the left again.

### Something that burns all the time

A torch has the component **particles.Emitter**: its effect goes on as long as the entity is there and is not hidden.

1. Add an effect `flame`, and open its workbench. Set **At Once** to 0, **Per Second** to 60 and **Lifetime** to 0.5. The **Direction** is up already: its `Y` is -1, because up is less in 2D. Set **Spread** to 15, and both numbers of **Size** to 12.
2. In the scene `main`, add an entity called `Torch`, and give it the component **particles.Emitter** with the **Effect** `flame`.
3. Drag the torch to where you want it, and press **Play**. It burns there.

`Play` leaves out a part that has a **Per Second** and no **Stop After**, because it would never end. The log says so.

### Explosions in 3D

Turn on **In 3D** at the bottom of the panel with the parts. The surface shows the effect in the 3D world, and dragging turns the view. An entity with a `Transform3D` can play it, with the same script.

- A unit is a metre, so numbers are much smaller than in 2D: a **Speed** of 8 and a **Size** of 0.3 are good for sparks. **Add** begins with these when **In 3D** is on.
- **Start** shows a box and a cone in space. Drag the arrow at the end of the cone to make it longer or shorter, which changes the **Speed**. It works from a **Speed** of 0 too.
- Beside that arrow are two points, each on a short curved line. Drag one along its line to turn the cone, which changes the **Direction**. **Up** turns it up and down, and **Sideways** to its sides. They stop at steps, and the circles show where, as when you [turn an entity](#working-in-the-editor). They are there when the **Speed** is more than 0.
- One corner of the box has an arrow for each direction, as an entity in 3D has: red for `X`, green for `Y` and blue for `Z`. Drag an arrow to change the **Area** only that way, or the square between them to change `X` and `Z` together. The square is a little outside of the corner.
- The points at the sides of the cone change the **Spread**. At 180, the cone is a ball.
- A point or an arrow that cannot be dragged well from where you look is not there: turn the view, and it is.
- Up is more in 3D. For a flame, the `Y` of **Direction** is 1. A part that you made before you turned on **In 3D** still has -1.
- Particles always face the camera, and what is in front of them hides them.

### More about playing effects

- `particles.PlayAt(ctx, b.Boom, at, turn)` plays an effect at another place, turned by some degrees. In 3D, that is `PlayAt3D`, which takes the direction that the front of the effect faces: away from a wall that was hit, for example.
- What plays goes on when its entity is destroyed, and ends when the scene does. It stops in a pause, unless the entity is `Realtime`.
- A game has at most 5000 particles at once. After that no new ones come until others are gone.
- Many large particles on top of each other take the longest to draw. If a game gets slow, use fewer or smaller ones, and a shorter **Lifetime**.

## Making your own tools

The editor has fields for numbers and names, but your game may need more: a brush that plants trees, a button that makes a harder level out of an easy one, or lines that you drag. You can add such a **tool** to the editor yourself. It is a function in your scripts. You see it in the inspector as a button with its name, and a click on that opens it.

`script.RegisterTool` connects a function to a type. The editor shows the tool wherever that type is:

- **a script:** with the component of an entity that has the script,
- **a type of data:** with each entry of its table,
- **the type of a field:** next to each field of that type. That is how **Way** comes to every trajectory.

### Try it: how strong is a tower

A tower with a long pause needs more damage. This tool says how much damage a tower does in a second.

1. Open the game with `mise run editor defense`, click the arrow above the list, then **towers** under **Data**, and click the row of the cannon.
2. Leave the editor open. In `examples/defense/scripts/towers.go`, add `"fmt"` to the imports, and this at the start of `init`:

   ```go
   script.RegisterTool("Balance", func(t *script.Tool, k *TowerKind) {
   	by := t.Slider("By", 1, 1, 10)
   	if t.Button("Stronger") {
   		k.Damage += int(by)
   	}
   	if k.Pause > 0 {
   		t.Text(fmt.Sprintf("%.1f damage in a second", float64(k.Damage)/k.Pause))
   	}
   })
   ```

3. Save. After a moment there is a button **Balance** in the inspector. Click it, and it says 2.8 damage in a second.
4. Click **Stronger**. The value **Damage** goes up, and so does the text. Cmd+Z takes it back.
5. Change the name of the button in the code, and save. The tool in the editor changes too.

### What a tool can show

The function runs whenever the tool has to be shown, and once for everything that you do with it. It gets a copy of the value. Change that, and the editor stores what is different, as one step that Cmd+Z takes back. So a tool keeps nothing in variables of its own: a slider remembers its number itself.

| In the inspector | What it does |
|---|---|
| `t.Field(&k.Damage)` | Shows the usual row for a field, also for one deep inside, such as `&k.Levels[0].Count` |
| `t.Slider("By", 1, 0, 10)` | A number from 0 to 10, which begins at 1 |
| `t.Switch("Mirror", false)` | On or off |
| `t.Choice("Kind", "oak", "pine")` | A menu that remembers what is chosen |
| `t.Menu("Shape", "Arc", "Straight")` | A menu that does something once |
| `t.Button("Stronger")` | Is true when it was clicked |
| `t.Text("…")` | A line of text |
| `t.Row("wave 1", "Bats")` | A row that says Bats. A click selects the name `wave 1`, as a click on a handle does. It returns if that is selected, and `t.Selected()` has it too. |
| `t.Group("Wave 1", func() { … })` | A **section**: a title with controls below it. Two sections can have controls with the same name. |
| `t.FoldedGroup("More", func() { … })` | The same, but at first only the title shows. The small arrow in it opens the section. |

`t.SetData("hard", level)` stores a whole entry of data under a key, which can be a new one, and returns a reference to it.

A tool can also show things in the scene, for a script, or in the [preview](#seeing-an-entry-while-you-edit-it), for data. Places count from the entity, or from the middle of the preview.

| In the scene or preview | What it does |
|---|---|
| `t.Handle("End", at)` | A place to drag. It returns where that is now, and if it is selected or was deleted. |
| `t.HandleOn("Top", plane, at, false)` | The same on a tilted or stretched plane, such as the wall of a house. In 3D, it is not there while you see the plane from its side. |
| `t.Turn("Side", plane, angle, 2)` | A handle to turn around the middle of a plane, here 2 units away from that. It returns the new angle in degrees, and if the user drags it. Circles show where it stops, as when you turn an entity. |
| `t.HandleAlong("Speed", from, way, 3)` | An arrow to drag along a line, which begins at `from` and goes in the direction `way`. Here it is 3 units along. It returns how far along it is now, and if the user drags it. In 3D, it is not there while the line leads to you. |
| `t.Line("Way", places)` | A line. It returns where it was double-clicked. |
| `t.Dots(places)` | Small dots |
| `t.Stroke()` | What the user draws, from the press to where the pointer is now, see below |
| `t.Spot("Gate", at)` | A place that a stroke can begin or end at, and that cannot be dragged |
| `t.Brush(2)` | A brush that is 2 units wide. It returns the places of a stroke when that is done. |
| `t.Selected()`, `t.Select("End")` | The names of the selected handles, and another selection |
| `t.Spawn(g.Tree, at)` | Adds a template below the entity. `Tree` is a field with a `script.TemplateRef` |
| `t.Children()`, `t.Move`, `t.Remove` | What is below the entity, and changing that |
| `t.PreviewPlace("Target")` | Where a handle of the preview is |

`t.In3D()` says if the entity or the preview is in 3D. There, use `Handle3D`, `Line3D`, `Dots3D`, `Brush3D` and `Spawn3D`. `Brush3D` paints on what is under the pointer, such as a hill. `Spot3D` and `Stroke3D` are there too.

Handles, lines, spots and dots that are made inside of a `t.Group` belong to that section. A click on the title of a section, or on one of its fields, selects it. What the other sections draw is then faint and cannot be dragged. Escape makes all of it bright again. What is made outside of any section is always bright. In a tool with many handles, this shows which of them belong to which values.

`stroke, ok := t.Stroke()` is for anything that one draws. While the button is down, the function runs again and again, each time with the value as it was before the press. So change the value as if the stroke were finished: the picture shows that, and only the end is stored, as one step to undo. Escape cancels.

- `stroke.Way` has all places so far, without gaps. After a click it has one.
- `stroke.From` and `stroke.To` are the names of the handle or spot where it began and where it is now. They are empty if there is none.
- `stroke.Done` is true when the button is up.

If a tool stops with an error, the panel shows it. One that never ends is stopped, and your game goes on. While the game plays, what a tool shows in the scene is hidden.

### Try it: a brush in a package

A tool that is useful for more than one game goes into a package of its own. Whoever imports that has the tool. Here you make a brush, and use it in two games.

1. Create `examples/ferry/scatter/scatter.go`:

```go
// Package scatter has a brush that places copies of a template.
package scatter

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Scatter{Wide: 2} })
	script.RegisterTool("Paint", paint)
}

// Scatter is for an entity that has what is painted below it.
type Scatter struct {
	Template script.TemplateRef
	Wide     float64 // how wide the brush is, in units
}

func (s *Scatter) ScriptName() string { return "Scatter" }

func paint(t *script.Tool, s *Scatter) {
	if t.In3D() {
		if stroke, ok := t.Brush3D(s.Wide); ok {
			for _, at := range stroke {
				t.Spawn3D(s.Template, at)
			}
		}
	} else if stroke, ok := t.Brush(s.Wide); ok {
		for _, at := range stroke {
			t.Spawn(s.Template, at)
		}
	}
	if t.Button("Remove all") {
		for _, child := range t.Children() {
			t.Remove(child.ID)
		}
	}
}
```

2. A game has the tool as soon as its scripts import the package. Create `examples/ferry/scripts/tools.go`:

```go
package scripts

import _ "github.com/fredrikkvalvik/gomeng/examples/ferry/scatter"
```

3. Open the game with `mise run editor ferry`, and go to the scene `day`. Add an entity with a `Transform3D` and the **Script: Scatter**. Set its **Template** to `rock` and **Wide** to 4.
4. Click **Paint**, and draw a line over the water. A dot shows where each rock will be. They appear when you let go.
5. Press Cmd+Z, and the whole stroke is gone. Escape cancels one that you have not finished, and pressed again it puts the brush away.
6. Now create the same file `tools.go` in `examples/bird/scripts`, and open that game with `mise run editor bird`. In the scene `main`, add an entity with the **Script: Scatter**, the **Template** `pipes` and **Wide** 80. Paint a row of pipes from left to right. It is the same tool, in 2D.

To share a package with others, put it in a Go module of its own, for example on GitHub. They add it with `go get`. The templates and images that it uses have to be in the game, which is why **Scatter** asks for a template and does not bring one.

`packages/trajectory` is made the same way. Its tool is in `tool.go`, and is a good one to read next.

### Components and systems of a package

A script is about one thing: this hero, that door. Some things are about everything at once, such as [physics](#physics), or a wind that carries whatever is light. A package can bring those, in two parts:

- A **component** holds facts about an entity, such as how heavy it is. It does nothing by itself. You add it in the editor like the [components of the engine](#the-components), and scripts [read and change it](#reading-and-changing-components) in the same way. Comments on its fields [show in the editor](#say-what-a-setting-means), so whoever uses the package can read there what they mean.
- A **system** gives the components a meaning. There is one for the whole game. It keeps what has to be remembered, and most run after the scripts in every update.

### Try it: a wind

This is a package in [Coin Hunt](#your-first-own-game). `coin-hunt` is the name of the game's module, which is in `go.mod`.

1. Create `wind/wind.go`, in a folder next to `scripts`:

```go
// Package wind has a wind that moves light things.
package wind

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.RegisterComponent(func() Sail { return Sail{Weight: 1} })
	script.Compile(New, Turn, Settings{}, Sail{})
}

// Sail lets the wind move an entity.
type Sail struct {
	Weight float64 `above:"0"`
}

// Settings say how the wind begins.
type Settings struct {
	Way script.Vec2 // units per second
}

// Weather is the wind of one game.
type Weather struct {
	way    script.Vec2
	turned bool // it blows the other way
}

// New makes the system.
func New(settings Settings) script.Loader {
	return script.NewLoader(func() *Weather { return &Weather{way: settings.Way} })
}

// Turn makes the wind blow the other way.
func Turn(in script.InGame) {
	w := script.Loaded[*Weather](in)
	w.turned = !w.turned
}

// blows returns the way that the wind blows now.
func (w *Weather) blows() script.Vec2 {
	if w.turned {
		return w.way.Mul(-1)
	}
	return w.way
}

// AfterScripts moves everything that has a sail.
func (w *Weather) AfterScripts(game script.Game, dt float64) {
	way := w.blows()
	for e, sail := range script.All[Sail](game) {
		e.SetPosition(e.Position().Add(way.Mul(dt / sail.Weight)))
	}
}

// SaveState keeps whether the wind has turned.
func (w *Weather) SaveState() ([]byte, error) { return script.Encode(w.turned) }

// LoadState goes on with it.
func (w *Weather) LoadState(data []byte) error { return script.Decode(data, &w.turned) }
```

2. A game lists its systems in `Host`. Change `scripts/scripts.go` to this. If there are other systems in the list already, keep them, with commas between them:

```go
// Package scripts holds the game's scripts, one per file.
package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/sound"

	"coin-hunt/wind"
)

// Host is how the engine gets at the scripts in this package.
func Host() *script.Host {
	return script.NewHost(wind.New(wind.Settings{Way: script.Vec2{X: 40}}), sound.New())
}
```

3. Scripts call the functions of the package. Create `scripts/leaf.go`:

```go
package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"

	"coin-hunt/wind"
)

func init() {
	script.Register(func() script.Script { return &Leaf{} })
}

// Leaf turns the wind when the player presses Enter.
type Leaf struct{}

func (l *Leaf) ScriptName() string { return "Leaf" }

func (l *Leaf) Handlers() []script.Handler { return []script.Handler{script.On(l.press)} }

func (l *Leaf) press(ctx script.Context, pressed script.KeyPressed) {
	if pressed.Is(script.ActionConfirm) {
		wind.Turn(ctx)
	}
}
```

4. In the editor, go to the scene `main`. Add an entity called `Leaf` at 100, 60. Give it a **Sprite** with the `Image` `player.png`, the component **wind.Sail** and the **Script: Leaf**.
5. Press **Play**. The leaf drifts to the right. Press Enter, and it comes back. With a **Weight** of 2, it is half as fast.

What the parts of the package do:

- **`RegisterComponent`** adds a component, and says what a new one begins with. Its fields are numbers, texts, `true` or `false`, `Vec2`, `Vec3`, and references such as `script.SoundRef`. After a field, you can say which numbers fit: `least:"0"`, `above:"0"`, `most:"100"` and `whole:"true"`. The fields of scripts and of data can have these too. A number with both a `least` and a `most` gets a slider in the editor.
- **`Compile`** lists the functions and types that scripts use. The package is then compiled also while you develop, which makes it fast. When you change it, the editor builds the game again and goes on where it was.
- **`NewLoader`** wraps the function that makes the system. Each running game gets one of its own, and so does each preview.
- **`InGame`** is what a function takes that is about the whole game, like `Turn`. You can pass it `ctx`, an entity, or the `game` that a system gets.
- **`Subject`** is what a function takes that is about one entity, such as one that says how strongly the wind pulls at it. You can pass it `ctx`, or another entity.
- **`Loaded`** finds the system. If the game does not have it in `Host`, the script stops and says so.
- **`All`** goes through all entities with a component. What you change in one of the package's own counts at once.
- **`SaveState`** and **`LoadState`** keep what the system has to remember when scripts reload. Leave them out if there is nothing. Settings do not belong in there: when you change `Way` in `Host`, the wind should follow.

What a system does depends on which of these methods it has. All of them are optional:

| Method | When the engine calls it |
|---|---|
| `AfterScripts(game script.Game, dt float64)` | After every update of the scripts. In a pause it is not called. |
| `AfterUpdate(game script.Game, dt float64)` | At the end of every update, also in a pause. `dt` is the player's time, whatever the speed of the game is. |
| `Hear(game script.Game, on script.EntityRef, message any)` | When something happens that the engine tells scripts, such as `Pressed`. `on` is the entity that it is about. |
| `Sounds() []script.Voice` | After every update, to ask what is to be heard now |
| `Pictures() []script.Picture` | At the end of every update, to ask what is to be seen now, besides the entities |
| `Pictures3D() []script.Picture3D` | The same for the 3D world |
| `Overlays() []script.Overlay` | When it is played from the editor, to ask which [overlays](#seeing-what-players-do-not-see) there are |

A system can also use parts of the engine. `Loaded` finds them, as in `script.Loaded[script.Disk](game)`:

| Part | What it does |
|---|---|
| `script.Input` | Says what the player holds down, and where the mouse is |
| `script.Screen` | Says what the camera shows, and what is where |
| `script.Running` | Says how fast time goes for an entity, and tells one run of a scene from the next |
| `script.Disk` | Keeps bytes until the next time the game is started |
| `script.Audio` | Says how long the file of a sound is |

To take a package out of a game, remove its system from the list in `Host`, and everything in your scripts that uses it. The editor builds the game again, and what the package added is gone. Your files stay as they are: its components are still in the scenes, and the inspector says that the game does not have them. In the same way, the editor says if a file in `data` belongs to nothing.

### Try it: see the wind

Nobody can see a wind. An [overlay](#seeing-what-players-do-not-see) of the package can show it to whoever makes the game. Here, everything with a **Sail** gets a line to where it will be in a second.

1. Add this to `wind/wind.go`:

```go
// Overlays shows in the editor where the wind takes everything.
func (w *Weather) Overlays() []script.Overlay {
	return []script.Overlay{{Name: "Wind", For: []any{Sail{}}, Draw: w.draw}}
}

func (w *Weather) draw(game script.Game, lines script.Lines) {
	lines.Color(script.Color{R: 0.4, G: 0.8, B: 1, A: 1})
	for e, sail := range script.All[Sail](game) {
		if !lines.About(e) {
			continue
		}
		end := e.Position().Add(w.blows().Mul(1 / sail.Weight))
		lines.Path(e.Position(), end)
		lines.Circle(end, 3)
	}
}
```

2. Save. When the editor has built the game again, select **Leaf**. A blue line points to the right.
3. Choose **View > Overlays > Wind**, and press **Play**. The line goes along with the leaf, and turns when you press Enter.
4. Press **Stop**, and set the **Weight** to 2. The line is half as long.

- **`Name`** is what the menu calls it.
- **`For`** lists the components that it is about, each as an empty value. They get the button in their header, and show the overlay when they are selected. An overlay about the whole game leaves it out.
- **`Draw`** draws it for the whole game, whenever somebody looks. It cannot change anything.
- **`lines.About`** says which entity the next lines are about. Their places then count from where its `Position` does. It returns `false` if only another entity is looked at now, so there is nothing to draw for this one. Lines before the first `About` have their places in the scene.

### Try it: a package that draws health bars

A system can draw. It returns a list of pictures, and the engine shows them until the next update. A picture is not an entity: you cannot click it or find it in the list of the scene. That is good for what follows from something else, such as a bar above everything that has health.

1. In the folder of [Coin Hunt](#your-first-own-game), create `lifebar/lifebar.go`:

```go
// Package lifebar draws a bar above everything that has health.
package lifebar

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.RegisterComponent(func() Health { return Health{Now: 10, Most: 10, Above: 24} })
	script.Compile(New, Hurt, Health{})
}

// Health is how much an entity can take.
type Health struct {
	Now   float64 `least:"0"` // how much is left
	Most  float64 `above:"0"` // how much there is when nothing is missing
	Above float64 // how far the bar is above the middle of the entity, in units
}

// Bars draws the bars of one game.
type Bars struct {
	pictures []script.Picture
}

// New makes the system.
func New() script.Loader { return script.NewLoader(func() *Bars { return &Bars{} }) }

// Hurt takes some health away.
func Hurt(who script.Subject, by float64) {
	e, ok := who.Game().Entity(who.Ref())
	if !ok {
		return
	}
	if health, ok := script.Get[Health](e); ok {
		health.Now = max(health.Now-by, 0)
		script.Set(e, health)
	}
}

const width, height = 32, 4 // of a bar, in units

// AfterUpdate makes the list of what there is to see.
func (b *Bars) AfterUpdate(game script.Game, dt float64) {
	b.pictures = nil
	for e, health := range script.All[Health](game) {
		full := width * script.Clamp(health.Now/health.Most, 0, 1)
		b.pictures = append(b.pictures,
			script.Picture{
				Under:    e.Ref(),
				Position: script.Vec2{Y: -health.Above},
				Size:     script.Vec2{X: width + 2, Y: height + 2},
				Tint:     script.Color{R: 0.1, G: 0.1, B: 0.15, A: 1},
				Layer:    1,
			},
			script.Picture{
				Under:    e.Ref(),
				Position: script.Vec2{X: (full - width) / 2, Y: -health.Above},
				Size:     script.Vec2{X: full, Y: height},
				Tint:     script.Color{R: 0.9, G: 0.25, B: 0.3, A: 1},
				Layer:    1,
			})
	}
}

// Pictures is what the engine asks for after every update.
func (b *Bars) Pictures() []script.Picture { return b.pictures }
```

2. In `scripts/scripts.go`, import `"coin-hunt/lifebar"`, and add `lifebar.New()` to the list in `Host`, after a comma.
3. Something has to hurt the player. Create `scripts/thorn.go`:

```go
package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"

	"coin-hunt/lifebar"
)

func init() {
	script.Register(func() script.Script { return &Thorn{} })
}

// Thorn hurts its entity when the player clicks it.
type Thorn struct{}

func (h *Thorn) ScriptName() string { return "Thorn" }

func (h *Thorn) Handlers() []script.Handler { return []script.Handler{script.On(h.click)} }

func (h *Thorn) click(ctx script.Context, clicked script.Clicked) {
	lifebar.Hurt(ctx, 3)
}
```

4. In the scene `main`, select the player. Add the component **lifebar.Health**, the component **Area** with a `Size` of 32 and 32, and the **Script: Thorn**.
5. Press **Play**. There is a bar above the player, which comes along when it walks. Click the player, and the bar gets shorter.

What a picture has:

- **`Under`** is the entity that it moves with, is turned with and is hidden with. `Position` counts from there. Without an `Under`, it counts from the scene.
- **`Size`** is in units, and **`Tint`** is a color. A picture with a **`Sprite`** shows an image, and one without is a rectangle. One without a `Tint` cannot be seen, so use `script.White()` for an image as it is.
- **`Layer`** is added to that of the entity. In the same layer, pictures are in front of entities, and later ones in front of earlier ones.

For the 3D world, a system has a method `Pictures3D`, which returns `script.Picture3D`. These always face the camera.

### Making a workbench

Every entry has a [workbench](#the-workbench-of-an-entry). For a type of data, you can give it panels of your own, and more: everything that one needs to design such an entry.

The towers of `examples/defense` have one. Open the game with `mise run editor defense`, click the arrow above the list, then **towers** under **Data**, and click the row of the cannon. Then click the button with the small window in the inspector:

- In the middle, the cannon shoots at an enemy. Drag the enemy, or the circle to change how far the cannon reaches.
- **Parts**, on the left, has what the cannon is made of. Click a picture to choose another one. Click **Way** to change how the ball flies.
- **Stats**, on the right, has its numbers, and says how many shots each enemy takes. Choose there which enemy the cannon shoots at.

This is all of the code that describes it, in `examples/defense/scripts/workbench.go`:

```go
script.RegisterWorkbench("Tower", func(w *script.Workbench[TowerKind]) {
	w.Panel("Parts", towerParts)
	w.Panel("Stats", towerStats)
})
```

- The surface always shows the [preview](#seeing-an-entry-while-you-edit-it) of the type. It is the same as the small one in the inspector.
- `Panel` gets a function like that of a tool, and can do all that a tool can. All panels get the same value, so a change in one shows in the others at once.
- `t.Field` with a field that has a tool of its own shows a button for that tool, such as **Way**.

The first panel starts on the left, the second on the right and the third at the bottom. After those come three that every workbench has: the **Inspector**, with all values of the entry, **Files** and the **Log**. The place with the Inspector is closed at first, because your panels have the values that matter most. Cmd+1, Cmd+2 and Cmd+3 open and close the places on the left, at the bottom and on the right. Click the name at the top of a panel to put another one there. The editor remembers where you had them, for all entries of the type.

If a panel stops with an error, it says so, and the other ones go on.

Two more functions are useful in a workbench, and work in any tool:

- `t.Entry[TowerKind]()` is a reference to the entry. With it, a panel can find what refers to the entry, or make it: the button **Make a card** of a new tower does that, with `t.SetData`.
- `script.Remember(t, "Enemy", start)` keeps something that is not part of the entry, such as what you try it on. It returns a pointer, and `t.Field` shows a row for that. Call it with the same name in another panel, or in the preview with `script.Remember(p, "Enemy", start)`, and that has the same value. It is gone when you close the window.

Three more things turn the surface into a place to draw in:

- `w.Mode("Connect", connect)` is a **mode**: a tool that works on the surface while it is chosen. A bar at the top of the surface has a button for each mode. What a mode shows with `t.Field` and the like is right below the bar.
- `w.Command("Duplicate", script.Shortcut{Key: "D"}, duplicate)` is a **command**: something that is done once. It is in the menu bar, in a menu with the name of the workbench. The shortcut is a letter or a digit, together with Cmd on a Mac and Ctrl elsewhere. `Shift: true` adds Shift, and `script.Shortcut{}` is for none. If the editor needs the same shortcut, the command has none, and the log says so. A command called `Delete` also runs with the key Delete.
- The **selection** is a list of names of handles and of rows in a panel, made with `t.Row`. All modes, panels and commands have the same one, with `t.Selected()`, and the preview has it with `p.Selected()`. Click a handle to select it, and hold Shift to add another. Drag over an empty place to select everything in a box, unless the mode uses `t.Stroke`. If you drag a handle that is selected, all that are selected come along.

### Try it: a workbench for the enemies

An enemy should be tough enough for the towers that it meets. This window says how often each tower has to hit it.

1. Open the game with `mise run editor defense`, and leave it open. Create `examples/defense/scripts/enemybench.go`, and save:

```go
package scripts

import (
	"fmt"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.RegisterWorkbench("Enemy", func(w *script.Workbench[EnemyKind]) {
		w.Panel("Strength", enemyStrength)
		w.Panel("Worth", func(t *script.Tool, e *EnemyKind) {
			t.Field(&e.Price)
			t.Field(&e.From)
			t.Field(&e.Hurts)
		})
	})
}

func enemyStrength(t *script.Tool, e *EnemyKind) {
	t.Field(&e.Health)
	t.Field(&e.Speed)
	if t.Button("Tougher") {
		e.Health += e.Health / 2
	}
	tower := script.Remember(t, "Tower", script.AllData[TowerKind]()[0]) // the archer
	t.Field(tower)
	if damage := towerOf(*tower).Damage; damage > 0 {
		t.Text(fmt.Sprintf("%d hits", (e.Health+damage-1)/damage))
	}
}
```

2. Click the arrow above the list, then **enemies** under **Data**, and click the row of the ogre. Click the button on the right of the line **enemies** in the inspector. The ogre walks in the middle, because enemies have a preview.
3. An archer needs 28 hits. Choose **cannon** next to **Tower**, and it is 11.
4. Click **Tougher**. The ogre has a health of 82 now, and the cannon needs 17 hits. Press Cmd+Z to take that back.
5. Click **Worth** at the top of the panel on the right, and choose **Files**. Close the window with Cmd+W, and open the one of the wolf. It has the files on the right too.
6. Change the text `"%d hits"` in the code to `"%d hits to beat it"`, and save. After a moment, the open window has the new text.

### Try it: gusts for the wind

A package can bring data too, with a preview, tools and a workbench, just as your scripts can. Whoever puts the package in a game has all of it in the editor. Here [the wind](#try-it-a-wind) gets gusts.

1. Open Coin Hunt in the editor, and leave it open. Create `wind/gust.go`, next to `wind.go`:

```go
package wind

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.RegisterData("gusts", func() Gust { return Gust{Way: script.Vec2{X: 100}, Seconds: 1} })
	script.RegisterPreview(preview)
	script.RegisterWorkbench("Gust", func(w *script.Workbench[Gust]) {
		w.Mode("Aim", aim)
		w.Panel("Strength", strength)
	})
}

// Gust is an entry of the table gusts: a short, strong wind.
type Gust struct {
	Way     script.Vec2        // units per second
	Seconds float64            `above:"0"`
	Shown   script.TemplateRef // what flies in the preview; it needs a Sail
}

// GustRef is how scripts and data say which gust they mean.
type GustRef struct{ script.Ref[Gust] }

// Blow lets a gust begin.
func Blow(in script.InGame, ref GustRef) {
	gust, _ := ref.Get()
	w := script.Loaded[*Weather](in)
	w.gust, w.left = ref, gust.Seconds
}

// preview lets the gust blow again and again.
func preview(p script.Preview, entry script.Ref[Gust]) {
	gust, _ := entry.Get()
	p.Spawn(gust.Shown, script.Vec2{})
	Blow(p, GustRef{entry})
	left := gust.Seconds + 1
	p.Update(func(dt float64) {
		if left -= dt; left < 0 {
			p.StartOver()
		}
	})
}

func aim(t *script.Tool, g *Gust) {
	g.Way = t.Handle("Way", g.Way).At
	t.Line("Path", []script.Vec2{{}, g.Way})
}

func strength(t *script.Tool, g *Gust) {
	t.Field(&g.Seconds)
	t.Field(&g.Shown)
	if t.Button("Stronger") {
		g.Way = g.Way.Mul(1.5)
	}
}
```

2. The game cannot be built until the wind knows about a gust that blows. In `wind/wind.go`, put `Blow`, `Gust` and `GustRef` in the list of `Compile`:

   ```go
   script.Compile(New, Turn, Blow, Settings{}, Sail{}, Gust{}, GustRef{})
   ```

   Give `Weather` two more fields:

   ```go
   gust GustRef
   left float64 // how many seconds the gust still blows
   ```

   And in `AfterScripts`, add this before the loop:

   ```go
   if w.left > 0 {
   	gust, _ := w.gust.Get()
   	way = way.Add(gust.Way)
   	w.left -= dt
   }
   ```

3. Let the leaf choose a gust. In `scripts/leaf.go`, change the type and the last method to this:

```go
// Leaf lets a gust blow when the player presses Enter.
type Leaf struct{ Gust wind.GustRef }

func (l *Leaf) press(ctx script.Context, pressed script.KeyPressed) {
	if pressed.Is(script.ActionConfirm) {
		wind.Blow(ctx, l.Gust)
	}
}
```

4. Create `data/gusts.toml`. The editor builds the game again, and then has the table:

```toml
format = 1

[[entry]]
key = "squall"
way = [100.0, 0.0]
```

5. In the scene `main`, select the entity `Leaf`. Next to **Gust**, choose `squall`. Then click **Make a template of it** above the list, type `leaf`, and press Enter.
6. Click the arrow above the list, then **gusts** under **Data**, and click the row of the squall. Next to **Shown**, choose `leaf`. The leaf flies in the picture.
7. Click the button on the right of the line **gusts** in the inspector. In the workbench, click **Aim** and zoom out until you see a circle at the end of a line. Drag it, and the leaf flies that way.
8. Click **Stronger** in the panel **Strength**. Press Cmd+Z to take it back.
9. In the main window, go back to `main` and press **Play**. Press Enter, and the gust takes the leaf along.

`GustRef` is the reference to a gust that everybody uses. A package names the references to its data like this, and lists them in `Compile`. In your scripts and your data, write `wind.GustRef`. `script.Ref[wind.Gust]` is refused, and the message says what to write.

Three rules are for a package that calls `Compile`:

- It has components, systems, data, blocks, tools, previews and workbenches, but no scripts. Those go into another package.
- It names the references to its data. If games need all entries, the package has a function that returns them, made with `script.AllData`.
- Its previews use `Show`, `Spawn` and `Send`, but not `Add` or `Announce`.

If the data of a package has [blocks](#things-that-each-have-their-own-fields), all kinds of them come from the package.

When you change the package, the editor builds the game again, which takes a few seconds. Your changes to `data/gusts.toml` count at once.

### Try it: draw a map

Many games have a map with places and paths between them. Here you make an editor for such maps, in a game of your own.

**What a map is**

1. Make a new game with the name `Map Maker`, as in [Your first own game](#your-first-own-game), and leave it open in the editor.
2. A place on the map looks the same each time, so it is a template. Create the file `templates/place.toml`, with a square, a frame that shows when the place is selected, and a name:

```toml
format = 1

[[entity]]
id = "place1"
name = "Place"
layer = 1

[[entity.component]]
type = "Panel"
size = [24.0, 24.0]
color = "#c0503c"

[[entity.component]]
type = "Script"
name = "PlaceView"
fields = { Name = { entity = "name01" }, Ring = { entity = "ring01" } }

[[entity]]
id = "ring01"
name = "Ring"
parent = "place1"
hidden = true
layer = -1

[[entity.component]]
type = "Panel"
size = [32.0, 32.0]
color = "#f5be3c"

[[entity]]
id = "name01"
name = "Name"
parent = "place1"
position = [0.0, 26.0]

[[entity.component]]
type = "Text"
text = "Name"
size = 13.0
color = "#ffffff"
align = "center"
```

Its script has two fields that refer to the other two entities. In a file, that is the `id` of an entity.

3. A path is a thin line. Create `templates/path.toml`:

```toml
format = 1

[[entity]]
id = "path01"
name = "Path"

[[entity.component]]
type = "Panel"
size = [16.0, 4.0]
color = "#8a7a5c"

[[entity.component]]
type = "Script"
name = "PathView"
```

4. Create `scripts/maps.go`. A map is an entry of data with a list of places and a list of paths. The scripts at the end make a template look like its place or path:

```go
package scripts

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.RegisterData("maps", func() WorldMap { return WorldMap{} })
	script.Register(func() script.Script { return &PlaceView{} })
	script.Register(func() script.Script { return &PathView{} })
}

// WorldMap is an entry of the table maps.
type WorldMap struct {
	PlaceTemplate script.TemplateRef // what a place is made from
	PathTemplate  script.TemplateRef
	Places        []Place
	Paths         []Path
}

// Place is somewhere to go on a map.
type Place struct {
	Key  string // what paths call it
	Name string
	Kind PlaceKind
	At   script.Vec2
}

// PlaceKind is what waits at a place.
type PlaceKind string

func (PlaceKind) Choices() []string { return []string{"fight", "shop", "boss"} }

// Path connects two places, by their keys.
type Path struct{ From, To string }

// at returns where a place is.
func (m WorldMap) at(key string) (at script.Vec2, ok bool) {
	for _, p := range m.Places {
		if p.Key == key {
			return p.At, true
		}
	}
	return at, false
}

// BePlace tells an entity which place it is.
type BePlace struct {
	Place    Place
	Selected bool // in the editor
}

// PlaceView is on the template place.
type PlaceView struct{ Name, Ring script.EntityRef }

func (v *PlaceView) ScriptName() string { return "PlaceView" }

func (v *PlaceView) Handlers() []script.Handler { return []script.Handler{script.On(v.be)} }

func (v *PlaceView) be(ctx script.Context, m BePlace) {
	ctx.SetPosition(m.Place.At)
	if panel, ok := script.Get[script.Panel](ctx); ok {
		panel.Color = map[PlaceKind]script.HexColor{"shop": "#3c8ac0", "boss": "#8a4cc0"}[m.Place.Kind]
		if panel.Color == "" {
			panel.Color = "#c0503c"
		}
		script.Set(ctx, panel)
	}
	if name, ok := ctx.Entity(v.Name); ok {
		name.SetText(m.Place.Name)
	}
	if ring, ok := ctx.Entity(v.Ring); ok {
		ring.SetHidden(!m.Selected)
	}
}

// Connect tells an entity which places it is the path between.
type Connect struct{ From, To script.Vec2 }

// PathView is on the template path.
type PathView struct{}

func (v *PathView) ScriptName() string { return "PathView" }

func (v *PathView) Handlers() []script.Handler { return []script.Handler{script.On(v.be)} }

func (v *PathView) be(ctx script.Context, m Connect) {
	way := m.To.Sub(m.From)
	ctx.SetPosition(m.From.Mix(m.To, 0.5))
	ctx.SetRotation(math.Atan2(way.Y, way.X) * 180 / math.Pi)
	if panel, ok := script.Get[script.Panel](ctx); ok {
		panel.Size.X = way.Length()
		script.Set(ctx, panel)
	}
}
```

5. Save. In the editor, click the arrow above the list. There is a table **maps** now. Click it, and then the plus above the table. Change the **Key** of the new entry on the right to `forest`, and press Enter. Choose `place` for **Place Template** and `path` for **Path Template**.

**Places**

6. Create `scripts/workbench.go`, and save:

```go
package scripts

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.RegisterPreview(showMap)
	script.RegisterWorkbench("Map", func(w *script.Workbench[WorldMap]) {
		w.Mode("Select", selectPlaces)
		w.Mode("Add", addPlaces)
		w.Panel("Place", placePanel)
	})
}

// showMap is the preview, which the workbench has on its surface.
func showMap(p script.Preview, of script.Ref[WorldMap]) {
	m, _ := of.Get()
	for _, path := range m.Paths {
		from, ok := m.at(path.From)
		to, too := m.at(path.To)
		if ok && too {
			p.Show(path.From+" to "+path.To, m.PathTemplate, from, Connect{From: from, To: to})
		}
	}
	for _, place := range m.Places {
		p.Show(place.Key, m.PlaceTemplate, place.At, BePlace{Place: place, Selected: slices.Contains(p.Selected(), place.Key)})
	}
}

func selectPlaces(t *script.Tool, m *WorldMap) {
	for i := range m.Places {
		m.Places[i].At = t.Handle(m.Places[i].Key, m.Places[i].At).At
	}
}

func addPlaces(t *script.Tool, m *WorldMap) {
	kind := PlaceKind(t.Choice("Kind", PlaceKind("").Choices()...))
	stroke, ok := t.Stroke()
	if !ok {
		return
	}
	key := m.newKey()
	m.Places = append(m.Places, Place{Key: key, Name: "Place " + key, Kind: kind, At: stroke.Way[len(stroke.Way)-1]})
	t.Select(key)
}

// placePanel has the fields of the place that is selected.
func placePanel(t *script.Tool, m *WorldMap) {
	for i := range m.Places {
		if p := &m.Places[i]; slices.Equal(t.Selected(), []string{p.Key}) {
			t.Field(&p.Name)
			t.Field(&p.Kind)
			t.Field(&p.At)
			return
		}
	}
	t.Text(fmt.Sprintf("Places: %d", len(m.Places)))
	t.Text(fmt.Sprintf("Paths: %d", len(m.Paths)))
}

// newKey returns one that is higher than all others.
func (m WorldMap) newKey() string {
	highest := 0
	for _, p := range m.Places {
		if n, err := strconv.Atoi(p.Key); err == nil {
			highest = max(highest, n)
		}
	}
	return strconv.Itoa(highest + 1)
}
```

`showMap` says what is there. It uses [`Show`](#seeing-an-entry-while-you-edit-it) once for each place and path. As long as the map is empty, the surface has the screen of the game. As for the others, `selectPlaces` gives each place a handle with its key as the name, `addPlaces` puts a new one where the stroke is, and `placePanel` has the fields of the place that is selected.

7. Click the row of `forest`, and then the button with the small window, on the right of the line **maps** in the inspector. The window shows the empty screen of the game, with **Select** and **Add** above it.
8. Click **Add**, and click three times on the surface. If you hold the button, the new place follows the pointer until you let go.
9. Click **Select**, and drag a place. Then drag over an empty part, so that the box touches two places. Both have a yellow frame. Drag one of them, and the other comes along.
10. Click a place that is not selected, and change its **Name** and **Kind** in the panel **Place**.
11. Press Cmd+Z a few times. Each press takes back one thing that you did. Press Cmd+Shift+Z to do them again.

**Paths**

12. To draw a path, one drags from a place to another. Add these two functions:

```go
func connectPlaces(t *script.Tool, m *WorldMap) {
	for _, p := range m.Places {
		t.Spot(p.Key, p.At)
	}
	for i, path := range m.Paths {
		from, _ := m.at(path.From)
		to, _ := m.at(path.To)
		if _, clicked := t.Line(path.From+" to "+path.To, []script.Vec2{from, to}); clicked {
			m.Paths = slices.Delete(m.Paths, i, i+1)
			return
		}
	}
	stroke, ok := t.Stroke()
	if !ok || stroke.From == "" {
		return
	}
	if !stroke.Done {
		t.Line("New path", []script.Vec2{stroke.Way[0], stroke.Way[len(stroke.Way)-1]})
	}
	if stroke.To != "" && stroke.To != stroke.From && !m.connected(stroke.From, stroke.To) {
		m.Paths = append(m.Paths, Path{From: stroke.From, To: stroke.To})
	}
}

func (m WorldMap) connected(a, b string) bool {
	return slices.Contains(m.Paths, Path{From: a, To: b}) || slices.Contains(m.Paths, Path{From: b, To: a})
}
```

13. Add the mode below the other two, and save:

```go
w.Mode("Connect", connectPlaces)
```

14. Click **Connect**, and drag from one place to another. A line follows the pointer. Double-click a path to remove it.

**Copying and deleting**

15. Add two commands:

```go
// duplicatePlaces copies what is selected, with the paths in between.
func duplicatePlaces(t *script.Tool, m *WorldMap) {
	copies := map[string]string{} // the key of each, by the one that it is a copy of
	var added []string
	for _, p := range m.Places {
		if slices.Contains(t.Selected(), p.Key) {
			key := m.newKey()
			copies[p.Key], added = key, append(added, key)
			p.Key, p.At = key, p.At.Add(script.Vec2{X: 40, Y: 40})
			m.Places = append(m.Places, p)
		}
	}
	for _, path := range m.Paths {
		if from, to := copies[path.From], copies[path.To]; from != "" && to != "" {
			m.Paths = append(m.Paths, Path{From: from, To: to})
		}
	}
	t.Select(added...)
}

// deletePlaces removes what is selected, and the paths to it.
func deletePlaces(t *script.Tool, m *WorldMap) {
	gone := func(key string) bool { return slices.Contains(t.Selected(), key) }
	m.Places = slices.DeleteFunc(m.Places, func(p Place) bool { return gone(p.Key) })
	m.Paths = slices.DeleteFunc(m.Paths, func(p Path) bool { return gone(p.From) || gone(p.To) })
}
```

16. Add them below the panel, and save:

```go
w.Command("Duplicate", script.Shortcut{Key: "D"}, duplicatePlaces)
w.Command("Delete", script.Shortcut{}, deletePlaces)
```

17. Click **Select**, draw a box around two places that have a path, and press Cmd+D. The copies are selected, so you can drag them away at once. Press Delete, and they are gone. The menu bar has both in the menu **Map**.

**In the game**

18. A script puts the map into a scene. Add this to `scripts/maps.go`:

```go
// MapView shows a map in the game.
type MapView struct{ Map script.Ref[WorldMap] }

func (v *MapView) ScriptName() string { return "MapView" }

func (v *MapView) Start(ctx script.Context) {
	m, _ := v.Map.Get()
	for _, path := range m.Paths {
		from, ok := m.at(path.From)
		to, too := m.at(path.To)
		if ok && too {
			ctx.Send(ctx.Spawn(m.PathTemplate, from), Connect{From: from, To: to})
		}
	}
	for _, p := range m.Places {
		ctx.Send(ctx.Spawn(m.PlaceTemplate, p.At), BePlace{Place: p})
	}
}
```

19. Register it in `init`, next to the others, and save:

```go
script.Register(func() script.Script { return &MapView{} })
```

20. In the main window, open the scene `main`. Add an entity with the **Script: MapView**, and choose `forest` next to **Map**. Press Cmd+S, and click **Play**.

## Saving

### What keeps what

There are several places for what a game remembers. They differ in how long they keep it:

| Where | Another scene | A changed script | The game is closed |
|---|---|---|---|
| A field of a script with a capital letter | gone | stays | gone |
| What `SaveState` of a script returns | gone | stays | gone |
| Any other field or variable of a script | gone | gone | gone |
| The first two, in the **global scene** | stays | stays | gone |
| `saves.Store` | stays | stays | stays |
| Data | stays | stays | stays |

"A changed script" is when you save a script while the game runs. Scripts cannot change data: it holds how things are at the start, such as prices.

Which of the first two? A field with a capital letter is for what you want to see or set in the editor. Everything else that a script remembers goes in `SaveState`.

- **A high score** goes in `saves.Store`, because it outlives every game. See [A record](#a-record).
- **The gold of the player** belongs to one script in the global scene, if it must last from one scene to the next. If the game has one scene, that can have the script.
- **How loud the game is** needs nothing: `sound.SetVolume` keeps it.
- **A new game** has to start over by itself, because the global scene goes on when the player returns to the menu. Let the menu announce it, such as with `ctx.Announce(RunBegun{})`, and let the script that has the gold set it to what a game begins with.
- **What you try an entry on in the editor**, such as the enemy next to a tower, is not part of the game. `script.Remember` keeps it for as long as the [workbench](#making-a-workbench) is open.

**The editor writes the same files.** What the game stores when you play it in the editor is there when you start it outside, and the other way round. So a record from testing counts as yours.

### Try it: a chest that stays open

A scene starts from the beginning each time, with all its chests closed. So something in the global scene has to know which ones were opened. The reference to an entity that you have placed in a scene is the same each time the scene starts, so that is what it writes down.

This goes on with the enemies and the [gold](#going-to-another-scene) of Coin Hunt. Create `scripts/chest.go`:

```go
package scripts

import (
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Chest{Gold: 5} })
	script.Register(func() script.Script { return &Diary{} })
}

// ChestOpened is announced by a chest that was opened. ChestAsked asks if one was before, and
// StillOpen is the answer if so.
type (
	ChestOpened struct{ Chest script.EntityRef }
	ChestAsked  struct{ Chest script.EntityRef }
	StillOpen   struct{}
)

// Diary is in the global scene, and knows which chests have been opened.
type Diary struct{ state diaryState }

type diaryState struct{ Opened []script.EntityRef }

func (d *Diary) ScriptName() string { return "Diary" }

func (d *Diary) Handlers() []script.Handler {
	return []script.Handler{script.On(d.Write), script.On(d.Tell)}
}

func (d *Diary) Write(ctx script.Context, opened ChestOpened) {
	d.state.Opened = append(d.state.Opened, opened.Chest)
}

func (d *Diary) Tell(ctx script.Context, asked ChestAsked) {
	if slices.Contains(d.state.Opened, asked.Chest) {
		ctx.Send(asked.Chest, StillOpen{})
	}
}

func (d *Diary) SaveState() ([]byte, error) { return script.Encode(d.state) }

func (d *Diary) LoadState(data []byte) error { return script.Decode(data, &d.state) }

// Chest gives gold to who clicks it, once.
type Chest struct {
	Gold int

	opened bool
}

func (c *Chest) ScriptName() string { return "Chest" }

func (c *Chest) Handlers() []script.Handler {
	return []script.Handler{script.On(c.Open), script.On(c.StayOpen)}
}

func (c *Chest) Start(ctx script.Context) {
	ctx.Announce(ChestAsked{Chest: ctx.Ref()})
}

func (c *Chest) Open(ctx script.Context, clicked script.Clicked) {
	if c.opened {
		return
	}
	ctx.Announce(EnemyDied{Reward: c.Gold}) // the bank adds it
	ctx.Announce(ChestOpened{Chest: ctx.Ref()})
	c.StayOpen(ctx, StillOpen{})
}

func (c *Chest) StayOpen(ctx script.Context, still StillOpen) {
	c.opened = true
	ctx.SetTint(script.Color{R: 0.3, G: 0.3, B: 0.3, A: 1})
}
```

1. In the scene `global`, add an entity called `Diary`, with **Script: Diary**. Save.
2. In the scene `main`, add an entity called `Chest` in a free corner. Give it a **Sprite** with the `Image` `player.png`, an [**Area**](#reacting-to-the-mouse) and **Script: Chest**. Save.
3. Click **Play**, and click the chest in the game's window. You have five gold more, and the chest turns dark.
4. Beat all enemies, and `main` starts over with the next wave. The chest is still dark, and gives nothing.

The diary is in the global scene, and `SaveState` returns what is in it, so it also stays when you change a script.

### A record

The package `saves` keeps values until the next time the game is started. `Store` keeps one under a name, and `Recall` reads it. This is for a record:

```go
most := 0
saves.Recall(ctx, "most-turns", &most)
if turn > most {
	saves.Store(ctx, "most-turns", turn)
}
```

`Recall` returns `false` and changes nothing if there is no such value. `saves.Delete` removes one. A name can have the letters a to z, digits, `-` and `_`. With any other name, the script stops.

### A saved game

To let a player go on another day, store what matters for that. You decide what it is: the level and the gold are enough for many games. Put it in a type of your own:

```go
// Progress is what is still there when the game is started again.
type Progress struct {
	Level int
	Gold  int
}
```

Store it at a good moment, such as when a level begins. When the player wants to go on, read it, and let your scripts make the scene from it. A main menu can use the same value to see if there is something to go on with. Here, the button is in the field `Continue`:

```go
var kept Progress
if button, ok := ctx.Entity(m.Continue); ok {
	button.SetDisabled(!saves.Recall(ctx, "progress", &kept))
}
```

- Only fields with a capital letter are stored. They can have numbers, texts, lists, maps, other structs, and references such as `script.Ref[Card]`.
- A player who gets a new version of your game keeps what was stored. A field that you add later stays as it was before `Recall`, so give it the value that suits an old player first. A field that you have removed is left out.
- For several saved games, use several names, such as `progress-1` and `progress-2`.

### Try it: gold for another day

In Coin Hunt, the [bank](#going-to-another-scene) has the gold. Let it keep the gold as well. In `scripts/gold.go`:

1. Add `"github.com/fredrikkvalvik/gomeng/packages/saves"` to the imports, below the one for `script`.
2. Add this below the type `Bank`:

```go
// Progress is what is still there when the game is started again.
type Progress struct{ Gold int }

func (b *Bank) Start(ctx script.Context) {
	kept := Progress{Gold: b.Gold}
	saves.Recall(ctx, "progress", &kept)
	b.Gold = kept.Gold
	ctx.Announce(GoldChanged{Gold: b.Gold})
}
```

3. Store the gold in `TakeReward`, below the line that adds the reward, and save the file:

```go
saves.Store(ctx, "progress", Progress{Gold: b.Gold})
```

4. Press **Play**, and beat some enemies. Click **Stop**, and then **Play** again. The gold is still there.

### Where it is on the computer

All of this is in a folder on the player's computer. Its name is `playerFolder` in `game.toml`. A game that you make with Gomeng has one already, such as `coin-hunt-k3f9`. Do not change it once somebody plays the game.

On a Mac, the files are then in `~/Library/Application Support/coin-hunt-k3f9`, and on Linux in `~/.config/coin-hunt-k3f9`. How loud the player wants the game, set with `sound.SetVolume`, is remembered there too. On Windows, look in `%AppData%\coin-hunt-k3f9`.

## Testing a game

A test can play your game: it presses keys, moves the mouse, lets time pass, and looks at what happened. No window opens, and ten seconds in the game take a fraction of a second.

Tests are ordinary Go tests in the game's folder, next to `main.go`, and use the package `gametest`. This one is for [the walker](#try-it-a-walker) in Coin Hunt, and needs a rock or water to the right of the player. Save it as `walker_test.go`:

```go
package main

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/engine/gametest"

	"coin-hunt/scripts"
)

func TestRocksStopTheWalker(t *testing.T) {
	g := gametest.StartAt(t, scripts.Host(), "field")
	g.Hold("right")
	g.Wait(3)
	stopped := g.Find("Player").Position().X
	g.Wait(1)
	assert.Equal(t, stopped, g.Find("Player").Position().X)
	assert.Empty(t, g.Problem())
}
```

Run it in the folder of the game:

```sh
gomeng test
```

This runs all tests of the game twice: with the scripts built in, as players have them, and with scripts that reload, as in the editor.

- **`scripts.Host()`** has all scripts of the game. `main.go` starts the game with it too.
- **`Start`** begins where a player does, and **`StartAt`** in the scene you name.
- **`StartWith`** begins like `Start`, but with other [settings of the game](#the-settings-of-a-game): its last argument is a function that changes them.
- **`Hold`** keeps [actions](#reacting-to-the-keyboard) or keys down until you say otherwise, and **`Press`** presses one briefly.
- **`MoveTo`** moves the mouse, and **`Scroll`** turns its wheel. Its buttons work with `Hold`, such as `g.Hold(script.MouseRight)`.
- **`Sounds()`** returns what can be heard now, music too, with the volume that it has after all fades and settings. Tests themselves are silent.
- **`Click("Play")`** clicks the entity with that name, and **`Drag`** drags from one place on the screen to another.
- **`Selected`** is the name of the button that the keyboard would press.
- **`Wait`** lets seconds pass, and **`WaitUntil`** lets them pass until something is true.
- **`Over`** says whether a script has ended the game with `ctx.Quit()`.
- **`Problem`** says what is wrong if a script has crashed, and **`Logs`** what the game has logged.

This test is for [the coin](#add-a-coin) of your first game. It belongs in `main_test.go`:

```go
func TestCoinIsFound(t *testing.T) {
	g := gametest.Start(t, scripts.Host())
	coin := g.Find("Coin")
	g.SetField(coin, "Reach", 1000) // it is close enough from anywhere
	g.Step()
	found := 0
	g.Field(coin, "Found", &found)
	assert.Equal(t, 1, found)

	g.Restart()
	g.Field(g.Find("Coin"), "Found", &found)
	assert.Equal(t, 0, found, "a new game starts from nothing")
}
```

- **`SetField`** takes the entity, the name of the field and the new value.
- **`Field`** puts the value that a field has now into your variable, such as a score.
- **`Restart`** closes the game and starts it again. What `saves.Store` has kept is still there. Entities are new, so find them again.

A test stores in a folder of its own, so what you have stored yourself is safe.

To see what a test sees, let it save a picture with `g.SavePicture("/tmp/game.png")`. It is enlarged, as in a window. `g.ShowOverlays("Colliders")` before it adds an [overlay](#seeing-what-players-do-not-see). Pictures need the graphics card, so such a test must also have this, once per game:

```go
func TestMain(m *testing.M) { gametest.Main(m) }
```

## Giving the game to players

*Exporting* turns a game into a single file that a player can start. The images, sounds, scenes and data are inside it, and the player needs nothing else. The computer must have OpenGL 3.3, which nearly all since about 2010 do.

Exporting is experimental. The files do not have the [licenses](../README.md#license) of Gomeng and the libraries in it yet. Add those yourself before you give a game to others.

In the editor, choose **File > Export…**. In the terminal, run this in the folder of the game, here that of [Coin Hunt](#your-first-own-game):

```sh
gomeng export
```

It takes a few seconds, longer the first time. The files are then in the folder `build` of the game:

| File | For |
|---|---|
| `build/linux/coin-hunt` | Linux on ordinary PCs |
| `build/windows/coin-hunt.exe` | Windows |
| `build/darwin/coin-hunt` | The computer you are on, here a Mac, to try the game |

You can make all of them on any computer. The Mac one is a plain program for yourself: it is not an app with an icon, and macOS does not let other people open it just like that.

### Before you export

Look at these in the [settings of the game](#the-settings-of-a-game):

- `Title` is what the player sees at the top of the window.
- `Version` is a whole number. Raise it with every version that you give to players. It is in the [log](#when-a-player-has-a-problem), so you know which one a player has.

### What it checks

Export first looks for files that the game refers to but does not have. If it finds any, it makes nothing and lists them:
```
the game has problems:
scenes/main.toml: Square, Sprite: assets/Square.png is called assets/square.png: capital letters count
```

Linux sees `Square.png` and `square.png` as two files, even though your own computer may not. That is why capital letters must be right.

When all files are there, it looks for fields that are [empty but need something](#show-a-setting-in-the-scene), and for those whose entity, entry or animation is gone. This is what it says in `examples/bird` if the bird has no `Next`, and an animation that does not exist:
```
the game has problems:
scenes/main.toml: Bird, Sprite, Animation: there is no animation "bird/fli"
scenes/main.toml: Bird, Bird, Next: it is empty
```

A line has the file, the entity, the component or script, and the field.

It looks at the settings of the game, and at everything that its scenes, templates and data refer to.

To check without exporting, run `gomeng check`.

Only files in `assets`, `data`, `scenes` and `templates` are in the release, and only the formats that the engine reads: `.png`, `.wav`, `.ogg`, `.ttf`, `.otf`, `.toml`, and `.glb`, `.gltf`, `.bin`, `.jpg` and `.jpeg` for [models](#models). You can keep the files of your drawing program next to the images.

### When a player has a problem

A released game writes a *log*: a text file with warnings, errors and crashes. It is called `log.txt` and lies next to [what the game has stored](#where-it-is-on-the-computer). Ask the player to send it. `log-before.txt` is from the time before, in case they have started the game again.

If the player's computer has no sound, the game goes on in silence, and the log says why.

## When things happen

The engine does the same things in the same order, 60 times a second:

1. **Input.** Clicks and key presses arrive as messages.
2. **Update.** Every script updates, in the order of the entities in the list. Entities that scripts have made come last.
3. **New entities** that scripts have asked for appear, and their scripts run `Start`.
4. **Messages** from `Send` and `Announce` arrive. Whatever is sent in answer arrives right after them, until nobody has anything more to say. If a message makes a new entity, that appears and starts before the next messages arrive.
5. **Changes.** Entities to be destroyed go away, and the scene changes if a script asked for it.
6. **Drawing.**

That has some consequences:

- `Update` can already use what a key press has changed.
- You can send a message to an entity right after `Spawn`, with the reference that you got. It arrives in the same update, after the `Start` of that entity. So `Start` does not know yet what the message will say.
- If something moves along with something else, such as a hero on a lift, put the one that leads higher up in the list.
- The key that closes a window does nothing behind it, even if the player keeps it down. A key that was down since before the window opened, such as the one to walk with, counts again as soon as it closes.
- The scripts of a new scene run `Start` before the scene is drawn for the first time.

### What takes time

All of an update has to fit into 16 milliseconds. Interpreted scripts are several times slower than the ones players get, so if a game runs well while you make it, it runs well for them.

- Every script takes a little time, even without an `Update`. Hundreds are fine. For thousands of things, let one script move them all.
- `script.Find` and `script.All` look through all entities. Call them a few times per update, not once for every enemy. `ctx.Entity` finds its entity at once.
- Paths in `ctx.Map()` are found quickly. Even so, ask again only when something has changed.
- Save sounds with 48,000 Hz. Others are converted while they play. That is no problem for a few, but many long loops at once would leave gaps in the sound.

## The components

| Component | What it does |
|---|---|
| `Sprite` | Shows an image, or [plays an animation](#images-that-move) |
| `Tilemap` | Shows a grid of tiles |
| `DepthSort` | Draws what moves with the entity by [how far down it is](#further-down-is-in-front) |
| `Projection` | Shows what moves with the entity [from an angle](#isometric-and-other-slanted-views), as in an isometric game |
| `Text` | Shows words |
| `Script` | Runs your code |
| `Area` | Makes the entity react to the mouse |
| `Camera` | Makes the screen centre on the entity |
| `Fixed` | Keeps the entity in its place on the screen when the camera moves |
| `Button` | Can be pressed, and tells a script |
| `Panel` | Draws a frame of any size |
| `Window` | Keeps keys and the mouse from everything behind it, while it is shown |
| `Menu` | Lets the player use the buttons below it with the keyboard |
| `Stack` | Places the children in a row or a column |
| `Anchor` | Keeps the entity at a side of the screen or of its parent |
| `Theme` | Says how the panels, buttons and texts below it look |
| `Realtime` | Lets the entity and its children go on when the game is paused, slower or faster |

These are from the package [`sound`](#sound):

| Component | What it does |
|---|---|
| `sound.Music` | Plays a file over and over |
| `sound.Buttons` | Gives a sound to the buttons on and below the entity |

The package `physics2d` has [three more](#three-kinds-of-things). These are for the [3D world](#3d):

| Component | What it does |
|---|---|
| `Transform3D` | Puts the entity in the 3D world, at a place there |
| `Camera3D` | Shows the 3D world |
| `Light` | The sun, with shadows |
| `Surroundings` | The sky, the light from everywhere, and fog |
| `Shape` | Shows a box, a ball, a cylinder or a plane |
| `Model` | Shows a 3D model, and plays its animations |
| `Facing` | Says how what is 2D on the entity [is turned](#flat-things-in-the-3d-world) |
| `Shading` | Says if the entity takes light, and if it throws a shadow |
| `View3D` | Shows the 3D world in [a picture](#a-picture-of-the-3d-world) on something 2D |

## Working in the editor

**Projects**

- **File > New Project…** makes a game, see [Your first own game](#your-first-own-game).
- **File > Open Project…** (Cmd+O) opens a game: choose the folder that has its `game.toml`. **File > Open Recent** has the last ones.
- `gomeng edit`, in the folder of a game or in any folder inside of it, opens that game. `gomeng edit <folder>` opens the one in that folder. Elsewhere, `gomeng edit` opens the last one that you had open, and says which.
- In the folder of Gomeng, `mise run editor` opens the first example. Add a name to open another, as in `mise run editor bird`; [The examples](#the-examples) lists them.

Shortcuts are written for a Mac. On other systems, use Ctrl where it says Cmd, and Alt where it says Option.

A right click on something in a list, a table or the project opens a menu with all that can be done to it, with the shortcuts that your system has for that. What cannot be done now is grey. A shortcut is about what you last clicked: with Cmd+D you duplicate an entity after a click in the scene, and a row after a click in a list.

**The project**

The view on the left has two levels: the project, and what is inside the open scene or template.

- The project lists every scene, template and table of data. Click one to open it. A scene or template then shows its entities. **Game settings**, at the top, shows [what counts for the whole game](#the-settings-of-a-game) on the right.
- The plus makes a scene or template: type its name in the new row and press Enter, or Escape to change your mind. A right click on a row does the same, and lists the new one under it. **New Copy** there begins with everything that the scene has now.
- **Delete**, in the menu of a right click, deletes a scene or template and its file. Cmd+Z brings it back. What something refers to cannot be deleted, such as the scene that the game starts with, or a template that is placed somewhere: a message says where it is used. To delete the start scene, let the game start with another one first.
- **Used by…**, in the same menu, lists every place that refers to a scene, a template or a file. Choose one to go there.
- To keep many scenes in order, drag one onto another. It is then listed under that one, such as the encounters of a map under the map. Drag it onto the heading **Scenes** to take it out again. **Put in a New Group**, in the menu of a right click, puts it under a name of your choice. All this works for templates too. It changes only the list: the game does not know it, and the files stay where they are.
- The arrow above the entities leads out to the project again, and so does Escape. The scene stays open in the middle.
- Scenes are blue, templates purple and data yellow. The house is the scene that the game starts with, and the globe is [the global scene](#going-to-another-scene), which is always there. A template also has a purple frame in the middle, so you see that you are changing all its copies.
- The path above the middle says what is open. Its arrows go back to where you were before, and forward again, with what you had selected there.

**Entities**

- Inside a scene, the list shows its entities. An entity with a parent is listed under it.
- The buttons above the list add, duplicate and delete. A new entity is in the middle of what you see. A right click on an entity offers the same, and **Add Child**, which makes a new entity with this one as its parent.
- **Rename**, in that menu, lets you type another name in the list. Enter keeps it, and Escape leaves the name as it was.
- Type in **Search**, above the list, to see only the entities whose name contains that, and what they are under. Escape or the cross shows all of them again. While you search, entities cannot be dragged.
- Drag an entity onto another to make that its parent, or between two others to move it there. It stays where it is on the screen.
- Entities further down the list are drawn on top of those above, unless their `Layer` is lower or [a `DepthSort`](#further-down-is-in-front) decides.
- Deleting, duplicating and moving an entity include its children.
- **Make Template**, in the menu that a right click on an entity opens, [makes a template of it](#placing-a-template-many-times). Placed templates have an icon in front of their name, or a warning sign if the template is missing or broken.
- If two entities next to each other have the same name, the list also shows what tells them apart: their script, or their first component.
- Hidden entities are dimmed.
- So are entities that are not in the scene you are editing. They are grouped by the scene they belong to, or under **Made by scripts**. You can look at their values, but not change them.

**Panels**

What is open is in the middle. Around it are three panels: left, right and below.

- The menu in the corner of a panel chooses what it shows: **Project**, **Inspector**, **Files**, **Log**, or one of your tables of data. With `towers` below the scene, for example, you see both at once. If another panel shows that already, the two swap.
- Drag the edge of a panel to resize it. The cross hides it, and so do the three buttons in the lower right corner of the window, Cmd+1, Cmd+2 and Cmd+3. The same buttons bring it back.
- **View > Reset the Panels** goes back to how they were at first.

The editor remembers this for each game, in the folder `.gomeng` of the game:

| File | Has | In git |
|---|---|---|
| `editor.toml` | What everyone who works on the game gets: what scenes and templates are listed under, and the panels of the project | Yes |
| `editor.local.toml` | What is only yours: your panels, the steps of **Snap**, and which scene was open | No |

Where both say something, the local file counts. **View > Use These Panels for the Project** writes yours to `editor.toml`. What you want in every game goes in [a file of your own](#your-settings-for-every-game).

**Files**

**Files** has what is in the `assets` folder of the game. A file that you put there shows up by itself. Images, models and templates have a small picture, which follows when you change them.

- Type in **Search** to find a file in any folder, or choose a kind in the menu next to it. The menu also has the game's [sheets](#images-that-move) and [templates](#making-and-removing-entities).
- Drag an image, a sheet or a model into the scene. That makes an entity that shows it, where you let go. A model needs a scene [in 3D](#3d), and lands on the ground.
- Drag a template to [place it](#placing-a-template-many-times), or double-click it to place it in the middle of the view. One with a `Transform3D` needs a 3D scene too.
- Click the triangle on a sound to hear it, and again to stop it. Clicking a sheet opens it.
- Right-click a sheet or a template for the same menu that it has in its table or in the project, for example to delete it. **Used by…** in the menu of any file lists the places that refer to it.

**Choosing what a field refers to**

Many fields refer to something in the game: an entity, an entry of [data](#data), an animation, a scene, a template, or a file such as an image or a sound. In the inspector, such a field is a button with an icon and a name. Click it, and a window opens with everything that fits:

- Type to search. Enter takes the first one that is found, and Escape closes the window without a change.
- Images, models, templates, and entries with a picture show what they look like. Click the triangle on a sound to hear it.
- **None** leaves the field empty.
- For an entry of data, **New** makes a new one and takes that.
- Entities are listed as in the scene. You can also drag one from the list on the left onto the button, without opening the window.

A mark next to the button says that the field is empty but needs something, or that what it refers to is not there. In the list, an entity with such a field has a mark too. The arrow next to an entity, an entry, a scene or a template goes to it.

What something refers to cannot be deleted. The editor says where it is used, so that you can change that first.

**The scene**

The middle of the editor shows the running game. You can work in it while the game is paused:

- Click an image to select its entity. If several are on top of each other, you get the one in front. Click an empty place to select nothing.
- Drag it to move it. The whole drag is one step for undo, and Escape takes you back to before it.
- The arrow keys move the selected entity by 1 pixel on the screen, or by 10 if you hold Shift.
- For a map, see [Painting](#painting).
- The small handles around the selected entity change its size. A corner keeps the proportions, and a handle in the middle of a side changes one direction.
- Drag the round handle above the entity to turn it around its position. How far away the pointer is decides where it stops, see "Stopping at steps" below.
- One component at a time has the handles, and its header on the right is a little bluer. Until you choose another, it is **Transform**, which moves, turns and stretches the entity. Click the header of a component, or one of its fields, to choose it. Escape goes back to **Transform**.
- A `Panel`, a `Button`, an `Area` and a `physics2d.Collider` have handles for their `Size`. There, a corner changes both directions freely, and the middle stays where it is.
- Lines in another colour belong to [settings](#show-a-setting-in-the-scene) of components and scripts. Those of the chosen one are bright: point at one to see its name and value, and drag it to change that. For scripts and components of packages, this works while the game plays, too.
- Lines can also be an [overlay](#seeing-what-players-do-not-see), which only shows something.
- Handles need some room, so things that look very small have none. Neither do maps and cameras. What a `Stack` or an `Anchor` places can be resized if it has a `Size`, but not scaled or turned.
- An entity without an image has nothing to click on. Select it in the list, and a small diamond shows where it is. You can drag that.

Moving an entity moves its children too.

**Looking around**

This works in the scene and in the picture of a sheet. It never changes the scene, and the camera of your game stays where it is.

| To | Do this |
|---|---|
| zoom | pinch on a touchpad, turn the wheel of a mouse, or press `+` or `-` |
| move the picture | click the hand in the lower right corner and drag, or hold Space and drag. Another click on the hand puts it away. |
| see what is selected | press F, also in the list of entities |
| see everything | press Shift+F |
| go back to the start | press Cmd+0 |

Two fingers on a touchpad move the picture on a Mac, and zoom when you hold Command. On other systems they zoom, like the wheel of a mouse.

- The keys work after a click on the picture. The buttons in its lower right corner do the same with the mouse. The number between them is the zoom: at 200%, a pixel of the game is two pixels wide on your display. Click it to go back to the start.
- The start shows the game's screen as large as it fits. A line shows where that screen ends, and what is outside is darker.
- "Everything" leaves out what is hidden.
- The editor remembers the view of each scene until you close it.

**The scene in 3D**

If something in the scene is [in 3D](#3d), you look at it with a camera of your own while the game is paused. What is 2D on the screen is left out.

- Click **2D** at the top to see the scene as the player does, with everything 2D. You can zoom in there to work on a menu. **3D** goes back.
- Drag to turn around the middle of the picture.
- To zoom and move, see "Looking around" above. Zooming goes towards the middle, and moving the picture goes over the ground. The house in the corner goes back to the start.
- With nothing selected, the arrow keys move over the ground too. Q and E go down and up. Hold Shift to go faster.
- Click something to select it. Lines show how large it is, and these handles change it:
  - The square in the middle moves it over the ground.
  - An arrow moves it along one axis: red is X, green is Y, which goes up, and blue is Z.
  - The ring turns it around. How far away the pointer is decides where it stops, see "Stopping at steps" below.
  - The squares on the box around it change its `Scale`. A corner keeps the proportions, and one on a side changes one direction.
- For the `Size` of a `Shape`, click its header on the right first. The squares then change that.
- The axes are those of its parent, so an arrow changes one number on the right.
- The arrow keys move what is selected over the ground by 0.1 metres, or by 1 if you hold Shift. With nothing selected, they move the view.
- What is [flat](#flat-things-in-the-3d-world) on a 3D entity has the same handles as in 2D, and a square in its middle to move it.
- From the side you cannot see how far away something is, so the square and the ring are gone. Look at it from higher up to get them back.
- The grid on the ground has squares of one metre. The red line is X and the blue one Z.

**Stopping at steps**

Switch on **Snap** at the top to place things in line with each other. What you drag, drop or move with the arrow keys then stops at every step. The field next to the switch has the step:

- In a 2D scene, it counts in the units of the game. It starts as one unit, or as 16 pixels in a game that has no unit of its own.
- In the 3D world, it counts in metres and starts as half a metre.
- What is fixed to the screen moves by the same length, though its position is in pixels.

Only the numbers that you change stop at a step. The editor remembers the switch and the steps for each game, on this computer.

Turning needs no switch. While you turn something, circles show around it:

| The pointer is | It stops at every |
|---|---|
| near the middle | 90 degrees |
| inside the ring, or closer than the handle | 15 degrees |
| around the ring or the handle | 5 degrees |
| further out | degree, and the further out, the finer |

The marks on the circle that you are in show where it stops.

**Opening scripts**

The button with the pencil next to the name of a script, on the right, opens its code at the right line. A double click on the name does the same. If an error at the bottom names a line of code, there is such a button too, and a click on that line in the log does the same.

Gomeng starts the code editor that you use. The first time, it asks for the command that does that. You can change it later under **File**, **Settings…**, and it counts for all games on this computer. It is the setting `code-command` in [your own settings](#your-settings-for-every-game). These parts are filled in:

| Part | Becomes |
|---|---|
| `{file}` | the whole path of the script; it comes last if you leave it out |
| `{line}` | the number of the line |
| `{project}` | the whole path of the game's folder |
| `{name}` | the name of that folder |

For VS Code, that is `code -g {file}:{line}`. An editor that runs in a terminal needs a command that starts the terminal with it. For Helix in a new window of the terminal Rex, that is:
```
rex run -c {project} -- hx {file}:{line}
```

Put quotes around a part that has spaces of its own. For anything longer, write a small script and use that as the command. **Try It** opens a script with what you have typed, and shows what is wrong if that fails. The log has each command that was started. If one is there and you see no editor, look for it in another window or session of your terminal.

**Playing**

- **Play** opens the game in its own window, where the mouse and keyboard are the game's. **Pause** and **Stop** hide that window again, and so does closing it, which pauses.
- The editor keeps showing the game while it plays, and you can still select entities there and change their values. The scene in the editor stands still while another program has the focus, such as the game: click in the editor, and it moves again. So do the previews of data. With **Update while not focused** under **File**, **Settings…**, both go on all the time, which takes more of the computer. To move entities, pause first: while the game plays, the scripts decide where things are.
- **Overlays**, next to these, shows and hides [what players do not see](#seeing-what-players-do-not-see), such as colliders, in both pictures.
- **Stop** puts the scene back the way you edited it. Whatever the scripts did is gone, and the global scene starts over too.
- If the game goes to another scene, the line at the bottom says which. The list keeps showing the scene you are editing, and **Stop** takes the game back to it.

**Components**

- **Add component** lists the kinds of components and all of the game's scripts.
- **New Script…**, at the end of that list, makes a script. Type its name and press Enter, or press Escape to make none. The entity gets the script as soon as the game has loaded it, and its file opens in your code editor. If another script has a mistake at that moment, only the file is made: correct the mistake, and then add the script from the list.
- Undo takes the script off the entity. The file stays.
- The cross on a component's header removes it.

**Values**

- Rest the mouse on the name of a value to read what it means, if [its comment in the code](#say-what-a-setting-means) says so.
- Press Enter, or leave the field, to make an edit count. The game follows at once.
- Press Escape to cancel an edit.
- Drag a number to the left or right to change it. The scene, or the preview of an entry, follows while you drag. The whole drag is one step for undo, and Escape puts the old number back. Large numbers change faster than small ones.
- Click a number to type another one.
- Tab goes to the next value. The up and down arrow keys change a number by 1, or by 10 if you hold Shift. If a number can only be from 0 to 1, for example, the steps are 0.1 and 1.
- Click a header, such as **Transform**, to give that component [the handles](#working-in-the-editor) in the scene. Click it again to fold what is below it.
- A script's field gets a menu if it [points at an entry](#pointing-at-another-entry) of the game's data, or is [a choice between a few words](#a-choice-between-a-few-words).

**Data**

If the game has [data](#data), the project lists its tables under **Data**. The number next to each says how many entries it has.

- Click a table in the project to open it. The arrow above the table goes back to where you were.
- The inspector on the right has the values of what you clicked last: an entry, or an entity in the scene. You can change them there or in the table.
- To change a cell, double-click it, or select it with the arrow keys and press Enter. Numbers and text can be typed, a cell with a choice opens a menu, a cell with a color opens the picker, a cell that refers to something opens the window to choose it, and a cell with yes or no changes to the other.
- Write a list of words with commas between them. A cell of any other list, or of a group of values, says what is in it, such as "3 levels". Change those in the panel on the right.
- A `script.Vec2` has two numbers. Change them in the panel on the right.
- A grey value is not in the file: it is what an entry starts with. To take a value out of the file again, right-click its line in the inspector and choose **Clear**. For a number or a text, you can also empty the field.
- The buttons above the table add, duplicate and delete an entry, and move it up or down. A right click on a row offers the same, and **Rename**. The order in the table is the order in the file.
- Click the header of a column to sort by it. That changes only what you see. To move entries, click the header until its arrow is gone.
- **Used by**, below the values of an entry, lists everything that refers to it in the data, the scenes and the templates. Click a line to go there.
- The arrow next to a value that refers to an entry goes to that entry. After following such a link, the arrow above the table takes you back to where you were.
- A list shows what is in it as a small table in the panel, with a row for each. The buttons above it add, duplicate, delete and move rows. What does not fit in a cell, such as a picture or another list, is below the table, for the row that you clicked.
- A list that refers to entries is such a table too, with the fields of the entries. A change in there counts for the entry itself. **Also used by** says which others have it too. Another button above it goes to the entry. Taking an entry off a list does not delete it.
- A curve shows as a small picture. Click it to [draw it](#drawing-a-change).
- A color shows as a small box, with its code. Click the box to [pick another](#picking-a-color).
- A list of blocks shows each block with its kind and its fields. **Add** has the kinds that fit. The buttons next to a kind move, duplicate and remove the block.
- Above the values can be a small scene with the entry, if the game [has a preview](#seeing-an-entry-while-you-edit-it) for this type. You can look around in it. If it has [shapes](#see-and-drag-a-value-in-the-preview), you can drag those.
- When you rename an entry, everything that refers to it follows, after a question. Scenes and templates that refer to it change too, and are saved with everything else.
- If you duplicate an entry with a list of things that nothing else uses, the editor asks whether to copy those too. If the two share them, a change to one of those things counts for both.
- An entry that something refers to cannot be deleted.
- Changes count in the running game at once, the next time a script asks for them.
- If a value in a file does not fit its field, the cell is marked in red. So is a cell that refers to something that is not there. If a file cannot be read at all, its table can only be looked at until the file is repaired.

**Which field can be edited where**

The type of a field decides that. It is the same for all games:

| Type of the field | In the inspector, for a script | In the inspector, for an entry | In a cell of the table |
|---|---|---|---|
| Number, text, `bool`, a [choice](#a-choice-between-a-few-words), a [color](#picking-a-color) | yes | yes | yes |
| A [reference](#show-a-setting-in-the-scene), such as `script.Ref[T]` or `script.ImageRef` | yes | yes | yes |
| `script.EntityRef` | yes | no: an entry has no scene | no |
| A list of words | yes, with commas | the same | the same |
| `script.Vec2`, `script.Vec3` | yes | yes | no |
| Another struct | yes, field by field | the same | no |
| `script.Sprite`, `script.Curve` | yes, as a picture | the same | no |
| A list of structs, numbers, colors or files | yes, as a small table | the same | no |
| A list of `script.Ref` | as a small table | the same, with the fields of the entries | no |
| [Blocks](#things-that-each-have-their-own-fields) | no, only entries can have them | yes | no |
| A map, a pointer or a function | no | no: an entry cannot have one | no |

- Only fields that start with a capital letter show up.
- A struct, a list or a block can have any of these inside, at any depth.
- A [tool](#making-your-own-tools) can change every field, also one that has no row.
- What entries look like in the file is shown in [A type and its file](#a-type-and-its-file). You can always change that by hand.

**The log**

- Click **Log** in the lower right corner of the window to see what the game reports: messages, warnings and errors. The button counts the errors.
- To write a message of your own, call `ctx.Log("hello")` in a script. The line shows which script it is from, and a click on it selects the entity.
- What the game prints, for example with `fmt.Println`, shows up too.
- If the game crashes, Go's report of what happened is here.
- **Only problems** leaves out everything but warnings and errors.

**Go to anything**

Press Cmd+P and type a part of the name of a scene, template, table, entry, entity, script, file or command. The arrow keys move through what is found, and Enter goes there.

You can also do things to what is found, without going there:

- The shortcuts of the menus work on the highlighted row, such as Cmd+D to duplicate it. To delete it, press Shift+Cmd+Backspace. The list stays open, so you can go on with the next one.
- Cmd+R renames an entity or entry: its name is then in the search field. Change it and press Enter, or Escape to go back.
- The line at the bottom has the keys for the highlighted row, as far as there is room.
- Tab lists everything that can be done to the highlighted row. Type to search that list too, press Enter to do one of them, or Escape to go back.

If something cannot be done, the reason is below the list.

**Undo and save**

| Shortcut | What it does |
|---|---|
| Cmd+Z | Undoes your last edit. While you type in a field, it undoes typing. |
| Shift+Cmd+Z | Makes the edit again |
| Cmd+S | Saves all scenes, templates and data |
| Cmd+N | Adds one of what you last clicked: an entity, an entry of a table, a row of a list, or a scene or template in the project |
| Shift+Cmd+N | Adds a child to the selected entity |
| Cmd+D | Duplicates what is selected: an entity, an entry, a row of a list, or a scene |
| Cmd+R | Renames the selected entity or entry |
| Cmd+E | Opens the [workbench](#the-workbench-of-an-entry) of the selected entry |
| Cmd+P | Goes to anything, see above |
| Cmd+F | Goes to the search field above the list |
| Option+Cmd+Left, Option+Cmd+Right | Goes back to where you were, and forward again |
| Escape | Leaves the inside of a scene or template, when you last clicked in the list |
| Cmd+1, Cmd+2, Cmd+3 | Hides or shows the left, bottom and right panel |
| F | Shows what is selected, when you last clicked in the list or the scene |
| Shift+F | Shows everything, when you last clicked in the scene |
| Cmd+0 | Shows the whole screen of the game again |
| Backspace or Delete | Deletes what is selected in the list, the scene, the table or the project that you last clicked in. |

Edits to scenes, templates and data are undone in the order you made them. The editor goes to what it changes, so you always see it. While an entry is open in its [workbench](#the-workbench-of-an-entry), its edits are undone there.

You can go to another scene without saving. The project has a dot after each one with unsaved edits. When you edit a template, the scenes that have it show that at once in the editor. The game makes new ones as they were last saved.

Only your own edits are saved, never what the scripts did. The window's title says when there is something to save, and the editor asks before it closes without saving. Saving rewrites every file that you have changed something in, so comments in it are lost.

**What happens when you save a file**

| You save | What happens |
|---|---|
| A script | The game loads it within about a second and carries on. |
| Other Go code, such as `main.go` | A new version of the game takes over after a few seconds, with everything where it was. |
| Code with a mistake in it | The editor shows the error, and the game carries on with the old code. |
| The scene, or a file with data | The editor loads it. If you have edits to it that are not saved, it asks which of the two to keep when you save. |
| An image | The game shows the new one at once. If the file is broken, it keeps the old one. |

If a script crashes, only that script stops. Fix it and save, and it starts working again. If the whole game stops, click the round arrow at the top to run it again.

### Your settings for every game

The editor starts with a file of your own, `config.toml`. What it says counts in every game. This opens it, and makes it if it is not there yet:

```sh
gomeng config edit
```

It opens in the editor that `VISUAL` or `EDITOR` names, as terminals use them. If you have set neither, it takes the command that [opens scripts](#working-in-the-editor). `gomeng config path` says where the file is, for when you would rather open it yourself.

With this in it, the panel on the left is wider in every game, and **Snap** has steps of 8:

```toml
[panels.left]
size = 25

[snapping]
step = 8
```

A game can say something else in the files in its folder `.gomeng`. If more than one file has a setting, the last one of these counts:

1. your own `config.toml`
2. `.gomeng/editor.toml` of the game
3. `.gomeng/editor.local.toml` of the game

To see which settings there are, what they are now and which file says so, type this in the folder of a game:

```sh
gomeng config
```

It cuts long values off. The file next to one has all of it.

A setting with a wrong value does not count, nor does one with a name that the editor does not know. The others in the file still do. `gomeng config` names such a setting at the end, and so does the **Log** when you open the game. The command that opens code may only be in your own file, because it runs on your computer, and a game can come from somebody else.

A change to these files counts the next time you open the game in the editor. What you choose under **File**, **Settings…** counts at once and is in your own file: the command that opens scripts as `code-command`, and **Update while not focused** as `update-unfocused`. With that on, the scene and the previews in the editor keep moving while another program has the focus.

### Where things are kept

| What | Mac | Linux | Windows |
|---|---|---|---|
| [Your settings](#your-settings-for-every-game) | `~/.config/gomeng` | `~/.config/gomeng` | `%AppData%\gomeng` |
| Which projects you have opened, and where the last new one went | `~/.local/state/gomeng` | `~/.local/state/gomeng` | `%LocalAppData%\gomeng` |
| The game that the editor has built to run it | `~/Library/Caches/gomeng` | `~/.cache/gomeng` | `%LocalAppData%\gomeng` |

On a Mac and on Linux, the first two follow `XDG_CONFIG_HOME` and `XDG_STATE_HOME` if you have set those.

You can remove the built games whenever the editor is closed. **Clear Build Cache…** in the settings of the editor (**File**, **Settings…**) does that too. It says first how much space that frees, and leaves the games of editors that are open. How the editor looks for one game is in the folder `.gomeng` of that game, exported games are in its folder `build`, and [saved games](#saving) have a folder for each game.

Go keeps compiled code in a cache of its own, which all Go projects share. It can grow to many gigabytes. `go env GOCACHE` says where it is, and `go clean -cache` empties it. The next build then takes longer.

## Running without the editor

`gomeng new` makes a game. The other commands work in the folder of a game and in every folder inside of it. With a folder behind them, as in `gomeng run examples/bird`, they take the game in there.

| Command | What it does |
|---|---|
| `gomeng new <folder>` | Makes a small game in a new folder. With the name of an example, as in `gomeng new my-bird --example bird`, the game is a copy of [that one](#the-examples). |
| `gomeng run` | Plays the game. Scripts still update when you save them. |
| `gomeng generate script <name>` | Makes a file with a new script, as in `gomeng generate script Bird`. It works on the game that you are in. `gomeng gen` is short for `gomeng generate`. |
| `gomeng test` | Runs its [tests](#testing-a-game) |
| `gomeng check` | Looks for [missing files, and for fields that refer to nothing](#what-it-checks) |
| `gomeng export` | Makes files to give to players, see [Giving the game to players](#giving-the-game-to-players) |
| `gomeng update` | Gives the game [a newer engine](#get-a-newer-engine) |
| `gomeng config` | Shows every [setting of the editor](#your-settings-for-every-game), and which file it is from |
| `gomeng version` | Says which version of Gomeng you have, and which engine the game has |

For the examples, there are also `mise run dev` and `mise run release`, in the folder of Gomeng. The first is like `gomeng run`. The second runs an example the way players would get it, with the scripts built in. Both take the name of an example, as in `mise run dev bird`.

You can also call Go yourself, in the folder of the game:

```sh
CGO_ENABLED=0 go run -tags dev .
```

`-tags dev` is for scripts that update when you save them. Without it, they are built in. `CGO_ENABLED=0` tells Go not to use a C compiler. The engine works with one too, but then a part of it is compiled first, which takes longer and needs more packages on Linux. `gomeng run`, `gomeng test` and `gomeng export` do this for you.

## The examples

| Name | What it shows |
|---|---|
| `mover` | One square that flies in a circle. The place to start. |
| `bird` | A bird that flies through pipes, with [physics](#physics) |
| `defense` | A whole game: a tower defense with a deck of cards. Win by surviving six waves. Its cards, towers and enemies are data. |
| `ferry` | A whole game in [2D and 3D](#a-game-in-2d-and-3d-ferry): bring twelve people home by boat before the sun sets |

Each is a folder in `examples`. To begin a game of your own with one, give its name to `gomeng new`, as in `gomeng new my-bird --example bird`.

## How it works inside

### Scripts run in two ways

While you develop, scripts are *interpreted*: a Go interpreter called [Yaegi](https://github.com/traefik/yaegi) reads the source files and runs them directly. That is why a change shows up without rebuilding the game.

In the version you give to players, the same files are compiled into the program like any other Go code. They run faster, and the interpreter is left out.

### Changing code without starting over

When you save a script, or a file in another package of your game that the scripts import, the engine loads all the scripts into a fresh interpreter in the background. If that works, it asks each running script for its settings and its saved state, hands them to the new version, and carries on from there. If it fails, the old scripts never notice.

Other Go code has to be compiled, so the editor builds a whole new game and starts it next to the old one. When the new game is ready, it receives the scene and the state of every script, and the old one closes.

### The editor and the game are two programs

The editor starts the game as a separate program, and the two talk over a network connection that never leaves your computer. If the game crashes, the editor keeps your scene and shows what went wrong.

The editor has a copy of the scene of its own. Everything you change is a small message, such as "set Radius to 60" or "remove this entity". It is carried out on that copy and sent to the running game, which carries it out too. Each change has an opposite, and that is what undo uses. This is how Stop can bring your scene back after the scripts have moved everything around.

What you see in the editor is a picture of the running game. The game draws the scene the way it draws it for players, and sends the picture over the same connection, up to 60 times a second while things move. The editor adds only the outline around what you have selected. When you click, it asks the game what is at that point.

### Where the code is

| Folder | What it does |
|---|---|
| `engine` | Runs the game: what is seen, heard and touched |
| `engine/scene` | Scenes, entities, components and their files |
| `engine/window` | Opens the window, and reads the keys and the mouse |
| `engine/graphics`, `engine/draw` | Draw images, crisp, smoothly or pixel by pixel |
| `engine/space` | The 3D world: what is in it, and in which order it is drawn |
| `engine/model` | Reads 3D models |
| `engine/letters` | Turns text into images |
| `engine/soundfile` | Reads sounds |
| `engine/data` | Reads and checks data files |
| `engine/script` | What you import to write a script |
| `engine/scripting` | Loads, runs and reloads scripts |
| `engine/gametest` | Plays a game from a test |
| `packages` | [Go packages that scripts can use](#the-packages-of-the-engine), such as `input` and `sound` |
| `protocol` | The messages between editor and game |
| `editor` | The editor |
| `examples` | Games to try and learn from |

To work on the engine itself, continue with [architecture.md](architecture.md), which goes into detail.
