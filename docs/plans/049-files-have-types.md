# Plan 049: Files have types

**Goal:** a field or a function that takes a file says in its type which kind. The game and the editor read the same type.

Until now such a field was a string with a tag, such as `file:"template"`, which only the editor reads. The owner asked for a type that both use, like `Ref`. This replaces two rows in `decisions.md`.

A fresh agent made the change in a copy of the project. It works with interpreted and compiled scripts, and all 98 scene, template and data files of the examples are written byte for byte as before.

## In a game

```go
type Shot struct {
	Projectile script.TemplateName
	Launch     script.SoundFile
	Target     script.Ref[Enemy]
}

ctx.Spawn(shot.Projectile, at)
ctx.Spawn("card", at)                             // fixed text works as before
ctx.SwitchScene(script.SceneName("level" + next)) // text put together needs the type
```

1. **Six types.** `ImageFile`, `SoundFile`, `FontFile` and `ModelFile` hold a path. `TemplateName` and `SceneName` hold a name, without folder and ending. The names say so, since `Sound` and `Model` are things that scripts have already.
2. **All of the engine uses them:** components, sheets, themes, spawning, sounds, changing scenes.
3. **The editor shows the picker from the type,** and the tag goes away everywhere. A field with a scene gets a menu of the scenes, which is new.
4. **A game or a package can make a type of its own from one of these,** if it has the same kind.
5. **A missing file in data is a warning when the game loads,** with the entry and the field. It is not an error, so one can type the name of a template before making it. The editor marks it red, as now.

## Steps

- The types, in the engine, the editor, the examples and the guide, in one commit. Then the last fields of plan 046.
- The menu of scenes.
- The warning for data.

## Not included

- Pickers for each row of a list of files. Such lists work, and show as text, as now.
- Renaming files in the editor, with all that name them: a plan of its own. The editor cannot rename files today.
- Names in code are still checked only when they are used.
- Types for IDs of entities. They can be mixed up in the same way, so that may come later.

## How you verify

1. `mise run editor swarm`: the pickers under **enemies** are as before.
2. Give a sound to `ctx.Spawn` in a script, save, and read the message.
3. Write the name of a template that does not exist in a data file, and see the warning.

## Outcome

Built as planned.

- What a file is, is asked in two ways: `data.Check` finds what does not fit a type, and `data.MissingFiles` finds files that are not there. Only a game that reads its own data files asks the second one. Under the editor, the red mark says it.
- A missing scene has the same red mark as other files. It stays in the menu until another one is chosen.
- `PixelFont` moved from `engine/scene` to `engine/api`, because data can name it too.
- A type of a game's own with a kind that does not exist is reported once, as a tag that has no effect.
- A tower of `defense` without a speed put its shot nowhere for a moment. That is repaired.
