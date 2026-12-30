# Plan 058: Examples to learn from

**Goal:** each example is a model that other developers can copy: easy to find one's way in, and built as a game should be. (Owner)

**Status:** signed off. Starts when plan 057 is merged, because that changes how scripts are written. Renaming files in the editor becomes plan 059.

## Rules for every example

- **One idea.** The first lines of `main.go` say what it teaches. What does not serve that may go.
- **Things are where one looks for them.** A script does one job and is named after it. A larger game has packages by subject, such as `towers` and `enemies`.
- **A rule of the game is written once,** apart from drawing and input. Previews and tools call the same code.
- **Choices are in the editor.** Code names no data. The start of the game is in `game.toml`.
- **No tricks.** If something can only be forced, the engine lacks something. That is reported, not worked around.
- **It plays as before,** unless a feature was only there for show. The internals may be written anew.
- **Tests** play the game as a player does, and check its rules.
- Comments are for somebody who learns: why it is done this way.

## Which ones

The owner wants fewer, because each change of the API has to be made in all of them. Five stay:

| Example | Shows |
|---|---|
| `mover` | the smallest game: one sprite, one script |
| `bird` | physics, templates, a score |
| `climb` | tile maps, a hero that walks and jumps, levels, menus, saving |
| `ferry` | 3D |
| `defense` | a large game: data, cards, waves, tools and a workbench. It is closest to the game that Gomeng is made for |

`cards`, `crowd`, `family`, `looks`, `quest`, `swarm`, `waves` and `worldmap` go, during plan 057. What only they tested moves to the engine's tests. They stay in the history of git, up to commit `f3f99e5`.

## Steps

1. `bird` is rewritten first, as the model. The owner sees it before the others begin.
2. One agent for each of `mover`, `climb`, `ferry` and `defense`, each in its own worktree, side by side.
3. Each is reviewed and merged by itself, with the chapters of the guide that show its code.
4. At the end, one review of all together: the same thing is done the same way everywhere. Then `mise run check:full`.

An agent changes only its own example and the guide's text about it. What it needs from the engine, it reports.
