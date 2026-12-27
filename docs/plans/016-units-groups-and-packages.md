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

In progress.
