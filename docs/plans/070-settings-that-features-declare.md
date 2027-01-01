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
