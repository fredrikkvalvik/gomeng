# Plan 025: Blocks

**Goal:** an entry can have a list of things that each have a kind and their own numbers, such as the effects of a card. The kind decides the fields.

```toml
effects = [
  { kind = "draw", count = 2 },
  { kind = "energy", amount = 1 },
]
```

A fresh agent reviewed the draft and built a rough version, which worked the same in Yaegi and in release builds. It corrected how the form is built and which script runs the effects.

## In scripts
1. **You write an interface, and a struct for each kind:**

   ```go
   type Effect interface{ Play(ctx script.Context) }

   type Draw struct{ Count int }

   func (d Draw) Play(ctx script.Context) { ctx.Announce(DrawAsked{Count: d.Count}) }

   func init() { script.RegisterBlock("draw", func() Draw { return Draw{Count: 1} }) }
   ```

   A card then has `Effects []Effect`. A field can also hold a single `Effect`, or none.
2. **Every kind that implements the interface fits the field.** A new kind is one Go file, plus a handler if it sends a message that nothing listens to yet.
3. **Mistakes don't stop the game.** An unknown kind is left out with a warning, and stays in the file.
4. **Blocks are for data only,** not for scenes or saved games. Those keep a reference to the entry.

## In the editor
5. **The form shows each block** with its kind, its fields and buttons to move, duplicate and remove it. **Add** offers the kinds that fit. Each change is one undo.
6. **Blocks are always open** in this first version. Folding needs a rebuild of how the form folds, and most blocks are short.
7. **References inside blocks** get their menu and arrow. "Used by", renaming and checking work there too.
8. **The table shows the kinds,** such as `draw, energy`.
9. **An unknown kind** is read-only, but you can remove it.

## Trying it on `defense`
10. **Drawing cards and getting energy become effects.** `Tower` stays an ordinary field, because the map marker needs it before the card is played.
11. **It must play exactly as before,** compared with seeded runs in both modes. The effects run right after the card is paid for.
12. **Then one new card with two effects,** Second Wind: draw one card and get one energy.
13. **Guide:** a chapter with an exercise: write a `heal` effect that gives lives back, and put it on a card while the editor runs.

## Order
Engine, then `defense`, then the form, then the guide. The form is the largest part.

## Not included
- Editing lists or other blocks inside a block. The editor shows them, and you change them in the file.
- The "new" button for references inside blocks.
- Changing a block's kind: remove it and add another.
- Towers as blocks. What a tower does would fit well, but the table would lose its columns for damage and range, which are needed to compare towers.

## How you verify
1. Run `mise run editor defense`, open **cards** and give Archer a `draw` effect. Play it and see the extra card.
2. Move, duplicate and remove effects, and undo each once.
3. Follow the `heal` exercise.

## Outcome

Built, and the owner has tried it: it works.

- Seeded runs of `defense` were the same before and after its effects became blocks, in both modes: eight runs, compared by every entity on every step. Second Wind came after that. It is one more card to be offered, so runs with the same seed now go another way, and the test that wins a run uses another seed.
- In a real window, every button for blocks was one undo. An unknown kind kept its values while its neighbours changed, and it got its fields as soon as a script with that kind was saved.
- The exercise in the guide was followed with the editor open, and played in both modes.
- The field for a single block has a menu **Change** when there is one, because replacing it was no extra work.
- How well the new card is balanced is open. A simple test player won 15 of 24 runs with it on offer, and 19 of 24 without. That is too few runs to say much.
