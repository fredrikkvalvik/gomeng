# Plan 021: Data for games

**Goal:** a game describes its cards, towers and enemies once in Go, and keeps the numbers in files. It is the base for editing them as tables and forms.

```go
type Tower struct {
	Title   string
	Look    script.Sprite
	Range   float64
	Levels  []TowerLevel
	Upgrade script.Ref[Tower] // or empty
}

func init() {
	script.RegisterData("towers", func() Tower { return Tower{Range: 2} }) // what a new one starts with
}

tower, ok := script.Data[Tower]("archer")
next, ok := tower.Upgrade.Get()
for _, ref := range script.AllData[Tower]() { … }
```

```toml
# data/towers.toml
[[entry]]
key = "archer"
title = "Archer"
range = 2.6
upgrade = "ballista"
```

## Rules

- **Files.** `data/<name>.toml`, one per type, with the entries in order. The same data always gives the same bytes. Only one package knows TOML, for scenes and data alike.
- **Keys** are of a to z, digits, `-` and `_`. Code, references and saved games use them. Players see a title, which can change freely.
- **`Ref[T]`** is a string, the key. `AllData` returns refs, so a script also has the key to send and save.
- **Choices.** A string type with a method `Choices() []string` can only have those values.
- **Copies.** A script gets its own copy, also of the lists in it.
- **Mistakes.** A field that Go does not know is kept in the file, at any depth, and gives a warning. So does a reference to nothing, or a value that is not among the choices. A file that is broken while the game runs leaves the old data. At the start, the game stops and says what is wrong.
- **When it counts.** Data is there before the first script starts, but not in `init`; asking for it there is a panic that says so. A changed file counts in dev builds the next time a script asks. The engine keeps the data as plain values and gives it to every new load of the scripts.
- **Types of the engine.** The engine can have data types of its own, in the same files. Sprite sheets will be the first, in plan 023.
- **Refused at registration:** a name or a type that is there already, embedded structs, and types that cannot be stored.

## Steps

1. Shapes: a description of a type as plain data, in a flat list of named types, for the editor. A package for the files, shared by scenes and data.
2. The calls above, in both modes.
3. Changes while the game runs, also together with a change of the Go code.
4. `defense` moves its cards, towers and enemies. It plays as before. Cards and towers become separate types.
5. Tests, docs, and an exercise in the guide: a new tower and its card.

## Not included

The editor: 022 is the table and the form, 023 sprite sheets, 024 nested data and finding uses, 025 previews. An agent prepares 022 and 023 meanwhile. Then two lanes can run side by side: the editor, and the engine with the examples.

Old saved games of `defense` may stop working, because names become keys.

## How the owner verifies

1. `mise run dev defense`, and change the damage of the Archer in `towers.toml` while playing.
2. Add a tower and a card with the guide.
3. Play a round. All else feels the same.

## Outcome

Built, and waits for the owner's review.

- All steps are done. The tests of `defense` play whole runs with fixed seeds, and give the same results as before the move. `mise run check:full` takes 28 s.
- The guide's chapter was tried in a copy, in both modes. There, a changed damage also counted for the next arrow of a running game.
- What does not fit is left out field by field, also inside lists. The rest of the entry counts.
- Maps are refused in data: a list of structs does the same, and fits in a table.
- Two fields of a card became one: a card with a `Tower` is dropped on a cell, and the tower's `Does` says what happens there.
- Runs of `defense` that were saved before do not fit any more. Start a new game.
- For plan 022: the game reads all data files again when one changes. With an editor connected, that would undo what is not saved there, so the editor has to become the only source.
