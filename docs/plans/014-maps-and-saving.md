# Plan 014: Maps and saving (milestone 6, part 5 of 5)

**Goal:** paint a map in the editor, let enemies find their way through it, and continue a game where you left it.

## 1. Tile maps
- A new `Tilemap` component draws a grid of tiles from one image, where all tiles have the same size. They need not be square.
- The map is stored as rows of numbers in the scene file, one row per line, so changes are readable in git. 0 is an empty cell.
- The entity is at the top left corner of its map, so a map can grow to the right and down without moving.
- Tiles can be in **groups** with names that the game chooses, such as `wall`, `water` or `ice`. The engine gives them no meaning.
- Scripts can ask which tile is in a cell and which groups it is in, and change it. They get a map as a type of its own, with functions from cells to positions and back.

## 2. Painting in the editor
- Select a map, pick a tile from a palette, and draw in the scene panel. There is also an eraser. The palette edits the groups too.
- One stroke is one undo step, and an edit of its own with only the cells it changes, so it does not undo what scripts did elsewhere.
- The map can be resized without losing what fits.
- The scene panel can be panned, because a map is often larger than the screen.
- A click goes through the empty cells of a map to what is below.

## 3. Finding a way
- `Path(from, to, rules)` returns the cells to walk through. If there is no way, it says so.
- `Reach(from, limit, rules)` returns all cells that cost at most that much to get to.
- The rules are plain data: what each group costs, which groups cannot be entered, extra blocked cells, and if diagonal steps are allowed. Different walkers can thus have different rules, and a script can try out a blocked cell without changing the map.
- The search is compiled engine code, so it is fast in dev builds too. Target: 100 paths on a 40 × 23 map in under 2 ms.

## 4. Sprites from a sheet
- `Sprite` gets a frame size and a `Frame`, the place in a sheet of frames. Scripts can set it, which also covers icons, card faces and puzzle pieces.
- A sprite can play a row of frames by itself: how many, how fast, and if it repeats. It follows the game's speed.
- Scripts can switch the image.

## 5. Saving
- `ctx.SaveGame("run")` stores the whole game, and `ctx.LoadGame("run")` continues it. Both happen after the update, like `SwitchScene`. A script can also check if a save exists, or delete it.
- This builds on what already moves a running game to a new version. Like there, running animations jump to their end.
- `ctx.Store("unlocks", value)` and `ctx.Recall("unlocks", &value)` keep a single value outside of any save, for what outlives a run. The engine keeps the volumes the same way, so loading a save does not change them.
- Everything goes in the user's own folder for the game, named by a new `Config.ID` that stays the same if the title changes. A file is written completely before it replaces the old one, and has a format version.

## 6. Example, tests and docs
- `cards` gets a painted map. Animated enemies walk along it, played cards block the way, and the main menu gets **Continue**.
- Fast tests in both modes cover paths, painting, undo, animation, and saving and loading. Painting is also tried in the real editor.
- The guide gets chapters on maps and on saving.

## Not included
Automatic borders between tiles, slanted or hexagonal grids, several layers in one map (use two maps), and collisions. Towers that shoot in `cards` wait for the proof game in milestone 7.

## How the owner verifies
1. Open `cards`, paint a wall across the road, and press Play: the enemies walk around it.
2. Undo it with one Cmd+Z per stroke.
3. Play a turn, close the game, start it again, and choose **Continue**.

## Decided at sign-off
- A save holds the whole game. An old save therefore keeps the old map, even after it has changed in the editor.
- In `cards`, a card that would block the only way is refused. This is a rule of the example, not of the engine.
- The owner asked for a review by another agent, to make sure that nothing here is too narrow or made for one type of game.

## Changed after the review

The agent checked the plan against a tower defense, a platformer, an adventure, a puzzle game and a tactics game. It found that these were too narrow or missing, and they are changed above: one fixed "solid" for tiles, one fixed rule for paths, sprites with a single strip of frames, no place for what outlives a save, painting only what is on the screen, and details of how maps and saves are stored.

Left for later: tile groups shared between scenes, animated and flipped tiles.

## Outcome

Done. The owner said to continue after the hand-over, without remarks. Different from the plan:

- `cards` also saves by itself: a second after each new hand, and when the player goes to the main menu.
- The main menu shows the most turns ever played, as an example of a value that outlives a saved game.
- The time for 100 paths is 1.9 ms on a winding map, just within the target.

Checked: tests in both modes for everything in the plan, and painting, undoing, panning and playing in the real editor. Not checked: a real mouse and touchpad, and closing the game and choosing **Continue** in a real window. A test does that with a simulated pointer.
