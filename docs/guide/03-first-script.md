# Add something of your own

Let's add a second square that goes back and forth.

## Write the script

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

## Put it in the scene

Open the editor with `mise run editor`, or go back to it if it is still open.

1. The images of the game are under the scene. Drag `square.png` from there into the scene, below the big square. A new entity appears there, already selected.
2. On the right, set its `Name` to `Guard`, and its `Scale` to 0.5 and 0.5.
3. Click **Add component** and choose **Patrol**, in the group **Scripts** at the bottom. The inspector then shows **Script: Patrol**. Set its `Distance` to 200.
4. Click **Play**. The small square now patrols below the big one.
5. Press Cmd+S to save the scene. If you look in `examples/mover/scenes/main.toml`, you will find your guard at the end.

If something goes wrong on the way, press Cmd+Z to go back a step.

## Say what a setting means

Rest the mouse on the name `Distance` in the editor, and a small window says "how far it goes to each side, in units". That is the comment behind the field in `patrol.go`. `Speed` has none, so nothing shows there.

1. Write a comment behind `Speed` too, and save the file:

   ```go
   Speed    float64 // how fast it goes: at 1, there and back takes about 6 seconds
   ```

2. After a moment, rest the mouse on the name `Speed` in the editor.

A name of several words has spaces in the editor: a field called `JumpHeight` reads as **Jump Height** there.

A longer comment can be on lines of its own above the field. This works for everything that you fill in: settings of scripts, [data](19-data.md), the engine's own [components](31-components.md), and those of [packages](24-components-and-systems.md). Say what the field does and what it is counted in, such as units or seconds, because its name rarely says that.

The comment above the script itself says what it is for. It shows when the mouse rests on **Script: Patrol** in the inspector, or on **Patrol** in the dialog of **Add component**, and the search there finds the words in it.

## Add a second scene

Most games have more than one scene: a menu, a map, a level. The arrow above the list of entities leads out of the open scene, to the project: a list of all its scenes, templates and data. A scene called `main` is the file `scenes/main.toml`.

1. Click the arrow, then the plus above the list. Choose **New Scene**, type `menu`, and press Enter.
2. The new scene is empty. Add entities to it as before, and save. For one in 3D, see [that chapter](17-3d.md).
3. Click the arrow again and then `main` to go back.

Every scene is a file in the `scenes` folder. Players start in the one with the house in the list. To let them start in another, right-click that and choose **Start with This Scene**. The first one is then a scene like all others, and you can delete it.

## The settings of a game

At the top of the project is **Game settings**. Click it, and the panel on the right shows what counts for the whole game: its title, the size of its screen, and the scene that it starts with. Cmd+Z and Cmd+S work there too. The file is `game.toml`, in the folder of the game. This is the one of `examples/bird`:

```toml
format = 1
title = "Bird"
width = 288
height = 320
start = "main"
```

What the file leaves out has its usual value, which the editor shows in gray.

| Setting | See |
|---|---|
| **Title** | The text at the top of the window |
| **Version** | [What to do before you export](28-testing-and-exporting.md#before-you-export) |
| **Width**, **Height**, **Unit Pixels**, **Filter**, **Small Screen**, **Whole Steps** | [Choosing a look](10-look.md) |
| **Start** | The scene that players start in |
| **Global** | [The global scene](06-scripts-that-work-together.md#going-to-another-scene), if the game has one |

When you change one of these, the game starts over with the scene that you have open.

Previous: [What a game is made of](02-what-a-game-is.md) | Next: [Settings and overlays](04-settings-and-overlays.md)
