# Plan 029: Tile maps with sheets

**Goal:** maps use the same sheets as sprites. Water can move, trees can be taller than their cell, and a hero can walk behind them.

A fresh agent reviewed the draft and built the drawing part in a copy. Sorting costs about 0.1 ms with 300 enemies in `swarm`.

## Tiles from a sheet
1. **A `Tilemap` has a `Sheet` instead of an `Image`.** The sheet's `Offset`, `Gap` and `Filter` then count for maps too.
2. **`CellSize` replaces `TileSize`,** because a tile can now be larger than its cell. It starts at 16 by 16 and never comes from the art, so new art cannot change how a game plays.
3. **A larger tile stands on the bottom edge of its cell,** in the middle, and reaches up over the cells above. Paths, walls and `CellAt` still go by cells.
4. **Animated tiles need no setting.** A tile that is the first frame of a moving animation in the sheet plays it, in all cells in step. An animation with `Once` stays on its first frame. Scripts always see the same tile number.
5. **Groups such as `water` move to the sheet,** so all maps with that sheet share them. Today, each scene repeats the list. An empty cell can no longer be in a group; no example needs that.

## Behind and in front
6. **A new component, `DepthSort`:** what is below its entity in the list is drawn by how far down the screen it is. What is further down is in front. An entity and its children stay together.
7. **A map below it is sorted row by row,** so a hero can stand between two trees. The ground is the map that has the `DepthSort`; the trees are a second map below it, next to the hero.
8. **`Layer` still comes first.** `DepthSort` decides only between things in the same layer.
9. **A sheet says where its frames stand:** `Origin` is `center`, as today, or `bottom`. With `bottom`, the position is at the feet, so tall and small figures sort correctly.

## Several maps
10. **Walls and paths can use more than one map,** as trees now have their own. `collision.Walls` gets `Maps` instead of `Map`, and `PathRules` gets `Maps` for more maps with the same cells.

## In the editor
11. **You paint as today,** with the tiles cut the way the sheet says. Animated ones have a mark.
12. **You edit a tile's groups in the same place.** The change goes to the sheet, and undo works as before.
13. **Clicking the top of a tree selects its map,** also where it covers other cells.

## Examples and old files
14. **All examples move to the new form.** An old scene still opens, with a warning that says what to change. Games saved before this no longer load.
15. **`quest` and `looks` get moving water and tall trees.** `quest` drops its own sorting. I'll show you the new art in a picture before I use it.
16. **Tests** cover the order of drawing and clicking, tall tiles at the edge of the screen, animation, groups, and walls on two maps.
17. **Guide:** the chapter on maps is rewritten, with an exercise: plant a tree and walk behind it.

## Not included
- Isometric maps, which are the next plan. The order goes by depth on the screen, so diamonds can use it too.
- Borders that choose their own tiles, filling an area, and tiles of different sizes in one sheet.

## Risks
- The review did not try clicking in the new order, painting, reloading a sheet while playing, or `Origin`. I test those first.
- A sheet that is missing also takes its groups along, so walls vanish. The game logs that clearly.

## How you verify
1. `mise run editor quest`: walk behind a tree and in front of it, and watch the water.
2. Paint a tree in `looks`, and undo it.
3. Change the frames of the water in **sheets** while the game runs.
