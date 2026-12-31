# Testing and exporting

## Testing a game

A test can play your game: it presses keys, moves the mouse, lets time pass, and looks at what happened. No window opens, and ten seconds in the game take a fraction of a second.

Tests are ordinary Go tests in the game's folder, next to `main.go`, and use the package `gametest`. This one is for [the walker](18-physics.md#try-it-a-walker) in Coin Hunt, and needs a rock or water to the right of the player. Save it as `walker_test.go`:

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
- **`StartWith`** begins like `Start`, but with other [settings of the game](03-first-script.md#the-settings-of-a-game): its last argument is a function that changes them.
- **`Hold`** keeps [actions](08-text-camera-and-input.md#reacting-to-the-keyboard) or keys down until you say otherwise, and **`Press`** presses one briefly.
- **`MoveTo`** moves the mouse, and **`Scroll`** turns its wheel. Its buttons work with `Hold`, such as `g.Hold(script.MouseRight)`.
- **`Sounds()`** returns what can be heard now, music too, with the volume that it has after all fades and settings. Tests themselves are silent.
- **`Click("Play")`** clicks the entity with that name, and **`Drag`** drags from one place on the screen to another.
- **`Selected`** is the name of the button that the keyboard would press.
- **`Wait`** lets seconds pass, and **`WaitUntil`** lets them pass until something is true.
- **`Over`** says whether a script has ended the game with `ctx.Quit()`.
- **`Problem`** says what is wrong if a script has crashed, and **`Logs`** what the game has logged.

This test is for [the coin](05-first-own-game.md#add-a-coin) of your first game. It belongs in `main_test.go`:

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

To see what a test sees, let it save a picture with `g.SavePicture("/tmp/game.png")`. It is enlarged, as in a window. `g.ShowOverlays("Colliders")` before it adds an [overlay](04-settings-and-overlays.md#seeing-what-players-do-not-see). Pictures need the graphics card, so such a test must also have this, once per game:

```go
func TestMain(m *testing.M) { gametest.Main(m) }
```

## Giving the game to players

*Exporting* turns a game into a single file that a player can start. The images, sounds, scenes and data are inside it, and the player needs nothing else. The computer must have OpenGL 3.3, which nearly all since about 2010 do.

Exporting is experimental. The files do not have the [licenses](../../README.md#license) of Gomeng and the libraries in it yet. Add those yourself before you give a game to others.

In the editor, choose **File > Export…**. In the terminal, run this in the folder of the game, here that of [Coin Hunt](05-first-own-game.md):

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

Look at these in the [settings of the game](03-first-script.md#the-settings-of-a-game):

- `Title` is what the player sees at the top of the window.
- `Version` is a whole number. Raise it with every version that you give to players. It is in the [log](#when-a-player-has-a-problem), so you know which one a player has.

### What it checks

Export first looks for files that the game refers to but does not have. If it finds any, it makes nothing and lists them:
```
the game has problems:
scenes/main.toml: Square, Sprite: assets/Square.png is called assets/square.png: capital letters count
```

Linux sees `Square.png` and `square.png` as two files, even though your own computer may not. That is why capital letters must be right.

When all files are there, it looks for fields that are [empty but need something](04-settings-and-overlays.md#show-a-setting-in-the-scene), and for those whose entity, entry or animation is gone. This is what it says in `examples/bird` if the bird has no `Next`, and an animation that does not exist:
```
the game has problems:
scenes/main.toml: Bird, Sprite, Animation: there is no animation "bird/fli"
scenes/main.toml: Bird, Bird, Next: it is empty
```

A line has the file, the entity, the component or script, and the field.

It looks at the settings of the game, and at everything that its scenes, templates and data refer to.

To check without exporting, run `gomeng check`.

Only files in `assets`, `data`, `scenes` and `templates` are in the release, and only the formats that the engine reads: `.png`, `.wav`, `.ogg`, `.ttf`, `.otf`, `.toml`, and `.glb`, `.gltf`, `.bin`, `.jpg` and `.jpeg` for [models](17-3d.md#models). You can keep the files of your drawing program next to the images.

### When a player has a problem

A released game writes a *log*: a text file with warnings, errors and crashes. It is called `log.txt` and lies next to [what the game has stored](27-saving.md#where-it-is-on-the-computer). Ask the player to send it. `log-before.txt` is from the time before, in case they have started the game again.

If the player's computer has no sound, the game goes on in silence, and the log says why.

Previous: [Saving](27-saving.md) | Next: [Working in the editor](29-editor.md)
