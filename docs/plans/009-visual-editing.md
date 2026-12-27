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

In progress.
