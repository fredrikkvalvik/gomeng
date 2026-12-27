# Plan 016: Units, groups and packages

**Goal:** game logic with its own units, and general help with what the four proof games each had to write themselves.

The engine holds only what a package cannot do itself. Everything else is a Go package that a game imports, copies and changes, or ignores.

## Steps

1. **Units.** `Config.UnitPixels` says how many image pixels make one unit in the world; 1 if it is left out. What is fixed to the screen keeps using the pixels of the game's screen. The editor shows and moves things in units.
2. **Input first.** Clicks and keys reach the scripts before they update, also in a pause.
3. **Groups.** Every entity can have groups, set in the editor or by a script, and `ctx.Group("enemy")` returns all in one. `Find` is for what there is one of, and warns if there are several.
4. **Reload.** Changes in all of a game's own packages reload the game, not only in `scripts`.
5. **`engine/gametest`.** Runs a game without a window from a Go test in the game's own folder: let time pass, press keys, use the mouse, look at entities. Pictures are tried first, and left out if they do not work well.
6. **`packages/collision`.** Boxes and circles: what overlaps, who is near, and how far something can move before it hits a wall. No gravity, speed or damage. Measured with 300 enemies in a dev build, and compiled there too if it is too slow. Nothing in `engine` may import `packages`.
7. **The games.** `cards` and the four proof games switch over, one at a time and each in its own commit. They get new IDs, so that old saves are neither loaded nor deleted. Workarounds and name prefixes go where the new parts fit. Where they do not, the game keeps its own, and the outcome says why.
8. **Tests and docs.** Both modes, and guide chapters on units, groups, collisions, testing a game, and using an own package instead of ours.

## Not included

Physics (mass, forces, bouncing), a camera package, steering, keys for menus, bars, and scripts that draw.

## How the owner verifies

1. Play the games. They feel as before, with a quicker jump in `climb`.
2. Put a new coin in the `coin` group in the editor, and pick it up in the game.
3. Double both an image and `UnitPixels` in a small example: the game plays the same.

## Outcome

Built, and waits for the owner's review. All eight steps are done.

**What was tried**

- All tests in dev and release builds. Each game is played from start to end by its own tests.
- All five games in the real editor, with the sound off, for a few seconds each. Moving something by 10 pixels in `cards` changes its position by 0.625.
- `mover` with an image, a screen and `UnitPixels` twice as large: after a second, its picture is the same, pixel for pixel.
- The guide's new exercises, in a copy of the project and in both modes.

Not tried: how the games feel, a real mouse, and sound.

**Measured with 300 enemies, per update**

| | Interpreted | Compiled |
|---|---|---|
| `swarm`, all of it | 3.0 ms (was 3.2) | 0.6 ms |
| Filling a `Space` | 0.8 ms | 0.01 ms |
| `Touching` for each of the 300 | 5.2 ms | 0.07 ms |
| `Move` for each of the 300 | 2.1 ms | 0.004 ms |

So `collision` stays interpreted in dev builds. `defense` with 100 enemies and 30 towers takes 1 ms in a dev build, as before.

**Where a game kept its own**

- `swarm` has its own grid and its own way around trees. Every enemy looks at its neighbours in every update, and its grid is made for just that. It is our example of a game that replaces a system.
- `climb` keeps gravity and jumping in its hero, which is what the package leaves to the game. Moving, lifts and touching are from `collision`.
- `defense` and `cards` do not use `collision`: they have paths, and look for the closest among few.

**Different from the plan**

- Pictures from tests work, so they are in.
- `FindAll` is gone, although plan 015 had just added it. Everything that used it wanted a group.
- `waves`, `family` and `crowd` got tests in their own folders too, so that it is the same everywhere.
- The tower in `waves` aims at a group. Whoever followed the guide's boss exercise earlier must put the boss in the group `enemy`.
