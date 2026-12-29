# Plan 037: Looking around in the editor

**Goal:** somebody who opens the editor for the first time finds out how to zoom and move, in 2D and in 3D, without reading the guide.

**Signed off** on 2026-12-29. A fresh agent reviewed the draft.

**Problem now:** nothing on the screen says how to look around. A 2D scene and the sheet editor cannot zoom. The picture is a thin strip in a tall panel. In 3D the view starts over with every scene, and in 2D it wrongly carries over.

## Rules

On the picture:

1. In the lower right corner: `-`, the zoom in percent, `+`, and a button that shows everything. In 3D, a house instead of the percentage: it goes back to the start.
2. Tooltips name the gesture and the key. One line on the picture says how, for a few seconds, the first two times the editor is used.
3. A switch **2D | 3D** in scenes that have both. Both can be zoomed and moved, so a HUD over a 3D world can be edited up close. It replaces the button with the photo camera.
4. The picture fills its panel. In 2D, a line shows the edge of the game's screen, and what is outside is darker.

Gestures and keys, the same everywhere:

5. Pinch, wheel, or two fingers with Command zoom: around the pointer in 2D, towards the middle in 3D.
6. Two fingers move the picture. So does dragging with Space held, also while painting tiles.
7. A drag does what it does today: in 2D it moves things, in 3D it turns.
8. `+` and `-` zoom, F shows what is selected, Shift+F shows everything. F also works from the list of entities. Cmd+0 fits the game's screen. The arrow keys stay as they are: they move the selection, and in 3D the view if nothing is selected.

What it means:

9. The percentage is pixels of the display for each pixel of the game's screen, from 5% to 6400%. The game draws at that size, so everything stays sharp.
10. "Everything" is what the scene shows, with the game's screen, without what is hidden.
11. In 3D, zooming never stops: close to the middle, the middle moves ahead too.
12. The editor remembers the view of each scene and template while it is open, also when a template changes and the game starts over.
13. The sheet editor uses the same view, with the same buttons and gestures. Previews keep framing themselves.

## Steps

1. The game draws any part of a scene at any size, with the code that previews already use for that. One message says which part, and replaces the pan and the implicit fitting.
2. One kind of view in the editor, with its gestures and buttons, first for 2D scenes. Selecting, handles, gizmos, snapping, dropping files and templates, and painting follow it.
3. The same for 3D, the switch, and a view for each scene.
4. The sheet editor.
5. The guide. Every rule tried in the real editor, in a small and a large window, with a large map at 5% measured. Then the owner tries it on a touchpad.

**Later:** an axis widget to look from the front, the side and above, views without perspective, and placing the game's camera where the editor looks.

**Not possible without changing the UI library:** dragging with the middle or right mouse button. FluidUI tells a surface about the left button only: a right press goes to menus, a right drag to panels of its own, and the middle button to nothing. Right clicks work.

## Outcome

Built on 2026-12-29. Steps 2 to 4 became one commit, because all views share the code.

Tried in the real editor with `quest` and `ferry`, in a narrow and a wider window: the buttons, the hint, wheel, Command with two fingers, Space with a drag, F, moving a thing while zoomed in, the switch, a view for each scene, and a sheet at 2656%. Pinching can only be tried by hand.

- F in the list of entities also went to the first name with an F, because the letter comes as text too. The scene now has the focus until the key is up.
- FluidUI blurs images that it enlarges. So the sheet editor enlarges the part that is seen itself.
- A map of 300 by 300 tiles, all of it in the picture at 5%, takes 34 ms to draw, and one of 600 by 600 takes 135 ms. At 100% both take 6 ms.
- "Everything" in `ferry` includes its sea, so the islands are small there.
- The hint first stayed until the user zoomed. The owner found that it should be told only once or twice, so it now goes away by itself.
