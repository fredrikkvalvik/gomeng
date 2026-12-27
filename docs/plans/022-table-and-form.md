# Plan 022: Table and form in the editor

**Goal:** the owner changes cards, towers and enemies in the editor, sees all of them side by side, and picks what they refer to from a menu. It works for the data of every game, with nothing written for it.

## What it looks like

- **A list of the types** is under the entities. A click on one shows its **table** where the scene is. An arrow goes back to the scene, and so does choosing an entity.
- **The form** is the inspector: it has the fields of the selected row. So both views are there at once, and need no button to switch.
- **In a cell,** a double click or Enter edits text and numbers, opens the menu of a reference or a choice, and turns a switch. A list or a group says what is in it ("3 levels").
- **A field that the file does not have** shows its starting value, greyed. Clearing it in the form takes it out of the file again.
- **Buttons and menu:** add, duplicate, delete, rename, move up and down. The actions for entities do the same for entries while a table is open.
- **Script fields** that are a `Ref` or have choices get the same menus in the inspector.

## Rules

- **The editor owns the data while it runs,** as it does the scene. The game gets the data with `Begin`, beside `GameState`, and each edit as a message of its own. It does not read the files itself then, or a saved file would throw away edits to another one. For this, a game connects to the editor before it loads data and scenes. Today it does so after, and a broken file would keep every new build from starting.
- **Edits** are plain data: `SetField{Type, Key, Field, Value}` with the whole top-level field, where no value means "not in the file"; `Add`, `Remove`, `Move` and `Rename`. Applying one returns its reverse, as in `scene`. They are sent also when the game could not load the scene. The data for a new build is copied at the moment from which edits are sent again, so that none counts twice. A new entry gets the first free key, such as `new-2`, and a copy that of its original with a number.
- **The editor judges them,** with the types it got from the game and the same check that the game uses for its warnings. The game takes them all, so nothing has to be taken back later, and does not check or warn itself. A problem says its type, key and field, so that the table marks the cell.
- **One history.** A step is a list of edits, each with its document: a scene or a type of data. Plan 024 needs several for a rename that takes its uses along. Undo opens the document that it changes, and selects the entry. Undo of an added entry that is in use by now is refused like deleting it, and the step stays. Replacing a document, by loading it or opening another scene, drops only its own steps.
- **Rename and delete** are refused if something in the data, or a field of a script or component in a scene or template, refers to the entry. The editor lists where. Keys in Go code are not found, and the message says so.
- **Saving** writes everything that has changed. It first looks if any of the files has changed on disk, and asks once if so. Each is written to a new file that then replaces the old one.
- **Changed on disk:** loaded at once if that type has no unsaved edits, and otherwise the same question as for scenes.
- **A file that cannot be read** leaves the last good table, or an empty one, read-only, and shows why. The editor never saves over it. A file without a type in the game is listed, and read-only.
- **Opening another scene** asks only about unsaved edits to the scene. Closing the editor asks about all.
- **Without a game that builds,** the types are those of the last time it did, as long as the project is open. If the editor starts with a game that does not build, tables are read-only until it does.

## What FluidUI's `DataGrid` needs

Tried in a real window, except that moving is off while sorted.

- **Reordering columns breaks editing:** a double click then edits another column than the one under the pointer. `OnColumnsChange` therefore puts the order back and keeps only the widths.
- **It never scrolls sideways,** but squeezes: 11 columns cannot be read in a window 840 points wide. It gets a width of its own, inside a `ScrollArea`. Then scrolling, clicking and editing work.
- **A column needs a width** that depends on its kind, and its title in full.
- **Enter commits a cell that nobody touched,** so the text is compared with what was shown.
- **A menu must open by itself** after the double click, and its options cannot be empty: "(none)" stands for no reference. No key can look like that.
- **An editor function may return nothing.** That is how a switch turns and, in plan 024, how nested data opens.
- **The footer** with pages is hidden, and one page holds everything.
- **Clicks on headers sort.** Moving is off while sorted, and says why.
- **Columns are fixed** when it is made, so another type, or a changed one, makes a new grid.

## Steps

1. **Edits.** `engine/data` gets the edits with their reverse, and problems as data in place of texts. New fields are written in the order of the Go type.
2. **Protocol and game.** Connecting before loading. The types from the game, and the shapes of the fields of scripts and components, sent again when scripts reload. A field that has no shape, such as a map, is left out of them and shown as today; the data in `Begin`; the edits. The game stops reading data files while an editor is connected.
3. **Session.** Documents, one history over them, saving, following the files, and the search for what refers to an entry: it needs scenes, templates and unsaved edits. Scenes move to it first, with no change that can be seen and all tests as they are.
4. **Form.** A field of the inspector makes its edit through a function, so that it can be of a scene or of data. Which row it gets depends on its shape, not on its value: `speed = 2` is still a number with decimals. Rows for references and choices.
5. **Window.** List, table, actions, undo that shows its document.
6. **Tests and docs.** Session tests with a made-up game: undo across a scene and data, a file changed on disk, a rebuilt game that keeps unsaved data, no game at all. The guide's exercise from plan 021, a new tower and its card, is done in the editor too.

## Where it meets plan 023

| File | This plan | Plan 023 |
|---|---|---|
| `engine/scripting/manager.go` | takes data and edits from the editor | tells the engine when sheets have changed |
| `editor/ui/inspector.go`, `model.go` | menus, edits through a function | a menu of animations |
| `protocol` | new messages, new `Version` | nothing |
| `engine/engine.go`, `editing.go`, `scripting/host.go`, `interpreted_dev.go`, `script/data.go` | in step 2 | after that step |
| `examples/defense` | only tried, not changed | the enemies move to sheets |
| `status.md`, `decisions.md` | written when merging | the same |

Steps 1 and 2 are merged first. From there, steps 3 to 5 and the engine and games of 023 are built side by side. The sheet editor of 023 waits for step 5.

## Not included

Editing nested values, also a `Sprite` inside an entry; a search for all uses (both 024). Previews, and pictures in cells (025). Filtering, editing several rows at once, copy and paste of cells, new types from the editor, columns in another order, and a window of its own for a table.

## How the owner verifies

1. `mise run editor defense`, choose the enemies, and change the health of the goblin in the table. The form follows. Do it the other way round.
2. Press Play and change the speed of an enemy: the next one that comes has it.
3. Let a card build another tower, with the menu. Try to delete that tower: the editor says what uses it.
4. Move an entity, change a card, and press Cmd+Z twice: each time the editor shows what goes back.
5. Break the Go code, change a number, save, repair the code: the number is there.

## Outcome

Built, and waits for the owner's review.

Steps 1 and 2, the edits and the messages:

- `data.Apply` with `SetField`, `Add`, `Remove`, `Move` and `Rename`; `data.Check` returns `Problem`s; `api.Types` has the types of data and the fields of scripts.
- The messages `Types`, `LoadData` and `ChangeData`, and `Begin.Data`. A game connects before it reads anything, so a broken file no longer keeps it from starting.
- The shapes of the fields of components are not sent, because the editor has the package `scene` itself. Plan 023 describes them there when it needs them.
- So that nothing got worse meanwhile, `editor/session/gamedata.go` already gave the game its data, followed the files and showed what does not fit. Step 3 built on that.

Steps 3 to 6, the editor, were built by an agent in a worktree of its own:

- All five points under "How the owner verifies" were tried in a real window, on a copy of `defense`. The entity was moved by its field, not by dragging.
- If data changes while a new build takes over, the new game gets all data again instead of the single edits, so none can count twice.
- Lists of words are edited in cells, with commas between them; a `Vec2` only in the form; a cell with a switch says yes or no.
- "Add Entity" is now "Add". While a table is open, the menus and shortcuts are for its entries.
- FluidUI's grid crashes when a screen reader asks for it before its first frame. It always gets a layout, which avoids that, and a test checks it.
- For 024: `takeBack` and the comparison of problems in `fitted` count on steps with one edit to the scene, and on paths that do not shift when a row is removed.
