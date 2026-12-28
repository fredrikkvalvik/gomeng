# Trial: Gomeng on raylib, with 3D

28 December 2026, on an M1 Max with macOS, at commit `b827a86`. The code was thrown together in a copy of the project and is not part of it. The [research](2d-and-3d.md) covers other engines, risks and alternatives.

## The questions

| Question | Answer |
|---|---|
| Does `quest` look the same in raylib? | Yes, and so do all other examples |
| Can one scene mix 2D and 3D in the editor's picture? | Yes, without changes to the editor |
| How do scripts work with 3D positions? | With a `Transform3D` component and a `Vec3`, through the same `Get` and `Set` as today |

## How it was done

The copy got a stand-in for the parts of Ebitengine that Gomeng uses, about 580 lines on top of raylib. The engine and the games were not changed for 2D. Raylib was used without a C compiler (raylib-go `0163dcc`, `CGO_ENABLED=0`).

## 2D

- **Looks:** all 23 scenes of the 10 examples were drawn with both and compared. In 22, no pixel differed by more than 22 of 255, and at most 0.2% of the pixels differed at all. `defense` differs because of chance in the game: two runs with Ebitengine differ more.
- **Text** is the same too, because Ebitengine's text package runs on top of the stand-in. It makes its letters in Go and only needs images.
- **Tests:** all packages pass in both modes except `engine/draw`. Its tests draw from another thread, which OpenGL does not allow.
- **Speed**, for a picture of 1920 pixels wide, drawn and read back:

| Scene | Ebitengine | raylib |
|---|---|---|
| `crowd` | 4.1 ms | 5.4 ms |
| `swarm` | 4.7 ms | 7.3 ms |
| `quest` | 5.2 ms | 7.4 ms |
| `looks` | 4.9 ms | 7.3 ms |

The stand-in is not optimized. Both are well within the 16.7 ms of a frame.

- **Size** of `quest` as a program: 10.9 MB instead of 14.7 for Linux, and 10.7 instead of 15.4 for Windows.

## 3D

A new scene had a ground, boxes, two glTF models, a sun with shadows and a camera that follows a fox, with a panel, text and a name above the fox in 2D. It took about 270 lines in the engine, light and shadow included.

- The new components appeared in the inspector by themselves. Their three numbers were shown but could not be edited: that needs a new input.
- Clicking the fox, the duck, the tower and the crates in the editor's picture selected the right entity. Outlines and handles for 3D were not made.
- A script moves in 3D by changing its `Transform3D`. Two additions to the context were enough for the rest: where a 3D place is on the screen, and which place on the ground is under the mouse.
- Edges are smooth because 3D is drawn at twice the size and made smaller. A picture took about 8 ms.
- Parents work between 3D entities. Every entity still has its 2D transform as well, which is confusing in the inspector. A real design should show only one.
- raylib reads models only from disk, so packed games must write them to a temporary folder first, or use raylib's file callbacks.
- raylib's own functions sometimes draw what is waiting and reset the shader. Our own drawing has to be kept apart from them.

## Linux

| System | Result |
|---|---|
| Debian 12, amd64, in a container | Runs. The pictures of `quest` match those from the Mac to within 1 of 255 |
| Debian 11, amd64, in a container | **Stops at start**: `libffi.so.8` is missing. With that file beside the game and `LD_LIBRARY_PATH` set, it gets past this. It was not tried with a screen |

## Not tested

- Windows, at all
- The game window by hand on a real screen: resizing, full screen, two displays, gamepads
- Turning the camera in the editor, and whether the picture follows quickly enough
- Animated models, and large 3D scenes
- Tetra3D, the 3D add-on for Ebitengine, for comparison
