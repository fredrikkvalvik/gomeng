# Is Gomeng one thing? An audit of its API and its code

Read at main `3b3a613`. Plan 052 was merged while this audit ran, so its names (`Mode`, `Action`, `Show`, `Stroke`, `Selected`) are in main now, but only `examples/worldmap`, one package and the guide use them.

How it was done: by reading, and by counting calls in `examples/*/scripts` with comments removed. No tests or builds were run, and none of the proposals has been tried. Counts are from before `worldmap` was added, except where it is named. Size: S is under an hour of edits, M is a few hours.

## Verdict

It is one product. Most of the suspected pairs turned out to be two jobs, not one job done twice. The core (entities, messages, `Get`/`Set`, templates, references) is used the same way in all examples.

The weak places are at the edges, mostly where the newest layer (previews, tools, workbenches) meets the older one:

- three words have got a second meaning there: action, select, handle;
- there are two ways to give the editor a picture of an entry, and two lifecycles inside that picture;
- a handful of small functions break a rule that everything around them follows.

Nothing found needs a redesign. Findings 1 to 10 are renames, removals of a second way, or text.

---

## A. Before a first game

### 1. "Action" means two things

**Evidence**
- What a player does: `api.Action`, `api.Actions`, `ActionLeft`… (`engine/api/action.go:13-27`), `data/actions.toml`, `ctx.Held(action)` (`engine/api/api.go:107`), `KeyPressed.Is` (31 uses).
- What the user of a workbench does from the menu: `Workbench.Action` (`engine/script/workbench.go:57`), `api.ActionType`, `api.DeleteAction`, `api.ToolAction` (`engine/api/tool.go:21-75`). 2 uses, both in `examples/worldmap/scripts/workbench.go:18-19`.
- `api.ActionLeft` is the key of a game action, and `api.DeleteAction` the name of a workbench action. `api.ToolAct` and `api.ToolAction` differ by three letters.
- `docs/decisions.md:238`: "Each word means one thing."
- The guide already calls the editor's menu items commands: Cmd+P finds a "script, file or command".

**No overlap in function.** One is polled or received by scripts and has keys that a game lists in data. The other runs once on an entry, in the editor.

**Proposal:** `Workbench.Action` becomes `Workbench.Command`; `ActionType`, `ToolAction` and `DeleteAction` follow. The editor's internal `action` (`editor/ui/actions.go:20`) should follow too, or the code keeps both words.
**Breaks:** two lines in `worldmap`, the guide's workbench chapters, tests, the protocol version. No scenes, data or saves.
**Size:** S for the API, M with the editor's own code.
**The catch:** "command" is also the command line that opens a code editor (Settings). That is a much weaker clash.

### 2. "Select" means two things on one type

**Evidence**
- `Context.Select(button)` moves to a button of a `Menu` (`engine/api/api.go:149`), with the message `Selected` (`engine/api/pointer.go:67`). `Select` has 0 uses in examples; only `engine/testdata/world/scripts/pointer.go:72` calls it.
- `Tool.Select(names...)` and `Tool.Selected()` are about handles (`engine/script/toolmarks.go:92-95`).
- `Preview` embeds `Context` (`engine/script/preview.go:15-16`), so on one `p`, `p.Selected()` returns handles while `p.Select(id)` moves in a menu. They look like a getter and its setter, and are unrelated.

**Proposal:** rename the one that nobody uses, `ctx.Select` to `ctx.SelectButton`. The message `Selected` can stay: its fields say `Button`.
**Breaks:** one line of test data and one of the guide (1111). **Size:** S.

### 3. Two ways to give an entry its picture: `RegisterPreview` and `Workbench.Surface`

**Evidence**
- Both take the same function type (`engine/script/preview.go:78`, `engine/script/workbench.go:35`).
- Without a surface, the window shows the preview of the type. That is in `Surface`'s own documentation.
- `defense` registers `firingRange` twice (`examples/defense/scripts/range.go:10` and `workbench.go:12`), and the second line does nothing that leaving it out would not. The test game does it too (`engine/testdata/world/scripts/boards.go:53-54`).
- It costs a second path: `WorkbenchType.Surface` (`engine/api/tool.go:17`), `preview.Surface` and the special case in `preview.Start` (`engine/script/preview.go:128-131`), and a flag in the protocol.

**What each can do that the other cannot**
- `RegisterPreview`: a picture above the values in the inspector, and in the window of an entry without a workbench.
- `Surface`: a window whose picture differs from the one in the inspector, or that has one where the inspector has none. `worldmap` has the second, though its `showMap` would work in the inspector too. Only a test (`ideas.go:38`) uses the first.

**Proposal, smallest:** delete the line in `defense`, and let the guide's example show `RegisterPreview` plus panels, with `Surface` only for "another picture than the preview".
**Proposal, cleanest:** remove `w.Surface`. "Surface" stays the word for the middle of the window; what is on it is the entry's preview, always. One function, one way.
**Breaks (cleanest):** `defense`, `worldmap`, test data, the guide. `worldmap` gets a picture in the inspector. **Size:** S or M.
Owner's choice, because plan 051 made `Surface` on purpose.

### 4. Two lifecycles in one preview: `Spawn` and `Show`

**Evidence**
- `Spawn`: runs once, and the preview starts over at every change. `Show`: the function runs again and says what there is now. Mixing them panics (`engine/script/preview.go:220,272,277`).
- `Show`'s own documentation says "Use it for everything in a preview", but `RegisterPreview`'s says "usually with p.Spawn" (`preview.go:73-77`), the guide starts with `Spawn` (2431), and all five older previews use it: `swarm/scripts/enemies.go:11`, `ferry/scripts/trips.go:14`, `defense/scripts/enemies.go:8`, `cards.go:8`, `range.go:22,28`. Only `worldmap` uses `Show`.
- `firingRange` does by hand part of what `Show` does: compare with what was told before and send again (`range.go:32-37`).

**What each can do that the other cannot**
- `Spawn`: put something under a parent (`SpawnUnder`), and end by itself, so that the preview starts over after a pause (the 1.5 seconds of a trap).
- `Show`: keep entities and their state while values change.

**Proposal:** keep both, but make `Show` the first one: correct the two texts, start the guide with it, and convert the four simple previews. Look at `firingRange` separately: its message would come again at every change, and its pause has no form in `Show`. That conversion is not tried.
**Breaks:** nothing; previews are only in the editor. **Size:** S, plus M for `firingRange` if wanted.

### 5. A scene is a path in one place and a name everywhere else

**Evidence**
- Path: `Config.Scene: "scenes/menu.toml"` and `Global`, in all 12 examples and `project/newgame/main.go.tmpl:33-35`.
- Name: `ctx.SwitchScene("menu")` (18 uses), `script.SceneName`, the editor's lists. `docs/decisions.md:225` says that `SceneName` holds a name.
- `engine/stage.go:54` has to build a path out of a name to start a test in another scene.

**Proposal:** `Scene: "menu"` and `Global: "global"`, both `api.SceneName`.
**Breaks:** `main.go` of every game, `engine/engine.go:176`, `engine/editing.go:23,196-208`, `engine/stage.go:54`, and the paths that the editor gets (`editor/session/session.go:397`). No scenes or saves were seen to hold this path, but `editing.go:201` compares files, so check that. **Size:** M.
This is the finding that gets dearer with each game, as it is in the first file that every game has.

### 6. `Data[T](key)` and `Ref[T].Get()` are the same function

**Evidence:** `Ref.Get` is `return Data[T](string(r))` (`engine/script/data.go:17`). About 32 uses of `Get`, one of `Data` (`examples/ferry/scripts/boat.go:126`), and two in test data. The guide teaches `Data` first (2123, 2212).
**Neither can do more:** `Data[Potion]("large")` is `Ref[Potion]("large").Get()`.
**Proposal:** drop `Data`, keep `AllData`, which returns references anyway. Then there is one sentence: "a `Ref` is how you get at data".
**Breaks:** one script, test data, two places in the guide. **Size:** S.

### 7. `SetData(t, key, entry)` is the only thing a tool does that is no method

**Evidence:** `engine/script/tool.go:350`. All others are `t.Field`, `t.Spawn`, `t.Move` and so on. 1 use (`examples/defense/scripts/workbench.go:39`).
**Is there a reason?** It needs a type parameter. The project's Go has methods with those, and `packages/random/random.go` uses one in interpreted scripts already.
**Proposal:** `t.SetData(key, entry)`.
**Not the same:** `Get`, `Set`, `Store`, `Recall` and `Remember` have to stay functions, because `Context`, `Entity` and `Preview` are interfaces, whose methods cannot have type parameters. That is a real rule: a function where the first argument is an interface, a method where it is a struct.
**Breaks:** one script, the guide (2669 and the text on `t.Key`). **Size:** S. Run it in a dev build first.

### 8. `Map.In(cell, "solid")` beside `InGroup`

**Evidence:** `engine/api/tilemap.go:18` against `Entity.InGroup` (`engine/api/api.go:57`) and `Sheet.InGroup`. 13 uses on 11 lines in four examples. `Map.In` reads as "is it inside".
**Proposal:** `Map.InGroup(cell, group)`. **Breaks:** those lines and the guide. **Size:** S.

### 9. One panel has two names

**Evidence:** the same view is "Inspector" in the main window (`editor/ui/main_workbench.go:20`) and in a plain window of an entry (`entry_workbench.go:96`), but "Fields" in a workbench of a game (`own_workbench.go:38`, `docs/decisions.md:247`).
**Proposal:** one name everywhere. "Inspector" is in far more text and tests; "Fields" says better what it is.
**Breaks:** tests and the guide. The settings keep the internal name of the view, not the title. **Size:** S.

### 10. Rules in the documents that are no longer true

Text only, but these are what the next plan is built on.

| Where | Says | Now |
|---|---|---|
| `decisions.md:123` | "The editor does not edit data inside data." | It does: `Sprite`, curves, `Trajectory`, and all of `worldmap`, whose `Places` and `Paths` are lists inside one entry, joined by a `Key` of their own instead of a `Ref` (`examples/worldmap/scripts/maps.go`) |
| `decisions.md:125` | Blocks are "the one kind of data inside data that the editor edits" | The same |
| `decisions.md:134` | "A game cannot draw gizmos of its own yet." | Tools do since plan 048 |
| `architecture.md:467` | The game sends `Scene` | The message is `Scenes` |
| `decisions.md:108` | Methods for single components are gone | `Text`/`SetText`, `Disabled`/`SetDisabled` and `Map` remain (29 and 14 uses of the setters). Good shortcuts, but the exception should be written down |

**Size:** S.

---

## B. Data, which the owner finds harder to hold in mind

The code is coherent: a table cell, a row in the inspector, a gizmo, a tool and a panel all end in the same edit of an entry, with one undo. What is hard is that **what a field is decides where it can be edited**, and nothing says so in one place:

| A field that holds | In the table | In the inspector | Otherwise |
|---|---|---|---|
| a number, text, yes or no, a choice, one `Ref` | yes | yes | |
| two numbers | no | yes | gizmo |
| a list of `Ref` | as text | as a small table | |
| blocks | no | yes | |
| a sprite, a curve | shows it | a picker, a drawing | |
| another struct, or a list of structs | no | **read only** | only with a tool of the game, or in the file |

So there are three ways to have "a list of things" in an entry. They are not duplicates:

- **a list of `Ref`**: things that exist by themselves and can be shared, without numbers of their own here;
- **blocks**: things of different kinds, with numbers, that belong to this entry;
- **a list of structs**: things of one kind that belong to this entry.

The third is the odd one: the most natural thing to write in Go, and the only one that the editor cannot edit without code. A list of structs of one kind is, seen from the owner's side, a block with a single kind.

**Proposal now, S:** put this table and the choice between the three in the guide's Data chapter, and correct decisions 123 and 125 to match. Whether the editor should get rows for lists of structs is a new feature, so it is not proposed here, but a first game will probably meet it.

The words table, type of data, entry and key are used consistently in Go, files, editor and guide. Tables are plural (`enemies`), Go types and templates singular.

---

## C. Can wait

| Finding | Evidence | Smallest change | Size |
|---|---|---|---|
| `Child` searches all descendants, `Children` returns only direct ones | `engine/context.go:188,216`; 73 and 0 uses | Say it in both comments. A rename would touch 73 lines. If wanted, do it before the first game | S/M |
| `View` and `View3D` are no 2D/3D pair, unlike the others | `View` is what the camera shows (6 uses); `View3D` is a component, a picture (`engine/api/space.go:189`; 1 script, 3 in scenes) | Rename the component, for example `Picture3D`. Breaks scene files, so before a game that uses it | S |
| "Handle" is a type in previews, but tools return a `Grip` | `engine/script/preview.go:49`; see D | Nothing, or one name for both results | S |
| `Sound.Volume` 0 is silent, `Pitch` 0 means 1 | `engine/api/sound.go:3-8` | Leave it: 0 is a real volume, and the comment says so. A warning once for a volume of 0 would catch the mistake | S |
| State is kept in two ways: exported fields, or a private struct with `SaveState`/`LoadState` | 48 of 138 scripts have the two methods; 36 scripts set an exported field themselves, such as `Ambience.Playing` (an ID) and `Hero.Health` | Exported fields that are not settings show up in the inspector. Write down which way is meant for what | S |
| 92 of 138 scripts have an empty `Update` | `Script` demands it, while `Start` and `Handlers` are optional | Make `Update` optional like those. Breaks nothing | S |
| `SheetRef` beside `Ref[Sheet]` | `engine/api/sheet.go:12`; 2 conversions in examples | Leave it. `api` cannot import `script` | - |
| `Component`, `SetComponent`, `StoreValue`, `StoredValue` are in every completion list, and only there for `Get`, `Set`, `Store`, `Recall` | `engine/api/api.go:37-40,180-182`; 0 uses | Leave it. It is the price of the interpreter | - |
| `Spawn` with a wrong template logs an error at every call, most others warn once | `engine/context.go:349` against `:327`. `DeleteGame` logs an error each time too, but is not called in every update | Use `warnOnce` | S |
| `camera.Follow` is one line around `script.Closer` | `packages/camera/camera.go:37`; 2 uses | Leave it, or drop it | S |
| `Tool.PreviewPlace`, `Move` and the places of children take only 3D places, but `Spawn`, `Handle`, `Line`, `Dots`, `Brush`, `Stroke`, `Spot` have both | `engine/script/toolmarks.go`; 0 direct uses | Leave it until somebody trips | S |
| Sheets and painted tiles are edited by views built into the main window, not by a workbench | `editor/ui` | Leave it. It would test whether workbenches are general enough | M+ |
| Scripts copied between examples: `ambience.go` (quest, ferry), `curtain.go` (climb, ferry), `help.go` (cards, climb, swarm) are the same | byte for byte; that of defense has two methods in another order | A package, once the first own game wants a copy too | S |

---

## D. Suspicions rejected

- **`KeyHeld` beside `Held`.** `KeyHeld` knows any key without an action, and counts a click on a `Button`. `Held` does not, by decision 214. 1 use each. The one use of `KeyHeld` (`ferry/scripts/boat.go:90`) could be an action, which is the example's matter. `KeyPressed` is one message, with `Is` for actions.
- **`Play` beside `PlaySound`.** `Play` is `PlaySound` with a volume of 1 (`engine/context.go:390`). 49 uses against 5: a shortcut that earns its place.
- **`Music`.** Goes on when the scene changes to one with the same file, and fades between two. A looping sound belongs to an entity and ends with it.
- **`Volume` beside `GroupVolume`.** The first is the player's setting and is kept. The second is the scene's, and can fade. The names say this badly, see the words below.
- **`Sprite.Image` beside `Sheet`.** 58 sprites use an image and 133 a sheet. A sheet without a frame size could do the same, but would need an entry of data for each picture.
- **`Preview.Update` beside scripts.** A preview has no script of its own to put it in. 1 use, and `Show` makes it rarer.
- **Gizmo tags beside handles.** They differ in who keeps the value. A gizmo changes a field, without code. A tool's handle changes whatever the tool does with it. A preview's handle is only for trying out, and is never stored.
- **`Store`, `SaveGame`, `SaveState`, `Remember`.** In turn: what outlives saved games (settings, best scores), a whole running game, what one script keeps to itself, and what a workbench window keeps until it closes. Four lifetimes, none replaces another.
- **Blocks beside interfaces, choices, references.** A block *is* a Go interface that data can hold. A choice is a word without fields, a reference shares an entry.
- **Package `collision` beside `Area`, `At`, `Hits`, `Covers`.** The package moves boxes against walls that the game gives it. The others ask what is shown at a place. No shared question.
- **2D and 3D pairs.** `Spawn`, `SpawnUnder`, `Convert`, `Covers`, `Handle`, `Show`, `Line`, `Dots`, `Brush`, `Stroke` and `Spot` all follow "the name, then 3D". Exceptions are in C. That there is no `Position3D` is right: it is `Get[Transform3D]`.

---

## E. What is consistent and good

- **Registering.** `Register`, `RegisterData`, `RegisterBlock`, `RegisterTool`, `RegisterWorkbench` and `RegisterPreview` are all called from `init`, and all panic with a clear text on a second one.
- **Mistakes.** Wrong code stops at once, missing content warns once. `Spawn` and `DeleteGame` are the exceptions found.
- **Looking up.** Names return `(Entity, bool)`, IDs are strings, data goes by `Ref`.
- **Edits.** Scenes and data have the same form: an edit goes in, its undo comes out. The names in the session pair up.
- **Windows.** The main one and the workbenches are made of the same surface, panels and actions.
- **Borders between packages.** The interpreter and the graphics library are imported only where `architecture.md` says.
- **Packages** use only what every script can use. The test game builds a button of its own to prove that rule.

## F. API without a use in the examples

`Layer`, `Tint`, `Disabled` (getters), `InGroup`, `Parent`, `Children`, `Covers3D`, `OnScreen`, `Ray`, `Hits`, `Inside`, `Select`, `SpawnUnder3D`, `StopSound`, `GroupVolume` (getter), `Map.Reach`, `LookAt`, `EaseInOut`, `Overshoot`, `Part`, `RotateToward`, `collision.Space`, `trajectory.Ends`, and in tools `Slider`, `Switch`, `Group`, `Brush`, `Spawn`, `Move`, `Remove`.

Most have a place in the guide or belong to a pair. None is worth removing for this reason alone; `Select` is only named because it can be renamed for free.

## G. Words that need the owner

| Word | Meanings now | Suggestion |
|---|---|---|
| action | what a player does; an item in a workbench's menu | "command" for the second |
| select | a button of a menu; handles in a workbench | `SelectButton` for the first |
| surface, preview | the middle of a window; the picture on it | the surface is the place, the preview what is on it |
| Inspector, Fields | one panel | pick one |
| handle, grip, gizmo | a place in a preview; a mark of a tool, whose result is a `Grip`; a field drawn by a tag; "handles" in the guide for resizing | "handle" for all that one drags, "gizmo" for the tag; `Grip` is the odd one |
| child | any depth in `Child`, one level in `Children` | say it, or `Child` gets a name for any depth |
| view | what the 2D camera shows; the component `View3D`; a menu of the editor | another name for the component |
| group | a label on entities, tiles and sounds; `Tool.Group`, a titled part of a panel | "section" for the second |
| volume | the player's setting; that of a group | name the first after the setting |
| shape | a 3D solid; the outline in `collision`; the kind of a field, inside the engine | fine, each in its own package |
| animation | frames of a sprite or model; what `Animate` does to a value, and `StopAnimation` stops | rename `StopAnimation` if it ever confuses; 2 uses |
| area, box | a component; `camera.Area` and `collision.Box` are both two corners | fine for now |
