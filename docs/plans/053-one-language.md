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
