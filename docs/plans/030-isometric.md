# Plan 030: Isometric

**Goal:** a scene can look isometric, or have another slanted view, while its scripts, walls and paths go on working on a square grid. The view belongs to the scene, not to the project.

## The engine
1. New component `Projection` with two vectors: `Right` and `Down` say where one step on the grid goes on the picture, in units. It starts as isometric: (1, 0.5) and (-1, 0.5). Vectors that are parallel are refused.
2. It counts for the positions of its entity's children. Pictures are never skewed, and what is below a child is flat again: a health bar stays straight above the hero.
3. A `Tilemap` that lies on such a grid passes it on to its own children. A plain folder does not; it needs a `Projection` of its own, as with `DepthSort`.
4. Tiles stand on the lower edge of the box around their diamond. For maps without a projection that is the same as today.
5. `DepthSort` sorts a map by diagonals. Without a `DepthSort`, a map still draws from the back to the front.
6. Sheets get `DrawOffset`, in pixels, for art such as blocks whose sides go below their top.
7. New for scripts: `ctx.Inside(position)` turns a position of the script's own entity into one that its children, and `CellAt`, use.
8. Paths, `collision`, the mouse and `Convert` stay as they are.

## The editor
9. Painting, the outline of a cell, selecting, dragging and moving to another parent work on diamonds.

## Example and docs
10. `looks` gets a scene `isometric.toml`, with art that the owner sees first.
11. The guide gets a chapter and an exercise: the camera with `Convert`, walking in screen directions, feet with `Origin`, and tile art that is a pixel larger on each side, against gaps.

## Tests
Every place agrees: drawing, clicking, `Convert`, dragging, new parents, `Stack` and `Anchor`. Scenes without a projection are drawn byte for byte as before.

## Limits
- Depth can be slightly wrong with uneven vectors: 2 to 4% of places in the trial. Isometric had no errors.
- `Covers` gives a size on the picture, also on a grid.
- An arrow key in the editor moves by a pixel on the picture, so positions get uneven numbers.
- A tall tile can be clicked anywhere in its rectangle, as today.

## Not included
Height, hexagons, and keeping the camera within a diamond. Height can come later as a third vector.

## Outcome

Built, and waits for the owner's review. The owner has seen the art. It is as planned, with these details:

- A map is divided into strips of equal depth. If the two steps of a projection do not fit each other, a strip is one pixel high.
- A tall tile is clicked in its diamond and as far above it as the tile goes, not in its whole rectangle. The corners beside a diamond count for its neighbours.
- `DrawOffset` counts for sprites too, as the other fields of a sheet do.
- The scripts of `looks` are the same in both scenes. The camera uses `Covers` of the ground. `AreaOf` stays on the grid, and its comment says so.
- Without a projection, 42 of 44 pictures of the examples are byte for byte as before. The other two are of `defense`, whose hand is random.
- In the real editor, on a copy: selecting, dragging, painting, undoing, a new parent and playing. The outline of a cell was seen while painting, but not while only pointing: the tool that moved the mouse does not show that on flat maps either.
- The exercise of the guide was run as a test, not by hand.
- Finding the tiles to draw of two maps of 100 by 100 cells on a screen of 640 by 360 takes 0.23 ms per frame, against 0.08 ms for flat ones. The drawing itself was only measured in the trial, where both took about 0.9 ms in all.
- Nothing was tried on Linux or Windows.
