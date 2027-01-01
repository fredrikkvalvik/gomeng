# Plan 069: The structure of the editor

Signed off by the owner on 2027-01-01.

## Why

Most of the code is in parts that are small and clear. The editor has a few that hold too much:

- `editor/ui` is one package with about 19,000 lines. Its two main types, `model` and `workbench`, have 237 methods together. Of the last 300 commits, 72 changed `model.go` and 67 `window.go`, so agents that work at the same time meet there.
- `Session` in `editor/session` has 132 methods and does four jobs under one lock: settings, building and starting games, the documents being edited, and keeping the running game in step.

Borders that the compiler enforces do for the structure what [plan 068](068-typed-values.md) does for values.

## What the map says

An agent measured what depends on what, at commit `a40616a`, and read the code at the borders.

- **`editor/ui` stays one package for now.** 62 of its 67 files depend on each other in a circle. The inspector, the previews and the workbenches are a knot of about 7,000 lines. There is one clean border, between the main window and what all windows use, but it would export over 600 names, and 42 of 75 commits crossed it.
- **`editor/session` can be split.** 2,600 of its 5,900 lines never touch `Session`.

```
ui -> session -> documents
   |         \-> launch
   \----------> settings
```

## Steps

Each step is small, and changes nothing that the user can see, except for the search in step 2.

1. **Remove duplicates.** Looking up a field by its name is written four times, finding an entry by its key twice, and waiting for the game's answer three times. The scene and the preview paint in the same way. The 3D question and the key of a component's row are written out where a function for them exists. The sprite picker has its own area of cards.
2. **Search in one way.** Everywhere in the editor, a search finds what has each of its words, in any order, in upper or lower case. One function does this for all lists, pickers and the finder.
3. **`editor/settings`.** This is the test of the idea. If the package only adds imports, no more packages are made, and steps 4 and 7 are dropped.
4. **`editor/launch`:** building and starting a game, and the log.
5. **Split `model.go` and `window.go` by subject,** inside the package.
6. **The scene view gets its own state:** the brush, the handled component, snapping and the user's own view in 3D. Then count again what it needs from the main window. With more than about ten names, it does not become a package.
7. **`editor/documents`:** scenes, data, undo, saving, references, and who owns an entry. An undo step returns what it has changed, and the session tells the game. This is the step with the most risk, so it comes last, and tests for undo, saving and refused edits come first, in a commit of their own.

Values are passed and code is moved. A border that needs many interfaces or callbacks is in the wrong place: then the work stops, and the owner hears why.

## Not in this plan

- The engine, which the map did not look at.
- Numbers and units with types of their own.

## Outcome

**Steps 1 and 2, 2027-01-01.** The duplicates of step 1 are joined, except where two only looked alike: waiting for the answer of a tool, of which there can be several at once, and what the scene and the preview paint around the picture.

Every search uses `hasWords` in `editor/ui/words.go`. The entity list, the project list and the picker for an entity looked for the whole text before. The finder also found letters with others in between, such as `DayNight` for `dnt`; it no longer does, so that it works like the rest.

**Step 3, 2027-01-01.** `editor/settings` has about 1,000 lines and does not know the session. It needed no interface and no callback. Opening `config.toml` stays in the session, with the other commands that open code, and so does finding the last game that is still there. The files and what `gomeng config` prints are the same.

Better: the color picker, the panels and snapping do not use the session any more, the names and the format of the editor's files are known in one package, and its tests take half a second. Worse: what scenes are listed under and the overlays are now each in two files, and most of the window imports one more package.

Of the last 100 commits in `editor/session`, 4 would have been in the settings only, 87 in the rest only, and 9 in both. A new setting still touches the window too. If steps 4 and 7 follow is for the owner to decide.

**Step 5, 2027-01-01.** `window.go` went from 742 to 259 lines and has only how the window connects to the computer. `model.go` went from 405 to 210. New files are `rows.go` for how the rows of a form look, `entityform.go` for the form of the selected entity, and `questions.go` for the dialogs that need an answer. The rest went to files that were there. `model` has 39 fields, before 50: the questions, the overlays, the filter of the log and the open sheet are with their subject. Nothing that the user sees has changed.

Of the last 100 commits that changed one of the two files, about 67 would still do so. 29 of them changed `controls`, the list of what the window asks of the session, and 31 `newModel`. A feature with a new session method or a new part of the main window still has its line there.

**Step 6, 2027-01-01.** The brush, the component with the handles, snapping and the user's own view in 3D are in `scenePanel`, with the methods that work on them. `model` has 32 fields, before 39. There is no new lock: the brush and that component must fit the state of the selected entity, so the lock of the workbench still guards all of it.

Counted again, the scene view needs 17 names of the main window, before 22, and 168 of what all windows use, before 140. The second number went up because the gizmos of an entity and the handled component came along with what they need. So it does not become a package.
