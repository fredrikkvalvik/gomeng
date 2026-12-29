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
