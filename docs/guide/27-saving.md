# Saving

## What keeps what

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
- **What you try an entry on in the editor**, such as the enemy next to a tower, is not part of the game. `script.Remember` keeps it for as long as the [workbench](25-workbenches.md) is open.

**The editor writes the same files.** What the game stores when you play it in the editor is there when you start it outside, and the other way round. So a record from testing counts as yours.

## Try it: a chest that stays open

A scene starts from the beginning each time, with all its chests closed. So something in the global scene has to know which ones were opened. The reference to an entity that you have placed in a scene is the same each time the scene starts, so that is what it writes down.

This goes on with the enemies and the [gold](06-scripts-that-work-together.md#going-to-another-scene) of Coin Hunt. Create `scripts/chest.go`:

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
2. In the scene `main`, add an entity called `Chest` in a free corner. Give it a **Sprite** with the `Image` `player.png`, an [**Area**](08-text-camera-and-input.md#reacting-to-the-mouse) and **Script: Chest**. Save.
3. Click **Play**, and click the chest in the game's window. You have five gold more, and the chest turns dark.
4. Beat all enemies, and `main` starts over with the next wave. The chest is still dark, and gives nothing.

The diary is in the global scene, and `SaveState` returns what is in it, so it also stays when you change a script.

## A record

The package `saves` keeps values until the next time the game is started. `Store` keeps one under a name, and `Recall` reads it. This is for a record:

```go
most := 0
saves.Recall(ctx, "most-turns", &most)
if turn > most {
	saves.Store(ctx, "most-turns", turn)
}
```

`Recall` returns `false` and changes nothing if there is no such value. `saves.Delete` removes one. A name can have the letters a to z, digits, `-` and `_`. With any other name, the script stops.

## A saved game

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

## Try it: gold for another day

In Coin Hunt, the [bank](06-scripts-that-work-together.md#going-to-another-scene) has the gold. Let it keep the gold as well. In `scripts/gold.go`:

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

## Where it is on the computer

All of this is in a folder on the player's computer. Its name is `playerFolder` in `game.toml`. A game that you make with Gomeng has one already, such as `coin-hunt-k3f9`. Do not change it once somebody plays the game.

On a Mac, the files are then in `~/Library/Application Support/coin-hunt-k3f9`, and on Linux in `~/.config/coin-hunt-k3f9`. How loud the player wants the game, set with `sound.SetVolume`, is remembered there too. On Windows, look in `%AppData%\coin-hunt-k3f9`.

Previous: [Try it: draw a map](26-draw-a-map.md) | Next: [Testing and exporting](28-testing-and-exporting.md)
