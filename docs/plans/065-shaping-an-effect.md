# Plan 065: Shaping an effect

Signed off 2026-12-31. The owner tried the workbench of particles: "The hardest part was just parsing and understanding what i was looking at. i could not make out what values did what." And about the sketches for this plan: "you do the main bulk work visually, and then you can fine-tune or round the values to whatever suits."

It is built after the colors (064). What goes into the engine and the editor is for every workbench; they know nothing about particles.

## For every workbench

- **Sections.** A `Group` of a panel is a section, and what is drawn in it belongs to it. A click on its header or into one of its fields selects it, as with the components of an entity: its gizmos are bright and can be dragged, those of other sections are faint and cannot. Another click on the header folds it. A section can start folded. What is drawn outside of any group is always bright.
- **Sliders** for a field that has a lowest and a highest value, in data too. A number outside of that can only be typed if the limits allow it.
- **Small buttons on a row,** with an icon, that can be on or off.
- **Packages can bring images,** which a game uses like its own.
- **The view.** A workbench can ask for a dark background, also in 3D. The Inspector starts closed if the workbench has panels of its own.

## Particles

| Section | Fields | Before | Gizmos |
|---|---|---|---|
| Look | Image, Size, Size over Life, Color, End Color, Glow | Look, Size, Scale, Color, EndColor, Glow | a frame with the size of one particle |
| Amount | At Once, Per Second, Lifetime | Burst, Rate, Life | none |
| Start | Area, Direction, Spread, Speed | Area, Way, Spread, Speed | a box, and a cone: its sides are the spread, its tip the direction and the speed |
| Movement | Slowdown, Gravity, Facing, Spin | Drag, Gravity, Turned, Spin | dotted paths that particles will take, and an arrow for gravity |
| More, folded | Randomness, Start After, Stop After | Vary, Delay, Time | none |

- All directions is a Spread of 180, not a Direction of zero.
- The gizmos work in 2D and in 3D.
- An eye on each row of **Parts** hides that part, and another button shows it alone. Neither changes the effect.
- **Add** is a menu: Fire, Smoke, Sparks, Flash, Rain, Snow, for 2D and 3D, with images from the package.
- The first view shows the main part of the effect. A few sparks may leave it.

Effects that were made before need the new names. No example has any.

## Steps

1. Sections, sliders and the view, for every workbench. The new names and the panel of particles. **The owner tries it before the rest is built.**
2. The gizmos of particles.
3. The buttons on rows, images of packages, and the menu **Add**.
4. Guide, architecture, decisions, status.

## Not now

A timeline, a button for random variants, effects made of other effects.
