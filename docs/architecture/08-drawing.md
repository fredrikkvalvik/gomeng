# Drawing

## The window and the graphics card

`engine/window` and `engine/graphics` stand between the engine and raylib. raylib opens the window and talks to the graphics card with OpenGL 3.3. Its drawing functions and its loop are not used.

**The loop.** `window.Run` calls `Update` 60 times a second. After a delay it catches up with several updates, but with five at most. It draws once after those, and only then. `window.Now` is the input for one update. It also has keys and clicks that were over before the update; on a Mac, `clicks_darwin.go` finds those clicks, because raylib does not tell.

**Images** begin in memory. `graphics.NewImage` needs no window, so loading a scene does not either. When an image is first drawn, it goes to the graphics card: up to 512 pixels wide and high on a page of 2048 by 2048 that it shares with others, and a larger one by itself. There are at most four pages, unless one picture needs more. When they are full, the page with the fewest pixels in use is emptied.

**Drawing** is written down first. `Target.Draw` adds triangles to a list, and `Submit` sends them to the graphics card together. What follows each other on the same target and from the same page becomes one call, however each part is blended, because the vertices carry the `Blending`. The window submits after each picture, and `Target.Read` before it reads. So everything but those two works without a window, and only they must be on the main thread.

**What an image is made of is apart from where it goes.** A `Quad` has four corners, with a place, a part of the image, and the distances to the sides of the picture. `Target.Draw` takes a matrix for all of them. Colors are multiplied with their opacity everywhere, also in a `Tint`.

raylib has a batch of its own, and changes the state of OpenGL when it empties that. `run` in `submit.go` therefore sets the blend mode first, before it binds the shader, and puts everything back at the end.

**Memory on the graphics card** is given back by the garbage collector: `runtime.AddCleanup` puts what nobody has any more on a list, which the next `Submit` deletes on the main thread. `Target.Free` does it at once.

### Letters

`letters.Lay` turns text into images with their places, and `textVisual` draws those like any other image. For a font from a file, `go-text/typesetting` chooses and places the letters. `outline.go` fills their shapes, in up to four places between two pixels if they are small. Each image is kept, and so is the layout of each line. Both caches start over when they are full. An emoji shows only if the font has it as a shape.

## What can be seen

`game.visualOf` in `visual.go` returns the `visual` of a component: the area it covers and how to draw it. `drawScene`, `At` (what is at a point) and `Areas` (for outlines) all use it. To add a kind of component that can be seen, add its `visual` there; the editor needs no change.

A `visual` that shows an image only says which `draw.Piece`s it consists of, and `draw.Image` draws them in a `Style`. `game.style` picks that from the `Filter` of the sheet, or else of the game, and from `SmallScreen`.

- `Pixels` copies whole pixels, for a small screen.
- `Crisp` and `Smooth` blend the four closest pixels, and never read outside the `Picture` of a piece. `Crisp` first moves the place it reads to the middle of a pixel, except within half a pixel of the display from where two meet. When a picture is made smaller, both read as many places for a pixel as pixels of the picture fall in it, up to 4 by 4. That is most of what large particles cost, so no more are read than needed.

In `graphics`, these are the `Blending`s `Copied`, `Kept` and `Mixed`. The outer edges of a picture fade out over one pixel. Sides that are `Joined`, such as those of a tile with a neighbour, do not. `OfPlain` keeps plain colors crisp, because their images have 3 by 3 pixels. The tests of the package read pixels, so the slow ones run inside of `window.Beside`.

`game.entities` returns everything that is not hidden, in the order it is drawn: by layer, then the global scene before the current one, then by place in the scene. Drawing, clicking and the editor all go by this one list.

There are three kinds of places. The scene's own; the *game's screen*, `GameSettings.Width` by `GameSettings.Height`, which is what the camera makes of the scene; and the pixels of the window or the editor's picture. A `lens` in `camera.go` goes from the first to the second, or changes nothing for an entity that is `Fixed`. `game.lens` returns the one of the player, and drawing and clicking get it as a parameter, so that somebody else can look at the scene in another way. `drawScene` also gets the matrix from the second to the third.

Positions are in units, and `GameSettings.UnitPixels` says how many pixels one is. Sizes in components are in pixels, as those of images are, and so are `visual`, `box` and `Areas`. Only `lens` in `camera.go` knows both: `lens.of` is for positions, and `lens.look` for what an entity looks like. Two more places convert, with `game.unit`: `arranger.put`, which sets positions, and `scriptMap`, which scripts ask about cells. What is `Fixed` is placed in pixels of the game's screen.

A `Projection` puts a grid between an entity and the positions of its children. `scene.Entity.Grid` is the matrix from that grid to the entity's own space, and changes nothing without one. `Entity.World` sends only the position of a child through it, so that nothing gets skewed, and `Entity.Inside` is the matrix for all positions in an entity. What turns places into positions must use `Inside`, not `World`: `game.siblings`, `game.inside`, `Transform.placed`, `arranger.put` and `protocol.PlacementOf` do.

For scripts, `game.view` says what the camera shows, and `game.convert` goes from the positions of one entity to those of another, by way of the screen. `game.siblings` is the matrix that both the mouse and `convert` use: from positions next to an entity to the screen. For both `convert` and `convert3D`, an empty reference stands for something without a parent.

`Draw` gets a target with as many pixels as the window has on the display, and fits the game's screen into them. A `Text` is drawn with letters of the size they end up with, so it is sharp at any zoom.

The choices of a look are independent of each other:

- With `GameSettings.SmallScreen`, `game.render` first draws the screen into `canvas`, which has exactly the game's size, and enlarges that. `draw.Snap` puts everything on whole pixels, and `View.Pixel` is their size. It is 0 without a small screen, so `camera.Snap` changes nothing.
- With `GameSettings.WholeSteps`, `fit` only picks whole numbers, for the window and the editor's pictures, and `Picture.Whole` tells the editor to do the same.
- `scene.PixelFont` is a `pixelFont`, with the letters of `engine/pixelfont`. Its letters are images, and drawn like them. On a small screen, its sizes are multiples of theirs.

An area is a rectangle, so a click on a transparent corner of an image counts too.

### The order

`game.order` in `order.go` lists what is drawn, from the back to the front, and drawing, clicking and focus all go by it. An item is a `drawn`: an entity, or one strip of its map.

1. Without a `DepthSort`, the order is the one in the scene.
2. Below a `DepthSort`, `depthSorter` makes a `clump` of each child with everything that moves with it, and sorts them by where their positions are on the screen, after all parents. A map becomes one clump for each of its `strips`: the cells that are equally far down its picture. Those are rows, or diagonals on an isometric `Projection`. If the steps of a `Projection` do not fit each other, a strip is a pixel high. What is below a map or another `DepthSort` is sorted along with the rest.
3. Layers are sorted last and keep that order among equals.

In a map that is sorted, `tilemapVisual.strip` is the one to draw or to click on; everything else of the entity goes with strip 0.

Previous: [Running a scene](07-running-a-scene.md) | Next: [Sheets and tile maps](09-sheets-and-tile-maps.md)
