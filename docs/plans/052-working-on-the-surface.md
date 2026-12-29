# Plan 052: Workbenches, part 3: working on the surface, with a small map editor

**Status:** signed off by the owner. It is built after plan 051, and what the review finds is worked in before that.

**Goal:** a workbench of a game can have modes, actions, a selection and free drawing on its surface. A small, hand-made world map shows all of it. The map is an example to copy and a test of the API, not the base of a real game.

## What games get

1. **A surface that follows its value.** With `p.Show(id, template, at, message)` the function says what is there now. It runs again after each change and while dragging. The same ID stays the same entity, and what is not shown again goes away. A surface without `Show` starts over, as before.
2. **Modes:** `w.Tool("Connect", connect)`. A toolbar on the surface shows them, and one is active at a time.
3. **Actions:** `w.Action("Duplicate", script.Shortcut{Key: "D"}, duplicate)`, in the menu bar and with their shortcut while that window has the focus. A shortcut always goes with the main key of the system, which is Command on a Mac and Ctrl on Linux and Windows; `Shift` and `Alt` can be added. So a game never names a key that only one system has. One that the editor needs itself, such as the one for saving, is an error when the game starts.
4. **One selection for all parts:** a list of names, the same as those of the handles. `t.Chosen()` reads it and `t.Choose(…)` changes it. It is not in the data or in undo.
5. **One gesture for drawing:** `t.Stroke()` returns the whole movement since the press, and what was under its start and its end. Each time, the tool works from the value before the gesture. Only the end is stored, as one step to undo; Escape drops it.

## With any pointer: a mouse, a trackpad or a pen

6. A click selects. Dragging a selected handle moves all that are selected, and Delete removes them.
7. A drag on an empty place draws a box to select, unless the mode uses the gesture itself. The view moves as everywhere else in the editor. Everything can be done with a mouse that has one button and no wheel; the rest only makes it quicker.
8. Shift+click adds to the selection. FluidUI does not tell a surface about Shift, so this needs a way around. If there is none without changing the library, it is left out.
   A tool is told what the user does (select, drag, draw, delete), not which button or key it was.

## General, not for one game or computer

- Nothing in the engine, the editor or the protocol knows of maps, places or paths.
- Before it is built, the API is written out for three other workbenches: a tile painter, a timeline and a dialogue. What does not fit is solved, or named here as a limit.
- Tests cover the shortcuts of all three systems. Trying it by hand on Linux and Windows is still to do, and the outcome says so.

## The example, `examples/worldmap`

9. One entry of data is one map: places (fight, shop or boss, with a name) and the paths between them.
10. Three modes, Select, Add and Connect; one panel for what is selected; Duplicate and Delete. About 250 lines with the game's own part, which only shows the map.

## Steps, each useful alone

11. The surface that follows. Then selection, with the box. Then modes. Then the gesture. Then actions. Then the example and a guide chapter that builds it.

## Limits

12. Up to about 100 places drag smoothly: a step took 26 ms in the prototype, and 130 ms with 400. That gets measured again, not improved.
13. Not included: random maps, small previews in panels, painting large tile maps, workbenches for entities or for many entries at once, and any change to `defense`.

## How you verify

14. Add three places, connect them, select two with a box, move them, duplicate them, and undo each step on its own.
15. Change the code of a mode while the window is open, and see the selection stay.
