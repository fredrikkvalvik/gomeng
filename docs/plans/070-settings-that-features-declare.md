# Plan 070: Settings that features declare

Signed off by the owner on 2027-01-01.

## Why

A setting is in a fixed list in `editor/settings`, in a struct next to it, in the code between the two, and in the feature that uses it. The owner expects many more settings, and wants each feature to declare its own. The package then only knows how settings are read, checked, joined and written.

A sketch with snapping and the overlays worked. The code as a whole does not get smaller, but a new setting becomes one declaration and one line in a list.

## The API

In the file of the feature:

```go
var (
	snapOn   = settings.New("snapping.on", false, "If places stop at steps", settings.AnyFile)
	snapStep = settings.New("snapping.step", 16, "The step in 2D", settings.AnyFile, settings.Between(0.01, 1024))
	colorWay = settings.New("colors.numbers", RGBA, "How a color is written", settings.AnyFile, settings.OneOf(RGBA, HSLA))
	overlay  = settings.NewFamily[bool]("overlays.chosen.*", "If an overlay is chosen", settings.LocalOnly)
)
```

- **Use:** `snapStep.Get(from)`, `settings.Keep(snapOn.To(true), snapStep.To(8))` with one write for all, and `overlay.Of("Colliders")`.
- **Required** are the name, the start value, the description and the files. Everything else is an option, a function at the end, so that new needs do not change what is there. An option has the type of the value: one that does not fit does not compile.
- **The files** that a setting may be in: `UserOnly` is the person's own `config.toml`, `ProjectOnly` is `.gomeng/editor.toml`, `LocalOnly` is `.gomeng/editor.local.toml`, and `AnyFile` is each of them, where the last one counts. Nobody can leave this out. What runs a program is `UserOnly`, because a game can come from somebody else.
- **One visible list** has all settings, in the order that `gomeng config` shows them. Nothing registers itself. A package with settings exports its list, not each setting, so that the window cannot change one of the session without the game hearing of it. A test fails for a declaration that is in no list.

## Names

- A part of a name has the letters a to z and A to Z, digits and `_`, and does not begin with a digit. This fits every format that we may want to write one day.
- Two names may not differ only in upper and lower case. Our own are in `snake_case`.
- A name has at most three parts, such as `panels.left.size`. In a window for settings these are a page, a heading and a row.
- A `*` stands for a name that comes from a game or a person, such as that of an overlay. That name can be any text, and does not count as a part.

Names of today that change: `code-command`, `update-unfocused`, `snapping.step-3d` and `overlays.hide-pictures` get a `_`, and `panels of <name>` becomes `workbenches.<name>`. The old names are still read, so that nobody loses a setting. A file gets the new name when the editor writes that setting.

## Steps

Each is a commit, and what the user has chosen stays.

1. The new code, the list, the rules for names, and snapping.
2. The overlays.
3. The numbers of colors, the scene that was open, and what scenes and templates are listed under.
4. The panels and the layouts of workbenches.
5. The command that opens code, and updating while not focused.
6. The old code goes, and the guide and the architecture follow.

If it does not get simpler after step 2, the work stops.

## Outcome

**Steps 1 and 2, 2027-01-01.** Snapping and the overlays declare their settings. What the two need for that went from about 115 lines to about 80, and is in one file each. The shared code is 400 lines, more than the sketch had, for the rules, the options and the old names. So `editor/settings` has 1,330 lines now, before 1,010, and some 250 of them go with the old code.

- Old names are in one table, `oldNames`, and a file is read as if it had the new ones. When the editor writes a file, all settings in it get their new names, not only the one that has changed.
- A step of snapping below 0.01 or above 1024 does not count any more, and cannot be typed in.
- What nobody knows inside of `[snapping]` and `[overlays]` stays when the editor writes the file. Before, it was lost.
- `Keep` writes only the local file, and refuses a setting that may not be there. Steps 3 and 5 need the other two files.
- The test that finds forgotten declarations reads the code, so each name must be written out in its declaration.

**Step 3, 2027-01-01.** The way to write a color belongs to the picker in the window. The scene that was open and the names that scenes and templates are listed under belong to the session.

- `Share` writes in the file of the project, for what scenes are listed under and later for the panels. It writes also what the user has in every game, because others do not have that, and returns an error, because this is something that the user asks for.
- `gomeng config` and the log say so when `colors.numbers` is something else than `rgba` or `hsla`. Before, it was ignored without a word.

**Step 4, 2027-01-01.** `editor/ui/layouts.go` has the layout of a window and its settings together. Each value of a panel is declared once, for the three panels of the main window and of every workbench. Another value for a panel is a field and a line. Another panel is its name in `panelNames`, a field of `layout` with its start, and a case in `panelIn`; its settings follow from that.

- `oldNames` has a rule for `panels of <name>`, next to the fixed names.
- The test that finds forgotten declarations follows the code from `AllSettings` to every declaration, so a function can declare some too, and a name can be put together.
- What nobody knows inside of `[panels]` stays when the editor writes the file.
- **Use These Panels for the Project** says that there is no game when no project is open. Before, it did nothing.

**Step 5, 2027-01-01.** `session.CodeCommand` is next to the code that runs it, and `updateUnfocused` next to the dialog that has it. `KeepInEveryGame` writes in `config.toml`, and changes only the lines of the settings that have changed. A line with an old name gets the new one then, and keeps its place and its comment.

- The safety test tries the old and the new name of the command in both files of a game.
- The dialog writes both settings at once. If one of them cannot be written, the other is not either.
- Messages about an old name have the new one.
- Versions before plan 054 had the command in a file `code-command`. That is still taken over.

**Step 6, 2027-01-01.** Nothing of the fixed list and its structs is left. `editor/settings` has one file for each thing that it does: `setting.go` declares, `list.go` has the list and what is asked of all settings at once, `reading.go` reads, `keeping.go` and `ownfile.go` write, and `oldnames.go` is the only place that knows old names. The lists are still exported, and so is `session.CodeCommand`, because the window changes that one.

A new setting is its declaration and its place in a list. Nothing in `editor/settings` changes for it.
