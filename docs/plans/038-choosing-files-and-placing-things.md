# Plan 038: Choosing files and placing things

**Signed off** on 2026-12-29, with rule 16 added by the owner.

**Goal:** build a scene, in 2D, 3D or both, without typing a coordinate or a path.

## Choosing files

1. A game's files are in `assets`, in any folders. Nothing to set up.
2. One browser shows them, with folders, search and a filter: images, sheets, models, sounds, fonts, templates. Images have thumbnails, and sounds can be played. New files show up by themselves.
3. It is a panel in the editor. The button on a field that holds a file opens the same browser with only what fits. That works for components, scripts and data.
4. Paths can still be typed. A field whose file is missing says so.

## Adding

5. Drag an image, sheet or model from the browser into the picture. It lands under the pointer: in 3D on the ground, that is, at height 0. One undo takes it back.
6. **Add** puts the new thing in the middle of the view and selects it.
7. The view decides what a new thing becomes: 3D in the 3D world, 2D otherwise. A model cannot be dropped in a 2D view, and the editor says why.
8. Templates are in the browser, but can be placed only once placed ones stay linked (plan 039).

## Moving, turning and scaling in 3D

9. A click selects. Handles change the selected thing. Dragging anywhere else turns the view.
10. All handles show at once: one in the middle moves it level, three arrows move it along one axis, a ring turns it, and a box around it scales it. Corners keep the proportions, sides stretch one direction. For a `Shape`, the box changes its `Size`.
11. The axes are those of its parent, so an arrow changes one number.
12. Flat things in the 3D world, such as a sign's text, get the handles of 2D, in their own plane.
13. The arrow keys move the selected thing on the ground. With nothing selected they move the view.
14. One drag is one undo, and Escape takes it back.

## Snapping, in 2D and 3D

15. One switch, with a step for places. The editor remembers both for each game, on this computer.
16. Turning needs no switch: how far the pointer is from the middle decides, as in PrusaSlicer, which the owner likes. Far out it turns freely, closer in it snaps to small steps, and close to the middle to large ones, such as 90 degrees. The ring shows the zones. It is the same in 2D, where turning always stops at 15 degrees now.

## Steps

1. File fields and the browser as a picker.
2. The browser as a panel, dragging into the scene, and new things in view.
3. Handles to move and turn in 3D, and the arrow keys.
4. Handles to scale in 3D, and those of flat things.
5. Snapping.
6. The guide. Every rule tried in the real editor in `ferry`, a 2D game and a slanted scene.

## For the build

- One tag, such as `file:"model"`; the value stays a string. Kinds and endings of files in one place, shared with exports. Files that belong to a `.gltf` are hidden.
- The browser is one element, used in the panel and in the dialog, so the overhaul of the UI only moves it. The editor lists files itself, so picking works while the game does not compile.
- The game sends the planes and axes of the selected thing in `Placement`, and the editor calculates, as for tiles in 3D. One kind of grip for 2D and 3D. Grips convert only through `placedPicture`, so plan 037 does not touch them.
- `Placed` must mean "a Stack or Anchor places it", not "it is 3D".
- In an open template, new things go below its root. While the game is stopped, dropping is off.
- Measure the memory of thumbnails with 500 images.
- Decision about dragging in 3D (`decisions.md`, plan 036) and rule 8 of plan 037 change.

## Later

- 039, right after this one: templates placed in a scene, linked to the template.
- 037: camera controls.
- Placing on surfaces, dropping to the floor, locking, thumbnails of models.
- Not planned yet: several selected things, tilting with handles, renaming files in the editor.

## Outcome

Built on 2026-12-29 in five commits. The owner has tried it, and likes it. `mise run check:full` passes.

**Decided while building:**

- Turning stops at 90 degrees up to 0.35 of the radius, at 15 up to 0.8, at 5 up to 1.2, and further out at whole degrees or less. In 2D, the radius is the distance of the round handle, but at least 60 points.
- The step in 2D counts in units of the game, and starts as one unit, or 16 pixels without a unit. What is fixed to the screen moves by the same length. In 3D it starts as half a metre. Snapping is off at first.
- Only places snap. Sizes, scales and the settings of scripts do not.
- With snapping on, an arrow key goes to the next step, and with Shift ten steps further.
- An image that is dropped in 3D has its middle at height 0, so its lower half is below the ground, as in other engines. The green arrow lifts it.
- Table cells keep typed paths. The form beside the table has the button for files.
- Clicking a handle selects what is below it, as in 2D.

**Tried in the real editor**, driven by a program in a copy of the project:

- `ferry`: a rock dropped, moved with the middle handle, the red arrow and the keys, turned in two zones, one undo, and Escape during a drag. An image dropped in 3D. The handles of a sign.
- `quest`: a bell dropped with snapping.
- `looks`, the slanted scene: a button dropped, dragged and moved with the keys, with and without snapping.

**Measured:** looking at all of 500 images of 844 by 1024 pixels in the browser takes the editor from 222 to 435 MB.

**Only in unit tests:** stretching in 3D, dragging the handles of flat things, and what is refused when dropped. **Not tested:** how sounds are heard, a real trackpad, and a person doing any of it.
