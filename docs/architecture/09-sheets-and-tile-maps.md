# Sheets and tile maps

## Sheets

A `Sprite` shows a whole image, or a frame of a sheet. An `api.Sheet` is an entry in `data/sheets.toml`: the image, where the frames are in it, and the animations with their names.

- **What a `Sprite` shows.** It has an `api.AnimationRef`, an `api.SheetRef` and an `api.ImageRef`, see [references](04-values-and-data.md#references). The first one that is set counts, and an animation has its sheet with it, so `Sprite.Shown` is the only one to ask for the sheet. `script.SheetOf` returns the entry that a `SheetRef` points to.
- **Cutting.** `Sheet.Cut` is the only code that knows where a frame is, with the offset and the gap. `Sheet.Grid` says how many there are. `Sheet.Shown` chooses the frame for a `Sprite`, with its animation, direction and frame. All three need only the size of the image, so the editor can use them too.
- **Looking up.** `game.useSheets` decodes the table into `game.sheets` whenever the data changes. `game.imageOf` and `game.animate` look a sheet up by its key every time. So nothing in a `Sprite` has to follow a change, and it keeps its animation and frame. `Shown` takes the first frame for one that is gone.
- **Playing.** `Sprite.Advance` counts the time that is left over in parts of a frame, so that another `Rate` does not make it jump.

## What is not there

Sheets and images can change without the scenes that use them. `game.fetch` therefore finds out what is not there, apart from `game.check`, which finds what is wrong with a component by itself.

- A scene, a template or a state with such a component is loaded. It shows nothing there, and `game.warnOfLack` says so once for everything that needs the same thing. `game.lookAgain` does the same after a change to the sheets.
- `script.Set` and `game.Apply` refuse a change that causes it. `isNew` compares with what was not there before, or nothing about a panel without its image could be changed any more.

## Changed images

`game.reloadImages` runs in every update and loads the images again whose files have changed, also those that were not there before. Then it does what `game.useSheets` does after a change, and `Link.Redraw` lets the editor have a new picture even in a pause. If a file is broken or gone, the old image stays, with a warning.

An `imageFiles` says which files have changed. In dev builds it is a `filewatch.Files`, which looks at each file about ten times a second, in the game's own loop, and waits until it is still. In release builds nothing ever changes. A `gametest` game does not look either, because it never calls `game.Update`.

## Tile maps

- `scene.Tilemap` names a sheet, and has the tiles as rows of numbers: tile n is frame n−1, and 0 is empty. Image, filter, animations and groups all come from the sheet. `scene.Tilemap.Check` looks at the map alone, `game.fetchTilemap` at what is not there of the sheet. Without its sheet, a map has cells but no groups, so nothing is a wall; that gives a warning.
- `api.Sheet.Moving` finds the frame that a tile shows. The time comes from `game.clock`, or `game.realClock` for what is `Realtime`, so all tiles are in step. Neither is saved.
- `tilemapVisual.cell` is the box around a cell on the picture, and a tile stands in the middle of the lower edge of that. On a `Projection` the cell is a diamond in the box, and the tile stays upright. `cells` finds the cells whose tiles reach into an area, from the back to the front, for drawing and clicking.
- `covers` says if a tile was clicked: in its cell, or above or below it as far as the tile goes over the box.
- `engine/toml` writes one row of tiles per line. `SetTile` copies the row it changes, so what was read before stays as it was.
- `tilemapVisual` draws only the cells that can be seen. It has a `Contains` of its own, so a click goes through empty cells.
- **Groups.** What tiles have in common, such as being a wall, is an entry in the table `tilegroups`, which has nothing but a key. The `Groups` of a sheet say which of its frames are in one, so tiles of several sheets can be in the same. Scripts and `PathRules` have a `TileGroupRef`.
- In the editor, the groups of a tile are changed where it is painted, but the edit is one to the data of the sheet, with the entity as the place that undo goes to. The user types their keys, and `groupsRow` adds an entry for each one that is not there yet, in the same step.
- `scriptMap` is the `api.Map` that scripts get. Its positions are relative to the entity with the map.
- `api.Map.Version` is another value whenever tiles or their groups may have changed. Physics compares it instead of all the tiles.
- `engine/pathfind` is compiled in both modes. It turns the rules into a cost for each cell once, and then searches. 100 paths on a 40 × 23 map take 1.9 ms (`BenchmarkPaths100`).
- A `PaintTiles` edit has only the cells it changes, so painting does not undo what scripts did elsewhere.

Previous: [Drawing](08-drawing.md) | Next: [Pictures of systems, particles and overlays](10-pictures-particles-overlays.md)
