# 009: Visual editing

**Goal:** see the scene in the editor, click an entity to select it and drag it to move it.

1. **Prototype, thrown away afterwards.** A hidden game sends its picture to a FluidUI panel. Measure how long `ReadPixels` holds up the game, the delay from drag to picture, and smoothness, at 800×600 and at double resolution. Good enough: dragging feels immediate at 30 frames a second or more, and the game keeps its 60 updates a second. The owner sees the numbers before the rest is built. If it falls short, the fallback is dragging in the game's own window.
2. **Scene panel.** Between the entity list and the inspector, scaled to fit. While paused, the game sends a new picture only when something changes. If the game stops, the last picture stays, greyed out.
3. **Play opens the game's own window.** It appears on Play and hides on Pause or Stop. The panel stays for editing.
4. **Select and drag.** A click selects the topmost sprite under the pointer; empty space selects nothing. Dragging moves the entity, also under a rotated or scaled parent. Escape cancels. Arrow keys move by 1 pixel, or by 10 with Shift. One drag is one undo step. The game draws the outline, and a small marker for a selected entity without an image. Release builds contain none of this.
5. **Tests and docs.** Fast tests for hit testing, dragging under parents, undo and refused moves. The drawing is checked in the real window. The guide and the working docs are updated.

**Not included:** zooming and panning, rotate and scale handles, grid snapping, tilemaps and an image picker. Entities outside the game's screen can still be moved by typing.

**The owner verifies:** click and drag Square, undo it with one Cmd+Z, drag a child of a rotated parent, then save and check the file.

## Outcome

In progress. Added after sign-off, from a question by the owner: every kind of component that can be seen gets one place in the engine that says how it is drawn and what area it covers. Drawing, clicking and the outline all use it. `Sprite` is the first.

**Prototype, 2026-12-27, on an M1 Max.** Good enough by a wide margin. A hidden game drew a new picture for every drag, for 10 seconds:

| | 800×600 | 1600×1200 |
|---|---|---|
| `ReadPixels`, typical and 95th percentile | 2.1 and 6.9 ms | 2.7 and 3.5 ms |
| From drag to picture, typical and 95th percentile | 12 and 21 ms | 16 and 16 ms |
| Pictures a second | 58 | 60 |
| Updates a second of the game | 59, startup included | 60 |

- A new `fluidui.Bitmap` for every picture does not work: FluidUI keeps them all, 4.3 GB after 10 seconds. `Renderer.NewVideoPresenter` and `DrawVideoFrame` are public, reuse one texture, and need no copy. With them the panel stays near 230 MB.
- `SetWindowVisible(false)` before the start keeps the game's window hidden, and it draws at full speed.
- Not tried: Linux and Windows, and showing and hiding the window while the game runs.
