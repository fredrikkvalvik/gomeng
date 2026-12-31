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

## Outcome

**Steps 1 and 2, 2026-12-31.** `mise run profile` measures all four situations in 17 seconds, and one in 7, of which 4 are the start. Three runs after each other, on battery:

| Situation | Editor | Frames in a second | Target |
|---|---|---|---|
| `idle` | 8.8 to 9.7 % | 0 | 2 %, and no frames |
| `playing` | 7.9 to 9.2 % | 0 | 5 % |
| `selected` | 30.8 to 32.9 % | 26 | 5 % |
| `effect` | 80.4 to 81.8 % | 114 to 124, in two windows | 30 % |

`ps` says the same by hand. The effect here is another one than when this plan began, which had 70 %. When somebody uses the computer meanwhile, a number can be far off: covered windows are noticed, other things are not.

The share of a core also depends on how fast the cores run. While other programs kept the computer busy, three runs gave 3 to 4 % for `idle`, 3 to 5 % for `playing`, 18 to 21 % for `selected` and 82 % for `effect`, with the same frames. So `playing` can be within its target then. Compare only runs from the same circumstances, best on a computer that does nothing else.

The tests count no frames in a window that rests, also with an entity selected, a paused preview and a pointer over it, and no rows that are made again when a number changes.

What the numbers show, the largest first:

1. **Live values that are the same as before make the window draw.** The game sends the selected entity ten times a second, also when it is paused, and each time makes three frames. In the test, ten times the same value are 30 frames; it should be none. No test holds this number, because it is to change.
2. **What Wails tells screen readers** after each repaint is about half of what `effect` and `selected` take. Fewer repaints are the only way to less of it here.
3. **Looking for changed code** is about three quarters of `idle`. That includes the engine's own folder, which a game with a released engine does not have.

**Step 3, the first lead, 2026-12-31.** The game sends the selected entity only if something about it has changed, once more after each message from the editor, and not while the editor stands still. `selected` went from 26 frames in a second to none, and takes as much as `playing`: 4.3 and 3.9 %, on a computer that was busy, where it was 18 to 21 % before. `TestAStateIsSentOnceUntilItChanges` holds it.

**Step 3, `idle`, 2026-12-31.** The editor looks for changed compiled code twice a second, not ten times. `idle` went from 3.7 % to between 2.2 and 3.1 %, on a computer that was not quiet. The game still looks at its scripts ten times a second.

**Step 3, what `effect` costs, 2026-12-31.** The particle system is not the reason. One step of a game with 754 particles takes 0.08 ms and with 3369 0.33 ms, of the 16.7 ms in a frame, without drawing. The game sends 60 pictures in a second, and the main window rests. FluidUI 3.2.0 counts each repaint as two changes (`accessibilityPublication.version` goes up in `Stage.settleUpdate` and again in `Stage.Draw`), so it tells screen readers about the whole window twice for each picture. Measured in throwaway copies:

| | Editor |
|---|---|
| As it is | 83 % |
| FluidUI counts once | 59 % |
| 30 pictures in a second | 47 % |

FluidUI counts twice on purpose, for drawing that changes what there is to say, and has tests for it. What it can leave out: on macOS, `nativeAdapter.publish` sets about 18 values of every element, also of those that say the same as before. Skipping these took `effect` from 83 to 47 % by itself.

**Step 3, `effect`, 2026-12-31.** A preview that plays sends 30 pictures in a second. What the user does is still shown at once. `effect` went from 83 to 45 %. With the change in FluidUI as well it is 29 %, which is within the target. Wails has made that change already, on 2026-12-25 (`9bfec9a80`), after 3.2.0: with the nightly version of 2026-12-31, `effect` takes 25 to 29 %. Gomeng stays on releases, so this comes with 3.3.0.
