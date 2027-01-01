# Images that move

An image can hold many pictures of the same size, side by side and in rows. Each is a **frame**, and the image with all of them is a **sheet**. Showing one frame after another makes things move: that is an **animation**.

## A sheet and its animations

The file `data/sheets.toml` says where the frames are in each sheet, and which of them belong together. This is for a goblin, with the four steps of a walk in `assets/goblin.png`:

```toml
format = 1

[[entry]]
key = "goblin"
image = "assets/goblin.png"
frameSize = [16.0, 16.0]
animations = [
  { name = "walk", first = 0, frames = 4, rate = 8.0 },
]
```

The `key` is what the sheet is called in the editor and in other files. Add as many entries as you have sheets.

- **`frameSize`** is how wide and how high a frame is, in pixels.
- **`offset`** is where the first frame begins, for an image with a border, and **`gap`** is the space between two frames. Leave them out if there is none.
- **`filter`** is `"crisp"` or `"smooth"`, and says [how the image is enlarged](10-look.md#how-images-are-enlarged). Leave it out to use the choice of the game.
- **`origin`** says which part of a frame is at the position of the entity: `"center"`, or `"bottom"` for the middle of the lower edge, where a figure has its feet. Without it, it is the center.
- **`drawOffset`** moves the image on the screen, in pixels, without moving the entity. Leave it out for most images.
- **`groups`** say what frames have in common, for sheets that are used as [the tiles of a map](15-maps.md#kinds-of-tiles).

Frames are counted from 0, from left to right and then row by row. An animation has these fields, and you can leave out those that you do not need:

- **`name`** is what it is called in its sheet. Everywhere else, the sheet comes first: `goblin/walk`.
- **`first`** is the frame it begins with, and **`frames`** how many there are.
- **`rate`** is how many frames there are per second. Without it, the first one stays.
- **`once`** stays on the last frame, instead of starting over.
- **`directions`** is for a figure that can be seen from several sides, see [below](#one-animation-seen-from-several-sides).

## Showing it

A `Sprite` shows one of these three:

- **`Animation`**: it plays from the start. If one is chosen, the other two do not count.
- **`Sheet`**: one frame of it, and nothing moves. So a sheet can also hold cards, icons or the two sides of a door.
- **`Image`**: all of an image, which is what you want for a background.

**`Frame`** is the frame to show. It is counted from the first one of the animation or of the sheet.

A script changes them, for example to let a hero walk. It has a field for the animation, and you choose that in the editor:

```go
type Hero struct {
	Walk script.AnimationRef
}
```

```go
sprite, _ := script.Get[script.Sprite](ctx)
sprite.Play(h.Walk)
script.Set(ctx, sprite)
```

`Play` begins with the first frame. If the sprite plays that animation already, it does nothing, so you can call it in every update. To start the same one over, also set `sprite.Frame = 0`.

If you set `sprite.Animation` yourself, the frame stays. Say the walk is in the sheet a second time, all in white. Whoever is hit can then change to that one for a moment, and does not miss a step.

## One animation, seen from several sides

In a game that is seen from above, a hero can walk in four directions. The sheet has a row for each, one below the other, and the animations say so with `directions`:

```toml
animations = [
  { directions = 4, first = 0, frames = 1, name = "stand" },
  { directions = 4, first = 0, frames = 4, name = "walk", rate = 8.0 },
]
```

`Direction` in the sprite chooses the row, counted from 0. Which number is which side is up to you: here, 0 is down, 1 up, 2 right and 3 left. When the hero turns, the walk goes on with the same step. A direction that is not there shows the first row.

## Changing a sheet while you play

While you develop, a sheet or an image that you save counts at once, and whatever plays goes on. So you can let the hero run and try out how fast its legs should move.

If a sprite has a sheet or an animation that is not there any more, you see nothing in its place, and the log says what is missing. It comes back when you put that right. A script that asks for something that is not there changes nothing.

When you give an animation another name in the editor, all scenes, templates and data that play it follow. One that something plays cannot be deleted.

Scripts can read a sheet too, for example to know how large its frames are. A script with a field of the type `script.SheetRef` gets it with `script.SheetOf(h.Sheet)`, and `h.Walk.Sheet()` is the sheet that an animation is in.

## In the editor

The editor shows the frames, so you do not have to count them. Open a game, for example with `mise run editor bird`, click the arrow above the list of entities, and then **sheets** under **Data**. Then click a sheet.

- Below the table is the image, with a border around each frame and its number. If the borders do not fit the picture, change `FrameSize`, `Offset` and `Gap` in the panel on the right.
- Above the image are the animations of the sheet. Click one, and its frames are marked. It also plays next to the image.
- Drag over frames in the image to choose those of the selected animation.
- To change its name, its rate or anything else, double-click the cell.

At the top of a `Sprite` in a scene is **Picture**, which shows what it looks like. Click it to choose from the animations and frames of all sheets. If there are many, type a part of a name into the search, such as `hero`.

## Try it: a bird that flutters

The bird of `examples/bird` has one animation, `fly`. Here it gets another one. That needs no new picture: it uses two of the three frames that are there.

1. Open the game with `mise run editor bird`. Click the arrow above the list, then **sheets** under **Data**, and then the sheet `bird`.
2. Press the plus next to **Animations**, name the new one `flutter`, drag over the frames 1 and 2, and set its **Rate** to `6`.
3. In `examples/bird/scripts/bird.go`, add a field to `Bird`:

```go
	Fly, Flutter script.AnimationRef
```

4. Add this below it, and `"github.com/fredrikkvalvik/gomeng/packages/input"` to the imports at the top. Save the file:

```go
func (b *Bird) Update(ctx script.Context, dt float64) {
	sprite, _ := script.Get[script.Sprite](ctx)
	if input.KeyHeld(ctx, script.KeyC) {
		sprite.Play(b.Flutter)
	} else {
		sprite.Play(b.Fly)
	}
	script.Set(ctx, sprite)
}
```

5. In the editor, go to the scene `main` and select **Bird**. Choose `bird/fly` for its `Fly`, and `bird/flutter` for its `Flutter`.
6. Press **Play**. Hold C, and look at the wings.
7. Go back to the sheet, and set the **Rate** to 30. The game goes on meanwhile. Hold C again.

To draw frames of your own, add them at the right end of `assets/bird.png`, 22 pixels wide each. The first new one is frame 3.

Previous: [Sound](13-sound.md) | Next: [Maps](15-maps.md)
