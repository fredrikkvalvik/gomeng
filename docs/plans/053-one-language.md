# Plan 053: One language

**Goal:** before the owner's first game, every word means one thing, there is one way to do each thing, and an entry of data can be edited without a tool, whatever is in it.

**Status:** signed off by the owner. It comes from two reviews of the whole project, one as a newcomer and one of the API and the code: [as a product](053-reviews/product.md) and [as code](053-reviews/code.md).

## The words

| Word | What it is |
|---|---|
| **Entity** | one thing in the game |
| **Component** | one ability of an entity |
| **Script** | a component that the author writes |
| **Template** | a saved entity that can be placed many times: what something is made of |
| **Scene** | a place with entities in it |
| **Entry** | the facts about one kind of thing |
| **Table** | a list of entries of one type. It is to entries what a scene is to entities. |
| **Asset** | a file made elsewhere: an image, a sound, a model |

"Data" is the word for all tables together. A sheet is an entry, and the global scene is a scene that is always there. Tools, previews and workbenches are for editing.

An entity becomes one of a kind with a field in its script: `Kind script.Ref[TowerKind]`. The template says what it is made of, the entry which kind it is, and the entity is the one in the scene.

**In the editor:** open a place (a scene, a template or a table), select a thing (an entity or an entry), and the inspector shows it. Every entry also has a workbench, for working on it at length.

## Changes to names and API

1. `Workbench.Action` becomes `Workbench.Command`. An action is what a player does.
2. `Workbench.Surface` goes. The surface shows the preview of the type, which the inspector shows small.
3. The panel with the fields is called Inspector in every window.
4. `Config.Scene` and `Config.Global` take the name of a scene, such as `script.SceneName("menu")`. A path gives a message that says what to write.
5. `script.Data[T](key)` goes, as `Ref[T].Get` does the same. `AllData` stays.
6. `Context.Select` becomes `SelectButton`, `Map.In` becomes `InGroup`, and `SetData` a method of the tool, if the interpreter can do that.
7. "A window of its own" goes as a term, in the editor and the guide: it is the workbench of the entry.
8. `RegisterPreview` and the guide teach `Show` first, and the simple previews of the examples use it. `Spawn` stays for what moves by itself.

## Lists inside an entry

9. The inspector shows a list of structs as a small table, as it does for lists of references: add, remove, sort, copy, and change cells. What does not fit in a cell, such as a list in a list, is shown below for the selected row. This works for fields of scripts too, if those can hold such a list.
10. The rule, in the decisions and the guide: what belongs to one entry goes inside it, and what several share is referred to. Things of different kinds are blocks.
11. `swarm` gets its levels of weapons inside the weapons, as the proof. A saved run from before must load, or be refused with a message.

## The guide

12. A chapter near the start with the words above, and one way to make a kind of thing, after `examples/defense/scripts/tower.go`.
13. What keeps what, and for how long: exported fields, `SaveState`, `Store`, `SaveGame`, the global scene, data and `Remember`. With a high score, the gold of a player, a chest that stays open, and a new game.
14. Which field can be edited where.
15. The wrong order of a message to a new entity, and all outdated decisions, are corrected.

## Small repairs

16. A `Trap` in `defense` that is placed by hand uses its `Kind`.

## Steps, each useful alone

1. The names and the API (1 to 8), with the templates for new games.
2. Lists of structs (9, 10), then `swarm` (11).
3. The guide (12 to 15) and the repair (16).

## Not included

- `View3D`, `Child` beside `Children`, and handle, grip and gizmo: the reviews name them, and they can wait.
- An optional `Update`, and moving what `quest` still keeps in Go.
- Any other new feature.

## How you verify

1. Read the first chapter of the guide. Do the words fit the way you think?
2. In `swarm`, change a level of a weapon in the inspector, add one, and undo it.
3. Open an entry of any table in its workbench, and find the Inspector there.

## Outcome

Built as planned, in three steps, with these differences:

- **`SetData` is a method,** `t.SetData(key, entry)`. Go 1.27 and Yaegi 2.0.1 can both do that.
- **Without a preview,** a workbench of a game has the inspector in the middle. Modes need a surface, so if there are any, the log reports a problem.
- `ferry` got a script `IsleView` and a message for it, so that its preview uses `Show3D`. The firing range of `defense` keeps `Spawn`, because things move there by themselves.
- **No saved run of `swarm` had to be converted or refused:** `swarm` stores only records, never a run.
- The levels of `swarm` now say `pause` and `count` also where they left them out, because a struct in a list has no starting values of its own. No number has changed.
- **Lists of numbers** are such a table too, with one column. A list of references in a script stays a line of keys.
- In the main window, the animations of a sheet are not in the inspector, because the editor below the table has them. The workbench of a sheet shows them.
- In the tests, `EntryWindow` is `Workbench`, and `Entry.List` also finds lists of structs.
- Many changes were made with short scripts, not with the edit tool.

**Small fixes besides the plan,** found by somebody who made new games by the guide:

- If the editor and the game are from different versions, the message says what to do: the `go get` of the guide, or a newer editor.
- Pictures that `gametest` saves are opaque.
- The guide has: logging in to a private repository without a question, `mise trust`, `gomeng new`, that editor and game must have the same version, a test with `SetField`, `Field` and `Restart`, that playing in the editor writes the same stored values, and how a script asks something of the global scene.

**Tried in real windows** on macOS, on copies, with events that a program sent. That is not a hand on a mouse:

- Point 2: in `swarm`, a level was changed and one was added, and each was undone on its own. Redo worked from the menu bar. Cmd+Shift+Z did not arrive when a program sent it, as in plan 052; a test covers it.
- Point 3: the workbenches of a weapon in `swarm`, a tower in `defense` and a map in `worldmap`. All have the fields. The one of the weapon has nothing but the inspector, so its name is not on the screen.
- From the guide: the gems up to choosing their kind, the wounded enemy, the workbench for the enemies, and of the map all but dragging a place, the box and the game.
- A workbench of a game without a preview.

**Only tests cover** lists in lists, blocks, curves, sprites and references inside structs, renaming an entry that is used in one, a script's list of structs, how the gems look in the game, and the chest of the guide.

**Not tried:** point 1, which only the owner can judge; a mouse in the hand; Linux and Windows; dragging the handle of the wounded enemy; and playing `swarm` with one more level.

**After the merge:** in a narrow panel, the buttons above a list covered its name. They go below it now.
