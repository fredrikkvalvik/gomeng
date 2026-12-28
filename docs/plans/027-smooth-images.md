# Plan 027: Smooth images

**Goal:** detailed pictures look as good as pixel art does now, and the look is a setting: one small scene runs in both styles with the same scripts.

In a trial, tiles that were drawn smoothly one by one got seams at every scale, and pixels of the neighbouring tile leaked in. A fresh agent reviewed the draft, which put tiles together in an extra image first. It found that one shader does the same without extra images, and faster.

## What changes for games
1. **Without `PixelArt`, images are drawn smoothly.** With it, nothing changes, and there is no new setting.
2. **It applies everywhere:** sprites, sheets, tile maps, panels, buttons, the editor's scene and previews.
3. **Plain colors with a border stay sharp.**
4. **Slow movement is smooth.** Ebitengine's `DrawImage` moves pictures in steps of about a third of a pixel. The new way does not, at normal size and larger.

## How it works
5. **One small shader inside the engine draws all smooth images.** It never reads outside its own tile or frame, so neighbours cannot leak in, and tiles that touch leave no seams.
6. **Speed in the trials:** a tile map that fills the screen takes 0.65 ms (2.3 ms today), 60 panels 0.9 ms, and 1,000 sprites from 8 images, mixed, 8.3 ms (3.2 ms today). Pixel-art games keep today's drawing code.

## One scene, two styles
7. **Two examples, `looks-pixel` and `looks-smooth`.** A hero walks on a tile map with grass and water, with a turning coin, a patrolling creature, and a button that zooms.
8. **Both use the scripts in `examples/looks`.** The art, sheets and scene files differ, because sizes of things like panels are in pixels.
9. **A test plays both with the same keys** and checks that everything is in the same place, in units.
10. **One limit:** the editor rebuilds the game when a shared script is saved. `mise run dev` does not notice, so there it is restarted by hand.

## Tests and docs
11. Tests check for seams, leaks, soft edges, movement of a tenth of a pixel, sharp plain panels, and that pixel art looks exactly as before.
12. The guide gets a chapter, "Choosing a look", which also covers detailed pixel art.

## Not included
Isometric views, tile maps that use sheets, shaders for games, and choosing the look per image.

## Risk
The shader does not blend across the border between two tiles. Detailed tiles that are enlarged a lot might show that, so it is checked by eye early.

## How you verify
1. Run `mise run editor looks-smooth`, then `looks-pixel`: walk, zoom, and resize the window.
2. Run `mise run editor defense`, which should look the same as before.

## Outcome

Built, and tried by the owner. It works, but `PixelArt` decided too much at once, pixel art should move smoothly, and the art of the examples was poor. [Plan 028](028-looks-from-separate-choices.md) changes that. It is as planned, and all images are now drawn in one place, `engine/draw`.

- Every scene of the pixel-art examples was drawn with the old and the new code, in two sizes. The pictures are the same byte for byte, except for the cards of `defense`, which are dealt at random.
- The parts of a panel know the whole picture they belong to, so they blend into each other. Tiles do not, and in the art of `looks-smooth` that cannot be seen at twice the size.
- Tried in the real editor: both looks, saving a shared script while playing, and the exercise of the guide.
- The speeds above are from the trial. They were not measured again in the engine, and nothing was tried on Linux or Windows.
