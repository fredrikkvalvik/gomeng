# 2D and 3D in Gomeng: is raylib the right base?

28 December 2026. Marks used:

- **[run]**: I ran it on an M1 Max with macOS
- **[code]**: read in source. raylib `432459a` (6.5-dev; latest release 6.2), raylib-go `0163dcc` (just after v0.63.0), Ebitengine `bbe6254`
- **[docs]**: the project's own documentation or tracker
- **[judgement]**: my opinion

> The [trial](raylib-trial.md) came after this report and tested parts of it. Where they differ, the trial counts: 2D does **not** lose text shaping, jagged edges in the editor can be avoided, and the missing `libffi.so.8` on Linux is confirmed.

## The answer

raylib can draw both 2D and 3D without a C compiler. It gives a quick start in 3D, but it is a **drawing library, not a 3D engine**. Lights, shadows, culling and physics stay our work.

The largest risk is raylib-go, not raylib:

- Its default macOS and Linux window code is not in upstream raylib. One person added it in November 2026.
- Its no-cgo mode needs `libffi.so.8` on the player's Linux machine.

2D would lose text shaping, and on macOS move from Metal to deprecated OpenGL.

My advice: run the trial, but do not decide yet. Choose the scene model separately, because it matters longer than the library.

## 1. How engines model 2D and 3D

| Engine | Transforms | Mixing and order | Choice made per |
|---|---|---|---|
| [Godot](https://docs.godotengine.org/en/stable/tutorials/3d/introduction_to_3d.html) | Two: `Node2D`, `Node3D` | Separate worlds. `Sprite3D` puts pictures in 3D | Node |
| [Unity](https://docs.unity.com/en-us/engine/current/manual/get-started/first-time-user/2dor3d) | One, 3D | Camera decides; 2D is a view | Project default for editor settings; change any time |
| [Bevy](https://hackmd.io/@bevy/B17Lzrh6ee) | One, 3D; UI now has its own | Z orders 2D | Entity |
| [Defold](https://defold.com/manuals/model/) | One, 3D | 2D is 3D seen flat. [Default order](https://defold.com/manuals/render/): models, sprites, GUI | Component |
| [Panda3D](https://docs.panda3d.org/1.10/python/programming/scene-graph/index) | One kind, two trees: `render`, `render2d` | 2D is drawn on top | Tree |
| [jMonkeyEngine](https://wiki.jmonkeyengine.org/docs/3.8/core/ui/hud.html) (search extract only) | One kind, two trees | GUI tree in pixels, Z sets order | Tree |

I could not open LÖVR's documentation on this, so it is left out.

**Units and axes.** Godot 3D uses metres, Y up, right-handed. Its 2D uses [pixels](https://godotengine.org/features/). glTF is also metres and Y up. Gomeng's 2D already has its own units, but Y points down.

**What people regret**

- **One transform (Bevy).** The design notes say rotating in 2D "should be easy. In Bevy, it's not", and that layering by Z "encourages magic numbers". Issues [#2548](https://github.com/bevyengine/bevy/issues/2548) and [#7876](https://github.com/bevyengine/bevy/issues/7876) are still open. The pull request for a [2D transform](https://github.com/bevyengine/bevy/pull/19389) was closed without merging. Changing this late is hard.
- **Two transforms (Godot).** Positions are not inherited between 2D and 3D nodes. A user calls driving a 3D scene from 2D nodes ["really really cumbersome"](https://forum.godotengine.org/t/is-it-possible-have-3d-environment-governed-by-a-2d-scene/126900).

**For Gomeng [judgement]**

- Keep the present 2D `Transform` and `Layer`. Add a separate 3D transform.
- An entity is 2D or 3D. Refuse a parent of the other kind.
- Draw the 3D world first, then 2D and UI on top. This covers a 3D game with a 2D interface.
- Pictures in the 3D world are 3D entities (billboards).
- None of these engines makes the project setting pick another library. In Unity it is only a default for the editor. **Use one library and let the scene's contents decide.** A setting at creation can choose the template.

## 2. What small 3D games need, and what raylib gives

All from [`raylib.h`](https://github.com/raysan5/raylib/blob/master/src/raylib.h), [`rmodels.c`](https://github.com/raysan5/raylib/blob/master/src/rmodels.c), [`rtext.c`](https://github.com/raysan5/raylib/blob/master/src/rtext.c) and the [shader examples](https://github.com/raysan5/raylib/tree/master/examples/shaders) [code].

| Need | raylib | Limits |
|---|---|---|
| glTF models | Partly | The node hierarchy is not kept. 32-bit indices are cut to 16. No Draco compression |
| Materials | Partly | Textures and colours load, but the default shader does not light them. Metal and roughness factors load only if there is a texture for them |
| Lights | Example only | `rlights.h` and its shader, 4 lights |
| Shadows | Example only | One shadow map |
| Cameras | Yes | Perspective and orthographic |
| Picking | Yes | Mesh test goes through every triangle; no spatial index |
| Collisions | Partly | Box, sphere and ray tests. No physics, no response |
| Skeletal animation | Yes | One skin per model |
| Billboards | Yes | Sorting transparent ones is up to us |
| Many copies | Yes | Instancing needs its own shader |
| Culling | No | I found no frustum culling in `rmodels.c` |
| Level building | No | Height maps and cube maps only |

[R3D](https://github.com/Bigfoot71/r3d) adds lights, shadows, PBR and culling to raylib. It is C, needs Assimp, and warns that its API can break before a first official release. It would end the easy no-cgo build.

**Quality**

| Area | Finding |
|---|---|
| Colour | No linear or sRGB pipeline. Example shaders apply gamma themselves [code] |
| Text | Glyphs are baked at one size and then scaled. Letters must be listed when loading. `DrawTextEx` only adds up advance widths: **no kerning, no shaping**. SDF fonts need a shader [code] |
| Antialiasing | 4x MSAA for the window only. In a render texture, a white cube on black had exactly 2 colours, so none [run]. **Editor pictures would have jagged edges** without supersampling or our own GL code |
| Batching | A change of texture, shader or blend mode starts a new draw call. Custom shaders work, but in GLSL, so `blend.kage` must be rewritten |
| High-DPI | A flag at start. Recent releases still fix [size and DPI bugs](https://github.com/raysan5/raylib/blob/master/CHANGELOG) |
| Resizing on macOS | Frames stop while the user drags the window edge, says raylib-go's [Cocoa backend](https://github.com/gen2brain/raylib-go/blob/master/raylib/platforms/rcore_desktop_cocoa.c) |
| Fullscreen | Present; not tested |
| Gamepads | 4 by default. No vibration on macOS |

Gomeng could keep good text by shaping and drawing glyphs in Go and sending only textures to raylib. That is extra work. [judgement]

## 3. Risks of raylib and raylib-go

### Maintenance

- raylib is very active: 36,155 stars, 9 open issues and pull requests. One person has 6,974 commits; the next has 150.
- raylib-go: 2,593 stars, 3 open. Two people made most commits in 2026.
- **raylib-go has moved away from upstream.** Cocoa, Wayland and X11 are still unchecked on raylib's [7.0 roadmap](https://github.com/raysan5/raylib/blob/master/ROADMAP.md). raylib-go wrote its own on 13 to 16 November, made them default on the 17th, and released v0.63.0 that day. The embedded macOS library reports "DESKTOP (COCOA)" [run]. Upstream's users do not test this code for us.

### No-cgo mode

- Its CI runs the no-cgo tests on Linux only, and just builds for Windows. macOS runs with cgo [[code](https://github.com/gen2brain/raylib-go/blob/master/.github/workflows/build.yml)].
- Bugs appear only when a function is called: [#552](https://github.com/gen2brain/raylib-go/issues/552) (resize crash, fixed), [#557](https://github.com/gen2brain/raylib-go/issues/557) (fixed), [#566](https://github.com/gen2brain/raylib-go/issues/566) (`UnloadMesh` crash, open).

### Loading at run time [code]

| System | What happens | Risk |
|---|---|---|
| All | The library is unpacked to a new temporary folder when the program starts, **before `main`**. Failure is a panic | Any test that imports it needs this to work |
| Windows | The DLL stays in the temporary folder while running, and is removed on a clean exit | Virus scanners may dislike this pattern [judgement; I found no reports] |
| macOS | raylib is deleted after loading. `libffi` stays in the user's cache folder | A signed app needs [`disable-library-validation`](https://github.com/gen2brain/raylib-go/blob/master/cmd/rlpkg/README.md). raylib-go's `rlpkg` tool adds it, signs and notarises |
| Linux | Needs glibc 2.29 **and an installed `libffi.so.8`**; nothing is embedded for it | See below |

**Linux is our first target, and this is the sharpest finding.** Debian 11 ships [`libffi7`](https://packages.debian.org/bullseye/libffi7). So does Valve's [Steam Runtime 3](https://repo.steampowered.com/steamrt3/images/latest-container-runtime-public-beta/), by its package list. A game should therefore panic at start there. Steam Runtime 4 has `libffi8`. I read this from code and package lists; I did not run it. Shipping `libffi.so.8` with the game may solve it.

On Linux arm64 the embedded library uses OpenGL ES 2 shaders, so custom shaders need a second version.

### Speed of calls [run]

| Call | Time | Memory |
|---|---|---|
| `GetRandomValue` | about 115 ns | 4 allocations, 272 bytes |
| `GetRayCollisionBox` | about 168 ns | 6 allocations, 336 bytes |

At that rate 5,000 draw calls cost under 1 ms, plus raylib's own work, but make 20,000 or more small allocations per frame. That is an estimate. Large maps should go over as one mesh, not tile by tile.

### OpenGL, windows and tests

- Apple [deprecated OpenGL](https://developer.apple.com/library/archive/documentation/GraphicsImaging/Conceptual/OpenGL-MacProgGuide/opengl_intro/opengl_intro.html) in macOS 10.14. It still works here, as "4.1 Metal" [run]. I found no removal date.
- One window and one GL context, all on the main thread. This suits Gomeng, whose editor is a separate program.
- **Hidden windows work** on macOS [run]. Reading pixels back took a median of 1.3 ms at 720p, 4.4 ms at 1080p and 3.1 ms at 4K, with peaks up to 25 ms. The odd order shows the test is noisy.
- The windowless "memory" platform needs cgo. Linux tests without a screen probably need a virtual display. [judgement]

### API stability

raylib breaks its API in larger releases. The changelog marks 15 entries with `-WARNING-` for 6.0 and 15 for 6.2. raylib-go demands exactly version 6.2 of the library.

## 4. Alternatives in Go

"Effort" is my judgement; activity is from GitHub today.

| Option | 2D effort | 3D effort | No-cgo builds | Maturity and activity |
|---|---|---|---|---|
| **raylib-go** | High: port drawing, text, input | Medium | Yes, with the caveats above | Old library, new window code |
| **Ebitengine + own 3D** | None | High | Yes, already used | Very mature; v2.10.7, December 2026 |
| **Ebitengine + [Tetra3D](https://github.com/SolarLune/tetra3d)** | None | Low to start, low ceiling | Yes | v0.18.0, July 2026; 531 stars |
| **[gogpu/wgpu](https://github.com/gogpu/wgpu)** | Very high | Very high | Yes, pure Go | One year old, v0.35; one main author |
| **[go-webgpu](https://github.com/go-webgpu/webgpu)** | Very high | Very high | Yes, but ships a Rust library | Calls itself beta |
| **[cogentcore/webgpu](https://github.com/cogentcore/webgpu)** | Very high | Very high | No | Unmaintained; points to a fork that needs cgo |
| **[SDL3 GPU](https://wiki.libsdl.org/SDL3/CategoryGPU) via [go-sdl3](https://github.com/Zyko0/go-sdl3)** | High | Very high | Yes, purego | SDL is solid; binding is v0.1.4 |
| **[g3n](https://github.com/g3n/engine)** | High; made for 3D | Low | No, needs GCC and OpenAL | v0.3.0 in November 2026, five years after v0.2.0 |
| **[sokol](https://github.com/floooh/sokol)** | Very high | Very high | No | No official Go binding; unofficial ones have under 5 stars |
| **[Kaiju](https://github.com/KaijuEngine/kaiju)** | n/a | n/a | Not checked | A whole engine with editor (Vulkan). Worth studying, not a base |

**Ebitengine now.** There is no `DrawTriangles3D`, no public depth buffer and no vertex shader [code]. The author says of vertex shaders: ["There is no guarantee"](https://github.com/hajimehoshi/ebiten/issues/2209). So 3D means transforming every vertex on the processor.

**Tetra3D** does that. It loads glTF and has lights. Its README describes games "on the level of a PS1, or N64 game", and says depth testing does not work between triangles of one object. If that look is what the owner wants, it is by far the cheapest way to try 3D.

**SDL3 GPU** uses Vulkan, Direct3D 12 and Metal, which avoids the OpenGL problem. The price is writing the whole renderer, and shaders in a format for each system.

**Both libraries in one engine** would mean two of everything: images, text, input, windows and tests. [judgement] That goes against the project's first rule, consistency.

## 5. What changes in the editor

What others do:

| Tool | Camera | Moving things |
|---|---|---|
| [Godot](https://docs.godotengine.org/en/stable/tutorials/3d/introduction_to_3d.html) | Middle drag orbits; right button with WASD flies; key for orthographic | Coloured arrows, arcs and squares; Ctrl snaps |
| [Unity](https://docs.unity.com/en-us/engine/current/manual/unity-editor/editor-windows-views-reference/using-the-scene-view/scene-view-navigation) | Alt-drag orbits; right button with WASD flies; F frames the selection | Not checked |
| [TrenchBroom](https://trenchbroom.github.io/manual/latest/) | Right drag looks; modifier orbits | **No handles**: drag moves on the ground plane, a modifier moves up and down. Always on a grid |
| [Blockbench](https://www.blockbench.net/wiki/guides/blockbench-overview-tips) | Orbit gizmo, also for side views | Move, resize and rotate gizmos |

**Smallest useful version [judgement]**

1. Orbit, pan, zoom, and F to frame the selection. Flying can wait.
2. Buttons for top, front and side views, orthographic.
3. Click to select, nearest first.
4. Drag on the ground plane, a modifier for height, snapping on by default. Then arrows for one axis.
5. Rotation and scale as numbers in the inspector at first.
6. A ground grid and a small axis cross.

**What fits already.** The game draws, and the editor shows pictures and asks what is at a point. That works for 3D too. `Pick` stays the same idea.

**What must change.** `Show.Pan` becomes a camera. `Placement` becomes a 3D place plus the camera's matrices, so the editor can still draw outlines and gizmos itself. While orbiting, every frame is a new picture, so delay will be felt more than in 2D.

## Conclusions

**The evidence supports**

- One library for 2D and 3D, with the choice in the scene, not in the project.
- Separate 2D and 3D transforms, with 2D drawn over 3D.
- raylib saves work on models, cameras, picking and animation, but not on lighting, shadows, text or levels.
- Ebitengine will not offer real 3D soon.
- Moving 2D to raylib has clear costs: text, shaders, editor antialiasing, OpenGL on macOS, and `libffi` on Linux.

**It does not settle**

- Which look the owner wants. PS1-like points to Tetra3D; modern lighting to raylib or a GPU API.
- Whether raylib-go's new window code is reliable on real Linux and Windows machines.
- How virus scanners react.
- Whether the pictures feel quick enough while orbiting.
- How long OpenGL stays on macOS.

**What a trial should measure**

1. **Start on clean machines**: Windows 11 with Defender, Ubuntu 22.04, Debian 11 and Steam Runtime 3. Does it start, and does shipping `libffi.so.8` fix the last two?
2. **2D likeness**: one existing game beside the Ebitengine version, comparing pixels, seams and crisp scaling.
3. **2D load**: 1,000 and 5,000 sprites plus a large map. Frame time, allocations and pauses.
4. **Text**: several sizes, kerning, "æøå", and one script that needs shaping, using glyphs made in Go.
5. **A real 3D scene**: ten glTF models from different sources, one animated, with one sun and its shadow. Count the lines of our own code.
6. **Editor loop**: time from mouse move to picture while orbiting at 1080p and 4K, with antialiasing.
7. **Window behaviour**: resize, fullscreen, two displays with different scaling, gamepad, on all three systems.
8. **The same 3D scene in Tetra3D**: looks, speed and lines of code, as the cheap comparison.

**When to stop [judgement].** If 1 cannot be fixed by shipping a file, or 4 or 6 fails, raylib should not replace Ebitengine for 2D. If 5 needs more than a few hundred lines for light and shadow, compare SDL3 GPU before deciding.

