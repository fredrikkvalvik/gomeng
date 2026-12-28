# Plan 028: Looks from separate choices

**Goal:** art stays pixelated while everything moves, turns and scales smoothly. Each part of the look is its own choice, and `PixelArt` goes away.

The owner found that `PixelArt` decided too much at once, and that pixel art should not have jagged movement. Godot and Unity have separate settings for how images are enlarged, what the game is drawn on, snapping, and how the window is filled. The owner chose the look from a comparison of three. A fresh agent tried the draft in a copy of the project: movement without shimmer, no seams, and the speeds below.

## The choices

| Choice | In `main.go` | If you leave it out |
|---|---|---|
| How images are enlarged | `Filter: engine.Crisp` or `engine.Smooth` | Crisp: hard pixels with clean edges |
| What the game is drawn on | `SmallScreen: true` | The window's full resolution |
| How the window is filled | `WholeSteps: true` | Any size that fits |

1. **A sheet can have its own `Filter`,** so pixel characters can stand in front of a painted background.
2. **The font is a separate choice.** The built-in pixel font gets a name, `pixel`, for a `Text` or a `Theme`. It stays clean at any size.
3. **`SmallScreen` is the strict retro look.** Only then does anything snap to big pixels. Together with `WholeSteps`, it is exactly what `PixelArt` was.

## What follows
4. **Scripts need not know the look.** `camera.Snap` does nothing unless there is a small screen, because `View.Pixel` is 0.
5. **The shader does not ask where an image is, so different images are drawn together.** At 2560 by 1440, `swarm` with 300 enemies takes 4.6 ms (about 3.3 today), and 1,000 sprites from 8 images 4.0 ms (3.4 today).
6. **The editor's scene and previews** follow the same choices.
7. **New windows** start as large as fits on the display in whole steps.

## Examples
8. `defense`, `swarm`, `quest`, `climb` and `cards` switch to full resolution and the pixel font. `waves` gets `Smooth`.
9. **One `looks` example** with the art of `quest` replaces `looks-pixel` and `looks-smooth`. A test plays it with every combination of choices and checks that everything is in the same place.

## Tests and docs
10. Tests check that art pixels keep their exact color, that edges blend over a single screen pixel, that small movements show, and that the retro look is unchanged.
11. The guide's chapter "Choosing a look" is rewritten.

## Limits
- Images on panels, buttons and tile maps use the game's `Filter`. Tile maps get their own once they use sheets.
- Two separate sprites placed edge to edge can show a faint line between them. Tiles in a map do not.
- Measured only on the owner's Mac.

## Not included
A small screen for only part of a scene, changing the look while playing, and showing more of the world instead of black bars.

## How you verify
1. Run `mise run editor defense`, play, drag cards and resize the window.
2. Run `mise run editor swarm` and watch the movement.
3. Set `SmallScreen` and `WholeSteps` in `defense`, and compare with the old look.

## Outcome

Built. It waits for the owner's review. It is as planned, with these details:

- With `SmallScreen` and `WholeSteps`, every scene of the examples in pixel art is drawn byte for byte as before. The hand of `defense` is dealt at random, so it cannot be compared. With `Smooth`, `waves`, `crowd` and `family` differ by at most 1 of 255 in a few pixels.
- `mover`, `crowd` and `family` have images without detail and use the default.
- Measured in the engine at 2560 by 1440: 1,000 sprites from 8 images take 4.0 ms, against 3.5 ms on a small screen. `swarm` was only measured in the trial.
- `gametest` saves its pictures enlarged, as in a window. In the size of the small screen, everything between two pixels would be blurred.
- The test of `climb` no longer wants the camera on whole pixels. The test of `swarm` failed once in hundreds of runs, because it expected a certain time for a run with random dice. It does not any more.
- The exercises of the guide were done in the real editor. Nothing was tried on Linux or Windows.
