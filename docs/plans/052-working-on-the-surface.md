# Plan 052: Workbenches, part 3: working on the surface, with a small map editor

**Status:** signed off by the owner, and then corrected after a review. It is built after plan 051.

**Goal:** a workbench of a game can have modes, actions, a selection and free drawing on its surface. A small, hand-made world map shows all of it. The map is an example to copy and a test of the API, not the base of a real game.

## What games get

1. **A surface that follows its value.** With `p.Show(id, template, at, message)` the function says what is there now, and `Spawn` still means once. It runs again when the value, the selection or something remembered changes, and while dragging.
   - The same ID stays the same entity, and always gets the message. With another template it is a new one. What is not shown again goes away, and what is gone by itself comes back.
   - The same ID twice, or `Spawn` together with `Show`, is a mistake that shows on the surface.
   - A preview without `Show` starts over after a change, as before. `RegisterPreview` can use `Show` too.
   - A surface may be empty. Then it shows the game's screen, so that the first thing can be placed.
2. **Modes:** `w.Mode("Connect", connect)`, with a function like that of a tool. A toolbar on the surface shows them, and one is active at a time.
3. **Actions:** `w.Action("Duplicate", script.Shortcut{Key: "D"}, duplicate)`, in the menu bar and with their shortcut while that window has the focus.
   - A shortcut is a letter or a digit, together with the main key of the system: Command on a Mac, Ctrl on Linux and Windows. `Shift` can be added. There is no `Alt`, which types characters on many keyboards.
   - If the editor needs the same shortcut in that window, the action stays in the menu without it, and the log says so. An older game can then not break with a newer editor.
   - A list with the focus comes first. What the user types is finished before an action runs.
4. **One selection for all parts:** names, the same as those of the handles. `t.Selected()` returns them and `t.Select(…)` changes them, in place of what tools have today. A surface can read them. It is not in the data or in undo. Names of things that are gone stay, and are skipped, so what undo brings back is selected again.
5. **One gesture for drawing:** `t.Stroke()` returns the whole movement since the press, without gaps, and what was under its start and its end. Each time, the tool works from the value before the gesture. Only the end is stored, as one step to undo. Escape, undo and new code drop it. `Brush` becomes a small helper on it.

## With any pointer: a mouse, a trackpad or a pen

6. A click selects. Dragging a selected handle moves all that are selected. The key Delete runs the action Delete, in every mode.
7. In 2D and in a workbench with modes, a drag on an empty place draws a box to select, unless the mode uses the gesture itself. Everywhere else, dragging does what it does today. What is under the pointer comes in this order: moving the view, a handle, a line, then the box or the gesture.
8. Moving the view has a button in the toolbar, besides Space and what the pointer can do. So it needs no keyboard and no wheel.
9. Shift+click adds to the selection.
10. A tool is told what the user does (select, drag, draw, delete), not which button or key it was.

## General, not for one game or computer

- Nothing in the engine, the editor or the protocol knows of maps, places or paths.
- The review wrote the API out for four other workbenches. A tile painter, a timeline of waves and a way for enemies fit. A dialogue over many entries does not, and is not included.
- Tests cover the shortcuts of all three systems. Trying it by hand on Linux and Windows is still to do, and the outcome says so.
- The guide says "two fingers" where that only moves the view on a Mac. That is corrected.

## The example, `examples/worldmap`

11. One entry of data is one map: places (fight, shop or boss, with a name) and the paths between them.
12. Three modes, Select, Add and Connect; one panel for what is selected; Duplicate and Delete. About 250 lines with the game's own part, which only shows the map.

## Steps, each useful alone

1. The surface that follows.
2. Modes.
3. The pointer: the gesture, and the order of item 7. This is the largest.
4. The selection, with the box and Shift.
5. Actions.
6. The example, and a guide chapter that builds it.

## Limits

- With 100 places, a picture came 26 ms after a drag in one measurement and 47 ms in another, and with 400 a step took 130 ms. That gets measured again, not improved.
- No picture of a tile under the pointer before it is painted, and no zoom in one direction only.
- On some keyboard layouts, letters are in other places than FluidUI thinks, such as A and Q on a French one. That is so for the editor's own shortcuts too.
- Not included: random maps, small previews in panels, painting large tile maps, workbenches for entities or for many entries at once, and any change to `defense`.

## How you verify

1. Start with an empty map. Add three places, connect them, select two with a box, move them, duplicate them, and undo each step on its own.
2. Change the code of a mode while the window is open, and see the selection stay.
3. Do all of it once with a plain mouse.
