# Plan 043: Actions

**Goal:** scripts ask for "jump" and not for the space key. A game lists its actions in one table, and controllers and players who change keys can come later without a change to the scripts.

Today 25 scripts in 7 examples name keys, and the code for walking with the arrows or W, A, S and D is there four times. The plan comes from research into other engines, and a fresh agent tried the draft in a copy of the project, with input for four kinds of games and in both modes.

## What a game writes

```toml
# data/actions.toml
[[entry]]
key = "jump"
inputs = ["Space", "W"]
```

```go
way := ctx.Direction("left", "right", "up", "down") // never longer than 1
if ctx.Held("jump") { … }

func (h *Hero) Press(ctx script.Context, pressed script.KeyPressed) {
	if pressed.Is("jump") { … }
}
```

1. **An action is a name and a list of keys.** There is only this one kind. Mouse buttons are keys already, and the buttons of controllers will be too.
2. **The table `actions`** belongs to the engine, as `sheets` does. The editor shows it as any other table, and it reloads while the game runs. A name that is not a key gives a warning.
3. **Six actions are always there:** `left`, `right`, `up`, `down`, `confirm` and `back`. An entry with `inputs` replaces the keys of one, and an entry without `inputs` changes nothing. New games and the examples have all six in their file, so that they can be seen in the editor.
4. **`Direction` makes one direction of four actions,** never longer than 1, so walking diagonally is not faster. `ctx.Axis("left", "right")` gives -1 to 1. Opposite keys cancel out.
5. **A press stays one message,** and a script asks it what it means. So Escape, which is both "pause" and "back", cannot open a menu and close it at once. A `KeyPressed` that a script makes itself, or that was saved, is no action.
6. **An unknown action** gives one warning in the log.

## Menus and the mouse

7. **In a `Menu` the arrows, Enter and Tab always work,** and the actions add to them. So a game that changes its keys cannot lock a player out. If a key both moves and confirms, it moves.
8. **`Menu.Letters` goes away,** because W, A, S and D now come from the actions.
9. **A `Menu` ignores mouse buttons,** and a click on a `Button` is no action, so that pressing "Pause" does not also shoot. An `Area` does not stop actions, since it can cover a whole map.
10. `Window` works as before: who gets a key is decided first, and what it means after that.

## Tests and examples

11. `game.Press("jump")` and `game.Hold("jump")` take an action or a key, go the same way as a real key, and fail for a name that is neither.
12. **All examples, the template for new games and the guide use actions.** What stays with keys: the numbers that choose an upgrade in `swarm`, and steering with the mouse in `ferry`. `Focus` in `quest` stays, and asks for actions.

## Room for later, checked now

- **Controllers:** a stick to the left becomes a key with a strength from 0 to 1. The dead zone belongs in the question: round for `Direction`, for each action in `Axis`. A trigger alone needs `ctx.Strength("gas")`. A stick held while a window closes must first go back to the middle.
- **Players who change keys:** their choice lies on top of the table, saved like the volumes.
- **Prompts:** the name of the key that an action has now, also in a `Text`.
- **Several players:** two on one keyboard work now, with actions such as `p1-punch` and `p2-punch`. Two controllers need a player in the question and in the message.

## Not included

Controllers, changing keys while playing, prompts, combinations of keys, holding or double tapping as an action of its own, sets of actions to switch between, looking around with the mouse, and typed text.

## How you verify

1. Play `climb`, `quest`, `swarm` and `cards`: the keys work as before, in windows and menus too.
2. In `climb`, add `J` to `jump` in the table while the game runs, and jump with it.
3. In `defense`, use the menus with the arrows, and click buttons with the mouse.

## Outcome

Built. It waits for the owner's review. It is as planned, with these details:

- The tests of the examples press the same keys as before, and pass without a change in both modes.
- In the editor, the keys of an action are typed with commas between them, like every list of words. A name that is not a key is refused. A menu with all names could come with the overhaul of the inspector.
- "The arrows, Enter and Tab always work" goes before "moving wins": Enter presses a button even if a game gives it to `up`.
- In the pause menus, both `pause` and `back` close the menu, so that the key that opens it closes it too when they differ.
- The example `waves` has no table, as nothing in it uses keys. The exercise with the gunner asks for the mouse button itself, because it aims with the mouse.
- `Menu` has no settings any more. An older scene with `letters` still opens, with a warning in the log, and loses the line when it is saved.
