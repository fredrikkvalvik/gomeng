# Plan 058: Examples to learn from

**Goal:** each example is a model that other developers can copy: easy to find one's way in, and built as a game should be. (Owner)

**Status:** signed off, except for which new ones are built. Starts when plan 057 is merged, because that changes how scripts are written. It includes choosing the animations of 3D models in the editor, which the examples in 3D need. (Owner) Renaming files in the editor becomes plan 060. The new examples wait for plan 059, which changes scripts once more.

## Rules for every example

- One idea each, and small.
- Easy to find one's way in.
- Code never names data.
- Prefer events.
- No tricks. If the engine lacks something, say so.
- Tested.

## Which ones

The old examples go, and new ones are built from scratch, with a better mix of 2D and 3D. (Owner: every change of the API has to be made in all of them, and a new one is better than an old one that is patched.)

During plan 057 nine go: `cards`, `climb`, `crowd`, `family`, `looks`, `quest`, `swarm`, `waves` and `worldmap`. What only they tested moves to the engine's tests. `mover` and `bird` stay. `ferry` and `defense` stay until the new ones are there, as the check that the API works in real games. All are in the history of git, up to commit `f3f99e5`.

Proposed, not agreed yet:

| Example | | Shows |
|---|---|---|
| `mover` | 2D | the smallest game: one sprite, one script |
| `bird` | 2D | physics, templates, a score |
| a platformer with one level | 2D | tile map, a hero that walks and jumps, menu, saving |
| a small walk in 3D | 3D | models, light, camera, mouse and keys in a 3D world |
| a small tower defense with cards | 3D world, 2D cards | a larger game: data, packages, tools, a workbench, sound. It is closest to the game that Gomeng is made for |

## Steps

1. `bird` is brought up to the rules first, as the model. The owner sees it before the others begin.
2. The owner agrees to what the new ones are, each with a short description.
3. One agent for each, in its own worktree, side by side. When the new ones are there, `ferry` and `defense` go.
4. Each is reviewed and merged by itself, with the chapters of the guide that show its code.
5. At the end, one review of all together: the same thing is done the same way everywhere. Then `mise run check:full`.

An agent changes only its own example and the guide's text about it. What it needs from the engine, it reports.
