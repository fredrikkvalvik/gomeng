# 009: Visual editing

**Goal:** see the scene in the editor, click an entity to select it and drag it to move it.

1. **Prototype, thrown away afterwards.** A hidden game sends its picture to a FluidUI panel. Measure how long `ReadPixels` holds up the game, the delay from drag to picture, and smoothness, at 800×600 and at double resolution. Good enough: dragging feels immediate at 30 frames a second or more, and the game keeps its 60 updates a second. The owner sees the numbers before the rest is built. If it falls short, the fallback is dragging in the game's own window.
2. **Scene panel.** Between the entity list and the inspector, scaled to fit. While paused, the game sends a new picture only when something changes. If the game stops, the last picture stays, greyed out.
3. **Play opens the game's own window.** It appears on Play and hides on Pause or Stop. The panel stays for editing.
4. **Select and drag.** A click selects the topmost sprite under the pointer; empty space selects nothing. Dragging moves the entity, also under a rotated or scaled parent. Escape cancels. Arrow keys move by 1 pixel, or by 10 with Shift. One drag is one undo step. The game draws the outline, and a small marker for a selected entity without an image. Release builds contain none of this.
5. **Tests and docs.** Fast tests for hit testing, dragging under parents, undo and refused moves. The drawing is checked in the real window. The guide and the working docs are updated.

**Not included:** zooming and panning, rotate and scale handles, grid snapping, tilemaps and an image picker. Entities outside the game's screen can still be moved by typing.

**The owner verifies:** click and drag Square, undo it with one Cmd+Z, drag a child of a rotated parent, then save and check the file.

## The plan after the prototype

Signed off on 2026-12-27, with the owner's comments worked in. Where it differs from the above, this counts.

### 1. Show and hide the game's window
- First, because it is the one part I haven't tried: the window appears on Play and hides on Pause and Stop, while the game keeps running.
- Closing the window while playing pauses and hides it, instead of ending the game. Otherwise the panel would lose its picture.
- If hiding doesn't work well, I stop and come back to you with options.

### 2. One place per visible component
- The engine gets one description for each kind of component you can see: how it is drawn, and what area it covers.
- Drawing, clicking and the outline all use it. `Sprite` is the first; text and tilemaps can join later without changes to the editor.

### 3. Scene panel
- Between the entity list and the inspector, scaled to fit, with widths you can drag. The editor's window starts larger to make room.
- While paused, a new picture is sent only when something changes. While playing, the panel keeps following the game.
- A slow editor never holds up the game: pictures it has no time for are skipped.
- If the game stops, the last picture stays, greyed out.

#### At any size
- The game draws the picture at exactly the panel's size in real pixels, so it is sharp on every screen and never larger than what you see. The game's own resolution doesn't matter.
- The game always keeps its 60 updates a second. If a picture is too large to keep up with, only the panel gets fewer pictures.
- I measure up to a full 4K panel, and scenes with 100, 1,000 and 10,000 sprites. The aim is 60 pictures a second, and never under 30.
- If that falls short, I try in this order: a lower resolution only while something moves, sprites outside the view left out, and shared memory in place of TCP. Each only if the numbers call for it.

### 4. Select and drag
- A click selects the topmost sprite; empty space selects nothing. The game works out what was hit.
- Dragging also works under a rotated or scaled parent. Escape cancels.
- Arrow keys move by 1 pixel, or by 10 with Shift.
- One drag is one undo step, and moves go through the normal edits, so saving and refused edits work as now.
- The editor draws the outline on top of the picture, and a marker for a selected entity without an image. Handles for moving, rotating and scaling can later be added the same way, in the editor only.
- The protocol stays small. It gains three things: the picture, "what is at this point?", and where the selected entity is on the screen. Dragging, and handles later, use the edits that exist already.
- While playing, you can select but not drag, because scripts would move the entity right back.

### 5. Tests and docs
- Fast tests: what a click hits, dragging under parents, undo, cancelling, and skipped pictures.
- I check the drawing and the dragging in the real window, and measure again with the real game, at the sizes in section 3.
- The guide and the working docs are updated. I commit after each step.

### Not included
Zooming and panning, rotate and scale handles, grid snapping, tilemaps, an image picker, tools of a component's own, and testing on Linux and Windows.

### How you verify
1. Run `mise run editor`: one window opens, with the scene in the middle.
2. Click and drag **Square**, then undo it with one Cmd+Z.
3. Rotate **Square**, add a child with an image, and drag the child: it follows the pointer.
4. Press Play: the game's window appears. Press Pause: it hides.
5. Save, and check the file: only your moves are in it.

## Outcome

Built 2026-12-27, waiting for the owner's review. Added after sign-off, from a question by the owner: every kind of component that can be seen gets one place in the engine that says how it is drawn and what area it covers. Drawing, clicking and the outline all use it. `Sprite` is the first.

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

**The real game, 2026-12-27.** A playing game with an editor, on the same machine. The game kept its 60 updates a second in every case.

| Panel | Sprites | Pictures a second at first | After the two changes below |
|---|---|---|---|
| 1600×900 | 100 | 120 | not measured again |
| 1600×900 | 10,000 | 80 | not measured again |
| 3840×2160 | 100 | 50 | 60 |
| 3840×2160 | 1,000 | 47 | 60 |
| 3840×2160 | 10,000 | 35 | 60 |

- The game now sends at most one picture per update, not one per frame of the screen.
- While something moves, a picture has at most 2560×1440 pixels. A full one follows when it is still. This was the first remedy on the plan's list; the others were not needed.
- In the editor's real window, dragging in a scene of 10,000 entities kept up with the mouse.
- Closing the game's window by hand is not tried: simulated input cannot reach it.
