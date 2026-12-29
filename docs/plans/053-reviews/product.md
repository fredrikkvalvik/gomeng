# Gomeng as one product: is it coherent?

Read at commit bf75b86 (plan 051 merged, 052 being built). Everything here comes from reading the guide, the examples, the docs and some code. The editor was not opened, and nothing was run. "Before" means before the first own game.

## Verdict

It is a coherent product with one soft spot, and the owner has named it: data. Scenes, entities, scripts, messages and workbenches fit together and follow few rules. Data was added later (plans 021 to 026) as a second world next to scenes, and two things about it were never settled:

1. **How an entry becomes something in a scene.** Each example has its own way (finding 1).
2. **What belongs inside an entry.** The decision "the editor does not edit data inside data" (decisions.md:123) was the early assumption that did not hold. Six things now go around it (finding 2).

Most of the rest is words. Only a little of this needs code.

## Where a newcomer gets stuck (written before reading the reasons)

- guide.md:51 introduces `data/` as "the frames of images that move, and the numbers of things such as enemies". Two unrelated things in one folder, and a third, keys, at :647.
- guide.md:383-396: an enemy is a template. guide.md:2163: an enemy is data. Nothing says when it is which, or how the two go together.
- guide.md:2316, "a new tower and its card": why is a tower not a template? There is a template `tower`, but it is one for all towers. The guide only shows it later, inside a preview.
- guide.md:2424-2607: preview, handle, gizmo, stage, trajectory, "a window of its own". Then :2740, a workbench "is a window", opened with the same button. Is it the same window?
- guide.md:2819: "what a script should remember must be in its settings, or in what `SaveState` returns". Which of the two?
- guide.md:491: a scene "always starts from the beginning". How does a chest stay open?
- `examples/quest`, the example that looks most like a real game, uses no data for items, foes or talks. After reading the data chapter, that looks like a contradiction.

## 1. The model

The smallest set that explains everything:

```
 PLACES                     THINGS IN THEM              WHAT A THING HAS
 scene, template   ──has──▶ entity (has a parent) ──▶  components
                              ▲                         └─ script: exported fields + its state
                              │ a field with a Ref
 table             ──has──▶ entry (has a key)     ──▶  fields, of a Go type

 Scripts talk with MESSAGES.   A WORKBENCH shows one thing large: a surface with panels.
```

Six ideas: **entity, script, message, template, entry, workbench**. A scene is a file of entities, a table a file of entries.

| Thing | Explained by | Exception? |
|---|---|---|
| Component | what an entity has | no; a script is the component you write |
| Global scene | a scene that stays | starts over only with the game, not with a "new game" (finding 4) |
| Sheet | an entry of the table `sheets` | yes: an editor of its own below the table, and lists inside the entry |
| Action | an entry of the table `actions` | yes: its `key` is its name, and its keys are `inputs` |
| Block | a script for an entry: a kind, and the fields of that kind | the only nested data the inspector edits freely |
| Curve, sprite, trajectory | types of a field | no |
| Gizmo | a tag that makes a field draggable | no |
| Tool | a function that edits a value | no |
| Preview | the surface of a workbench, small | today it has its own name and its own panel |
| Panel of a workbench | a tool with a place | no: good reuse (decisions.md:245) |
| Group | a label | five unrelated ones (section 6) |

## 2. One tower: how many places?

For a **new kind** of tower in `defense`: 2 places, an entry in `towers.toml` and one in `cards.toml`. The workbench has a button for the second (workbench.go:38). That is good.

For the **idea** of a tower, there are nine:

| Place | Why |
|---|---|
| `towers.go` | the type and its defaults |
| `towers.toml` | the kinds |
| `templates/tower.toml` and `trap.toml` | what is spawned; which one depends on `Does` (ground.go:55-64) |
| `tower.go` and `trap.go` | behaviour |
| `shot.toml`, `shot.go`, `burst.toml`, `burst.go` | what it makes |
| `messages.go`: `BeTower`, `Fly`, `Blast`, `Grow` | telling each copy what it is |
| `sheets.toml` | `things`, `shots`, `burst` |
| `cards.toml` | how the player gets it |
| `range.go`, `templates/range.toml`, `workbench.go` | editor only |

That is fair for a tower defense, except the sixth row, which exists only because nothing connects an entry to an entity.

A foe in `quest` is worse, because nothing is shared. For a goblin: `foes.go:23` (numbers), an animation in the sheet `foes`, a frame in the sheet `fight-foes` **that must be in the same order as the Go list** (foes.go:3-4), and each placed entity repeats sheet, animation, kind, speed, chase and sight. `scenes/cave.toml` has `Chase = 2.8125, Kind = "goblin", Sight = 3.75, Speed = 1.5625` four times. Making goblins slower takes four edits.

### Is the line clear?

No, and the guide does not draw it. I looked through every mention of templates in the guide. The proposed rule:

| Use | For | Test |
|---|---|---|
| **Template** | what something is made of: entities, components, scripts | "What parts does it have?" |
| **Entry of data** | the kinds of it, once there are several, or something that is a list without being in a scene (cards, a shop, the plan of waves) | "Would I compare them in a table?" |
| **Exported field** | what differs for one copy: its path, where a door leads, **which kind it is** | "Would two of the same kind differ here?" |
| **Constant in the script** | what there is one of | |

So: one template per structure, one entry per kind, and the script on the template has `Kind script.Ref[EnemyKind]`.

## 3. Data in the editor

### Every way there is today

| Way | For | Evidence |
|---|---|---|
| 1. Table in the middle | all entries | guide:2357 |
| 2. The same table in a panel | beside the scene | guide:3080; it cannot be in both (main_workbench.go:136) |
| 3. Inspector form | one entry | guide:3224 |
| 4. Small table inside a form | the entries that a list refers to | guide:3233 |
| 5. Preview above the form | see it, drag gizmos | guide:2426 |
| 6. Preview as a panel | the same, larger | guide:2440 |
| 7. Window of its own | preview large, with the form | guide:2587 |
| 8. Workbench of the game | the same window, other panels | guide:2740 |
| 9. Tool in the inspector | one value | guide:2611 |
| 10. Sheet editor below the table | only sheets | guide:2129 |
| 11. The file | only way for nested values | guide:3226, 3235 |

**What could be one**

- 1 and 2 are one thing in two places. Fine.
- 5, 6, 7 and 8 are four sizes of one thing: *an entry with its picture*. 6 is what one used before 7 existed. 7 and 8 are the same window in the code already (entry_workbench.go:80-98: with `own`, or without).
- 11 should not be needed for editing (finding 2).

### Compared with scenes

| | Scene or template | Table |
|---|---|---|
| Click it in the project | opens in the middle | the same |
| Click a thing in it | selected, shown on the right | the same |
| The list on the left | goes inside | stays with the project |
| Can be in a panel | no | yes |
| A thing has a window of its own | no | yes |

The base is already consistent: **a table is to an entry what a scene is to an entity.** The guide never says so. That sentence alone removes most of the confusion.

### Proposed rule

> **Open a place, select a thing, and the inspector shows it. To work on one thing at length, open its workbench.**

- Places are scenes, templates and tables. Things are entities and entries.
- An entry has two views: the **inspector** (small) and its **workbench** (large). Both show the same: a preview, if the type has one, the fields and the tools.
- **Every entry has a workbench.** A game can replace what is in it. "A window of its own" is no longer a term.
- A preview is not a place to go to. It is the picture in those two.
- The file is how it is stored, and never the only way to edit something.

Smallest changes, in order:

1. Merge guide:2587-2607 into the section on workbenches, and rename the button "Open in a window of its own" (window.go:504) to "Open its workbench". Breaks tests that use the name.
2. Take away the panel **Preview** (main_workbench.go:21). Whoever has it in a saved layout gets that panel's first choice. Can wait. Ask the owner first: they like previews, and may use it while playing.
3. Lists of structs in the inspector (finding 2).
4. Leave the sheet editor where it is. Moving it into a workbench would be tidy and has no other gain.

## 4. State

| What | Where it belongs | Is it clear today? |
|---|---|---|
| High score, wins, unlocked things | `ctx.Store` | Yes (guide:2852). `quest` also uses it for a short-lived flag (saver.go:44-57), which is a trick and not a pattern |
| Volume | nothing to do, `SetVolume` keeps it | Yes (guide:2870) |
| Gold during a run | one script that owns it. In the global scene if it must survive a change of scene (`waves`), else in the scene (`defense`, `Rules`) | Yes, the best explained of all (guide:493-500) |
| Which level one is on | the scene that runs; `SaveGame` has it | Not said. `climb` shows it |
| A door or chest that stays open | a list of facts in a script of the global scene (`quest`: tale.go:14, chest.go:35) | Not in the guide at all |
| Prices, health of a kind | data; scripts cannot change it | Yes (guide:2215), but "cannot change" is easy to miss |
| What the editor tries an entry on | `Remember`, or a handle | Two ways with two lifetimes (finding 8) |

Five pairs of words mean "keep": `SaveState`/`LoadState` (code reload and saved games), `SaveGame`/`LoadGame`, `Store`/`Recall`, exported fields, `Remember`. The first three are needed. The guide should have this table in the chapter on saving.

## 5. Findings, most important first

### F1. Nothing says how an entry becomes an entity, so there are six ways
**Evidence**

| Example | A kind is | An entity learns it by |
|---|---|---|
| waves | a template per kind, numbers in script fields (guide:502-510) | being that template |
| climb | one template, numbers in script fields | being that template |
| swarm | an entry **and** a template per kind (enemies.go:20) | the entry names the template |
| defense | an entry, one template for all | a message: `BeEnemy`, `BeTower`, `Dealt` |
| ferry | an entry and an entity **with the same name** (trips.go:22-34) | `strings.ToLower(isle.Name())` |
| quest | a Go list | a text, `Kind = "goblin"`, and the order of a sheet |

`ferry` shows the cost most plainly: `Isle.Model` is in the data only for the preview, "in the game, its entity has them" (trips.go:28-30). The model is stored twice, and the preview can show another one than the game.

`Spawn` takes no values, so each game invents messages such as `BeTower`, `Dealt`, `Come`, `Fly`, `Sized`, `Written`. `Tower` needs both ways in: a message for spawned copies and `Start` for placed ones (tower.go:28-38). `Trap` has the field `Kind` but no `Start` (trap.go:11), so a trap placed by hand keeps the look of the template, whatever its `Kind`. And since scripts do not run while the editor is paused (engine.go:208-212), a placed cannon looks like an archer until one presses Play.

**Hurts:** the owner in week one, when they make their first enemy and have to pick one of six patterns.
**Smallest change:** no engine change.
- Put the table of section 2 in the guide, at the start of **Data**.
- Name one pattern: one template, `Kind script.Ref[…]` on its script, one message that says what a new copy is, and `Start` that does the same for a placed one. `defense/tower.go` is the model.
- Fix `Trap`. Let `ferry` take the model from one place.

**Breaks:** nothing.
**When:** before. How kinds are stored decides the shape of the whole game, and keys end up in saves.
**Left open:** a placed entity does not show its kind in the editor. Live with it in the first game, and see if it hurts.

### F2. "No data inside data" was the wrong assumption
**Evidence.** The rule is decisions.md:123. What has gone around it since:
1. animations and groups of sheets, with an editor of their own (architecture.md:562)
2. blocks (decisions.md:125, "the one kind of data inside data that the editor edits")
3. curves
4. trajectories, whose points are a list inside a struct, edited by a tool
5. `script.Sprite` in a field
6. plan 052: "one entry of data is one map: places and the paths between them" (052:39). That is nested lists as the main case

What following it costs:
- `swarm` has a separate table `levels` with 24 entries called `bolt-1`, `bolt-2` and so on. They are parts of weapons, not things. To make them feel like parts, the editor has a table in the form, "Also used by", a question when duplicating, rules for keys, and parts that a window owns (guide:3233, 3238; architecture.md, `parts.go`).
- A plain list of structs is accepted in Go and in files, but shown as text, "change those in the file" (guide:3226; `kindOfShape` ends in `readOnlyRow`, inspector.go:128).
- A tool can edit what the inspector cannot: `t.Field(&k.Levels[0].Count)` (guide:2648).
- The talks of `quest` have choices inside talks (talks.go:8-27). They are still in Go (status.md:122).

**Hurts:** anyone with a wave, a recipe, a loot table or a dialogue, so nearly every game. They must invent a table and keys for something that has no name, or edit the file.
**Smallest change:** change the decision to **"What only one entry has goes inside it. What several share is referred to."** and let the inspector show a list of simple structs as the small table it already uses for references and for animations: `entryGrid` "works for anything with entries and fields", and `sheetIn` makes such a table from a nested list (architecture.md:561-562). One level deep is enough.
**Breaks:** no files and no scripts. `swarm` may stay as it is.
**When:** the decision before, as moving parts into or out of an entry later means rewriting data and saves. The code before too if the first game has such lists; most do.

### F3. Plan 052 is about to give two words a second meaning
**Evidence.** An **action** is what a player does, with keys in a table (guide:645; decisions.md:210). 052:15 adds `w.Action("Duplicate", script.Shortcut{Key: "D"}, …)`, a menu command with a shortcut. Both are a name plus a key, both in `engine/script`, and they have nothing to do with each other. `script.Action` is a type already (engine/script/action.go:7).
`ctx.Select` and the message `Selected` are about buttons in a menu (guide:1111). 052:19 adds `t.Selected()` and `t.Select(…)` for things on a surface.
**Hurts:** whoever reads "action" in the guide or searches for it.
**Smallest change:** call it `w.Command`. Leave `Select`: it is on `t`, not on `ctx`, and means what one expects.
**Breaks:** nothing yet; it is not merged.
**When:** now. Later it means changing every workbench.

### F4. State has two styles, and two traps the guide does not mention
**Evidence for two styles.** `climb` keeps lives, coins and time in exported fields (run.go:17-22), and `waves` its gold. `defense` keeps the same kind of thing in a private struct with `SaveState` and `LoadState` (rules.go:35-42, 157-159). 13 of 22 scripts in `defense` have that pair, 4 of 20 in `climb`. In one script, `Horde.Coming` is exported and the rest is not (horde.go:19-29). The guide calls exported fields "settings" (guide:129), and then counts in them: `Found`, `Count`, `Playing` (guide:336, 800, 1426).
**Trap 1:** a private field outside of `SaveState` is lost in a saved game without a warning, such as `burst` in trap.go:14.
**Trap 2:** the global scene does not start over when the player chooses "New game". `quest` and `climb` reset it by hand, field by field (story.go:24, climb/scripts/run.go:44). Nothing in the guide says that one has to.
**Missing:** how something in a scene stays changed after leaving it. `quest` has a good answer.
**Hurts:** the owner, at the first "New game" after a finished one, and at the first saved game.
**Smallest change:** in the guide, one rule: *an exported field is what you want to see or set in the editor, also when it changes in play; anything else a script remembers goes in `state`.* Add the table of section 4, a line about new games, and the facts of `quest` as a short pattern. No code.
**Breaks:** nothing. The examples can stay, as both styles follow that rule.
**When:** before. It costs an hour, and saves are hard to repair later.

### F5. One entry, four sizes of picture, two names for one window
See section 3. **Hurts:** exactly the confusion the owner describes.
**Smallest change:** the sentence "a table is to an entry what a scene is to an entity", one name for the window, and later the panel **Preview** goes.
**When:** the words before, as they cost nothing. The panel can wait.

### F6. `quest` teaches the way the engine has left behind
Items, foes, skills, talks, goals and tunes are Go lists found by a text (items.go:13, foes.go:20, skills.go:11, talks.go:29 and 151, jukebox.go:11). A typing mistake in `Items = ["Iron key"]` in a scene gives an item without a description, silently (items.go:31). `cards` has its deck in Go as well (hand.go:10).
**Hurts:** an owner who copies from the example closest to an RPG.
**Smallest change:** move items and foes into data. That needs nothing new. Talks wait for F2. Until then, one line in the guide's list of examples: "`quest` keeps its tables in Go".
**Breaks:** old saves of `quest`, if names become keys.
**When:** the line before, the move when convenient. It is also the best test of F1 and F2.

### F7. Two ways to say "this kind has other fields"
A word with `Choices` plus fields that only some use (`Does` in towers.go:30-44 and in swarm/weapons.go:24-32), and blocks, made for exactly this (guide:2269). With the first, the inspector shows a pause for a wall and a range that a fireball "does not use" (guide:2531). `towerParts` and `towerStats` then hide those by hand (workbench.go:22-29, 64-72).
**Hurts:** whoever edits a tower in the inspector, where nothing is hidden.
**Smallest change:** a sentence in the guide: *a word if all kinds have the same fields, a block if they do not.* Do not convert `defense` now.
**When:** the sentence before. The rest can wait.

### F8. Two memories for trying things out
A handle of a preview is remembered "until you close the game" (guide:2471), `Remember` until the window closes (guide:2771). The firing range uses both side by side: the enemy is remembered, its place is a handle (range.go:27-31).
And **handle** has two meanings: `p.Handle` never changes data, `t.Handle` is how a tool changes it (guide:2473, 2663).
**Smallest change:** give both the same lifetime, and say in the guide that a preview's handle is a remembered place. **Breaks:** at most where a handle is when a window opens again. **When:** can wait; best inside 052, which touches both.

### F9. A picture is a number in some places
decisions.md:251 says a number "says nothing to who reads or changes it". Still numbers: `Icon` in swarm (weapons.go:28, upgrades.go:26), `Icon` and `Look` in ferry (trips.go:26, 40). In the same game, a tower has `Look script.Sprite` and an enemy `Sheet script.Ref[script.Sheet]` (defense/enemies.go:17), which then needs a conversion to `SheetRef` (enemy.go:42).
**Smallest change:** use `script.Sprite` there. **When:** can wait.

### F10. Mistakes in the guide found on the way
- guide:2985-2986 says messages arrive first and new entities appear after. In the code, new entities start first, so a message to one that was just spawned arrives in the same update (engine/scripting/manager.go:425-431; architecture.md:193). The `Spawn` and `Send` pattern of F1 depends on that, and the guide makes it look impossible. **Before.**
- guide:3221 says the types of data are "listed under the entities". They are in the project list.

## 6. Words

Only those that can mislead. Many others share a word harmlessly.

| Word | Means | Do |
|---|---|---|
| **action** | what a player does; from 052, a menu command | rename the second (F3) |
| **group** | of entities; of tiles; of sounds; a title in a tool (`t.Group`); in the project list | leave the first three: all are "a name for things that belong together". The project list could say **folder**, as it is one for the user |
| **window** | the game's window; the component that takes input; "a window of its own" | goes away with F5 for the third |
| **panel** | the component that draws a frame; a part of the editor; `w.Panel` | leave. The first is in a game, the others in the editor |
| **preview / surface** | the same function in `RegisterPreview` and `w.Surface` | keep, and say "the surface is the preview" once. `defense` passes the same function to both (range.go:10, workbench.go:12); the second line is not needed |
| **key** | of an entry; on the keyboard; both at once in `actions.toml` (`key = "jump"`) | one sentence at guide:647: "`key` is the name of the action". Not worth a change of files |
| **handle** | tries out, or edits | F8 |
| **table / type of data / data** | one thing | say **table** for what one opens and **entry** for a row. "Type" only for the Go struct |
| **kind** | a kind of thing; the `kind` of a block | fine |
| **shape** | 3D component; collision; "shapes" for gizmos; ready-made ways | use "gizmo" where guide:2498-2502 says "shape" |
| **select** | a button in a menu; things in the editor | fine |
| **view** | what the camera shows, `View3D`, what a panel shows | fine; the last is not in the guide |
| **tool** | clean, one meaning (decisions.md:238) | protect it: 052 calls its modes *modes*, which is right |

Things are also pointed at in five ways: an ID (a plain `string`), an entity's name, a template's or scene's name, a path, a key. The last three have types and are checked. IDs in messages are not, and are marked with the comment "// an ID" throughout. That is acceptable. Do not change it now.

## 7. How others let people think

**Godot.** Nodes do things, resources hold data, and the Inspector edits both. A resource can sit **inside** its owner or be a file that others share. That is the "own it or refer to it" rule of F2, and there is one form for everything. Simpler: no question of where data lives. Harder: no tables, so comparing twenty enemies is work. Autoloads are the global scene.
<https://docs.godotengine.org/en/stable/tutorials/scripting/resources.html>

**Unity.** The manual gives the line that Gomeng lacks: if a prefab holds unchanging data in its scripts, every instance gets a copy, so put it in a ScriptableObject and let the prefab **refer** to it. That is `Kind script.Ref[…]` on a template. One sentence, one pattern, known to every user. Harder: no tables, and writing to such an object in play mode is a well-known trap. Gomeng's "scripts cannot change data" (decisions.md:116) is better.
<https://docs.unity3d.com/6000.1/Documentation/Manual/class-ScriptableObject.html>

**CastleDB.** Sheets with typed columns. Two of the types are **Reference** ("a reference to another sheet row") and **List** ("a list of structured values"), which opens inside the row. One grid for both. It also has "show references to this row", like **Used by**. That is F2 solved with the smallest idea.
<http://castledb.org/>

**RPG Maker** (from memory, not looked up). One database window with fixed tabs. An event placed on a map refers to an enemy or item by choosing it in a menu. Simple because the way from data to map is built in. That is F1.

All of them have one answer to "how does data get into the scene". Gomeng has better tables, previews and undo than the first two, and lacks only that answer.

## 8. What is good and should not be touched

- **Workbench, surface, panel, tool**: few words, one meaning each, and made of parts that exist (decisions.md:238-249).
- **Messages** as Go types, `Handlers`, and "one script owns it, others ask".
- **The global scene.** It needs no idea of its own.
- **`Ref`, keys, Used by, rename with all uses, refusing to delete.** Better than Unity or Godot.
- **Defaults in Go, only differences in the file**, grey values, and nothing lost when types change.
- **One list of undo** for scenes, templates and data.
- **Linked templates** with one rule: a value follows until you set it.
- **Previews with the real scripts.** No second version of the rules.
- **`Store` apart from `SaveGame`.**
- **Blocks.** They are to an entry what scripts are to an entity.
- **Optional packages** that the engine does not know.
- **Sheets and actions as tables.** The user learns one thing. The list could show them apart from the game's own, but that is taste.

## 9. Before the first game, and after

**Before, words only (half a day):** F1's rule and pattern, F4's rule and table, F5's sentence and name, F7's sentence, F10, the line about `quest`.
**Before, small code:** `w.Command` in 052 (F3), `Trap` (F1).
**Before, one real change:** lists of structs in the inspector (F2).
**Can wait:** the panel Preview, handles and Remember, `quest` into data, icons as sprites.

The best check is the first game itself: make one enemy with a template, an entry and a `Kind`, and one wave as a list inside an entry. If both feel obvious, data is settled.
