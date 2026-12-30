# Plan 057: Code never names data

**Goal:** what a script needs from files and scenes, it gets through a typed field that is filled in the editor. A reference survives a rename, and says at once when it is empty or what it points to is gone.

**Status:** signed off. Built after plan 056, which changes the same files. A trial in a copy and a [review](057-review.md) came before it. Plan 058 is renaming files, templates and scenes in the editor; sound as a package comes after that.

## The rule

- Code refers to code, and data refers to data.
- They meet in a field: code gives its name and type, data its value.
- To see which one a name is, ask who makes the thing. An entry, sound, scene, entity, action or animation is made in the editor or a file: code gets it through a field. What only code knows, such as the name of a saved game, is a constant.

Tests are an exception. They look for what a player sees, by name.

## Types

| Points to | Type | Stored as |
|---|---|---|
| data of a game or package | `Ref[T]` | key of the entry |
| sound, image, model, font | `SoundRef`, `ImageRef`, `ModelRef`, `FontRef` | path |
| template, scene | `TemplateRef`, `SceneRef` | name |
| sheet | `SheetRef` | key of the entry |
| animation | `AnimationRef` | sheet and animation |
| group of tiles | `TileGroupRef` | key of an entry in a table that every game has |
| input action | `ActionRef` | key of the entry |
| entity | `EntityRef` | its fixed ID |

- They are structs with an unexported field, so no text fits in, and have `GobEncode` and `GobDecode`.
- Those that the engine knows are plain types in `engine/api`. One generic type for all is not equal in compiled and interpreted code: in dev builds, `==` between a reference in a message and one in a script was false, without an error.
- All have one interface, which says what kind of thing is referred to and which one. The selector, "Used by", the mark for something missing, checks and renames use only that.
- `Get()` is only on `Ref[T]`. `ctx.Entity(ref)` returns an entity.
- `TemplateName`, `SceneName`, `SoundFile`, `ImageFile`, `ModelFile` and `FontFile` go away.
- A type cannot be registered as both data and a script.

```go
type Tower struct {
	Kind   script.Ref[TowerKind]
	Shot   script.TemplateRef
	Bang   script.SoundRef
	Muzzle script.EntityRef
	Look   script.AnimationRef `optional:"true"`
}
```

## Entities

- `api.Value` gets a kind for them, written as `Muzzle = { entity = "muz4c1" }`. Copying can then redirect them without asking the game for its types, also while its code does not compile.
- Inside something that is spawned, placed, duplicated or made into a template, references follow to the copy. Those to something outside stay. When a part of the scene becomes a template, references from the rest follow, and those from it to the scene stay in the scene as values set there.
- They reach only the same scene or template. For another scene, both sides refer to the same entry of data, such as a door.
- `Spawn` returns an `EntityRef`, and messages have one instead of an ID or a name.
- `script.Find[T](ctx)` returns the entity with a script or component of type T, first in the scene and then in the global one, and warns if there are several. `script.All[T](ctx)` returns all. `Each` of plan 056 gets the same name.
- `Find(name)`, `Child(name)`, `Name()` for scripts and groups of entities go away.
- An entity that something outside of it refers to cannot be deleted, as for entries, also by undo. A part of a template can be used in all scenes that have the template.

## Previews run the game

In `defense`, the preview of a tower has a stand-in for the horde. Its entity is called "Map", so that towers find it, and it has its own copy of the rule for what a blast hits. (Owner: that is forcing something to work, not building it.)

- A preview can add an entity with a script straight from code. No template and no name is needed for a helper that is only there.
- A rule of the game is written once, and the game and its previews call the same code. In `defense` that is who is in range, and whom a blast hits.
- A shot does not need the map to be found by name. The entity "Map", the template `range.toml` and the field for it on towers go away.
- All other previews in the examples are checked for copies of rules.

## Input

An action is a field with an `ActionRef`, and its keys are data as before. The six that every game has are constants, such as `script.ActionLeft`.

## Empty and missing

- An empty reference is a mistake, unless the field has the tag `optional:"true"`. One to something that is gone always is.
- The editor marks the field and the entity. The game logs scene or template, entity and field before `Start`, once each, and goes on. `gomeng check` fails.

## Settings of the game

All of `engine.Config` but the scripts moves from `main.go` to `game.toml` in the game's folder: title, ID, version, size of the screen, pixels in a unit, filter, start scene and global scene. (Owner: these are settings, to be changed in the editor.)

- `main.go` only starts the game with its scripts, and nobody has to open it.
- The editor shows them in the inspector, like an entry of data, with the selector for the two scenes. In the menu of a scene are "Start with This Scene" and "Make Global".
- No scene is special by its name. Any can be the first one, and any can be renamed or deleted.
- The start scene follows the same rule as everything else that is used: it cannot be deleted while the settings refer to it. The message says so, and choosing another one frees it. The global scene can also be set to none.
- A game without a start scene opens in the editor. Playing it says that there is none.

## In the editor

- The selector also shows entities, as a tree with a search.
- An entity can be dragged from the list onto a field.
- "Go to it" and "Used by" work for all kinds.

## Decisions

- **Names stay in the files for everything but entities.** They are readable, and there is no extra file beside each asset. The editor changes all uses in a rename.
- **Starting values in code name no data.** They are empty.
- **Old saved games are refused as a whole.** They would load half otherwise. What `Store` keeps survives.
- **A script does not reach into the parts of another entity.** That one gets a script of its own and a message. The guide shows how.

## Steps

Each step has its API, editor, examples, packages and guide, and passes `mise run check`.

1. A map from ID to entity. `ctx.Entity` looks through all of them today, 14 µs among 3000.
2. The interface; references to files, templates and scenes; `game.toml` with its settings in the editor; the format of saved games.
3. `Ref[T]`, `SheetRef` and `ActionRef`.
4. `EntityRef`: files, copying, selector, dragging. `Pressed.Button` and the like go.
5. `Find[T]` and `All[T]`. Names, children by name and groups go. Previews run the code of the game.
6. Empty and missing references, and deleting.
7. `AnimationRef` and `TileGroupRef`.
8. `ModelAnimationRef`, for the animations of 3D models. (Owner, added after step 7: the new examples need it.)

## Later

Connecting files again that were renamed outside the editor; a field that takes only entities with a certain script; dragging files onto fields; groups of sounds, with the plan for sound.

## Outcome

All eight steps are built, and wait for the owner's review.

Between steps 2 and 3, nine of the thirteen examples were removed, because the owner wants no more time spent on them while the API changes. `mover`, `bird`, `ferry` and `defense` are left. What only the removed ones tested has small tests in the engine. New examples are plan 058.

The guide followed in one pass at the end, not in each step, because steps 3 to 7 all change the same chapters. Its scripts were tried in copies of the projects, by tests, in both kinds of builds.

Step 8:

- **It is a type of its own,** `ModelAnimationRef`, because a `Sprite` cannot play one and a `Model` cannot play that of a sheet.
- **It is written `assets/whale.glb:swim`.** Paths and names have slashes, but no path has a colon on Windows.
- **A `Model` that plays one needs no `File`,** just as a `Sprite` needs no `Sheet`. `File` is therefore optional, and a `Model` with neither has no mark.
- **An animation that has another name in the file now gets a mark.** The editor cannot know that the two are the same one.
- **The selector shows the picture of the model** for each of its animations. It does not play them.
- **An older file with only the name of an animation** shows no model there. The game warns of it, and `gomeng check` says what to write.
- **Two animations with the same name in one file** get a number, so that both can be chosen.

Step 7, and where it differs from the plan:

- **An animation is written `hero/walk`,** the key of the sheet and the name of the animation. A `Sprite` that plays one needs no `Sheet` next to it, just as one with a `Sheet` needs no `Image`.
- **An older file with only the name of an animation** shows nothing there, with a message that says what to write. The editor does not guess the sheet.
- **An animation follows its new name like an entry,** in all scenes, templates and data, and one that is used cannot be deleted. This happens at once, without the question that comes before an entry gets another key.
- **Groups of tiles are typed as before,** next to the brush. A new one gets its entry by itself.
- **One name is left that code could write:** `Sound.Group`. A group of sounds is not listed anywhere, so there is nothing to choose from. No example names one. It waits for the plan about sound.

Step 6, and where it differs from the plan:

- **`gomeng check` builds the game and asks it for its types.** Only the code says which fields are references and which are optional. It does so when no file is missing, because the message about a file is the clearer one. `gomeng export` checks the same.
- **A template that is only placed is not checked by itself.** What it leaves empty can be set in the scene, and is reported there if it is not. One that is spawned is checked by itself, in the log when it is first spawned.
- **Fields that only a script fills** while it runs need `optional:"true"` too. There are three in `ferry` and `defense`.
- **The editor marks what is empty, but does not say it at the bottom of the window.** An entry that is being filled in would always have a message there.
- **An entity counts as used also if only something inside of it is,** because that goes with it.

Step 5, and where it differs from the plan:

- **`All` gives the entities, and a pointer to a component.** For a script the pointer is nil, because only the script changes itself. Others send it a message.
- **`Find` and `All` look through all entities,** as the search by name did. An index waits until a game needs it.
- **`Collider.Through` is a number.** What has the same one goes through each other. A number names nothing, needs no list to keep, and is set in the editor.
- **`Preview.Add` is for previews with `Spawn`,** not for those with `Show`. A script goes on by itself, and `Show` says again and again what there is.
- **`View3D.Camera` is an `EntityRef` too.** It held the name of an entity as text.
- **Tests still look by name,** with `Find`, `All`, `Child` and `Name` of `gametest`. `script.Find` and `script.All` work there too.
- **In `defense`, the preview of a tower uses the horde of the game.** An enemy walks from the place that the user drags to the middle. It used to stand still, which only the stand-in could do.
- **The scripts of a game cannot have components in dev builds,** only a compiled package can. So what several scripts need to know about a thing travels in a message, as the places of `ferry` do.

Step 4, and where it differs from the plan:

- **`ctx.Ref()` replaces `ctx.ID()`,** for all entities. Nothing in a script needs the ID as text.
- **`Pressed`, `Selected`, `Dropped` and `Over` have an `EntityRef`.** A menu has a field for each of its buttons and compares.
- **Data cannot point to an entity.** No scene has to be there. The entity refers to the entry instead, and the game says so at the start.
- **An `EntityRef` does not take text from an older file.** A field that was a name is empty, with a message.
- **The list of entities selects when the mouse button goes up,** so that the inspector still shows the field while one drags to it.
- **A part of a placed template can be chosen, but not dragged onto the scene's tree**, as before.

Step 3, and where it differs from the plan:

- **The six built-in actions are variables,** such as `script.ActionLeft`, because Go has no constants of a struct.
- **A tool gets the entry it is in from `t.Entry[T]()`,** and `t.SetData` returns a reference to the entry that it made. Both used to have the key as text. A key that a tool makes up for a new entry is still text: it names nothing that exists.
- **`Ref[Sheet]` and `Ref[Action]` in a field are refused,** with a message that names the right type. `AllData[Sheet]` returns them, since it works for every type.
- **"Used by" has no rows about code** any more, and renaming an entry does not mention code.

Step 2, and where it differs from the plan:

- **`SheetRef` came already here,** because the component `Sprite` has one, and one kind left out would have needed its own path. `script.SheetOf(ref)` returns the entry.
- **The part that all references share is exported** as `api.Named`. Interpreted code cannot call the methods of an embedded type that is not. Its text cannot be set from a script.
- **The settings are a table of data** with one entry for the engine and the editor. So the form, undo, "Used by" and the selector work without code of their own.
- **`gomeng update` makes `game.toml`** from the code of an older game, if every setting there is a plain value. It leaves `main.go` alone. In all other cases the message has the text for the file, or says what goes in it.
- **`gomeng check` does not look for names in code** any more. There are none to find.
- **Tests change settings** with `gametest.StartWith`.
- **Deleting a scene or template can be undone,** and so the editor does not ask first.
- **A tool of the editor gets its template from a field** of its script.
- **There are no tables with one entry** that only hold what code needs. The examples had some for a while, called `kit`. The script that uses something has the field.

## How to try it

1. `mise run editor defense`: make a new scene the start scene, delete the old one, and undo.
2. `mise run editor bird`: rename an animation of the sheet `bird`, and play. It still works.
3. Drag an entity onto a field, then try to delete it.
4. Empty a field, and look at the mark, the log and `gomeng check`.
5. Write `ctx.Play("assets/coin.wav")` in a script, and read the message.
