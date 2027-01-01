# In-game UI and input

## In-game UI

Panels and buttons are entities like any other. Nothing but the parts below knows about UI.

- `game.arrange` in `layout.go` works out what every `Stack` and `Anchor` does, and writes it to the positions of the entities. Drawing, clicking, scripts and outlines then need no special case. It runs before drawing and pointing and at the end of a step, but does nothing unless `game.arranged` is false. Whatever changes how large an entity is, or if it is there, must set that to false: edits, new and removed entities, and the setters in `context.go`.
- It then does all of the layout again. 300 entities, with finding what is under the pointer, take 0.24 ms (`BenchmarkUI300`).
- Positions are rounded in `arranger.put`, to whole pixels from the corner of the parent. Its middle is between two pixels if its size is odd.
- `Entity.PlacedBy` says if a position is decided by one of these two. An edit or a script that moves such an entity is refused.
- The size of an entity in a layout is what its own components cover, without its children. A `Stack` counts, so stacks work inside each other.
- `frame.go`: a `frameVisual` draws an image in nine parts. A plain color with a border is such an image too, of 3 by 3 pixels. These are kept, up to `mostPlainFrames`, because scripts can now ask for any color.
- `buttonVisual` picks the look of a button from `game.pointer` and `game.focus`, so nothing about it is stored. A selected button without an image for that gets an outline, `frameVisual.mark`. `game.press` sends `Pressed` to the closest entity upwards with a script that handles it.
- `game.theme` finds the closest `Theme` that says what is asked for: upwards along the parents, then in the global scene.

## The mouse

`pointer.go` takes three steps, so that another device can replace the first:

1. `readMouse` takes the mouse from `window.Now`, and says where the pointer is on the game's screen and what the button does.
2. `target` finds who gets it. `topmost` walks from the entity on top down, and asks for the `shape`s in which each is touched. The first that contains the point takes the event, also if none of its scripts handles it, so nothing behind it hears of it. `Area` and `Button` have such shapes. To add another, return it from `touched`.
3. `point` compares that with the last update and tells the scripts, with positions relative to the parent of the one that is told.

After 4 pixels a press becomes a drag, but only on an entity with a script that handles drags; `Host.Handles` knows. From then on, the dragged entity gets everything, and `target` skips it and what moves with it to see what is below.

An open `Window` leaves out everything that is not in it, and ends a drag that began behind it.

Scripts can also ask, with `packages/input` and the part `script.Input`. `game.pointerFor` says where the pointer is as an entity sees it, and `view.At`, by the part `script.Screen`, goes through `game.under`, which is also what `topmost` uses. Behind an open `Window`, `Over` is empty and no button is held.

The editor's scene panel uses `At` instead: what can be seen comes first there, and an `Area` only where there is nothing else, so that one as large as the screen is not in the way.

## The keyboard

`window.Now` has the keys, and the buttons and wheel of the mouse, and `game.typed` tells the scripts, so tests can type too. A press is a `KeyPressed` message to every script that handles it, posted without an entity; while a `Window` is open, it is posted to each entity in the window instead. It is a message because those arrive once at any speed, and in a pause. `Scrolled` takes the same way, `game.tellIn`. All keys are constants in `keyboard.go` of `api`, and its list `keys` is what the data is checked against. `engine/script` passes the constants on to scripts. `input.go` of `window` has raylib's number for each, and a test compares it with the list.

`actions.go` has what the user does by its meaning. The table `actions` belongs to the engine, like `sheets`: `game.useData` gets the data whenever it changes, and makes an `api.Actions` of it, which begins with the six actions that every game has. Only those have names in code, such as `script.ActionLeft`: the engine brings them, so they are always there. A script gets any other from an `ActionRef` in a field. An empty one has no keys. `Held` of `script.Input` asks `game.holds` for each key of an action, and `packages/input` makes `Axis` and `Direction` of that, so windows count for them too. A `KeyPressed` has an unexported pointer to the actions, which `Is` asks. One without it is no action: a script has made it, it was saved, or it was a click on a `Button`. `focus.clicked` remembers those clicks for `Held`. An `Area` does not stop an action, because it can be as large as the map.

## Windows and menus

`focus.go` decides who gets the input. `game.focus` has the open `Window`, the `Menu` in use and the button selected in each menu that is shown.

- `refocus` finds the topmost `Window` and `Menu` again. It runs before the input and at the end of a step, because scripts may have shown, hidden or removed something.
- `typed` first gives a key to `steer`, which moves between the buttons or presses one. The arrows, Enter and Tab always do that, and the keys of the actions do too. If a key moves and confirms, it moves. What it does not use goes to the scripts. All keys of one update go to the window that was open when it began, so a key pressed with the one that closes a window cannot reach what is behind.
- `focus.taken` remembers the keys that went down while a window was open. `game.holds`, behind `KeyHeld`, says they are not held for anybody outside of that window until they are pressed again.
- `beside` finds the next button by the areas on the screen: the closest in that direction, with what is off to the side counting double. If there is none, it goes on at the other end.
- The pointer selects a button only when it moves or presses, so a mouse that lies still does not work against the keys.
- Nothing of this is saved. After a reload, a rebuild or a load the first button is selected again, and scripts get a new `Selected`.

`game.begin` runs at the start of every update and right after the scene has changed. It starts new scripts and delivers their messages, so `Start` has run before a scene is drawn or gets keys. Of what the scripts ask for, only removing entities is done at once; the rest waits for the end of the step. An editor that is paused does not step, so it runs no scripts.

Previous: [Sound](13-sound.md) | Next: [The editor connection](15-editor-connection.md)
