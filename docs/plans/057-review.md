# Review of plan 057 (draft): Code never names data

Read at commit `ba69e78`. Trials were made in a copy, `/private/tmp/claude-501/s/804030183752/scratchpad/review057.LC7o5U`. The project was not changed.

**Verdict.** The direction is right and the riskiest part works: a reference can be a type that no text fits in, in both modes. The plan is not ready to build, for four reasons:

1. One `Ref[T]` for everything goes wrong silently in dev builds: a reference from the engine is not equal to the same one in a script.
2. Files do not say which texts are references to entities, so copying cannot redirect them reliably.
3. It misses kinds of names that the rule also covers: animations, groups of tiles, the start scene in `main.go`, entrances in other scenes.
4. Its steps do not leave the project working one by one.

## A test for every name

Most open questions in the draft go away with one question: **who makes the thing that the name stands for?**

| Made by | Examples | In code | In the editor |
|---|---|---|---|
| The editor or a file | entry, sound, template, scene, entity, action, animation, group of tiles | a field, never the name | chosen in a selector |
| Code, and data picks from it | types of scripts and data, kinds of blocks, `Choices`, `Key` | its Go type or constant | offered as a choice |
| Code, and data never sees it | `savedRun`, `bestTime`, the name in `Animate`, a group that only scripts join | a constant | not there |

The third row breaks nothing when files change, so it is not part of this plan.

## Problems to solve before building, by weight

### 1. One `Ref[T]` for everything goes wrong in dev builds

Components, messages and the context are in `engine/api`, which is always compiled. Scripts are interpreted in dev builds. For `Ref[Entity]` to be in `Pressed` and in a script, the generic type has to be in `api`.

I tried that. It loads, and passing one to the engine works. But when the engine sends a message with a `Ref` in it, `m.Entity == f.One` is **false** in a dev build and true in a release, although both hold the same text. `switch` and map keys fail in the same way, without any error. Every menu would do nothing.

An ordinary compiled type, not generic, is equal in both modes. `SheetRef` is such a type.

**Solution.** Two families that look and act the same:

- What the engine knows has a type of its own, in `api`: `ImageFile`, `SoundFile`, `ModelFile`, `FontFile`, `TemplateFile`, `SceneFile`, `SheetRef`, `ActionRef`, `EntityRef`. Components, messages, the context and scripts all use these same types.
- `Ref[T]` stays for types of data that a game or a package registers.

`Ref[SoundFile]`, `Ref[Sheet]`, `Ref[Action]` and `Ref[Entity]` are refused with a message that names the right type, as for files today.

### 2. A copy must know what is a reference to an entity

An ID in a field is a text like any other. `copyWithIDs`, `Template.placed` and `Swap` know nothing of the types in scripts. Asking the game for the types would work only while it compiles, so duplicating with broken code would leave the copy pointing at the original. Godot had that bug: a duplicated node with an exported node kept pointing at the original's ([#82670](https://github.com/godotengine/godot/issues/82670), fixed for 4.3).

**Solution.** `api.Value` describes itself, so give it one more kind, `KindEntity`. In a file:

```toml
Muzzle = { entity = "muz4c1" }
```

All copying can then redirect without knowing types. I tried this, see below. A struct whose only field is a text called `entity` must be refused, since it would look the same.

### 3. Looking up an ID is slow

`ctx.Entity(id)` scans all entities: 1.8 µs among 300 and 14 µs among 3000, compiled. References make this the usual way to reach anything. 3000 lookups among 3000 entities are over 40 ms, more than two frames.

**Solution.** A map from ID to entity in `scene.Scene`, before the API changes.

### 4. Names that the draft does not mention

- **The start scene.** `Scene: "menu"` and `Global: "global"` are in every `main.go`. Renaming a scene breaks the game, and the editor cannot follow it. They belong in a file of the game.
- **Animations.** `show(ctx, "jump")` in `climb`, `inWhite` in `swarm`.
- **Groups of tiles.** `tiles.InGroup(cell, "solid")`, and the `Solid []string` of `packages/collision`.
- **Entities in another scene.** An exit in `quest` names an entrance in the scene behind it.
- **`Name()`.** `climb` finds the size of a thing with `boxes[e.Name()]`, and `ferry` builds `e.Name() + " sign"`. Without `Find`, this is the next way around the rule.
- **`Pressed.Button` and `Selected.Button`** hold the name of an entity. Every menu switches on it.
- **Starting values.** `RegisterData` and `Register` name data: `Sprite{Sheet: "things"}`, `Projectile: "shot"`. These become empty.
- **Parts of an entry.** In `worldmap`, a path names two places in the same entry as plain text. Animations and tile groups are the same case: something with a name inside an entry.

Question 6 has an answer for each.

### 5. The steps do not stand alone

Once a text no longer fits, every example, package, test script and chapter of the guide stops compiling. The draft moves the examples in step 3, after steps 1 and 2. `mise run check` would fail in between.

**Solution.** One step per kind of reference, each with its API, examples, packages and guide. See question 8.

### 6. Old saved games lose state quietly

Gob refuses to read an old text into the new type (tried). `Host.Restore` turns that into a warning and starts the script with empty state, so an old game would load half.

**Solution.** Raise `gameFormat`, so that old saved games are refused as a whole, as `TestOldSaves` already expects. What `Store` keeps is stored as `Value`, where references are still texts, so records survive.

Renaming a file has the same effect later: saved games contain paths and names. The plan should say that a rename needs a new `Version`, or that old saved games are not carried over.

### 7. Two plans name the same thing differently

Plan 056 is signed off and has `script.Each[Body](game)`, a plain scan "until a game needs an index", and `Subject.ID()`. This plan has `script.All[Isle](ctx)`. Use one name, and settle `EntityRef` before 056 fixes `Subject` and `Game`.

### 8. Deleting: two rules

The decision for entries is that a used one cannot be deleted. The draft says that an entity cannot be deleted "without seeing what uses it", which sounds like a warning. Use one rule, see decision 4 at the end. A part of a template can also be referred to from every scene that has the template, so its deletion must look through all files, as `Session.uses` does.

## 1. Too narrow? What others do

The scope is right except for problem 4. It is not fitted to one game.

| | In a scene | In a template | Across scenes | Spawned |
|---|---|---|---|---|
| Unity | dragged, by ID | clones point into the clone; a prefab cannot hold an object of a scene | cannot be saved | given after `Instantiate` |
| Godot | exported node, stored as a path; the editor updates it on a rename | only inside the same scene | not possible; groups or autoloads | set by who spawns it |
| Bevy | an entity value | rewritten on spawning by `MapEntities` | rewritten into the world | a missing one becomes an ID that is never alive |

To copy: redirecting as part of copying (Bevy), a clear "same file only" (Unity, Godot).

To avoid:

- Redirecting only in some kinds of copy (Godot #82670).
- References that come out empty without a word. Unity's advice for references across scenes is to find objects by name or tag at runtime, which is what the owner wants to be rid of.
- A second identity file beside each file. Godot's `.uid` files survive moves outside the editor, but must be committed and moved along. Our paths are readable, and the editor changes all of them in a rename. That is enough while renames happen in the editor.

Sources: [Unity, preventCrossSceneReferences](https://docs.unity3d.com/ScriptReference/SceneManagement.EditorSceneManager-preventCrossSceneReferences.html), [Unity forum on prefabs](https://discussions.unity.com/t/how-can-i-make-a-prefab-refrence-a-non-prefab-object-without-the-prefab-being-in-the-scene/829406), [Godot NodePath](https://docs.godotengine.org/de/4.3/classes/class_nodepath.html), [Godot UIDs](https://godotengine.org/article/uid-changes-coming-to-godot-4-4/), [Bevy MapEntities](https://docs.rs/bevy/latest/bevy/ecs/entity/trait.MapEntities.html) and [its source](https://docs.rs/bevy_ecs/0.18.1/src/bevy_ecs/entity/map_entities.rs.html). The Unity rules for prefabs are from forum answers, not from the manual.

## 2. Trial: a reference that is not a string

Each variant was a script field, a list, a field in a struct, a message, a map key, saved state and a reloaded script. Results were the same compiled and interpreted.

| Variant | Works | A text in quotes compiles |
|---|---|---|
| Struct, unexported field | all but gob: "has no exported fields" | no |
| **Struct, unexported field, with `GobEncode` and `GobDecode`** | **all** | **no** |
| Struct with exported `Key` | all | only as `Ref[T]{"bat"}` |
| `[1]string` | all | not as a plain text; `Ref[T]{"bat"}` not tried |
| **Compiled struct in `api`, unexported field, gob methods** | **all, also in messages from the engine** | **no** |
| Generic struct in `api`, used by both sides | not equal to one from the engine in dev builds, see problem 1 | no |
| Today's `TemplateName` | | yes |

Also refused in both modes for the second row: `r == "bat"`, and a `Ref` of one type given where another is expected.

**Use the first bold one for `Ref[T]`, and the second for the engine's types.** `package value` cannot set an unexported field, so the types need two methods, for example `Value() api.Value` and `SetValue(api.Value) error`. A script could call `SetValue` on purpose, but nobody does that by accident.

In a dev build, the interpreter prints the mistake with its file and line.

This changes the decision "A `Ref` is a string with a type, not a struct". Files stay the same.

## 3. What `T` means

- **`T` is only a registered type of data.** The engine's kinds have their own types, so `script.Sound` (how a sound is played) and `SoundFile` (which file) do not clash.
- **Can a type be both data and a script?** Go allows it: `RegisterData` takes the struct, `Register` a pointer to it. Nothing checks this today. With `Ref[T]` for both, it would be ambiguous. Refuse it when registering.
- **`Get()` stays, on `Ref[T]` only.** It is the only kind where there is something to get. An entity is reached with `ctx.Entity(ref)`, which exists. Files are only passed on. Nothing needs to replace it.
- **"Only entities with the script Ground"** is useful for the selector, but must not be `Ref[Ground]`, where `Get` would promise a `Ground`. Scripts do not reach into each other. A separate `EntityWith[Ground]` is clear, and can come later: it is a filter, and `EntityRef` works without it.

## 4. References to entities

| When | What must happen |
|---|---|
| Template placed or linked | Own values of the template become `<top>.<own>`; values set in the scene keep the scene's IDs. Tried, also with a template in a template. |
| Spawned | IDs are new; all references inside follow. Tried. Remember per template whether it has any, so that `swarm` pays nothing for those without. |
| Duplicated | Inside the copy they point to the copy, to the outside they stay. Tried. |
| Entity made into a template | IDs change from `muz` to `<top>.muz`. References from the rest of the scene to those parts must follow, in the same step. References from inside to the outside cannot be in the template: they stay in the scene, as values set there. |
| Unlinked | IDs stay, so nothing to do. |
| Global scene | Separate file, so no reference in either direction. `Find[T]` looks in the current scene, then in the global one, as today. |
| Saved games | IDs are kept, so nothing to do, except for problem 6. |
| Live reload of scripts | IDs stay. A field that was a text and becomes an `EntityRef` must refuse the old text, not take a name as an ID. |
| Same scene started again | IDs from the file come back. An ID kept by the global scene then points at the new entity. That is so today; say it in the guide. |

**A template that needs something in the scene that spawns it.** Three ways, and all work without new API:

- There is one of it: `script.Find[Ground](ctx)`.
- The spawner knows it: a message after `Spawn`, which `swarm` does with `Flight` already.
- The template is placed and not spawned: set the field on the placed one.

**Something in another scene.** Let both sides refer to the same entry of data. For the exits of `quest`:

```go
type Door struct{}                                    // data/doors.toml
type Exit struct { To script.SceneFile; Door script.Ref[Door] }
type Entrance struct{ Door script.Ref[Door] }         // on the entity in the other scene
```

## 5. `Find[T]` and `All[T]`

**Scripts.** The engine side knows only the name of a script. The `Host` has the instances, in both modes, so an index by Go type belongs there, beside `byEntity`. Tried with 2000 scripts of another type present: one lookup takes 40 ns compiled and about 390 ns interpreted. Keeping the index up to date is one insert and one removal per script.

Today's `Find` by name takes 0.65 µs among 300 entities and 6.5 µs among 3000, so this is no slower and does not grow.

**Components.** The engine scans, 1.9 µs among 300 and 19 µs among 3000. That is as slow as `Group` today. Fine once per update, not once per entity.

**Which is it?** `any(new(T)).(Script)` tells scripts from components, in both modes (tried).

**Order.** By script ID, which is the order they were attached in. The index does not know worlds, and `Find` must still prefer the current scene to the global one.

**In `swarm`** it changes little. Its enemies have no script: one `Swarm` moves them all and keeps their IDs. `Find[Hero]` replaces the five searches for the hero. The cost there is `ctx.Entity`, once per enemy per update, see problem 3.

**Compiled packages** cannot name a game's scripts, and should not: a system knows nothing of one game. They have their own components. A script passes what a package needs, as with `collision` today.

## 6. The kinds of names

| Name | Data? | Answer |
|---|---|---|
| Groups of entities | yes | Remove. Types say it better, see below. |
| Input actions of a game | yes | `ActionRef` field. |
| `left`, `right`, `up`, `down`, `confirm`, `back` | made by the engine | Constants, such as `script.ActionLeft`. `pause` is not built in: each example has it in its data. |
| Animations | yes, inside a sheet | A `script.Sprite` field, whose picker shows sheets and animations already. `Play` takes that instead of a text. |
| Groups of tiles | yes, shared by several sheets | An entry in a table that every game has, like actions. Sheets, scripts and `collision` refer to it. |
| Groups of sounds | yes | Leave to the plan for sound, which rewrites this. |
| Saved games and values | no | Constants, as today. |
| `ctx.Child` | yes | `EntityRef` fields. |
| Start and global scene | yes | A file of the game. |

**Groups of entities.** The examples have seven in their files: `lift`, `touchable`, `solid`, `isle`, `hard`, `trap`, `enemy`. Each is a kind of thing, and most already have a script of that kind. `touchable` even gets better, because the size moves from a table by name to the thing itself:

```go
// before: the group "touchable", and in the hero
var boxes = map[string]collision.Box{"Coin": reach(7, 7, 11), ...}
for _, e := range ctx.Group(touchable) {
	if collision.Overlap(body, at, boxes[e.Name()], e.Position()) { ... }

// after: a script Touchable{Size, Offset} on the thing, which the editor can show as a box
for _, e := range script.All[Touchable](ctx) { ... }
```

A script cannot read the fields of another script, so the hero either announces where it is and each `Touchable` decides, or `Touchable` is a component. Components of a game arrive with 056. Until then the message works.

The groups that `ferry` joins at runtime (`waitingAt(isle)`) are never in a file. They become state of the `Folk`, or a count that an isle keeps.

### Where it gets better: a menu (`climb`)

```go
// before
if button, ok := ctx.Child("Continue"); ok { button.SetDisabled(!ctx.HasGame(savedRun)) }
...
switch pressed.Button {
case "Continue": ctx.LoadGame(savedRun)
case "Play":     ctx.Announce(RunBegun{})
}

// after
type MainMenu struct{ Continue, Play, Help, Best script.EntityRef }

if button, ok := ctx.Entity(m.Continue); ok { button.SetDisabled(!ctx.HasGame(savedRun)) }
...
switch pressed.Entity {
case m.Continue: ctx.LoadGame(savedRun)
case m.Play:     ctx.Announce(RunBegun{})
}
```

As long as before, and a button can be renamed. The price is four fields to fill.

### Where it is even: the hero in `climb`

```go
type Hero struct {
	...
	JumpKey                    script.ActionRef
	JumpSound, HurtSound       script.SoundFile
	Stand, Run, Rise, Fall, Die script.Sprite
}

ground, ok := script.Find[Ground](ctx)  // needs a script Ground on the map
if pressed.Is(h.JumpKey) { ... }
ctx.Play(h.JumpSound)
```

Eight more fields, once per template. Each says something that a designer may want to change. `climb` has no `Ground` script, so either it gets one, or the hero looks for the component: `Find[Tilemap]`, which scripts cannot name today.

### Where it gets clumsy: the choice in `swarm`

`Choice` has three buttons, each with `Icon`, `Name`, `Words` and `Level`. That would be 15 references on one script. Better: a script `OfferButton` with its four references, on a template that is placed three times. `Choice` has `Offers []script.EntityRef` and sends each one its offer.

That is one more script and one more message. The same goes for the cards in `cards` and `defense`: a script no longer reaches into the parts of another entity. It is cleaner, but it is the real cost of the rule, and the guide needs a pattern for it.

Flashing in white (`inWhite`) also changes: the enemies have different sheets, so each kind needs `Walk` and `Hurt` in its data.

## 7. Empty references

**How to say it.** A tag, like `gizmo` today:

```go
Input script.ActionRef `optional:"true"`
```

Everything else must be filled. The owner's own `GoToScene` has such a field, with the comment "empty for none". In data, `swarm` has weapons without a sound. Most file fields of `Button`, `Theme` and `Panel` need the tag, because empty means "use the default" there.

**A reference to something that is gone** is always a mistake, also with the tag.

**When it is checked**

- In the editor, all the time: a mark on the field and on the entity.
- By `gomeng check`: all data, all scenes with their templates filled in, and templates that something spawns. A template that is only placed is checked where it is placed, because the field may be set there.
- In the game, when an entity gets its scripts and before `Start`. That is one place, `prepare`, for scenes and spawned entities alike. Each mistake is logged once per scene or template and field, or `swarm` would log it hundreds of times.

**It should warn, not stop.** One fills in fields while the game runs. `gomeng check` can fail on it. `mise run check` is for Gomeng itself; the examples need a test that runs the same check.

## 8. What is not needed, and the order

**Not needed now**

- Connecting lost files by their contents. It needs a record of what every file contained, and helps only when somebody renames outside the editor. "Used by" and the mark for a missing file show the problem.
- A check that finds names of data in code. With these types, most of it does not compile. What remains is a search for `string` in a few signatures.
- `EntityWith[T]`, dragging a file from the Files panel, references to parts of an entry such as the places in `worldmap`. All can follow.
- Groups of sounds.

**Order.** Each step has its API, the examples, packages and guide, and passes the check by itself.

1. A map from ID to entity. No change for games.
2. Files, templates and scenes as types of their own, also in components. The start scene moves to a file. Raise the format of saved games.
3. `Ref[T]`, `SheetRef` and `ActionRef` as types of their own; the six built-in actions as constants.
4. `EntityRef`: `KindEntity`, all ways to copy, the selector with the tree of entities, dragging. `Pressed.Button` goes. The selector must be here and not in step 5 of the draft, or nobody can fill the fields.
5. `Find[T]` and `All[T]`. `Find(name)`, `Child(name)`, `Name()` and groups of entities go.
6. Empty and missing references, and deleting entities.
7. Animations and groups of tiles.
8. Renaming and moving files.

Steps 1 to 6 are what the owner asked for. 7 and 8 could be a plan of their own. Steps 2 to 4 should come before 056 fixes its API.

**Not decided by the rule: tests.** `gametest` finds entities, templates and scenes by name. A test does what a player does and looks for what a player sees, so I would leave it and write that down as an exception.

## Trials

| Tried | Result |
|---|---|
| Seven ways to make a reference, both modes | See question 2 |
| A reference in a message from the engine, both modes | Equal for a plain compiled type; not equal in dev for a generic one |
| Texts in quotes, both modes | Refused by the compiler and by the interpreter |
| Old gob text into the new type, both modes | Refused: "wrong type" |
| Index by script type with 2000 scripts, both modes | 40 ns and 390 ns |
| Redirecting with `KindEntity`: template in a template, value set in the scene, duplicate, spawn | All correct; an equal text in another field stayed as it was; the file was written back byte for byte |
| Existing tests of `engine/scene` and `engine/data` with that change | Pass |
| Speed of today's searches | See 3 and 5 |

**Not verified**

- The editor: selector, dragging, undo, showing marks.
- Making an entity into a template with references across its edge; I only read the code.
- A whole example moved to the new API. The code above was not compiled.
- Real saved games, and a reload through the `Manager` with files that change. I used `Save` and `Restore` of the `Host`.
- Why a generic type from `api` is not equal in dev builds, and if something in the symbol table could mend it. If so, one `Ref[T]` would be possible after all.
- Memory, and the speed of spawning with redirecting.

## Decisions for the owner

1. **Types of references.** Recommended: the engine's kinds have a type each, `Ref[T]` is for your own data.

   ```go
   Bang script.SoundFile
   Shot script.TemplateFile
   Door script.EntityRef
   Kind script.Ref[TowerKind]
   ```

2. **Groups of entities.** Recommended: remove them; a type says what something is.

   ```go
   for _, lift := range script.All[Shuttle](ctx) { ... }  // was ctx.Group("lift")
   ```

3. **Input actions.** Recommended: a field, as `flappy` does already. The six of the engine are constants. The alternative is to declare actions in code, with only their keys in data: fewer fields, but a new action then needs a programmer.

   ```go
   type Bird struct{ Flap script.ActionRef }
   if pressed.Is(b.Flap) { ... }
   way := ctx.Direction(script.ActionLeft, script.ActionRight, script.ActionUp, script.ActionDown)
   ```

4. **Strictness.** Recommended: an empty required field warns and the game runs, `gomeng check` fails; an entity that something outside of it refers to cannot be deleted, as for entries.

   ```go
   Input script.ActionRef `optional:"true"` // may be empty
   Scene script.SceneFile                   // empty is a mistake
   ```
