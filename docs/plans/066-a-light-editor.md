# Plan 066: A light editor

Signed off 2026-12-31. The owner saw the graphics card at 94 % with one effect open, on a laptop that got hot: "if it consumes 70-95% of the CPU, then we will never be able to handle a 3d game that has non trivial requirements." And: "i think having some target is good."

**The rule:** only do work when what it depends on has changed.

## Targets

As a share of one processor core, on the owner's computer, an M1 Max.

| Situation | At the start | When this plan began | Target |
|---|---|---|---|
| `idle`: nothing moves | 24 % | 8 % | 2 %, and no frames |
| `playing`: the focus is on the game | 65 % | 10 % | 5 % |
| `selected`: the same, with an entity selected | 92 % | 33 % | 5 % |
| `effect`: one plays in its workbench, with the focus | 87 % | 70 % | 30 % |
| Dragging, typing and scrolling | not measured | not measured | a frame within 8 ms, also in a large game |

## Steps

1. **Count in tests.** What should not happen can be counted, without a window or a clock: the frames of an idle window, the pictures that a game sends without the focus, the rows that are made again when one number changes. These are normal tests.
2. **`mise run profile`.** It opens the real editor once and measures the situations above for about 2 seconds each, next to their targets. With a name, such as `mise run profile idle`, it measures only that one, in about 5 seconds. `--details` also shows which functions take the time. It does not measure the graphics card, because other programs change that.
3. **Follow what the numbers show,** the largest first. The first leads: the live values of the inspector go on without the focus, and looking for changed files ten times a second takes most of an idle editor.
4. **Benchmarks** for what we find, on a small and a large game, when there is something to follow.

It runs at the end of a milestone. It is no test, because its numbers depend on what else the computer does.

## Not now

- A newer FluidUI. The nightly version of 2026-12-26 took about half as much for a moving effect, because it shows no frames in which nothing was painted. The owner wants to stay on a release.
- A report to Wails about what is left: it tells the system's screen readers about the whole window after every repaint, about a third of what a moving effect takes.
- Pictures that the game and the editor share on the graphics card.
