# Plan 064: Colors and choices

**Status:** signed off on 2026-12-31. All four steps are built. It waits for the owner's review.

The owner: "we should have a color picker. i think supporting both RGB(A) and HSL(A) is enough to get started", and a dropdown for "enum values", such as those of a `Stack`.

It is built on the overlays (063) and the workbench of particles (062).

## Choices

A type with a method `Choices` has a dropdown already. These fields are still plain text and get such a type: `Direction` and `Align` of a `Stack`, `Align` of a `Text`, `Side` of an `Anchor`. Any other field that only takes some words gets one too.

## Colors

- **A type:** `script.HexColor`, a text such as `#ffcc00` or `#ffcc0080`. Files stay as they are. Empty is "not set", as before.
- **Every color field of the engine and its packages has it:** tint, text, panels, buttons, themes, 3D, particles. Scripts, data and tools can use it too.
- **The row:** a swatch and the code, which can still be typed. A click on the swatch opens the picker of FluidUI, with opacity.
- **Numbers** below it, as RGBA or as HSLA. The editor remembers which.
- The scene shows a color while it is dragged, and one drag is one undo.
- A color can be cleared.
- A wrong color is refused, as now.

## Steps

1. The choices.
2. The type `HexColor`, in all fields.
3. The row and the picker, also in lists, grids and workbenches. The owner tries it.
4. Guide, architecture, decisions, status.

## Not now

A palette of the game, a pipette, gradients.

## How to try it

All of this is in `defense`: `mise run editor defense`. Do not save, or take it back with `git checkout examples` after it.

**Menus**

1. Click the arrow above the list, and open the scene `menu`. Click **Main menu** in the list.
2. **Side** of its **Anchor**, and **Direction** and **Align** of its **Stack** are menus now. Set **Direction** to `row`. The buttons are next to each other.
3. Click **Title** in the list. **Align** of its **Text** is a menu too.

**A color in a scene**

1. Click the small yellow box of **Color** of the **Title**. The picker opens next to it.
2. Drag in the square, along the strip for the hue, and along the one for opacity. The title follows. Let go, and press Cmd+Z: each drag is one step.
3. Press Escape while you drag. The old color is back, and the picker is still open.
4. Drag one of the four numbers sideways, and click another one to type it.
5. Choose **HSLA**. Set **L** to 0, and then to 50. **H** and **S** are what they were.
6. Click **None**. The box has a line across, and the title is white. Close the picker with Escape.
7. Click the color of another text. The numbers are HSLA there too, also after you close the editor and open it again.
8. Type `red` into the text next to a box, and press Enter. It is refused.

**With the keyboard**

1. Click the text of a color, and press Shift+Tab and Enter. The picker opens.
2. The arrow keys move in the square and on the strips, with Shift faster. Tab goes on to the next part, and Escape closes the picker.

**Data and workbenches**

1. Make the [gems of the guide](../guide.md#making-a-kind-of-thing) in `mover`. Double-click a cell in the column **Color**.
2. Make the [explosion of the guide](../guide.md#try-it-an-explosion) and open its workbench. Change **Color** and **EndColor** of a part: the preview shows it while you drag.

## What a game of your own has to change

Files stay as they are. In Go code, these fields are no plain texts any more:

| Field | Type now |
|---|---|
| `Direction` of a `Stack` | `script.Direction` |
| `Align` of a `Stack` | `script.StackAlign` |
| `Align` of a `Text` | `script.TextAlign` |
| `Side` of an `Anchor` | `script.Side` |
| Every color of the engine's components, and `Color` and `EndColor` of a part of an effect | `script.HexColor` |

- `panel.Color = "#ffcc00"` still works. A variable, a map or the result of a function needs the new type, or `script.HexColor(text)`. To use such a field as a text, write `string(panel.Color)`.
- A field `Color string` in your own scripts and data stays a text. With `script.HexColor`, it gets the picker. If code takes that apart, `Color()` returns the numbers.

## Outcome

All four steps are built. What differs from the plan, or was open in it:

- **The picker is a panel of our own around the square and the strips of FluidUI.** Its own one closes when a number is dragged, and Escape would close it during a drag. The panel does not cover the scene, unlike a dialog.
- **The small box is in lists and tables too.** A double click on the cell opens the picker, as it does for a reference. During the drag, the cell shows the color in its box, and its code follows after it.
- **A gray, white or black keeps the hue and saturation** for as long as the picker is open. A file has no place for them.
- **RGBA or HSLA is a setting,** `numbers` in `[colors]`, kept for each game on this computer like the steps of snapping.
- **None is not the same as Clear.** None sets no color. Clear, in the menu of a right click, takes the value out of the file, and then what an entry starts with counts.
- **A wrong color in an effect** is reported once when the game loads the data, and not again when the effect plays.
- **A tint that a script sets** is written with 6 digits if it is not see-through at all.
- **The keys of an action stay a text with commas,** although only some words fit. It is a list, and a menu with all keys would be long.

Not tried: the editor in a real window. Nobody has seen the picker and the box yet, only tests have used them, and none of it has run on Windows or Linux.

**Review, 2026-12-31:** the owner saw the picker and a menu in pictures of the real editor and likes them. The menu for RGBA and HSLA was too narrow for its words, which is fixed.
