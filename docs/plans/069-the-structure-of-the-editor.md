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
