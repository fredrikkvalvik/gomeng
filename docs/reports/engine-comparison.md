# Where Gomeng stands among game engines

December 2026, at commit `4bb945d`. Claims are marked:

- **[measured]**: run for this report, or in the repository where a link says so
- **[code]**: read from the code or docs of this repository
- **[docs]**: from the other engine's documentation, listed under [Sources](#sources)
- **[judgement]**: my opinion

## The answer

You are half right. Gomeng suits **small, complete games**, not only tiny ones: a few hundred active things, a handful of scenes, and about 2,000 lines of scripts. Four such games exist. A deck-builder tower defense is in the middle of that range.

The primitives are high level, but so are those of GameMaker and Godot. The real difference is that **Gomeng has no floor below them**. When `Sprite` or `Music` does not fit, a game in another engine goes one step down. A Gomeng game has to change the engine. This limits it sooner than speed does.

The closest neighbour is **Defold**. My recommendation is to keep the design and open it: give scripts one general way to reach components, fill the holes in pointer input and audio, and later let a game draw for itself in compiled Go. Do not rebuild it for large games.

## Overview

| | Object model | How scripts reach others | Below the ready-made drawing | Collision | Reuse in scenes | Editor |
|---|---|---|---|---|---|---|
| **Gomeng** [code] | Entities with components | IDs, names, groups; queued messages | Nothing | Optional Go package, no physics | Templates, only from scripts | Yes |
| **Defold** [docs] | Game objects with components, in collections | Addresses; queued messages; shared Lua modules | Own render script, materials | Box2D | Collections and object files, with own values per copy | Yes |
| **Godot** [docs] | Tree of nodes | References, calls, signals, groups | `_draw`, shaders, then the servers below the scene system | Areas and three kinds of bodies | Scenes in scenes, with overrides | Yes |
| **Unity** [docs] | GameObjects with components | `GetComponent`, then direct use | Materials, `Graphics.RenderMesh` | Physics with queries such as `OverlapCircle` | Prefabs: nested, variants, overrides | Yes |
| **GameMaker** [docs] | Objects and instances | Direct access: `obj.speed`, `with` | Own Draw event, shaders, vertex buffers | Many built-in checks, also against tile maps | Objects placed in rooms | Yes |
| **Bevy** [docs] | ECS: plain data, and functions that query it | Queries | `Material2d` with own shaders | Not looked at | Scene format in progress | No official one yet |
| **LÖVE** [docs] | None | Ordinary Lua | You draw everything; shaders, sprite batches | Box2D module | None | No |
| **Ebitengine** [docs] | None | Ordinary Go | You draw everything; shaders in Kage | None listed | None | No |
| **PICO-8** [docs] | None | Ordinary Lua | Draw calls, and `poke` into memory | None listed | None | Yes, all tools built in |

## 1. What size and kind of game?

### What has been built [code]

| Game | Lines of script | Entities in scene files | Kinds of messages |
|---|---|---|---|
| `defense` | 2,047 | 71 | 44 |
| `quest` | 2,268 | 133 | 29 |
| `climb` | 1,268 | 74 | 20 |
| `swarm` | 2,346 | 79 | 30 |

The [findings](../plans/015-findings/README.md) say that nothing was blocking. They also show what does not scale: the global scene of `quest` is one file of 1,769 lines, and `defense` has the same card written out three more times.

### How many things [measured]

One update of `examples/crowd`, on an Apple M1 Max, without drawing. This is the median of 60 updates. The budget is 16 ms.

| Entities | A simple script on each, release | The same, dev | Each also calls `ctx.Entity` once, release | The same, dev |
|---|---|---|---|---|
| 250 | 0.04 ms | 0.7 ms | 0.2 ms | 1.1 ms |
| 1,000 | 0.17 ms | 2.8 ms | 3.5 ms | 7.1 ms |
| 2,000 | 0.28 ms | 5.7 ms | 13.5 ms | 20 ms |
| 4,000 | 0.56 ms | 11.7 ms | 51 ms | 74 ms |

- **Entities are cheap. Finding them is not.** `ctx.Entity` goes through the whole list, so when everybody looks somebody up, twice as many entities cost four times as much.
- Making 4,000 entities at once took 89 ms in release: a visible stop.
- `swarm` with 300 enemies takes 0.6 ms in release and 3.3 ms in dev. `defense` with 100 enemies and 30 towers takes 0.16 and 1.0 ms.
- Working out where 1,000 sprites go takes 0.09 ms. The graphics card's part was **not** measured.

### Limits of the design, hard to change later

| Limit | Why it is hard |
|---|---|
| **In dev builds, scripts cannot use compiled code other than `engine/api`.** A script that imported Ebitengine compiled in release, but did not load in dev, because the interpreter refuses `unsafe`. [measured] | It is the price of live reload. The game's own packages are interpreted too, so heavy calculation is slow in dev. Single packages can be let through by listing their names in a table, as `engine/api` is, but not freely. |
| **Scripts can only talk through messages that arrive later.** A question and its answer take two rounds. [code] | Reloading and saving build on it. Scripts can share functions and variables, as they are one Go package, but a variable is neither reloaded nor saved. |
| **A saved game contains the whole scene.** Old saves keep old levels. [code] | It makes saving almost free. A game that is updated for years needs something else. |
| **One current scene and one global scene.** [code] | Large worlds load parts as you walk, and close parts behind you. Everything here is loaded and updated. |
| **Scripts run one after another, in the order of the list.** [code] | Order between systems, and use of several processor cores, would need another model. |

None of these is in the way of the guiding example. [judgement]

### Only missing or slow so far, easy to add [judgement]

- An index for `ctx.Entity`. Entities are added and removed in few places in `engine/scene`.
- Skipping sprites that are off the screen. Tile maps already do this.
- Loading sounds and images ahead of time.
- Copies of a template inside a scene, with their own settings. This is medium work, because the editor is involved. It matters most for the amount of content.
- Right mouse button, wheel, gamepad, typed text, scrolling lists.
- Shipping scenes and images inside the binary, which is planned for milestone 8.

## 2. Are the primitives high level?

| Area | Compared with others [judgement] | If it does not fit [code] |
|---|---|---|
| Entities and components | Level with Unity and Defold | **Stuck** with the built-in kinds. `scene.Register` accepts a new kind, but nothing draws it and scripts cannot read it. |
| Scripts | Level | Free: it is Go, with packages of your own |
| Messages | Level with Defold, higher than direct calls | Share Go functions and variables |
| Drawing | Higher than all of them | **Stuck.** No lines, shapes, shaders, blend modes or drawing function |
| Collision | Lower than Godot, Unity and Defold | **Replace**: copy the package. The best escape in the engine |
| Pathfinding | Higher than a framework: one call on a map | Write your own from `Tile` and `In`; interpreted in dev |
| Camera | Position is low level, the rest closed | Movement: replace. Zoom from a script: **stuck** |
| UI | Higher than Defold, which has no button; far fewer parts than Godot | Build with `Area`, `Panel` and messages. Clipping, as for a scrolling list: **stuck** |
| Audio | Higher than all compared | **Stuck** |
| Time and animation | Level: any function over time | Do it in `Update` |
| Saving | Higher: Godot's tutorial lets the game collect and write its own data | `Store` and `Recall` with your own data |

**High level is not the problem. A closed top is.** Godot is as high level, but its manual says the scene system "can be completely bypassed". GameMaker draws your sprite until you write a Draw event, and then you decide. In Gomeng, game logic can go below or around almost everything, while what one **sees and hears** cannot.

The games show where it ends [code]:

- `swarm` has each enemy frame drawn a second time in white, because a `Tint` cannot make anything lighter. Elsewhere that is a tiny shader.
- `defense` stretches a large picture of a circle to show a tower's range.
- `swarm` moves all enemies from one script, with a grid of its own. That is a good sign: logic could be replaced without touching the engine.

"Then change the engine" is a fair answer for a hobby project where you own both. But it breaks your own rule that a game must never have to work against the engine.

## 3. How expressive is the script API?

### What a script can reach on an entity [code]

| | Which |
|---|---|
| Read and change fully | Position, rotation, scale, layer, tint, hidden, groups; `Sprite`, `Panel`, `Music` |
| Partly | `Text` (only the words), `Button` (only `Disabled`), `Tilemap` (the tiles, not image or groups) |
| Not at all | `Camera`, `Area`, `Stack`, `Anchor`, `Theme`, `Window`, `Menu`, `Fixed`, `Realtime`, the fields of other scripts |
| Never at run time | Add or remove a component, change the parent, ask for the parent, list the children |

So **10 of 16 kinds of components are out of reach**, counting `Script`. If an entity has two of a kind, only the first counts. Unity scripts can get, add and destroy any component. Defold reads, writes and animates many properties by address.

### Area by area

| Area | Can express [code] | Common need it cannot express | Others [docs] |
|---|---|---|---|
| **Audio** | Play a file once; one looping music with a 1 s fade; two volumes | See below | See below |
| **Drawing** | Images, frames, tint, text, panels, tiles | Lines, circles, flash, glow, particles, clipping, text style from a script | Godot: `_draw`, shaders. GameMaker: Draw event. LÖVE: everything |
| **Camera** | Position, what is visible | Zoom from a script, rotation, two views | Godot: zoom, rotation, limits and smoothing as settings |
| **Input** | Keys, left button, hover, drag and drop | **Where the pointer is.** Only entering, clicking and dragging tell, so a hero cannot aim at the mouse. The way around is many small `Area`s that report `PointerEntered`. Also right button, wheel, gamepad, and naming actions so keys can be changed | Godot: named actions, also changed at run time |
| **Time, animation** | Timers, any function with any curve, speed, pause | Little. Sequences are nested functions; no "sprite is done" message | Godot: tweens that chain, run in parallel and loop |
| **Entities** | Spawn, destroy, find by ID, name, group | Give a copy its values before it starts; pick up an item, which needs a new parent | Defold: values passed to `factory.create` |
| **Messages** | Send to one, announce to all, any Go type | An answer at once | Godot, Unity, GameMaker: direct calls or access |
| **Scenes** | Switch, one global scene | Pass something along; two at once; load in the background | Unity: additive loading. Defold: several worlds. Godot: threaded loading |
| **Saving** | Everything in one call; single values | List saved games | Usually more work, and more control |
| **UI** | Buttons, panels, stacks, anchors, theme, menus | Text input, scrolling, grid; change a layout from a script | Godot: more than ten kinds of containers |
| **Maps** | Read and set tiles, groups, paths, reach | Shapes other than squares, turned tiles, data on a tile | Godot: diamonds, own data on tiles |

### Audio, your example

You are right about it. A script cannot do any of this [code]:

- make one sound quieter, higher or lower, or place it to the left
- stop a sound, or loop one, such as an engine or rain
- know when a sound has ended
- play two musics at once, choose how long the fade is, or start music at a certain place
- have groups other than "sounds" and "music"
- change the rule that at most 4 of the same sound and 24 in all are heard

| Engine [docs] | What plays | Settings per sound | Groups |
|---|---|---|---|
| Godot | Player nodes, as many as you like | Volume, pitch, position, how many at once; `finished` signal | Buses: named channels that lead into each other, with effects |
| Unity | `AudioSource` components | Volume, pitch, loop, time, 2D or 3D | Mixer groups |
| Defold | Sound components; `play` returns an ID | Gain, pan, speed, loop count | Sound groups with their own gain |
| GameMaker | `audio_play_sound` returns an ID | Priority, loop, gain, offset, pitch | Not looked at |
| LÖVE | `Source` objects | Volume, pitch, position, filters, effects | Not looked at |
| Ebitengine | `Player` objects | Volume and position in the file | None mentioned |

Even Ebitengine, underneath, offers more than Gomeng passes on. The simple calls are good. There is only nothing behind them.

### The pattern behind it

It is the **shape**, not single settings. A script's `Context` has 60 methods: 29 of an entity and 31 more. Each part of a component that scripts may touch gets methods of its own: `Text`/`SetText`, `Panel`/`SetPanel`, `Disabled`/`SetDisabled`. This has three effects [judgement]:

1. **Closed by default.** What nobody thought of cannot be done. Plan 018 had to add four methods for two components.
2. **It grows with everything.** Each addition means a type, methods, a check and an entry in the interpreter's table.
3. **What should be many becomes one.** `Music` on the context reads as "the" music.

### Shape A: components by type

```go
eye, ok := script.Get[script.Camera](entity)
eye.Zoom = 2
script.Set(entity, eye) // checked, as SetSprite is now
```

Two functions replace a pair for each component. `SetText` and `SetPosition` stay for everyday use.

I built this for `Sprite` in a copy of the project, and it worked in both modes [measured]:

| One read and one write | Release | Dev |
|---|---|---|
| `Sprite` and `SetSprite` | 0.08 µs | 1.4 µs |
| `Get` and `Set` | 0.20 µs | 2.1 µs |

A thousand of these per update cost 0.7 ms more in dev. That is fine for cameras and buttons; for everyday calls keep the short form.

Other costs: each type must move to `engine/api` and into the symbol table. Copies share slices, which Yaegi can lose changes to, so `Tilemap` should keep `Map()`. `Add` and `Remove` could follow and take effect at the end of the update, like `Spawn`.

### Shape B: sound as something there can be many of

```go
ctx.Play("assets/hit.wav") // stays

rain := ctx.PlaySound(script.Sound{
	File: "assets/rain.wav", Volume: 0.4, Loop: true, Group: "weather",
})
ctx.StopSound(rain, 2) // fade over 2 seconds
ctx.SetGroupVolume("weather", 0.5)
```

`rain` is an ID, like that of an entity: plain data that survives a reload. `Play` becomes `PlaySound` with defaults, `SetVolume` sets the groups "sounds" and "music", and `Music` stays as the easy way. The struct can get more fields without new methods.

The cost is medium [judgement]. Volume, loop, stop and groups are bookkeeping in `sound.go`. Pan and pitch are more, because the documentation of Ebitengine's player mentions neither, so the engine would have to change the samples itself. Sounds that loop must also be in saved games. The interpreter does not matter: there are few such calls.

Together, A is for **what an entity has**, and B for **what happens and may happen many times**. Particles would fit B as well.

## 4. A test: an isometric game

Isometric means seen from above at an angle, so that square tiles become diamonds.

### Today

| Part | State |
|---|---|
| Pathfinding, movement, collision | **Work**, if positions stay on a square grid. They never ask how it looks. [code] |
| Grid to picture and back | **Works with a trick.** I hid a `Tilemap`, turned it by 45° below a parent of half height, and let `ctx.Convert` translate. Cell 1, 0 came out 16 right and 8 down, and back again, in both modes. [measured] |
| Drawing the tiles | **By hand.** `Tilemap` draws rectangles, and a turned one would squash the art. Each diamond must be an entity, so 40 by 40 is 1,600 of them. |
| Depth | **By hand**: `SetLayer` from the position, as `quest` does. A `Tilemap` is one piece, so nobody can stand between its tiles. |
| Height | **By hand**: move the picture up, and remember the real place |
| Clicking a tile | **Works**: an `Area` over everything, then `Convert` and `CellAt` |
| Marking the tile under the pointer | **Awkward**: only during a drag, or with an `Area` per tile. Those are rectangles, so they overlap at the corners of diamonds |
| Painting the map in the editor | **Stuck**: it shows squares |

So it is possible, but the game carries two positions for everything.

### How others do it [docs]

- **Godot**: a tile set has a diamond shape. "Y-sort" draws what is lower on the screen in front.
- **Unity**: an isometric tile map, a grid that converts between cells and places, and sorting along an axis of your choice. Height is one map per level, or a height per tile. To stand between tiles, the map must draw them one by one, which is slower.
- **Ebitengine**: its example has a function of two lines, `(x - y) * w/2` and `(x + y) * h/2`, and draws the tiles in order.

### Two designs

| | 1. Only the tile map knows about diamonds | 2. Positions are logic, and a projection places them |
|---|---|---|
| Position of a hero | On the flat picture | On the square grid |
| Follows your rule that logic and drawing are separate | **No** | **Yes** |
| Speed, ranges, boxes | Wrong by direction: a round range must become an ellipse. Each game corrects it | Right without any thought |
| `collision`, `camera.AreaOf` | Must change: both work out square tiles from `Center` | `collision` stays; `AreaOf` must change |
| Health bar above a hero | Simple: up is up | Needs a rule, see below |
| Size of the change | Medium: the tile map and painting | Larger: also the camera, the pointer, dragging in the editor |

**The rule for children** decides if design 2 works. A projection in the camera would be wrong: `lens.look` applies to the whole entity, so images would be skewed, and "20 up" for a health bar would point to a corner of the map.

Instead, put it on **one entity**, the world, as a component. The positions of its direct children are on the grid. What is below them is flat again. `Fixed` already draws such a line between two kinds of positions.

```
World   (Projection: 32 by 16)
└─ Hero          position 2, 1     on the grid
   └─ Health bar position 0, -20   on the picture, straight up
```

I tried this in a copy, with changes in two functions, `Entity.World` and `game.siblings`. The hero came out at the right place, the bar exactly 20 above it, and `Convert` worked in both directions, in both modes. The tests of all example games still passed. [measured]

Not tried, and most of the work [judgement]: drawing diamonds in `Tilemap`, painting them, dragging in the editor, a height, and sorting by depth. One hard line remains: something on the grid cannot be a child of the hero.

**Choose design 2**, when a game wants it. Depth sorting is worth having earlier, as `quest` needs it too.

## 5. Where that puts it

From "you do everything" to "it is done for you" [judgement]:

```
Ebitengine, LÖVE ── Bevy ── Defold ── Unity, Godot ── GameMaker ── PICO-8
                              └ Gomeng, without the way down
```

- **Defold is the closest.** Both have objects with components, queued messages delivered in rounds until none are left, copies made from files, and a small engine. Defold adds a render script, native extensions and collections in collections. It is the best place to look for how to grow without becoming Unity.
- **GameMaker is closest in the games it is for.** Its Draw event is the best model for an escape: automatic until you take over.
- **Unity** gave the components, but Gomeng leaves out the direct access that makes them flexible.
- **PICO-8** shows that a small, closed tool can be good. But its limits are the point, and they are written down. Gomeng's are accidental.

What is its own: ordinary Go that reloads while the game runs, saving everything in one call, and testing whole games without a window. Any change should protect these.

## 6. Options

| Option | What you get | Cost [judgement] |
|---|---|---|
| **A. Leave it** | More games like the four. Gaps are closed one by one | None now. The context keeps growing |
| **B. Open the API**: `Get` and `Set`, the pointer's position and other buttons, `PlaySound` and groups | Most of what section 3 lists. Still simple for small things | Small to medium, one or two plans. No existing script has to change |
| **C. Add a floor**: a game registers a component with its own drawing function in compiled Go | Shapes, shaders, particles without changing the engine | Medium. Such code needs a rebuild of a few seconds instead of a reload. Its data must cross to scripts as plain values, as `Store` does |
| **D. More content**: copies of templates in scenes, with settings; an index for IDs; loading ahead | Games several times as large | Medium. Mostly the editor |
| **E. Build for large games**: ECS, several worlds, parallel updates | Tens of thousands of things, large worlds | Very large. Loses the simple scripts, and saving and reloading start over |

### Recommendation

1. **B next.** It fixes the cause and not only the example. Start with the pointer's position: it is small, and without it a game cannot really aim with the mouse. Then `Get` and `Set`, then sound.
2. **The template part of D** when the tower defense gets more cards. It already hurts there.
3. **C when the first game needs a shape or a shader.** Decide the principle now: every ready-made part should have a way below it or around it.
4. **Projection** when you want to make an isometric game, and not before.
5. **Not E.** Nothing in your games asks for it. If one does, Godot or Bevy is the better answer.

The index for `ctx.Entity` is small, but you decided that speed waits until a game needs it. The table in section 1 says when: at about 1,000 entities that look each other up.

## How it was measured

In a copy of the project made with `git archive`, without windows or sound, through `gametest`. The numbers are from single runs, with other programs open. The prototypes for `Get`/`Set` and the projection exist only in that copy and are not finished code. They made two engine tests fail: one lists all component types, which now had one more, and one checks the scene files of the examples, to which I had added.

Not checked: the time of the graphics card, Linux and Windows, how reloading grows with more scripts, and Defold's and Unity's own speed. No other engine was run. LÖVE's wiki refused to be opened, so what is said about it comes from search extracts of its pages.

## Sources

**Godot** (stable): [servers](https://docs.godotengine.org/en/stable/tutorials/performance/using_servers.html), [custom drawing](https://docs.godotengine.org/en/stable/tutorials/2d/custom_drawing_in_2d.html), [2D shaders](https://docs.godotengine.org/en/stable/tutorials/shaders/shader_reference/canvas_item_shader.html), [instancing](https://docs.godotengine.org/en/stable/getting_started/step_by_step/instancing.html), [scene organization](https://docs.godotengine.org/en/stable/tutorials/best_practices/scene_organization.html), [physics](https://docs.godotengine.org/en/stable/tutorials/physics/physics_introduction.html), [audio player](https://docs.godotengine.org/en/stable/classes/class_audiostreamplayer2d.html), [audio buses](https://docs.godotengine.org/en/stable/tutorials/audio/audio_buses.html), [tween](https://docs.godotengine.org/en/stable/classes/class_tween.html), [input map](https://docs.godotengine.org/en/stable/classes/class_inputmap.html), [camera](https://docs.godotengine.org/en/stable/classes/class_camera2d.html), [containers](https://docs.godotengine.org/en/stable/tutorials/ui/gui_containers.html), [background loading](https://docs.godotengine.org/en/stable/tutorials/io/background_loading.html), [saving](https://docs.godotengine.org/en/stable/tutorials/io/saving_games.html), [tile set](https://docs.godotengine.org/en/stable/classes/class_tileset.html), [tile map layer](https://docs.godotengine.org/en/stable/classes/class_tilemaplayer.html), [Y-sort](https://docs.godotengine.org/en/stable/classes/class_canvasitem.html)

**Unity** (6000.0 unless noted): [prefabs](https://docs.unity.com/en-us/engine/6000.0/manual/working-with-gameobjects/prefabs), [GetComponent](https://docs.unity.com/en-us/engine/6000.0/script-reference/unityengine/component/getcomponent), [AddComponent](https://docs.unity.com/en-us/engine/6000.0/script-reference/unityengine/gameobject/addcomponent), [RenderMesh](https://docs.unity.com/en-us/engine/6000.0/script-reference/unityengine/graphics/rendermesh), [sprite renderer](https://docs.unity3d.com/6000.3/Documentation/Manual/sprite/renderer/sprite-renderer-reference.html) (6000.3, search extract), [OverlapCircle](https://docs.unity.com/en-us/engine/6000.0/script-reference/unityengine/physics2d/overlapcircle), [AudioSource](https://docs.unity.com/en-us/engine/6000.0/script-reference/unityengine/audiosource), [additive loading](https://docs.unity.com/en-us/engine/6000.0/script-reference/unityengine/scenemanagement/loadscenemode/additive), [isometric tile map](https://docs.unity.com/en-us/engine/6000.0/manual/unity2d/tilemaps/isometric-tilemap/create-isometric-tilemap), [isometric height](https://docs.unity.com/en-us/engine/7000.0/manual/unity2d/tilemaps/isometric-tilemap/tilemap-renderer-isometric-modes) (7000.0), [CellToWorld](https://docs.unity.com/en-us/engine/6000.0/script-reference/unityengine/gridlayout/celltoworld)

**Defold**: [building blocks](https://defold.com/manuals/building-blocks/), [messages](https://defold.com/manuals/message-passing/), [modules](https://defold.com/manuals/modules/), [properties](https://defold.com/manuals/properties/), [script properties](https://defold.com/manuals/script-properties/), [factories](https://defold.com/manuals/factory/), [collection proxies](https://defold.com/manuals/collection-proxy/), [rendering](https://defold.com/manuals/render/), [physics](https://defold.com/manuals/physics/), [GUI](https://defold.com/manuals/gui/), [sound](https://defold.com/manuals/sound/), [native extensions](https://defold.com/manuals/extensions/)

**GameMaker**: [instances](https://manual.gamemaker.io/monthly/en/GameMaker_Language/GML_Reference/Asset_Management/Instances/Instances.htm), [variables of other instances](https://manual.gamemaker.io/monthly/en/GameMaker_Language/GML_Overview/Addressing_Variables_In_Other_Instances.htm), [Draw events](https://manual.gamemaker.io/monthly/en/The_Asset_Editors/Object_Properties/Draw_Events.htm), [shaders](https://manual.gamemaker.io/monthly/en/GameMaker_Language/GML_Reference/Asset_Management/Shaders/Shaders.htm), [vertex buffers](https://manual.gamemaker.io/monthly/en/GameMaker_Language/GML_Reference/Drawing/Primitives/Primitives_And_Vertex_Formats.htm), [collisions](https://manual.gamemaker.io/monthly/en/GameMaker_Language/GML_Reference/Movement_And_Collisions/Collisions/Collisions.htm), [audio_play_sound](https://manual.gamemaker.io/monthly/en/GameMaker_Language/GML_Reference/Asset_Management/Audio/audio_play_sound.htm)

**Bevy**: [ECS](https://bevy.org/learn/quick-start/getting-started/ecs/), [Material2d](https://docs.rs/bevy/latest/bevy/sprite_render/trait.Material2d.html), [state of the editor and scenes, August 2026](https://bevy.org/news/bevys-sixth-birthday/)

**LÖVE**: [readme](https://raw.githubusercontent.com/love2d/love/main/readme.md); as search extracts: [modules](https://love2d.org/wiki/love), [graphics](https://love2d.org/wiki/love.graphics), [Source](https://love2d.org/wiki/Source)

**Ebitengine**: [package](https://pkg.go.dev/github.com/hajimehoshi/ebiten/v2), [audio](https://pkg.go.dev/github.com/hajimehoshi/ebiten/v2/audio), [shaders](https://ebitengine.org/en/documents/shader.html), [isometric example](https://raw.githubusercontent.com/hajimehoshi/ebiten/main/examples/isometric/game.go)

**PICO-8**: [manual](https://www.lexaloffle.com/dl/docs/pico-8_manual.html)
