# Plan 050: Workbenches, part 1: one type for every window

**Goal:** a window of the editor is a `Workbench`: a surface, panels around it, and the things it owns, with undo for just those. Today's editor becomes the first one, and looks and works as before. A second kind proves that the type is general: any entry of data can be opened in a window of its own.

Part 2 (plan 051) lets a game describe its own with `script.RegisterWorkbench`, with a map editor as the first. Nothing of that is built here.

The idea is the owner's. A trial ran two windows on one game without changes to FluidUI, and research looked at Unity, Godot, Unreal, Blender, VS Code, Tiled and others. A fresh agent reviewed the draft and tried its undo rules in a copy.

## The words

- **Editor:** Gomeng's app, and nothing else.
- **Workbench:** a window for working on one thing. The **main workbench** is the one for the scene.
- **Surface:** the large area in its middle, drawn by the game.
- **Panel:** an area around that.
- **Tool:** a small helper for one value, in the inspector (plan 048).

## What belongs to what

| The project, shared | A workbench, one each |
|---|---|
| the running game, documents, saving, files, types, log | window, focus, open tool, view and zoom, panels, dialogs |
| who owns what, and the list of steps | what it owns, and its own questions to the game |

## Ownership

1. A workbench owns a set of places: entries of data, or whole tables. The main one owns all that no other does. Here, a workbench opens one entry, with the parts that only it uses. Entities come in plan 051, and need no other rules than these.
2. Only the owner changes a thing. All others see it, live. Where it is locked, its fields are read-only, with a button that brings its workbench to the front.
3. The session checks this before anything happens: for an edit, for one that is only tried, and for undo and redo. No window or tool has to think of it.
4. If a tool also changes other entries, its workbench takes those too, if they are free. If not, the whole step is refused, and the message names the workbench that has them.
5. Deleting or renaming a thing that is open elsewhere is refused by the same check. An entry is renamed in the main workbench only.
6. Opening what is open already brings its window to the front.

## Undo

7. There is one list of steps, in the order they were made. Undo in a workbench takes the newest one about what it owns. In the main one, it takes the newest that is about nothing that others own.
8. A step about things of two owners is refused, with the name of the other. It waits until that one is closed.
9. A new edit clears only what its own workbench could redo.
10. So closing a workbench moves nothing: its steps are in the list already, and the main one can undo them one by one.
11. An entry or entity that comes back goes to the end of its list if its old place is not there any more.

## Windows

12. Menu items and shortcuts go to the workbench with the focus. They belong to `Workbench`, not to panels.
13. Saving is for the whole project, from every window.
14. Closing the main window closes all, after the usual question. So does opening another project. Cmd+W closes a workbench that is not the main one.
15. If the thing is gone, because its file changed or was reverted, its window closes. If the game crashes, the window stays, and the data can still be edited.

## The second kind

16. An entry gets a button that opens it in a window. The surface is its preview, and a panel has its fields and tools. One without a preview has only the panel.

## Steps, each useful alone

1. **Undo by owner** in the session, with a test for each rule and for the cases that the review found.
2. **Measure two previews at once** in a dev build. If that is too slow, stop and tell the owner.
3. **State of the project and of the window are apart** in `editor/ui`, one group of fields for each commit. No visible change.
4. **The `Workbench` type,** and the main one made with it. No visible change.
5. **Previews and the scene have a name** in the protocol, and the game can show several. Each window gets its own answers.
6. **`editortest` can have several windows.**
7. **The second window,** menus that follow the focus, and the button. The guide gets a section.

After steps 3 and 4 all tests pass unchanged, apart from names that moved.

## Not included

- `script.RegisterWorkbench`, workbenches for entities, raw input on a surface, new controls, the map editor: plan 051. Leaving a scene will be refused while something in it is open.
- Several views of one thing, moving panels between windows, remembering which windows were open.
- Rules for how the protocol may change (the owner put that off).

## How you verify

1. Use the editor as always, and notice nothing.
2. In `defense`, open the cannon in a window. Drag its trajectory, and see the preview move.
3. Change something in the scene, then something in that window. Cmd+Z in each takes back its own.
4. Try to change the cannon in the main window. It is locked, and the button brings its window to the front.
5. Close the window, and press Cmd+Z in the main one. It takes back the last thing you did there.

## Outcome

Built. The owner has not reviewed it yet.

**What differs from the plan**

- Steps 6 and 7 are one commit: a test cannot use several windows before the editor has them.
- `data.Move` past the end also goes to the end, like putting something back.
- Undo is also refused if it would bring back a reference to an entry that another workbench has since deleted. A step about things of two workbenches holds back the older ones until the other window is closed.
- Undo in a window can take back the step that made its entry. The window then closes. (Changed in plan 052: undo stops there.)
- Following a reference in the window of an entry shows it there if the window owns it. Otherwise the main window comes to the front with it.
- Problems show only in the window where they came up. A question, such as saving over a changed file, always comes in the main window.
- Whether a window has a large preview is decided when it opens. Its panels are not remembered. New, opening another project, settings and exporting are only in the menu bar of the main window.
- Pick, Measure and Touch belong to the scene, which only the main window has, so they have no name in the protocol.
- The game keeps one spare preview ready, so that a window opens faster.
- Two tests of step 1, in `edit_structure_test.go` and `engine/data/edit_test.go`, expected an error for a place past the end. Rule 11 changes that, so they changed too.
- A small fault is gone: Space let go over the preview was not noticed.

**Measured** in step 2, in a dev build of `defense` with the scene at 1600 by 900 and a preview of 900 by 340. One update has 16.7 ms.

| Second preview | Median | 95% |
|---|---|---|
| None | 3.4 ms | |
| 900 by 340 | 4.5 ms | |
| 1600 by 900 | 5.9 ms | 9.1 ms |
| 2560 by 1440 | 8.8 ms | 12.5 ms |

The scripts went from 0.24 to 0.42 ms. A preview takes about 90 MB of memory. Both were ready after 1.2 s, and the longest update meanwhile took 14.3 ms.

**Tried in real windows,** on a copy of `defense` on macOS, with clicks, drags and keys sent to the windows by a program: points 2 to 5 above; saving from the window; undo and redo from the menu bar; an entry without a preview; an entry that is deleted from its file; a game that is killed and run again; closing with Cmd+W and with the red button; and closing the main window and quitting with unsaved edits. That showed a fault that no test could: a new window had the menu bar of the main one. It is fixed.

**Only tests cover** opening another project with a window open, a file that changed on disk when saving from the window, following references, refused steps, and lists with a locked row.

**Not tried:** other systems than macOS, more than three windows, two displays, full screen, and working by hand for a longer time. Point 1 has only been checked by the tests that were there before, which did not change in steps 3 and 4, and by looking at the main window. Shift+Cmd+Z did not work with the keys that the program sent, in either window, and neither window was tried with a real keyboard; **Redo** in the menu bar did work.

**What of the main window does not fit the type.** It is made with `setSurface`, `addPanel` and `addActions`, like the window of an entry. These parts are not, and are input for plan 051. Line numbers are those of this plan's last commit.

- `editor/ui/main_workbench.go:24`, `panels.also`: there is a panel for each table of the game, and they come and go while it runs. `addPanel` is called once.
- `main_workbench.go:93` and `:103`, `middleElement` and `middleView`: the middle is a scene, a table or a sheet, depending on what is open. A surface is one thing.
- `main_workbench.go:114`, `:130` and `:137`, `tableView`, `leaveTable` and `takeFromMiddle`: a table can move between the middle and a panel, so the surface and the panels have to know of each other.
- `main_workbench.go:144` and `:180`, `keyInScene` and `takeBackFocus`: keys that depend on what has the focus and on being held down. An action has one shortcut and no "let go".
- `main_workbench.go:64`, `dialogs`, and `actions.go:541`: dialogs are laid over the whole window, and belong to no panel.
- `main_workbench.go:73`, `others`, and `:74`, `drawn`: rows in the inspector that only the scene needs, such as those for an entity.
- `window.go:218`, `toolbar`: buttons that show a state, such as playing or snapping, and hide when they do not apply. An action has a name and a function.
- `window.go:232`, `statusBar`: it shows the state of the game, not of the workbench.
- `places.go:129`, `pathBar`: it goes to other scenes and back, and a window for one thing goes nowhere.
- `projects.go:110`, `startPage`: it is there when no project is open, so before there can be a workbench.
- `actions.go:61`, `inTableOrScene`: the same action means something else in a table and in the scene.
- `actions.go:209` and `:219`, `menuOptions` and `entryOptions`: some actions are also in the menu of a row, and an action cannot say where else it belongs.
- `actions.go:109`, `:122`, `:135` and `:146`: the items of the system and **Open Recent** are no actions, because the system fills in the first, and the second changes.
- `main_workbench.go:21` and `:23`, `home`: the order of the panels gives left, right and bottom. The preview and the log both begin at the bottom, so they say so themselves. The window of an entry does too, at `entry_workbench.go:87`, because its only panel is on the right.
