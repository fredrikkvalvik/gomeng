# Plan 040: Finding your way in the editor

**Goal:** in a game with hundreds of scenes, templates and entries of data, the user gets anywhere at once, and always sees what they are in.

**Signed off** on 2026-12-29. The owner chose the layout from clickable mocks. A fresh agent researched other tools, and another reviewed the draft.

**Problem now:** scenes and templates share one flat menu and look alike. Data is a small list below the entities, and a table takes the place of the scene. Leaving a scene with edits asks a question every time. What each panel shows is fixed.

## Rules

Moving around:

1. The project view shows scenes, templates and data. Opening a scene or template there shows what is inside, and an arrow leads out again, while the scene stays in the middle. With a table open, it shows the project with the table marked. Escape leads out only while the view has the focus and its search is empty.
2. A path above the middle says what is open, with buttons for back and forward. Each place keeps its selection and view. The shortcut must work on a Nordic keyboard, where brackets need Option.
3. Opening something never asks about saving. What has unsaved edits stays in memory, with a dot, and Cmd+S saves all of it. Undo first opens the scene that it is about. If one of the files changes on disk, the question names it.
4. An open scene shows a template as it is in the editor, also unsaved. The game's `Spawn` and previews use it after saving.
5. Opening a scene or template ends play, as before. Tables, search and the project view do not.
6. Cmd+P goes to anything: scenes, templates, tables, entries, entities of the open scene, scripts, files and commands. The best matches come first, and of those the ones that were open last.

Telling things apart:

7. Each kind has an icon and a colour, the same everywhere. A template also has a frame and another background in the middle. The start scene has a house. The global scene has a globe and is on top.
8. Scenes and templates can be put under a name by dragging. If a scene or template has that name, it is the parent; otherwise the name is a plain group. This is only for people: the game does not know it, and no file moves. Numbers in names sort as numbers.
9. An entity that shares its name with a sibling also shows its script or main component.

Making things:

10. `+` makes a scene or template in the list, with its name ready to type. A scene can begin as a copy of another. A button makes a template of an entity.

Panels:

11. There are three panels: left, right and bottom. Each can be resized and hidden, and has a menu that chooses its view. The middle is for what is open.
12. A view is registered once and works in every panel: project, inspector, files, log, and a table of data. Panels know nothing about views. A view is in one place at a time, so choosing it elsewhere moves it. Two different tables can be open.
13. The inspector shows what was clicked last, in the scene or in a table.
14. A shortcut belongs to a view, wherever that is. A command brings back the first layout.

Files:

15. `.gomeng/` in the game's folder has the settings of the editor. Any `name.toml` there can have a `name.local.toml`, which git ignores by a `.gitignore` in the same folder. The local one counts, setting by setting; tables merge, lists are replaced.
16. `editor.toml` has the names that scenes and templates are under, one sorted line for each, and the layout of the project. Names that do not exist are kept, or changing branches would lose them. The local file cannot change the names.
17. What the user changes in the layout goes to `editor.local.toml`, as do snapping and what was open. A command makes the layout that of the project.
18. The command that opens code stays with the computer. A game from somewhere else must not choose what runs.

## Steps

Each leaves an editor that works, with its part of the guide.

1. Several scenes and templates stay open in the session, with one history. Where something is used is remembered for each file. A generated game with 200 scenes, 200 templates and 5000 entries is the test for this and the later steps.
2. Panels, views, and the files in `.gomeng/`.
3. The project view, the path, back and forward, kinds and colours.
4. Putting things under names.
5. Making things in the list.
6. Go to anything.

**Found out:** a scene can keep its undo when a template that it uses changes. Only if the template gets or loses components, the steps about the scene are lost.

**Later, each with a plan:** renaming, duplicating and deleting scenes and templates; a page with pictures of everything; views that a game registers itself; sorting, filtering and changing many entries at once; a shorter inspector.

## Outcome

Built on 2026-12-29, one commit for each step. Each step was tried in the real editor, with `quest`, `cards` or `defense`.

- What each panel shows, its size, the open scene and the snapping are now in `.gomeng/` in the game's folder. Snapping that was chosen for a computer before that is lost.
- FluidUI has no field in a row of a tree. The name of something new is typed in a field that lies over its row.
- Commands are in Cmd+P too. One that needs a selection does nothing without one, as in the menu bar.
- Going to a file searches for it in the Files panel, where it could otherwise be far down.
- Searching 20 000 names takes 7 ms.
- Two tests of the examples read every TOML file of a game, and failed on the editor's own settings as soon as somebody had opened an example. They skip those now.

**Review** on 2026-12-29: the owner finds it far better than before.
