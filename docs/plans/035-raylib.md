# Plan 035: raylib instead of Ebitengine

**Goal:** every game looks, plays, tests and exports as before, and Ebitengine is gone from `go.mod`. This makes room for 3D in [plan 036](036-3d-beside-2d.md).

**Why:** the owner wants options: to mix 2D and 3D into a look of their own, with control over how it is drawn, and to understand the tool. See the [research](../reports/2d-and-3d.md) and the [trial](../reports/raylib-trial.md).

**Status:** signed off on 28 December 2026, together with plan 036. A fresh agent reviewed the draft of both.

## Rules

1. **Two packages know raylib.** `engine/graphics` draws: images, targets, matrices, tints, batches, shaders and reading back. `engine/window` has the window, the loop and the input. No other package imports raylib, so that it can be replaced again. `engine/draw` keeps deciding which pieces an image is drawn in.
2. **Images live in memory first** and go to the graphics card when they are first drawn. Loading a scene, the windowless mode and tests without pictures need no graphics card.
3. **The drawing interface leaves room for 3D:** what a picture is made of (its corners, its part of the image, its color) is separate from the matrix that places it.
4. **Text is made in Go** with the shaping library that Ebitengine used, and looks as it does now, with letters such as æøå. Letters are kept in atlases of a limited size.
5. **Sound keeps `oto`.** WAV and OGG files are read by small libraries, with the same result.
6. **No C compiler is needed.** Whatever starts, tests or exports a game sets that itself: mise, new games, the editor, `gomeng`. `go run` without them works too when there is a C compiler, and the guide says what to do. Only the editor itself uses cgo.
7. **Linux:** the game carries `libffi.so.8` with its license, and uses it only if the system has none. That must happen before raylib starts, so a check runs in a Debian 11 container.
8. **Only the main thread draws.** Tests that draw go through the loop of `gametest`.

## Steps

1. Keep pictures of every scene of every example from the engine as it is, outside of the repository.
2. `engine/graphics` with the blend shader in GLSL, and `engine/window`.
3. Move the engine, text, sound, `gametest` and the tests over. Remove Ebitengine.
4. Starting, testing and exporting without cgo; the packed `libffi`.
5. Batching, until the speed is good enough.
6. Architecture, decisions, README, guide and status.

## Done when

- The pictures match those of step 1: no pixel differs by more than 25 of 255, and at most 0.3% differ at all. Chance in a game is taken out of the comparison.
- `mise run check:full` passes.
- An exported `quest` runs in containers with Debian 11 and 12.
- A picture of the heaviest scenes takes at most 1.5 times as long as today, and less than 8 ms.
- The real editor shows, plays, pauses and reloads a game, shows previews, and survives that the game's window is resized.
- There is a `quest.exe` for the owner to try on Windows.

## Not included

Anything new that a player or a script can see.
