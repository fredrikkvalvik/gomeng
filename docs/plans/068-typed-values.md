# Plan 068: Typed values

Signed off by the owner on 2027-01-01.

## Why

Most values in the code are a plain `string`: about 880 parameters and 420 fields, without tests. An entity, a table and a file are the same to the compiler. A swapped argument, a typo or an old name compiles, and fails only when the code runs, or never says anything. Mistakes that the compiler finds are fixed in seconds.

## The rules

1. **No literals for typed values.** Not as an argument, in a field, in a comparison, in an assignment or as a result. A conversion such as `TextAlign("centre")` counts too, outside the package of the type.
2. **No plain `string` in our own parameters and fields.** Each kind of value has its own type.
3. **Only a constructor turns text into a type.** `NewX` returns an error, and is for files, messages and what the user types. `MustX` panics, and is for values in the code.
4. **A type with a fixed set of values is an enum:** a type with a constant for each value. Its constructor refuses everything else.

Exceptions:

- Text for people, such as the label of a button, has a type that takes literals.
- The functions of other modules are not checked.
- Tests are not checked for now.

## How

- A checker of our own runs in `go vet`, as a part of `mise run check`. It has a list of the packages that follow the rules. The list only grows.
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

**Steps 1 and 2, 2027-01-01.** The checker is `cmd/typedvalues`. Five files follow the rules: the edits in `engine/scene`, and `editor/session/entities.go`. The owner has not seen the trial yet.

- An empty text counts as a literal too. A type has a method `IsSet` instead.
- `api.EntityRef` cannot be in an edit, because it would change what goes to the game. So an entity has a `scene.EntityID` there. Templates are an `api.TemplateRef`.
- Files and messages have not changed: gob and TOML give the same bytes as before.
- What has not been converted yet needs about 115 conversions around the trial. Most are for `Entity.ID` and `api.Field.Name`, so those should come first in step 3.
- A tool that places a template under an entity that is gone now gets an error. Before, the template went to the top of the scene.
