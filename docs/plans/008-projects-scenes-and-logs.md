# 008: Projects, scenes and logs (milestone 5, part 3 of 3)

**Goal:** open any Gomeng game in the editor, move between its scenes, and see what it logs without looking at the terminal. This finishes milestone 5.

## 1. Tests without a game window
- Dev builds get a windowless mode: the same game loop without opening a window or drawing. The slow editor test uses it, so `check:full` never opens anything.
- What it cannot catch is a fault in the drawing itself. I check that in the real window when drawing code changes.

## 2. Opening projects
- **File > Open Project** (Cmd+O) picks a game's folder. **Open Recent** lists the last ones.
- Started without a folder, the editor opens the last project, or a start page with an Open button. `mise run editor` still opens the example.
- A folder that isn't a Gomeng game gives a clear message, and the current project stays open.
- Unsaved edits are asked about first, as when closing.

## 3. Several scenes in one game
- A menu above the tree lists the files in `scenes/`. Picking one opens it in the editor and the running game, paused.
- **New Scene** asks for a name and creates an empty scene file.
- `main.go` still decides which scene players start in. Switching scenes from a script comes in milestone 6.

## 4. Log panel
- The game's log messages, `print` output and crashes go to a panel at the bottom that opens and closes. It keeps the latest 1,000 lines, also across restarts.
- Warnings and errors stand out, and a filter can show only those. **Clear** empties it.
- Log messages say which script and entity they came from. Clicking one selects the entity.
- Current build and script errors keep their own strip, since they are about now, not history.
- The terminal still gets everything too.

## 5. Tests and docs
- Fast tests: switching projects and scenes with unsaved edits, bad folders, recent projects, and the log's limit and filter.
- Slow test: the real game, windowless, with a second scene and a log message from a script.
- The guide gets opening a project, using several scenes and reading the log. The working docs follow the code.

## Not included
Creating a new game from a template, renaming or deleting scenes, opening code in your own editor from an error, and reloading images.

## The owner verifies
1. Run `mise run check:full`: no window opens.
2. Make a new scene, add an entity, save, and switch back and forth.
3. Add `ctx.Log("hello")` to `Start` in `mover.go`, then press Stop and Play. The line shows in the log, and clicking it selects **Square**.
4. Copy `examples/mover` to `examples/second` and open that folder with Cmd+O, then go back through Open Recent.

## Outcome

Built 2026-12-27. The owner: "the testing went fine".

- The windowless game does not even register as an app with macOS. The slow session test takes about 8 s, as before.
- If the game cannot load a scene, any edit now makes it load the whole scene again. Before, it refused the edits that would have repaired it.
- The button for the log counts errors, not lines: one crash is hundreds of lines.
- Checked in the real window with simulated input: the start page, making, opening and saving scenes, the log, and a crash. Not checked there: the folder dialog and Open Recent, because simulated input does not reach macOS's own menus and dialogs. Fast tests cover what comes after them.
