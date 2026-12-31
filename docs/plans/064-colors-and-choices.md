# Plan 064: Colors and choices

Signed off 2026-12-31. The owner: "we should have a color picker. i think supporting both RGB(A) and HSL(A) is enough to get started", and a dropdown for "enum values", such as those of a `Stack`.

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
