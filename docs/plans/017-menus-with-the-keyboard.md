# Plan 017: Menus with the keyboard

**Goal:** a menu works with the keyboard without any script code, and keys no longer reach what is behind an open window. Three of the four proof games had to solve this themselves.

## Steps
1. **New scenes start first.** The scripts of a new scene run `Start` before its first picture is drawn and before it gets any keys. Today you can see one picture of a half-prepared scene.
2. **`Window`, a component that takes the input.** While one is shown, key presses, held keys and the mouse reach only that entity and its children. If several are shown, the topmost takes it.
   - The key that closes a window never also acts on what is behind it.
   - Arrows that you keep holding work again in the game at once.
   - A window does not pause the game. That stays the script's choice.
3. **`Menu`, a component that moves between buttons.** The arrow keys and Tab select one, by where it is on the screen. Enter or Space presses it, with the same `Pressed` message as a click.
   - The first enabled button is selected at the start. If the selected one is hidden, disabled or removed, another takes over.
   - Only one button is ever highlighted. Moving the mouse moves the selection; a mouse that lies still does not.
   - The selected button looks like one the mouse is on. If it has no image for that, it gets a visible mark anyway.
4. **For scripts:** a `Selected` message says which button it is now, for example to describe an item. `ctx.Select(id)` selects one, so a game can use other keys, such as WASD, or build its own menu on top.
5. **For tests:** `gametest` can tell which button is selected.
6. **The games,** each in its own commit. `quest` loses `menu.go` and `option.go`, and `focus.go` shrinks. `climb`, `swarm`, `defense` and `cards` get menus that work with the keyboard.
7. **Tests and docs:** both modes, a guide chapter, and the working docs.

## Good to know
- Both components are optional. A game without them works as it does today.
- Escape stays with each window's own script, because only the game knows what closing means.
- The riskiest part is step 1: it must not run scripts in a paused editor. I start with it.

## How you verify
1. Play `quest` without touching the mouse: menu, talk, bag, fight.
2. In `swarm`, choose an upgrade with the arrow keys while you keep walking.
3. In `cards`, open the pause menu, and switch between mouse and keyboard.

## Afterwards, in plan 018
Scripts can set the size of a `Panel`, which is all that a health bar needs. What the camera shows and `packages/camera`, positions as seen from another entity, changing the music, and cancelling an `After`.

## Later, or when a game needs it
Copies of a template in a scene with their own settings (needs its own plan), fades between scenes, drawing by height, lists that scroll, gamepad, how loud one sound is, and a message when a sprite has played.

## Decided at sign-off

- A `Window` also stops the mouse.
- The engine gets no component for bars. A bar is a panel that changes its size, and the game does the rest.

## Outcome

In progress.
