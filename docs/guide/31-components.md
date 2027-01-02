# The components

| Component | What it does |
|---|---|
| `Sprite` | Shows an image, or [plays an animation](14-images-that-move.md) |
| `Tilemap` | Shows a grid of tiles |
| `DepthSort` | Draws what moves with the entity by [how far down it is](08-text-camera-and-input.md#further-down-is-in-front) |
| `Projection` | Shows what moves with the entity [from an angle](16-isometric.md), as in an isometric game |
| `Text` | Shows words |
| `Script` | Runs your code |
| `Area` | Makes the entity react to the mouse |
| `Camera` | Makes the screen center on the entity |
| `Fixed` | Keeps the entity in its place on the screen when the camera moves |
| `Button` | Can be pressed, and tells a script |
| `Panel` | Draws a frame of any size |
| `Window` | Keeps keys and the mouse from everything behind it, while it is shown |
| `Menu` | Lets the player use the buttons below it with the keyboard |
| `Stack` | Places the children in a row or a column |
| `Anchor` | Keeps the entity at a side of the screen or of its parent |
| `Theme` | Says how the panels, buttons and texts below it look |
| `Realtime` | Lets the entity and its children go on when the game is paused, slower or faster |

These are from the package [`sound`](13-sound.md):

| Component | What it does |
|---|---|
| `sound.Music` | Plays a file over and over |
| `sound.Buttons` | Gives a sound to the buttons on and below the entity |

This one is from the package [`particles`](22-explosions.md):

| Component | What it does |
|---|---|
| `particles.Emitter` | Shows an effect, such as a fire, for as long as the entity is there and not hidden |

The package `physics2d` has [three more](18-physics.md#three-kinds-of-things). These are for the [3D world](17-3d.md):

| Component | What it does |
|---|---|
| `Transform3D` | Puts the entity in the 3D world, at a place there |
| `Camera3D` | Shows the 3D world |
| `Light` | The sun, with shadows |
| `Surroundings` | The sky, the light from everywhere, and fog |
| `Shape` | Shows a box, a ball, a cylinder or a plane |
| `Model` | Shows a 3D model, and plays its animations |
| `MeshShape` | Shows a shape [made by a script](17-3d.md#shapes-made-by-code) |
| `Facing` | Says how what is 2D on the entity [is turned](17-3d.md#flat-things-in-the-3d-world) |
| `Shading` | Says if the entity takes light, and if it throws a shadow |
| `View3D` | Shows the 3D world in [a picture](17-3d.md#a-picture-of-the-3d-world) on something 2D |

Previous: [The scene and values in the editor](30-editor-scene-and-values.md) | Next: [Commands and settings](32-commands-and-settings.md)
