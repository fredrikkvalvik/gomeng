# Plan 023: Sprite sheets

**Goal:** a sheet is set up once, with its frames and named animations, by looking at it. A script then says "walk", not "frames 8 to 11".

```toml
# data/sheets.toml
format = 1

[[entry]]
key = "hero"
image = "assets/hero.png"
frameSize = [16.0, 16.0]
animations = [
  { name = "stand", first = 0, frames = 1, directions = 4 },
  { name = "walk", first = 0, frames = 4, rate = 8.0, directions = 4 },
]
```

```go
sprite, _ := script.Get[script.Sprite](ctx)
sprite.Play("walk")    // from its first frame, unless it plays already
sprite.Direction = 2   // the third row of the walk
script.Set(ctx, sprite)
```

## Rules

- **A sheet** has `Image`, `FrameSize`, `Offset` (where the first frame begins), `Gap` (between two frames) and `Animations`, all in pixels. Frames count from 0, row by row. A strip at the end that is too small for a frame does not count.
- **An animation** has `Name`, `First`, `Frames`, `Rate`, `Once` and `Directions`. With directions, each has a row of the sheet, one below the other from `First`. Which number is which way is up to the game. One that is out of range shows the first row.
- **A `Sprite`** has `Image`, `Sheet`, `Animation`, `Direction` and `Frame`. `FrameSize`, `First`, `Frames`, `Rate` and `Once` go away: they are the sheet's.
  - `Image` is for a whole picture, such as a background. Of the 150 sprites in the examples, 55 are. A sheet for each would be a detour. If `Sheet` is set, it counts.
  - `Frame` is counted from the start of the animation. Without an animation it is a frame of the whole sheet, for scripts that pick an icon by number. Setting `Animation` instead of calling `Play` keeps the frame, so a hero that flashes white walks on.
- **It is ordinary data,** of a type that the engine registers. Scripts can read sheets with `script.Data[script.Sheet]`, and a card can have a `script.Ref[script.Sheet]`. The name `sheets` is taken for every game. In components, the reference is a string type of its own in `engine/api`, which cannot import `script`. Tried in both modes.
- **When a sheet changes while the game runs,** sprites follow at once: the engine reads the table again, loads the image and lays out stacks and anchors anew. A sprite keeps its animation and its frame; a frame that is gone becomes the first. An animation or a sheet that is gone shows nothing and gives one warning. The game goes on.
- **An edit or a script** that names a sheet or an animation that is not there is refused. Loading a scene, a template or a saved game with one only warns. A missing image goes by the same rule from now on.
- **Names of animations are not protected:** scripts have them in their code. After a rename, sprites with the old name give the warning.
- **Reloads and saved games** keep names, so they take the new sheet. Saved games from before are refused with a clear message. They get a format number of their own for that, because `saveFormat` also counts for records and volumes, which must stay.
- **Old scenes** are converted once, by a script that is not kept. The engine gets no code for the old fields. One that is found anyway stays in the file with a warning, as every unknown field does.
- **Panels and buttons** keep an `Image`. Their nine parts are something else than frames.

## The editor

- This is the first view for one type of data. A game's own could later be shown in the same place.
- With `sheets` open, the table is on top. Below it is the picture of the selected sheet, enlarged by whole pixels, with the grid and the number of each frame over it. The selected animation plays beside it.
- `FrameSize`, `Offset` and `Gap` are in the form, and the grid follows while they change.
- **Animations** are a small table next to the picture, with the same grid as every table. Dragging over frames sets `First` and `Frames` of the selected one; a click sets one frame. All changes to an animation are one `SetField` of `Animations`, made when the button is let go.
- In the inspector of a `Sprite`, the sheet is a menu, and so is the animation, with those of that sheet.

## Steps

Steps 1 to 3 are built beside steps 3 to 5 of plan 022, and 4 after them.

1. **Engine.** The types in `engine/api`, registered by `engine/script`. One function that cuts a frame out of a sheet, with offset and gap. The engine looks the sheet up by key when it draws, so there is nothing to update. Tests: gaps, directions, changes while playing, both modes.
2. **Games.** `cards`, `climb`, `defense`, `quest` and `swarm` move to sheets. Each looks the same as before, compared by pictures. `defense` drops the size and image of an enemy for a reference; `swarm` gets "stand" and "walk", each also in white; `quest` uses directions.
3. **Changed images.** In dev builds, a PNG file that changes is loaded again, as the palette of the editor already does. Otherwise the editor and the game show different pictures.
4. **Sheet editor,** and the menus in the inspector.
5. **Docs.** The guide explains sheets where it now explains `Frames`, with an exercise: a new animation for the hero.
## Where it meets plan 022

- `engine/scripting/manager.go`: 022 changes where data comes from, and this plan reads sheets from there. 022 does that step first.
- `editor/ui/inspector.go` and `model.go`: only step 4, after 022.
- The examples: only this plan.
- `docs/guide.md` and `architecture.md`: both, in different chapters.

## Not included

Tile maps with a sheet, so that maps share their groups of tiles: a plan of its own, after 025. The palette, painting and what scripts ask of a map all use the size of a tile, so it is larger than it looks.

Frames of different sizes, and files of other programs (Aseprite, TexturePacker). A time for each frame, frames in any order, and messages when an animation ends. Choosing a direction from an angle, mirroring, finding the grid by itself, an image picker, and animated tiles.

## Decided by the owner

1. **`Directions`:** yes, because one line then covers all ways, and turning keeps the step of the walk. Without it, names such as "walk-left" do the same with four times as many lines.
2. **Whole pictures without a sheet:** yes, as above.

## How the owner verifies

1. `mise run editor quest`: open the sheet of the hero, drag over other frames, and watch it play. Change the frame size and see the grid move.
2. Press Play, change the rate of "walk" while the hero walks, and turn in all four directions.
3. Set up a sheet with a border and gaps from scratch, and use it on a new entity.
4. Play a little of each game. All looks as before.

## Outcome

Built, and waits for the owner's review.

Steps 1 to 3, the engine and the games, were built by an agent in a worktree of its own, beside plan 022:

- `cards` and `defense` look the same as before. `climb`, `quest` and `swarm` differ in when a step of the hero comes: `Play` gives the first frame its full time, where the old scripts carried over a part of a frame, and the hero of `quest` keeps its step when it turns. With only these two undone, a copy matched about 5,700 old pictures in each mode, apart from a few pixels that also differ between two runs of the same code.
- A change is refused only if it causes something to be missing. Otherwise nothing about a panel without its image could be changed.
- A map with tiles that are not in its image now warns on load too.

Step 4, the sheet editor:

- The animations are above the image, not beside it: side by side, both were too narrow.
- Dragging over frames, undo, another frame size and the guide's exercise were tried in a real window. The menus of a `Sprite` are tried in tests only.
- Another sheet and a cleared animation are one edit, `scene.SetFields`. Plan 024 can use it to rename an entry in a scene.
