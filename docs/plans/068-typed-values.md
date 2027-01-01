# Plan 068: Typed values

Signed off by the owner on 2027-01-01.

## Why

Most values in the code are a plain `string`: about 880 parameters and 420 fields, without tests. An entity, a table and a file are the same to the compiler. A swapped argument, a typo or an old name compiles, and fails only when the code runs, or never says anything. Mistakes that the compiler finds are fixed in seconds.

## The rules

1. **No literals for typed values.** Not as an argument, in a field, in a comparison, in an assignment or as a result. An empty text is a literal too: ask `IsSet`. A conversion such as `TextAlign("centre")` counts too, outside the package of the type. A constant with a type can be declared in any package: it belongs with the code that knows it.
2. **No plain `string` in our own parameters and fields.** Each kind of value has its own type.
3. **Only a constructor turns text into a type.** `NewX` returns an error, and is for files, messages and what the user types. `MustX` panics, and is for values in the code.
4. **A type with a fixed set of values is an enum:** a type with a constant for each value. Its constructor refuses everything else.

Exceptions:

- Text for people, such as the label of a button, has a type that takes literals.
- The functions of other modules are not checked, nor is one of ours whose shape another module decides: a method of its interface, or a function literal that it gets.
- Tests are not checked for now.

## How

- A checker of our own runs in `go vet`, as a part of `mise run check`. It has a list of what follows the rules, whole packages where possible. The list only grows.
- One kind of value at a time is converted, from top to bottom, so that conversions disappear instead of moving. The editor's window goes along with what it gets from the session.
- Numbers come later, for units that can be mixed up.
- What is in data files can only be checked when it is read. That happens once, where it comes in.
- A type cannot tell two values of the same kind apart, such as the entity and the parent in `Move(entity, parent, before)`. There, the parameters become a struct, so that each value is named where it is given.
- Interpreted code has to accept the types, so each step is tested in both modes.

## Steps

1. `go fix` in both modes.
2. The checker, and a trial on the edits of entities in `engine/scene` and `editor/session`, such as `Move`. The owner sees the code before and after, and the rules are adjusted.
3. `engine/api`, `engine/script` and `protocol`, which everything else builds on.
4. The rest of `engine`, `editor/session` and `editor/ui`.
5. `project`, `cmd`, the packages and the examples. Then `gomeng check` can use the same rules for games.

## Outcome

**Steps 1 and 2, 2027-01-01.** The checker is `cmd/typedvalues`. Five files follow the rules: the edits in `engine/scene`, and `editor/session/entities.go`. The owner approved the trial.

- `api.EntityRef` cannot be in an edit, because it would change what goes to the game. So an entity has a `scene.EntityID` there. Templates are an `api.TemplateRef`.
- Files and messages have not changed: gob and TOML give the same bytes as before.
- What has not been converted yet needs about 115 conversions around the trial. Most are for `Entity.ID` and `api.Field.Name`, so those should come first in step 3.
- A tool that places a template under an entity that is gone now gets an error. Before, the template went to the top of the scene.

**The ID of an entity, 2027-01-01.** It is an `api.EntityID` everywhere, also for scripts: `ToolChild.ID`, `Tool.Move` and `Tool.Remove`.

- The protocol has version 53: gob describes a list of IDs in another way. Both versions can read each other's messages.
- Found on the way: the window kept the ID of an entity and the key of an entry in one text; the arrow keys selected a group in the list of entities as if it were an entity; the stand-in for a game in the tests gave scripts their own name as the ID of their entity.

**The name of a component, 2027-01-01.** It is an `api.ComponentName` everywhere. Those of the engine come from the names of their structs. Packages have more of them, so its constructor can only refuse an empty text; the catalogue says if there is such a type. What people see, such as the names in the list of entities, can also be the name of a script, so that is text.

**The name of a field, 2027-01-01.** It is an `api.FieldName` everywhere. An `api.Field` also has the keys of maps, the controls of a tool and what a tool remembers, so its constructor takes any text, and only a struct knows if it has such a field. `Game.Field` and `Game.SetField` in `gametest` take one. What is left are conversions for the columns of a table in FluidUI, Go's `reflect`, and files.

The fields and components that the code itself knows are constants: in `engine/api/names.go` if several packages use them, and otherwise next to the code that does.

**Paths to a value, 2027-01-01.** They are an `api.FieldPath` everywhere: a list of steps, each into a field or to an item of a list.

- The protocol has version 54: the path of a control was a list of text, and older versions cannot read the new one.
- Found on the way: there were two ways to write an item in a path, `0` for values and `item 1` for problems, and code to turn one into the other. The window joined paths with a slash and took them apart again, which goes wrong for the key of a map with a slash in it.
- The ID of a control for an item of a list is now `Waves.item 1.Count`. It was `Waves.0.Count`.

**Files in a game, 2027-01-01.** The path of a file in the game's folder is a `paths.InGame`, with slashes on every system. `engine/filekind` is the one place that turns what a field names into a path, and back. References such as `api.ImageRef` stay what they are. Scenes and data have not changed, and neither have the editor's settings.

- Found on the way: the editor had three ways to write the path of a scene, and about ten functions to go from one to another. It sent the game the path of the scene to start with as the system writes it, so on Windows with the wrong slashes. In a game whose own folder is called `data`, `game.toml` was taken for a table.
- An error about a scene now says `scenes/main.toml`, where it said `main.toml` or the whole path on the computer.

**Files on the computer, 2027-01-01.** Their path is a `paths.OnDisk`, as the system writes it. A path in a game becomes one with `InGame.OnDisk`, which needs the folder of the game. The packages `os` and `filepath` take text, so a call of them has a conversion. The list of recent projects is written as it was.

**Tables and keys, 2027-01-01.** A table has an `api.TableName`, an entry an `api.EntryKey`, and the two together are an `api.DataID`. A `script.Ref` could not be that: it has the type of the entry in Go, which the editor does not know.

- `api.DataID` takes the place of `protocol.Subject`, `session.Part` and the many pairs of text. The names of its fields are those of `Subject`, so the version of the protocol stays 54.
- In scripts, `Tool.SetData` takes a `script.EntryKey`, and `RegisterData` a `script.TableName`. Both take a literal. A key that is put together needs `script.NewEntryKey`.
- Found on the way: a row in the editor had one text for the key of an entry or for a heading of the project list.

**What a reference points to, and other fixed sets, 2027-01-01.** They are enums: `api.RefType` for `RefKind.What`, `api.Gizmo`, and in the editor the panels, the menus, the ways to write a color and what the pointer does. The text of a reference whose kind only its field knows is an `api.RefName`. The groups of components and the views of panels are not enums, because games and packages add to them.

- Found on the way: `gomeng check` did not report a missing template, scene or image that is called `pixel`, because it took that for the font of the engine.

**Scripts, scenes and templates, 2027-01-01.** Templates and scenes are an `api.TemplateRef` and an `api.SceneRef`, also where one is placed or made. A script has an `api.ScriptName`. `engine/gametest` still takes text, and so does the method `ScriptName` of a script.

- The protocol has version 55: a placed template is a reference in a message too, and older versions cannot read that. Scenes are written as before.
- Found on the way: a new scene or template that was typed with `.toml`, and made under another one in the list of the project, did not show there.

**Controls and marks of tools, 2027-01-01.** A tool has an `api.ToolID`, a control or a mark an `api.ControlID`, and what the user can select an `api.MarkName`.
- Found on the way: a row of the inspector had one text for the ID of a control or for the name of what it selects.

**Keys, 2027-01-01.** Every `api.Key` is a constant in `engine/api`, and `engine/script` passes all of them on. Scripts had names for 15 of the 112.

**Colors, 2027-01-01.** The colors in the code are constants, next to the code that uses them. `api.NewHexColor` checks any other text. Files with a wrong color say the same as before.

**Names in the editor's window, 2027-01-01.** An open tool has a `toolName`, a header that folds a `foldName`, and what a panel shows a `session.ViewName`.

- Found on the way: one map had the names of tables and of tools as its keys, and another the labels of headers and the names of sections. The names of the views were written down twice, in `session` and in `ui`.
- The modes and panels of a workbench are still text too: games name them, and people read them.

**The list of the checker, 2027-01-01.** It is turned around: the checker looks at every file, except the 205 in `notYet` that do not follow the rules yet. So a new file follows them from its first line. Another 159 files do so already.

- The games in `examples` are not checked. They give names to the engine as text, as the guide shows, and each script returns its own name as text.
- `editor/editortest` and `engine/gametest` are checked like the rest. Most of their files are in the list, because tests look for text on the screen.
- With an empty list the checker would report about 1,100 places. All are plain text. By a sample, about half of that is for people, such as titles and problems, and a fifth are IDs of elements in the window.

**The rule for text, 2027-01-01.** The owner decided: text for people, such as labels and errors, stays a plain `string`. What the code refers to gets a type, and a constant if it is used in more than one place.

**IDs of elements and commands, 2027-01-01.** An element of the window has an `elementID`, a command a `commandID`, and an icon is a `lucide.Icon`. So `iconButton` and `wideButton` cannot get them in the wrong order.

- Both types have a new mark for the checker, `//gomeng:parts`. Text can be added to a value of such a type, as in `r.key + "/menu"`, but is none by itself. A part that two places use is a constant.
- All commands are in one list, `commandids.go`.
- The nodes of trees are still text. Their IDs are those of entities, scenes and groups, which FluidUI gives back as text.
- Found on the way: five places each put together the key of a component's row, and a gizmo is only found with its row while they all do that the same way. They use `headerKey` now. The checker did not see a text that is put together from literals alone.

**Names of handles, spots and rows in scripts, 2027-01-01.** `script.Tool`, `script.Preview` and what belongs to them take and return a `script.MarkName`. Names of lines and titles of groups stay text: nobody can select them.

- Text in quotes still works in games. A name that is put together needs `script.NewMarkName`. `Selected`, `stroke.From` and `stroke.To` are no plain text anymore.
- A name that is kept in data can be a field of type `script.MarkName`. Files stay the same.

**How the checker can tell text for people, 2027-01-01.** It cannot without a mark at every place. With an empty list it reports 1,037 places in 200 files, all of them plain text. These were the options, and the first one is built:

- Check text in quotes and conversions in every file, so that the list only excuses plain strings. No file has such a mistake now, so this needs no marks, but the list stays as long as it is.
- Go by names such as `title`, `label` and `problem`. That allows 216 places and takes 20 files out of the list. Another 199 places are called `name`, which can be both.
- Go by use: report plain text that is compared with text in quotes, is the key of a map, or comes from a value with a type. That is 332 places in 104 files, many of them right, such as the names of systems. A new function that takes an entity as plain text is not reported.
- Mark each place. By the sample, that is about 500 marks.

**Done, 2027-01-01.** The checker finds literals and conversions in every file. Its list is called `plainStrings` now, and only allows plain strings in the 200 files. Most of those are text for people, which stays a `string` by the owner's rule, so the list does not have to become empty. Numbers and units get a plan of their own.
