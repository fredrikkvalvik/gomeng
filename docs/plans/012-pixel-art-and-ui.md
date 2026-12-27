# Plan 012: Pixel art and in-game UI (milestone 6, part 3 of 5)

**Goal:** a low-resolution pixel art game with a main menu, a pause menu and a "choose one of three cards" window, built in the editor with only a few lines of script each.

The UI is retained: buttons and panels are entities. It borrows a few proven ideas and leaves out the rest: containers and themes from Godot, and stretching images in nine parts from nearly everyone.

## 1. Pixel art first
- A new setting, `PixelArt: true`. The game is drawn at its own small size, such as 320 by 180, and then enlarged by a whole number, so every pixel is equally large. Black borders fill what is left.
- Text and rotated images get the same large pixels. Without the setting, everything works as today.
- The window opens several times larger than the game's size, and can be resized. The scene panel shows the same picture.
- A pixel font comes with the engine, if I find one with a suitable licence. Otherwise I ask you.

## 2. Panels
- `Panel` stretches a small image to any size, and keeps its corners and borders as they are. Without an image, it is a plain colour with a border.
- `Text` gets a `Width`, where it wraps onto the next line.

## 3. Buttons
- `Button` has an image for normal, pointed at, held down and disabled. It needs no script for that.
- A click sends `script.Pressed` with the button's name. If no script on the button handles it, the closest parent that does gets it, so one script handles a whole menu. Only `Pressed` does this.
- It uses the same walk as `Area`, so a covered button cannot be clicked.

## 4. One look for the whole game
- `Theme` holds a panel image, button images, a font, a text size and a colour. It counts for everything below it that leaves those empty.

## 5. Layout
- `Stack` places its children in a row or column, with a gap and an alignment. It is as large as what is in it, so stacks fit in stacks.
- `Anchor` keeps an entity at an edge, a corner or the middle of the screen, or of the panel it is in.
- What these place cannot be dragged, and the editor says why.

## 6. Showing and hiding
- Every entity gets `Hidden`. It and its children are not drawn and take no clicks, but their scripts run. In the list they are dimmed.
- Scripts can set `Hidden`, and turn a button on and off.

## 7. Speed
- Layout is worked out again only where something has changed, not on every update. In Unity, too much of that is the best-known reason for slow UI.
- I measure a screen with 300 UI entities. It should take less than 1 ms of an update's 16.7 ms.

## 8. Example, tests and docs
- `cards` becomes a pixel art game, with the two menus and the window to choose a card after each turn.
- Fast tests in both modes: whole-number scaling, clicks when enlarged, covered and disabled buttons, hidden parents, wrapping, themes and stacks. I check the drawing in the real window.
- The guide gets a chapter on building a menu. The working docs follow.

## Not included
Text input, sliders, scrolling lists, tooltips, controller focus, elements that share leftover space, and animated sprites. The pause menu covers the game; stopping time comes in part 4.

## How you verify
1. Run `mise run editor cards`, press Play, and make the window larger: the pixels stay square and equal.
2. Start from the menu, end a turn and choose a card. Nothing behind the window reacts.
3. Add a button to the menu in the editor: the others make room. Change the theme's button image: all buttons follow.

## Decided at sign-off

- The owner's games are mostly sprite-based, low-resolution pixel art. The UI need not be more general than that.
- The UI is retained: it lives in the scene as entities.
- The owner went with the suggestions: 320 by 180 as the usual size, large pixels for rotated images too, and a click goes up to a parent if nothing on the button handles it.
- Buttons are enough for now. Sliders and text input wait until a game needs them.

## Outcome

In progress.
