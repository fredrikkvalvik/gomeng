# Plan 018: Bars, cameras and other small gaps

**Goal:** close the gaps the proof games worked around, where a script or package cannot do it alone. No new systems.

## Steps

1. **`Panel` and `Music` from scripts,** in the way `Sprite` works: `Panel()` gives a copy and `SetPanel(p)` changes it, and the same for `Music()` and `SetMusic(m)`. Both types move to `engine/api`.
   - A health bar is a panel in a panel, anchored left, whose width the script sets.
   - `SetPanel` checks the image and colors, refuses negative sizes, and does no layout if nothing changed. `Panel()` returns 0 and 0 for a panel that is as large as its stack.
   - New music fades over from the old.
2. **What the camera shows:** `ctx.View()` returns the centre and size of what is visible, in units, and the size of a screen pixel, which is only for placing the camera exactly.
3. **`packages/camera`,** optional and only functions: `Follow` moves smoothly towards a place, `Keep` stays inside the map, `Snap` puts the camera on a whole pixel. Whoever uses `Follow` with `Snap` must keep the exact place, or it stops too early.
4. **Positions between entities:** `ctx.Convert(position, from, to)` turns a position as one entity has it into one as another has it, also between the screen and the world. It returns false if there is no answer, such as with a scale of 0.
5. **Cancelling a timer:** `ctx.Cancel(NoticeOver{})` forgets every message of that type that the script waits for, also one that is due in the same update.
6. **The games,** each in its own commit: `quest` (bars, music, camera, timers), `swarm` (bars, camera, blades), `climb` (camera), `cards` (camera), `defense` (health bars, dropping cards, its hint, and a camera). They look and play as before. Where a new part does not fit, the game keeps its own and the outcome says why.
7. **Tests and docs,** in both modes. The guide gets a health bar to build, and parts on the camera and positions.

## Not included

Camera shake, zooming from a script, fades between scenes, drawing by height, scrolling lists and gamepad.

## How the owner verifies

1. Build the health bar from the guide.
2. Play the five games. Bars, camera and music are as before.
3. In `defense`, move the camera a little in the editor, then play and drop a card. It lands where the pointer is.
4. In `defense`, drop two cards where they are not allowed, shortly after each other. The second hint stays for its full time.

## Good to know

`quest` and `defense` get new IDs, because old saves contain the old bars. The old files stay, but both games start over, and `defense` forgets its best result.

A fresh agent reviewed the draft. It found that `defense` had no camera to move, that an empty ID mixed up the screen and the scene, and that a cancelled timer could still arrive.

## Outcome

In progress.
