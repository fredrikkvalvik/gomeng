# Plan 052: Workbenches, part 3: working on the surface, with a small map editor

**Status:** signed off by the owner, and then corrected after a review. It is built after plan 051, and waits for the owner's review.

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

## Outcome

Built as planned, in six steps, with these differences:

- **New besides the plan:** `t.Spot`, a place where a stroke can begin or end but that cannot be dragged. Without it, a mode for connecting would need handles, and a drag on those moves them. `data.Together` makes several edits one try, for a drag of several places. The protocol is version 40.
- `Spawn` after `Show`, or the other way around, is refused at any time, not only in the function of the preview.
- `Brush` now also begins only after the click distance, like every stroke.
- The shortcuts that the editor keeps are the same on all systems. While the user drags something, actions wait: they do nothing.
- In a narrow window the modes come below the buttons of the preview. At first they covered them.
- The places of a stroke are rounded to less than a point, as for a handle. At first files had numbers such as 214.54775458570526.
- Some changes were made with short scripts, not with the edit tool.

**Faults from before, now fixed:**

- Sometimes a new window had the menu bar of the main one. Two goroutines set it, and the older could come last. No test can show it; four openings in real windows had the right one.
- One Cmd+Z too many in the window of a new entry took back the making of the entry, and the window closed. That is the likely reason why the window of a new tower closed in the trial of plan 051, though nobody can prove it now. Undo stops there now, with a test. This changes a point in the Outcome of plan 050.

**Clicks into number fields,** left over from plan 051: the fault was in the trial, not in the editor. FluidUI asks in every frame where the real mouse is, and that was somewhere else than the clicks that the program sent. With the pointer reported at the click, the cursor goes into the field, typing works, and so does dragging the number.

**Measured** in real windows in a dev build on an M1 Max: the time from a movement of the pointer until the editor gets the new picture, for 60 movements, and the pictures in a second of steady dragging.

| Places | Middle | 90% | Pictures per second |
|---|---|---|---|
| 4 | 33 ms | 36 ms | 57 |
| 100 | 66 ms | 82 to 90 ms | 10 to 12 |

With 100 places all selected, it was 68 ms. The two measurements of the review, 26 and 47 ms, were done in another way.

**Tried in real windows** on macOS, with events that a program sent to the windows. That is not a hand on a mouse:

- Point 1 of "How you verify": all of it, on an empty map. Each step was undone on its own, and redone from the menu bar.
- Point 2: the selection stayed when a mode got another name and the code of an action changed.
- Shift+click, the key Delete with one place and with two, a double click on a path, the hand button, and Duplicate right after typing a name.
- The guide's chapter in a new game that was made from the same files as **New Project…**, with the engine of this branch. The last step, which adds an entity with a script in the main window and plays, was done in the scene file and checked by a test, not in the window.
- The cannon of `defense` in its workbench: it opened with its panels, and it shot at the goblin.

**Only tests cover** the shortcuts for Linux and Windows, `Show3D`, `Stroke3D`, `Spot3D`, an endless loop in the function of a surface, a shortcut that the editor needs itself, and mistakes such as the same ID twice.

**Not tried:** point 3, a plain mouse in the hand; a pen or a real trackpad; Linux and Windows; and a workbench in 3D or in a package in a real window. Cmd+Shift+Z did not arrive when a program sent it.
