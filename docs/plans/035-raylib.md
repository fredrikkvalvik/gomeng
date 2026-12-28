# Plan 035: raylib instead of Ebitengine

**Goal:** every game looks, plays, tests and exports as before, and Ebitengine is gone from `go.mod`. This makes room for 3D in [plan 036](036-3d-beside-2d.md).

**Why:** the owner wants options: to mix 2D and 3D into a look of their own, with control over how it is drawn, and to understand the tool. See the [research](../reports/2d-and-3d.md) and the [trial](../reports/raylib-trial.md).

**Status:** built, and waits for the owner's review. Signed off on 28 December 2026, together with plan 036. A fresh agent reviewed the draft of both.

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

## Outcome

Built as planned. Waits for the owner's review, above all of `quest.exe` on a Windows computer: raylib on Windows has not been tried at all.

**Measured** on the owner's Mac, 28 December 2026:

| | Before | Now |
|---|---|---|
| Pictures that differ by more than allowed | | 0 of 46; at most 22 of 255, and 0.18% of the pixels |
| `crowd`, a picture 1920 wide | 4.0 ms | 3.3 ms |
| `swarm` | 4.6 ms | 4.2 ms |
| `quest`, the village | 5.0 ms | 4.5 ms |
| `looks`, isometric | 5.2 ms | 4.5 ms |
| `climb`, level 3 | 5.2 ms | 4.5 ms |
| `quest` for 6 seconds, time of the processor | 1.8 s | 1.2 s |
| `quest`, memory | 129 MB | 167 MB |

- **Debian 11 and 12:** the exported `quest` ran in containers with a display that is only simulated. In Debian 11 there was no `libffi.so.8`, so the packed one was used. Its pictures are those of the Mac, except for steps of 1 of 255. Debian 11 is no longer on Debian's usual servers; its packages came from `archive.debian.org`.
- **The editor**, driven by a script with `defense`: scene, play, pause, a reload, a script that does not compile, a new version of the game while it plays, 20 quick changes of the window's size, closing the window, and previews of enemies and cards.
- **Input** in a window, with events made by a program: a key for 5 ms and a click for 3 ms both arrive.

**Different from the plan:**

- Batching came with step 2, because drawing is written down first. Step 5 had nothing left to do.
- Pictures in windows that are no whole number of times the size of the game were compared as well, which the plan did not ask for. There, 3 pictures of `climb` differ in up to 0.43% of the pixels, by 1 of 255. Smooth text in `waves` differs by up to 77 at the edges of letters: they used to be cut off there, and now fade out.
- The converter for sounds of another rate is our own, after the same formula. Samples differ by at most 33 of 32767.
- Two small packages more than planned: `letters` for text and `soundfile` for sound.
- The editor's folder has a `mise.toml`, because `go run .` there needs cgo.

**What got lost:** see the known problems in [status.md](../status.md): the keys F13 to F24 and the one next to the left Shift on European keyboards, very short taps on Linux, and colored emojis. Right-to-left text with numbers in it now has its spaces on the correct side.

**Not tested:** Windows, sound by ear, a real Linux desktop, a trackpad, a window that is dragged to a display with another density, and a computer without a C compiler. For the last, everything was built with cgo off.
