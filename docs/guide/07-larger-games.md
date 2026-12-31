# A larger game

When a game grows, you place one thing many times, sort its scripts into folders, and use the packages of the engine.

## Placing a template many times

A template can also be placed in a scene by hand, as often as you like. Every placed one stays **linked** to the template: when the template changes, they all change with it. The rocks in the sea of the example `examples/ferry` are made that way:

```sh
mise run editor ferry
```

1. Click the arrow above the list, choose the scene `day`, and type `rock` in **Search**. Rocks have the icon of a template in front of their name.
2. Select one. Next to **Template** is the name of its template, and an arrow that opens it. Click the arrow.
3. Set the three numbers of `Scale` to 1, and press Cmd+S.
4. Go back to `day`. The rocks are smaller now, all but one: the last in the list is still huge, because it has a `Scale` of its own.

To place one more, choose **Templates** in the menu of the [files panel](29-editor.md#files), and drag `rock` into the scene.

A placed template follows its template in everything until you set a value on it. From then on it keeps that value, and an arrow next to the value says so. Click the arrow to follow the template again. The position and the rotation are always its own.

The template also decides which entities and components there are. You can put more entities under a placed one, such as a flag on a tower, but to change what comes from the template, open that. The line **Template** has three buttons:

| Button | What it does |
|---|---|
| Curved arrow | Everything follows the template again, except the place |
| Broken chain | Unlinks it: it becomes ordinary entities that you can change as you like |
| Arrow to the right | Opens the template |

To make a template of something that is in a scene already, select it and click **Make a template of it** above the list, or right-click it and choose **Make Template**. Type a name for the template and press Enter. The entity and everything under it move to the template, and a linked one takes their place.

Templates can hold other templates, but not themselves. Copies that a script makes with `Spawn` are not linked: they are made from the template as it is at that moment.

## Organising a larger game

Begin with all scripts in the folder `scripts`, which is one Go package, and one file for each thing in the game. For a tower, the file `tower.go` has everything about towers: the type of its [data](19-data.md), its script, and the [preview and tools](23-tools.md) for it. If towers have a workbench of their own, that goes in a file beside it, such as `towerworkbench.go`.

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
- Two packages cannot import each other. What both of them need, such as the [messages](06-scripts-that-work-together.md#sending-messages) between enemies and towers, goes in a third one, such as `scripts/messages`. As `scripts` imports the others, they cannot import `scripts` either.

## The packages of the engine

A script imports `engine/script` for everything about itself, about entities and about the scene. The rest is in packages of their own, in the folder `packages`:

| Package | What it is for |
|---|---|
| [`input`](08-text-camera-and-input.md#reacting-to-the-keyboard) | What the player holds down, and where the mouse is |
| [`view`](08-text-camera-and-input.md#the-camera) | What the camera shows, and what is where on the screen |
| [`camera`](08-text-camera-and-input.md#the-camera) | Where a camera goes |
| [`sound`](13-sound.md) | Sounds and music |
| [`saves`](27-saving.md) | What is still there when the game is started again |
| [`random`](09-moving-and-luck.md#luck) | Luck that can be repeated |
| [`physics2d`](18-physics.md) | Things that fall, bounce and stop each other |
| [`trajectory`](21-previews.md#draw-how-something-flies) | How something flies from one place to another |
| [`particles`](22-explosions.md) | Explosions, fire, smoke and sparks |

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

[Components and systems of a package](24-components-and-systems.md) shows how to write such a package.

Previous: [Scripts that work together](06-scripts-that-work-together.md) | Next: [Text, the camera and the mouse](08-text-camera-and-input.md)
