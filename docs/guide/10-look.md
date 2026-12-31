# Choosing a look

What a game looks like comes from a few of its [settings](03-first-script.md#the-settings-of-a-game). The example `bird` is made of pixel art, and good for trying them. Open it:

```sh
mise run editor bird
```

Click the arrow above the list, and then **Game settings**. These decide the look:

| Setting | In `bird` |
|---|---|
| **Width**, **Height** | 288 and 320 |
| **Unit Pixels** | 1: a pixel is one unit |
| **Filter** | `crisp` |
| **Small Screen** | off |
| **Whole Steps** | off |

The last four have the values here that they have in a new game. With those, pixel art keeps its square pixels, while everything moves, turns and zooms smoothly.

## How much fits on the screen

`Width` and `Height` are the size of the game's screen. The window can have any size: the engine enlarges the game to fill it, and what is left over is black. A new window is as large as fits well on your display.

A tile of 16 by 16 pixels on a screen of 320 by 180 takes a twentieth of the width, however large the window is. So choose the size together with your art:

| Art | `Width` and `Height` | A tile, for example |
|---|---|---|
| Pixel art | 320 and 180 | 16 by 16 pixels |
| Detailed pixel art | 640 and 360 | 32 by 32 pixels |
| Painted pictures | 1280 and 720 | 64 by 64 pixels |

## How images are enlarged

`Filter` says what happens to the pixels of an image when it is larger on the display than in its file:

- `crisp` keeps them as squares with clean edges. This is for pixel art.
- `smooth` blends them into each other. This is for painted pictures and photos. If they look blurred in a large window, draw them larger, and make them smaller again with the `Scale` of their entity.

A [sheet](14-images-that-move.md#a-sheet-and-its-animations) can have its own `Filter`. So characters in pixel art can stand in front of a painted background. A sheet can also be a single image, if you leave out its `FrameSize`.

A `Panel` or `Button` that has only a color and a border is always sharp.

## A small screen

With **Small Screen**, the game is drawn on a screen that really has only `Width` by `Height` pixels, like that of an old console. That is then enlarged. Things move from one large pixel to the next, and an image that is turned gets stairs along its edges.

**Whole Steps** enlarges the game only by whole numbers, such as 4 times in a window of 1280 by 720. Every pixel is then exactly as large as all others, and there is more black around the game. Use both for the strictest look of an old game.

A camera that moves slowly over a small screen can make things tremble. `camera.Snap` prevents that, see [the camera](08-text-camera-and-input.md#the-camera). On any other screen it changes nothing, so a script can always use it.

## Fonts

The engine comes with two fonts. Texts have a plain one, unless their `Font` is `pixel`: then they have one that is made of pixels. To use it in the whole game, set the `Font` of the [`Theme`](11-menus.md#one-look-for-everything) in the global scene. Its letters are 8 and 10 pixels high, so sizes such as 8, 10, 16 and 20 look best. On a small screen, other sizes are rounded to one of these.

`Font` can also be the path of your own TTF or OTF file.

## Units

Positions in a scene are in **units**. A unit is as large as you want. Say your game has tiles of 16 by 16 pixels. Set **Unit Pixels** in its settings to 16, and a tile is one unit.

A goblin with a speed of 1.9 then walks about two tiles per second, and the tile in column 5 and row 3 has its middle at 5.5 and 3.5. If you draw all images twice as large one day, set **Unit Pixels** to 32, and the game plays the same. In a new game, a unit is one pixel.

Two things are in pixels:

- **Sizes in components**, such as the `Size` of a text or the `CellSize` of a map. They belong to the images.
- **Positions on the screen**: those of entities with `Fixed`, or with an `Anchor` and no parent, and of everything below them.

## Try it: an old console

1. Open `bird` in the editor, select **Bird**, and set its **Rotation** to 20. Look closely at it: its pixels are slanted squares.
2. Click the arrow above the list, then **Game settings**. Switch on **Small Screen** and **Whole Steps**.
3. The bird now has stairs along its edges. Press **Play**, and everything moves from pixel to pixel.
4. Switch both off again, and choose `smooth` next to **Filter**. Now the pictures are blurred: this art is too small for it.

## Try it: see more of the world

1. In the same place, set **Filter** back to `crisp`, and **Width** to 400.
2. There is more room on the right now. The sky ends there, and when you play, you see the pipes appear.
3. The score is no longer in the middle, because it has a fixed place. In `main`, select **Score**, and add an [**Anchor**](11-menus.md#placing-things) with the **Side** `top` and the **Offset** 0 and 20. Now it is in the middle at any width.

Previous: [Moving, aiming and luck](09-moving-and-luck.md) | Next: [Menus and windows](11-menus.md)
