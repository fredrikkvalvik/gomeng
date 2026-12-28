# Plan 036: 3D beside 2D

**Goal:** a scene can mix 2D and 3D freely, in the game and in the editor, and there is a small 3D game to play.

**Status:** built on 28 and 29 December 2026, waits for the owner's review. Signed off on 28 December, together with [plan 035](035-raylib.md). A fresh agent reviewed the draft.

## Three ways to mix

1. **2D over 3D.** The 3D world is drawn first and fills the screen, and what is 2D comes on top.
2. **2D inside 3D.** Whatever is 2D (sprite, text, tile map, panel) on a 3D entity, or on a 2D entity inside of one, is flat in the 3D world, at that place and with depth. A pixel art hero can stand among models, on a floor that is a tile map.
3. **3D inside 2D.** A `View3D` component is a picture of the 3D world: a camera, a size, and its own number of pixels. It is drawn like a sprite, so it has a layer and a tint, and can be in a menu. With few pixels, 3D looks like pixel art while text stays sharp.

## The 3D entity

4. A `Transform3D` component makes an entity 3D: position, rotation and scale with three numbers each (`Vec3`). Y is up, as in glTF, and one unit is one metre. An entity has at most one.
5. The inspector then hides the 2D position, rotation and scale. Name, layer, hidden, tint and groups stay and count in 3D too.
6. A 3D entity can only be inside of another 3D entity, or of none. This is checked when loading, editing and spawning. Folders that the editor makes for 3D things are 3D.
7. Changing the 2D position of a 3D entity from a script does nothing, and warns once.

## Flat things in the 3D world

8. `UnitPixels` says how many pixels make a unit, as in 2D.
9. A `Facing` component says how the picture is turned: as its entity, upright towards the camera, fully towards the camera, or lying on the ground. Only the picture turns, not what is inside of the entity. On the ground, cell (x, y) of a tile map is the place (x, 0, y).
10. All 2D under one 3D entity keeps today's order among itself, `DepthSort` included, and is compared by depth only with the rest of the world. So a panel and its text never flicker.
11. Pixels that can hardly be seen leave no depth and no shadow. See-through things are drawn after the others, from the back.
12. Text on planes uses a few sizes of letters, whatever the camera does.
13. `Fixed` and an `Anchor` to the screen are refused on what is in the 3D world. `Window` and `Menu` stay in 2D.

## Components

14. `Model` shows a glTF file (`.glb`, or `.gltf` with its files) and plays its animations. Files are read in Go, so a game without a window can load them and knows their size.
15. `Shape` is a box, ball, cylinder or plane with a color.
16. `Light` is one sun with shadows. Each thing chooses if it takes light and throws a shadow, flat pictures included.
17. `Camera3D` has an angle, or no perspective, which gives a true isometric view.
18. `Surroundings` has the color of the sky, the light that is everywhere, and fog.

## Scripts

19. `Vec3`, and `Get` and `Set` on the new components. `Spawn` at a place in 3D.
20. `OnScreen` says where a 3D place is on the screen. `Ray` gives the line from the camera through a place on the screen, and says where that meets a plane or an entity.
21. The messages of the mouse work on 3D entities, and say where in the world it was. The end of a drag always arrives. 2D on top is hit first, then what is closest.
22. `At`, `Convert`, `Inside` and `View` are defined for 3D entities, or return false.

## Editor

23. The picture has a camera of its own for a 3D scene: turn, move, zoom, and F to look at what is selected. It never changes the scene.
24. Three numbers can be typed. Clicking selects, and what is selected has an outline. A grid lies on the ground.
25. **New Scene** can begin with a 3D camera, a sun and a ground.
26. Export takes the model files along, and the check says which files a `.gltf` lacks.

## The example

27. A small game to play, in `examples`: pixel art characters in a 3D world with models, light and shadows, with a start, a goal and an end, in about five minutes. It uses all three ways to mix. It opens with `mise run editor <name>`, has tests, and gets a chapter in the guide.

## Order

Each step is a commit that passes `mise run check`: the camera as a parameter of drawing and clicking; `Vec3` and `Transform3D`; shapes, light and shadow; flat things; models; `View3D`; scripts and mouse; editor; example; docs.

## Later

- Plan 037: arrows and snapping to move things in the editor, previews of 3D, lamps.
- Plan 038: shaders and effects of your own.
- 3D physics, building levels, and sound in 3D.

## Outcome

All 27 rules are built. Waits for the owner's review. The game is `ferry`: `mise run dev ferry` plays it, and `mise run editor ferry` opens it.

**Different from the plan:**

- Shapes, light and flat things are one commit, because the order of drawing needs all three at once.
- A component `Shading` says if a thing takes light and throws a shadow (rule 16). It counts for all that moves with the entity.
- The scene in the editor cannot be dragged in 3D: that is plan 037. Until then, a click never moves anything.
- The editor's own camera shows the 3D world without what is 2D on the screen, and a button shows what the player sees. While the game plays, it is always the player's view.
- Rule 25: the new scene also has a sky and a box, so that there is something to look at.
- `Position` in the messages of the mouse also exists for a 3D entity: it is where something 2D on it would be.
- An `Anchor` is refused on a 3D entity. In something 2D that is in the 3D world, it works with its parent.
- `MixVec3`, `TurnTo`, `LookAt`, `Covers3D`, `Convert3D` and `Hits` were not in the plan. `ferry` or the tests needed them.

**Measured** on the owner's Mac, 29 December 2026:

| | Before | Now |
|---|---|---|
| Pictures of the 2D scenes that differ | | 0 of 46, not by one pixel |
| `crowd`, a picture 1920 wide | 3.2 to 3.3 ms | 3.3 to 3.4 ms |
| `swarm` | 4.2 to 4.3 ms | 4.2 to 4.3 ms |
| `quest`, the village | 4.5 to 4.6 ms | 4.4 to 4.7 ms |
| `looks`, isometric | 4.5 to 4.7 ms | 4.6 to 4.8 ms |
| `climb`, level 3 | 4.3 to 4.5 ms | 4.3 to 4.5 ms |
| `cards` | 4.2 to 4.4 ms | 4.3 to 4.4 ms |
| `ferry`, the day, with chart | | 8.4 to 8.5 ms |
| `ferry`, the menu | | 6.1 to 6.3 ms |
| 50 animated foxes | | 5.3 ms |
| 2,000 boxes and 1,000 figures | | about 9.7 ms |

These times include reading the picture back, which a window does not do.

- **`ferry`** is won by a test that steers with the arrow keys and sees only what a player sees. It needs 175 of the 270 seconds, with one heart lost. Other tests lose by sunset and by rocks. All of them pass in both modes.
- **The real editor**, driven by a program with `ferry`: the new scene in 3D with its dialog, looking around, zooming, F, selecting by a click, the outline, adding 3D components, the player's view, and playing.
- **Export:** a `ferry` for the Mac was started from an empty folder. Those for Linux and Windows were only built.
- **The two exercises** in the guide were done in a copy: the scene partly in the editor and partly in its file, the scripts as printed.

**Not tested:** Windows and Linux with 3D, other graphics cards, how the sounds of `ferry` sound, a person playing it, a real trackpad, and models made by an artist's program, apart from two samples of Khronos: a duck, and a fox with animations.
