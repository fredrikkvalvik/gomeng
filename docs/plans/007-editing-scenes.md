# 007: Editing scenes (milestone 5, part 2 of 3)

**Goal:** build a scene in the editor from start to finish, without opening the scene file.

1. **Try dragging in the tree first.** FluidUI shows where something will land, but the dragging is ours to handle. If it works badly, a "Move to…" menu takes its place.
2. **Save.** Cmd+S writes the editor's copy to the scene file. The title shows unsaved changes, and closing the window asks before losing them. If the file changes on disk, the editor loads it when there is nothing unsaved; otherwise it says so, and asks before overwriting.
3. **Undo and redo.** Cmd+Z and Shift+Cmd+Z cover everything in this plan and value edits. In a text field that is being typed in, they undo the typing. They work while the game plays, and Stop does not clear the history.
4. **Entities.** Add, duplicate and delete with buttons above the tree, a right-click menu and shortcuts; children come along. Rename at the top of the inspector. Drag in the tree to change parent or order. An entity keeps its place on screen when its parent changes.
5. **Components.** An Add component button lists `Sprite` and the scripts by name. Each header has a remove button. A sprite without an image draws nothing.
6. **One kind of mechanism.** Each of these is an edit that the editor and the game apply with the same code, and applying it returns its undo. The game keeps running, and can refuse an edit.
7. **Tests and docs.** Fast: every edit with its undo, save and load, shortcuts and menus. Slow: build a scene in a session with the real game, save it and load it again. The working docs and the guide are updated along with the code; the guide's walkthrough adds its square in the editor.

**Not included:** selecting several entities, copy and paste between scenes, creating or switching scenes, a file picker for images, and editing lists and structs.

**The owner verifies:**

1. Add an entity with a sprite and the `Mover` script, and press Play.
2. Drag it onto Square, so that it follows along.
3. Undo everything step by step, then redo it.
4. Save, restart the editor, and check that it is all there. The file's diff in git shows only what was done.
5. Make a change and close the window: it asks first.

## Outcome

Built 2026-12-27. The owner: "i tested and it worked well!"

- Dragging in the tree works, so there is no "Move to…" menu.
- Checked in the real window with simulated input: adding, renaming, components, dragging, the right-click menu, saving, undoing back to the original file, redoing, and the question about a changed file. The guide's walkthrough was followed the same way.
- Not checked: shortcuts through the macOS menu bar and the window's close button, because simulated input bypasses both. Fast tests cover what they lead to.
- FluidUI undoes typing by pressing Cmd+Z again, which came back to our own shortcut forever. `model.passKeys` lets the second one through.
- The slow test of the session failed, because it expected the example's square to turn the other way. `go test` had shown an old result from its cache, since the game is in another module. `test:full:editor` now runs without the cache.
