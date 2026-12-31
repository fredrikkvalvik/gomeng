# Menus and windows

A menu is made of ordinary entities, with a few components that are made for this. The next sections explain them, and then you [make one](#try-it-a-menu-for-a-break).

## Buttons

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

## Placing things

A `Stack` places the children of its entity in a column or a row, with a `Gap` between them. Add a child, and the others make room.

An `Anchor` keeps an entity at a side of its parent, such as `top right` or `center`. An entity without a parent is placed on the screen, and stays there when the camera moves. `Offset` moves it from there.

You cannot drag what these two place. To change the order in a stack, drag the entities in the list.

## Panels and windows

A `Panel` is the background of a menu or a window. If it has a `Size` of 0 and 0, and there is a `Stack` on the same entity, it is as large as the stack.

Its `Image` can be tiny, such as 12 by 12 pixels. Only the middle is stretched to the size of the panel. The outer pixels, as many as `Edge` says, keep their size, so borders and corners stay sharp. Buttons work the same way.

To make the game darker behind a window, use two panels: one as large as the screen, in a colour you can see through, and the window as its child.

While a window is open, nothing behind it should react. That is what the component `Window` is for. As long as the entity is shown, keys and the mouse reach only it and its children. If several windows are open, the topmost gets everything. A `Window` does not pause the game; a script does that with [`ctx.SetSpeed(0)`](12-time.md#pausing-and-going-faster).

A window is **hidden** until it is needed. Every entity has the switch `Hidden`, below its position. It hides the children too, but their scripts keep running, so that the window can wait for the message that opens it:

```go
func (h *Help) Open(ctx script.Context, asked HelpAsked) { ctx.SetHidden(false) }
```

`HelpAsked` is a message of the game's own. The window can also [fade in](12-time.md#fading-and-colouring).

To work on a hidden window in the editor, switch `Hidden` off for a while.

A script changes a panel like [any other component](06-scripts-that-work-together.md#reading-and-changing-components). The size of a panel that is as large as its stack reads as 0 and 0. To know how much room something takes up, ask `entity.Covers()`. It returns the top left and the bottom right corner of what the entity shows, counted like its position.

## Using a menu with the keyboard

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

## One look for everything

Your buttons need not say what they look like. A `Theme` does that for them: a component with the images for panels and buttons, and the font, size and colour of text. It counts for its entity and everything below it. A theme in the [global scene](06-scripts-that-work-together.md#going-to-another-scene) counts for the whole game.

What a button, panel or text says about itself comes before the theme. So a single button can have an image of its own.

## Try it: a menu for a break

In [Coin Hunt](05-first-own-game.md), Escape stops the game and opens a menu.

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

The next chapter explains [`SetSpeed`](12-time.md#pausing-and-going-faster) and [`Animate`](12-time.md#changing-something-bit-by-bit).

2. In `main`, add an entity called `Pause`, and set its `Layer` to 20. Add the components **Anchor**, **Panel**, **Stack**, **Window**, **Menu**, **Realtime** and **Script: PauseMenu**. Set the `Size` of the panel to 0 and 0, and its `Color` to `#262b44`.
3. Right-click **Pause** in the list and choose **Add Child**. Call the new entity `Title`, and add a **Text** that says `Pause`.
4. Add another child to **Pause**, called `Resume`. Give it a **Button** with the `Size` 100 and 28, and a **Text** that says `Resume`.
5. Press Cmd+D to make a copy of that button. Set its `Name` and its `Text` to `Quit`. The panel grows to fit it.
6. Select **Pause**. Drag the two buttons from the list onto the fields `Resume` and `Quit` of the script. Switch on `Hidden`, and save.
7. Press **Play**, and then Escape in the game's window. Everything stands still, and you can choose a button with the mouse or the arrow keys. Escape also closes the menu.

## Try it: one more button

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

## Try it: a health bar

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

In a real game, something else takes the health away, and tells the bar with a [message](06-scripts-that-work-together.md#sending-messages). To use an image, set it on the panel: its borders stay sharp at any width.

Previous: [Choosing a look](10-look.md) | Next: [Time](12-time.md)
