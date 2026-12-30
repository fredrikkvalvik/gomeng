# Plan 058: Examples to learn from

**Goal:** each example is a model that other developers can copy: easy to find one's way in, and built as a game should be. (Owner)

**Status:** signed off, except for which new ones are built. Starts when plan 057 is merged, because that changes how scripts are written. Renaming files in the editor becomes plan 059.

## Rules for every example

- **One idea.** The first lines of `main.go` say what it teaches. What does not serve that may go.
- **Things are where one looks for them.** A script does one job and is named after it. A larger game has packages by subject, such as `towers` and `enemies`.
- **A rule of the game is written once,** apart from drawing and input. Previews and tools call the same code.
- **Choices are in the editor.** Code names no data. The start of the game is in `game.toml`.
- **Scripts say what happened, and do not know who listens.** (Owner)
  - `Announce` is the first choice: `CastleHit`, `EnemyBeaten`, `GoldEarned`. A message says what it is about, so that only the right scripts handle it.
  - `Send` is for one of many, such as the enemy that an arrow hit.
  - A field or `Find` is for when a script needs something from another entity, such as where it is.
  - A script therefore works alone, in a preview or a test, without the rest of the game. What listens there can be something else, such as a counter of damage. It only reacts, and has no copy of a rule of the game.
- **No tricks.** If something can only be forced, the engine lacks something. That is reported, not worked around.
- **Small.** It is read in one sitting, apart from the largest one.
- **Tests** play the game as a player does, and check its rules.
- Comments are for somebody who learns: why it is done this way.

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
