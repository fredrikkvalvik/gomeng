# Plan 011: See and touch (milestone 6, part 2 of 5)

**Goal:** a hand of cards at the bottom of the screen. Point at a card and it rises, drag it onto a field to play it, and text shows what it costs and the energy you have left. The map behind the cards can be moved around.

## 1. Try the risky part first
- Mouse events come from compiled engine code, but should reach scripts as typed messages, like everything else. Until now, messages have only gone from script to script. I try this in both modes first, and show you if it has to look different from section 5.

## 2. Text
- A new component, `Text`: the text, size, colour (`#ffcc00`), alignment, and a font file. Without a font file it uses one that comes with the engine.
- The game's window draws at the screen's real resolution, so text is sharp there too.

## 3. Draw order
- Each entity gets a `Layer`, a whole number, 0 by default. Higher layers are on top, and children add theirs to their parent's. Within a layer, the order in the list counts, as today.
- This also applies across the global scene, so it can show gold on top of everything.

## 4. Camera
- A `Camera` component on an entity: the screen centres on that entity, with a `Zoom`. Scripts move it like any other entity. Without a camera, everything looks as it does today.
- A `Fixed` component keeps an entity and its children in place on the screen, for cards, gold and buttons.
- The scene panel shows what the camera sees. Clicking and dragging there keep working, also when it is moved or zoomed.

## 5. Click, hover and drag
- An `Area` component makes an entity react to the mouse. It covers what the entity shows, or a size you set. Anything without an area lets the mouse through, so text on a card is not in the way.
- **One place decides who gets input.** Once per update, before the scripts run, the engine walks from the topmost entity down, in exactly the order they are drawn, and stops at the first area under the pointer. Only that entity gets the event.
- **`Area` is the component that checks and takes.** The walk asks each area "is this point yours?", and the first that says yes takes the event. Scripts never check positions or claim a click themselves, they only hear about it. The check sits behind one small interface in the engine, so other shapes, such as a circle, can be added without changing the walk.
- **An area blocks what is behind it**, even if no script on it handles the event. A click in a window therefore never reaches something hidden behind it. A window that should block the whole screen gets an area of that size.
- During a drag, the dragged entity keeps getting the events, wherever the pointer is. The walk then skips it and its children, to find what is under it.
- **Ready for a controller:** reading the device, finding the target and telling the scripts are three separate steps. A controller can later pick the target by moving a focus instead of a pointer, and scripts get the same `Clicked`. This part builds only the mouse.
- Scripts handle it like other messages: `script.On(c.Lift)`, with a method that takes `script.PointerEntered`. The others are `PointerLeft`, `Clicked`, `DragStarted`, `Dragged` and `DragEnded`.
- `DragEnded` says which area it was dropped on, and that one gets `Dropped` with the ID of what landed there. The script decides what happens: the engine doesn't move anything by itself.
- A press becomes a drag after a few pixels, so a shaky click is still a click.

## 6. More for scripts
- Read and set `Rotation`, `Scale`, `Layer` and `Text` of an entity, next to `Position`.
- Spawn an entity as a child of another, which cards in a hand need. This removes a limit from part 1.

## 7. Example, tests and docs
- A new example, `examples/cards`, does what the goal says. `waves` shows its gold as text.
- Fast tests, the same in both modes, simulate the pointer: overlapping areas, a window that blocks what is behind it, layers, a moved and zoomed camera, dropping, and a card that disappears while it is dragged. I check the drawing in the real window.
- The guide gets a chapter on text, the camera and the mouse. The working docs follow the code.

## Not included
Ready-made buttons and panels (part 3), smooth movement (part 4: cards jump into place for now), keyboard, gamepad and touch, text in several styles, and zooming the scene panel itself.

## How you verify
1. Run `mise run editor cards` and press Play. Point at cards, drag one onto the field, and drop one elsewhere: it goes back.
2. Drag the map: it moves, and the cards stay.
3. Change the text, colour and layer of something in the editor.
4. While it plays, change how far a card rises in its script, and point at a card again.

## Decided at sign-off

- An entity needs an `Area` to react to the mouse, so the editor shows what is clickable.
- Keyboard input waits for a later part.
- Owner's comments, worked into section 5: one system resolves who gets input, in order, so that nothing behind a window gets a click. Checking and taking is the job of a component. It should be possible to add a controller later.

## Outcome

Built 2026-12-27. The owner was happy with it.

**The risky part.** Messages from compiled code reach typed handlers in interpreted scripts without any change to section 5. Their types are in `engine/api`.

**Differs from the plan**
- Only an entity whose script handles drags can be dragged. On others, such as a button, a click counts even if the pointer moved a little further.
- Added `Child(name)`, because the name and cost of a card are entities of their own and scripts need to reach them.
- `Dragged` also says what is below, so that a field can light up later.
- The coins in `waves` are gone: its gold is one line of text.

**Checked.** Tests play a turn of `cards` with a simulated pointer in both modes. In the real editor, with simulated input: selecting text, dragging a field through a camera that has moved and zooms, and changing a script while playing. The game's own window was captured: text is sharp at the display's resolution. Its cursor position matched that of macOS, and a card rose under the real pointer. Clicking and dragging with a real mouse in that window is left for the owner's test, and so are Linux and Windows.
