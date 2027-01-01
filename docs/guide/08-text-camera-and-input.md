# Text, the camera and the mouse

This chapter is about what the player sees, and how the game notices what the player does. The exercises go on with [Coin Hunt](05-first-own-game.md).

## Showing text

A `Text` component shows words. Its `Size` is in pixels, and its `Color` is written as on web pages: `#ff0000` is red. You can also click the small box in front of it, and [pick a color](12-time.md#picking-a-color). `Align` is `left`, `center` or `right`, and says which part of the text is at the entity's position. If you set a `Width`, longer lines wrap onto the next. To use a font of your own, put the TTF file in `assets` and its path in `Font`.

A script changes the text of its entity with `SetText`:

```go
ctx.SetText(fmt.Sprintf("Gold: %d", changed.Gold))
```

## What is on top

Every entity has a **layer**, a whole number. Higher layers are drawn on top of lower ones. Within a layer, the last in the list is on top. A layer is added to the one of the parent, so what is printed on a card comes along when the card is raised.

## Further down is in front

In a scene that is seen from above at a slant, a hero below a tree stands in front of it, and one above it is behind it. Give the entity that they are children of the component `DepthSort`. Everything that moves with it is then drawn by how far down the screen it is.

- Often, that entity is the map with the ground. The ground itself is drawn first, below everything that stands on it.
- What counts is the position of each child of that entity. What moves with a child, such as the sword of a hero, stays together with it.
- A map among the children is sorted row by row, or by its diagonals in an [isometric scene](16-isometric.md). So a hero can walk between two rows of trees.
- Layers still count first. Leave the layers of everything that is to be sorted at 0, and use a higher one for something that is always on top, such as a speech bubble.

The position of a sprite is in its middle. If you have figures of different heights, sort them by their feet: set `origin = "bottom"` in their [sheet](14-images-that-move.md#a-sheet-and-its-animations), and the lower edge of the image is at the position.

## The camera

Without a camera, you see the scene from its top left corner. If an entity has a `Camera` component, the screen centers on that entity instead. Move it, and you look at another part of the scene. Set its `Zoom` to 2, and everything is twice as large.

Cards and buttons should stay put when the camera moves. For that, give them the component `Fixed`. It also counts for everything that has them as a parent. Positions then start at the top left corner of the screen, and are in its pixels.

A script can move the camera like any other entity. `view.Shown(ctx)` says what it shows: `Center` and `Size` are in units, and `Pixel` is how large one pixel of a [small screen](10-look.md#a-small-screen) is, or 0 if the game has none.

The package `camera` has the usual calculations.

| Function | What it returns |
|---|---|
| `Follow(from, to, haste, dt)` | A place on the way to another: far away it goes fast, and close by slowly |
| `Keep(at, view, area)` | The closest place from which nothing outside of the area can be seen |
| `AreaOf(tiles)` | The area of a [map](15-maps.md) that is seen straight from above |
| `Snap(at, view)` | The closest place on a whole pixel of a [small screen](10-look.md#a-small-screen), so that nothing trembles |

This moves a camera to the place `at`, but never past the edge of a map. `tiles` is the [map](15-maps.md#reading-and-changing-a-map):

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

## From one place to another

The position of an entity counts from its parent, or from the corner of the screen if it is `Fixed`. To compare two that do not count from the same place, let the package `view` convert one:

```go
at, ok := view.Convert(ctx, dragged.Position, ctx.Ref(), marker.Ref())
```

This takes a position as the script's own entity has it, and returns it as `marker` would have it. If you give `at` to `marker.SetPosition`, the marker is where the pointer is. In `examples/defense`, a card is `Fixed` and the towers are on the map, so this is how a card finds out where it was dropped.

`ok` is false if there is no answer, for example because one of the two entities is gone.

## Reacting to the mouse

An entity reacts to the mouse if it has an `Area` component. Leave its `Size` at 0 and 0, and it is as large as what the entity shows.

What the user does arrives as messages, which scripts handle like [any other](06-scripts-that-work-together.md#sending-messages):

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

## Reacting to the keyboard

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

While a [window](11-menus.md#panels-and-windows) is open, only its own scripts hear about keys. In a [menu](11-menus.md#using-a-menu-with-the-keyboard), the keys that move between the buttons and press them belong to the menu.

**The names of keys.** Letters are `A` to `Z`, digits `Digit0` to `Digit9`, and others are `Space`, `Enter`, `Escape`, `Tab`, `Shift`, `ArrowLeft` and so on. Capital letters matter. A key is named by its place on an American keyboard, so W, A, S and D are next to each other for everyone. The buttons of the mouse are keys too: `MouseLeft`, `MouseRight` and `MouseMiddle`.

A script can also ask for a certain key: `input.KeyHeld(ctx, script.KeyShift)`, and `pressed.Key` in the message. Every key has such a name in the package `script`: `KeyC` for C, `KeyDigit1` for the digit 1, and `KeyLeft` for the left arrow. If `KeyHeld` gets a name that no key has, the script stops.

## Try it: another key to fly

1. Run `mise run editor bird`, and click **Play**. Space, the up arrow and the left button of the mouse make the bird fly.
2. In the editor, click the arrow above the list of entities, and then **actions** under **Data**.
3. Click the row **flap**. In the panel on the right, change **Inputs** to `Space, ArrowUp, MouseLeft, J`, and press Enter.
4. Go back to the game, and press J.

## Asking where the mouse is

`input.Pointer(ctx)` says where the mouse is, at any time and without an `Area`:

- **`Position`** counts from the same place as `ctx.Position()`, so you can compare the two.
- **`Inside`** says if the mouse is on the game's screen.
- **`Over`** refers to the entity whose `Area` or `Button` the mouse is on. `Over.IsSet()` is false if there is none.

The [buttons of the mouse](#reacting-to-the-keyboard) can be in an action, and `script.MouseLeft`, `script.MouseRight` and `script.MouseMiddle` work with `input.KeyHeld` and `pressed.Key`. When the player turns the wheel, scripts get the message `Scrolled`; its `Move.Y` is above 0 for down.

A click on a `Button` is no action: with `MouseLeft` for `shoot`, clicking **Pause** does not shoot. `KeyHeld` and `pressed.Key` tell you about every click, so look at `Over` first if you use those.

`view.At(ctx, position)` returns everything that can be seen or touched at a position, the topmost first.

## Try it: a tower that you aim

This goes on with the [enemies](06-scripts-that-work-together.md) in Coin Hunt.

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

## Try it: a button that counts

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

Previous: [A larger game](07-larger-games.md) | Next: [Moving, aiming and luck](09-moving-and-luck.md)
