# Plan 019: An open API

**Goal:** a script can reach what only the engine knows, so that a game can replace the ready-made parts. The reasons are in the [comparison with other engines](../reports/engine-comparison.md).

## The rule

The engine has what only it can know or do, what the editor must show without running scripts, and what is far too slow as a script. Whatever is ready-made must be built from things that scripts can use too. If a game cannot replace a part, we add the missing piece below it, not another setting on top.

## Steps

1. **Any component, one way.** `script.Get[script.Camera](entity)` returns a copy, and if there is one. `script.Set(entity, camera)` checks it, and does nothing if nothing has changed.
   - It replaces `Sprite`/`SetSprite`, `Panel`/`SetPanel` and `Music`/`SetMusic`, and the games are converted. `SetText` and `SetDisabled` stay as short forms.
   - `Tilemap` keeps `Map()`, and `Script` is left out: its fields belong to that script. No other component may have a slice, because copies would share it. A test checks that.
2. **Family and size.** `Parent()` and `Children()` of an entity, and `ctx.Size(id)`, which measures what an entity shows.
3. **The mouse.** `ctx.Pointer()` returns `Position`, as the script's entity has positions, `Inside`, and `Over`: the ID of the entity whose `Area` or `Button` has the pointer.
   - Mouse buttons are keys: `ctx.KeyHeld(script.MouseLeft)` and `KeyPressed`. A message `Scrolled` for the wheel goes where `KeyPressed` goes.
   - `ctx.At(position)` returns everything that is seen or touched at a place, topmost first.
   - Behind an open `Window`, a script gets the position, but no buttons, wheel or `Over`.
4. **Proof:** a test script makes its own button without `Area` or `Button`, and another its own row without `Stack`.
5. **Tests and docs,** in both modes. The guide gets a tower that aims at the mouse. `architecture.md` gets a table of how a game replaces each part.

## Not included

- Sound: plan 020. Sounds to hold on to, change, loop and group, with pitch and left and right. The engine must do the fading, because a script ends with its scene.
- Adding and removing components while a game runs: edits in the editor name a component by its number, and would hit the wrong one.
- Changing an entity's parent: it fails between the screen and the world, and what is moved off an entity that is destroyed in the same update would go with it.
- Controllers, drawing of a game's own, copies of templates in scenes, and isometric maps.

## How the owner verifies

1. Build the aiming tower from the guide.
2. Play the five games. They are exactly as before.

## Outcome

Built, and waiting for the owner's review.

- **`Covers` instead of `Size`:** an entity returns two corners, because a text with `Align` left is not centred on its position. A size alone would put it in the wrong place.
- **`Covers`, `Parent` and `Children`** are methods of every entity, like `Position`, and not of the context.
- **The five games** look the same: 63 pictures, taken as for plan 018, are equal to the pixel.
- **Proof:** the scripts `Switch` and `Line` make a button and a row without the engine's.
- **What still cannot be replaced** is in a table in `architecture.md`: music and sound until plan 020, and everything that is drawn.
- **On the way:** a button with a size below 0 is now refused, and so is a zoom that is not a number.
- `gametest` lost `g.Parent(e)`, as `e.Parent()` does the same.
