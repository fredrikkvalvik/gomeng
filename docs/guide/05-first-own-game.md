# Your first own game

This chapter makes a small game from nothing: the player collects coins. In the end you have a file that you can give to somebody.

Many of the later chapters add something to this game. They need only its player, so to begin with one of those, just [make the game](#make-it).

## Make it

You can make a game in the terminal, as in [Try it](01-install.md#try-it), or in the editor:

1. Open the editor with `gomeng edit`. Outside of a game, it opens the last one that you had open. Choose **File > New Project…**.
2. Type `Coin Hunt`. The line below shows the folder that it will get. Click **Choose…** to put it somewhere else.
3. Click **Create**. Getting the engine takes a moment, the first time longer. Then the game opens.
4. Click **Play**, and move the square with the arrow keys. Click **Stop**.

You also find it under **File > Open Recent**.

The folder has the parts from [What a game looks like](02-what-a-game-is.md#what-a-game-looks-like), and these:

| File | What is in it |
|---|---|
| `main_test.go` | A [test](28-testing-and-exporting.md#testing-a-game) that plays the game |
| `data/actions.toml` | Which [keys](08-text-camera-and-input.md#reacting-to-the-keyboard) do what |
| `go.mod`, `go.sum` | Which version of the engine the game uses |
| `mise.toml` | For those who use [mise](https://mise.jdx.dev): the version of Go, and the tasks `dev`, `test` and `export`, which are `gomeng run`, `gomeng test` and `gomeng export` |

Look into its [settings](03-first-script.md#the-settings-of-a-game): they have more choices, such as a small screen for pixel art.

## Add a coin

A coin needs an image and a script.

1. Put a small PNG image in the folder `assets`, and call it `coin.png`. If you have none, copy `player.png`.
2. In the editor, drag `coin.png` from the panel below the scene to a place next to the player. Set the `Name` of the new entity to `Coin`, and its `Scale` to 0.5 and 0.5.
3. Click **Add component** and choose **New Script…**, the last one at the bottom. Type `Coin` and press Enter. The entity gets a new script, and its file `scripts/coin.go` opens in your code editor. The first time, Gomeng [asks for the command](29-editor.md#opening-scripts) that opens it.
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

## Give it to somebody

Choose **File > Export…**, or run `gomeng export` in the folder of the game. The folder `build` then has a file for Windows and one for Linux. [Giving the game to players](28-testing-and-exporting.md#giving-the-game-to-players) has the details.

## Get a newer engine

A new game gets the engine that belongs to your `gomeng`, and keeps it until you say otherwise. To get a newer one, install the program again, and then run `gomeng update` in the folder of the game:

```sh
go install github.com/fredrikkvalvik/gomeng/cmd/gomeng@main
gomeng update
gomeng test
```

The last command shows whether the game still works. `gomeng update` never gives a game an older engine than it has.

The program and the engine of a game talk to each other, so they have to fit. If they do not, `gomeng edit` and `gomeng export` say so, and what to do. The examples in the folder of Gomeng always have the engine that is in there too, so there is nothing to update.

Previous: [Settings and overlays](04-settings-and-overlays.md) | Next: [Scripts that work together](06-scripts-that-work-together.md)
