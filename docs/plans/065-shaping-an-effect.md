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

## Outcome

Step 1 is built, with the gizmos of the section Start in 2D. It waits for the owner. Steps 2 to 4 are not begun, but the guide, architecture and decisions have what step 1 changed.

What was chosen on the way:

- **Sliders are few in the panel of particles:** Spread, Slowdown and Randomness. The sketches had one for nearly every number, but a slider needs a highest value, and a limit that is only there for a slider would stop somebody. If the owner misses them, a field could say how far its slider goes, apart from what is allowed.
- **At first no section is selected,** and all gizmos are bright. The groups of many tools are items of a list, and one wants to drag any of them. Escape goes back to that.
- **The preview asks for the dark background,** not the workbench. The small preview in the inspector is then dark too.
- **Names of fields are in words** in the whole editor: "End Color" for `EndColor`. Code and files keep the name of the Go field.
- **The Inspector opens by itself** when a workbench shows another entry, because only the Inspector can.
- **What a click on the surface selects** leaves a row alone if nothing on the surface stands for it. Otherwise a drag of a gizmo of the third part would select the first part.
- **The first view** fits the smallest size that has nine tenths of what the particles cover.
- **In 2D, Area and Direction show a Z** that does nothing there, because one field is for both worlds. Hiding it would take a new function for tools that shows only some numbers of a field, and a row in the editor that keeps the others.
- **Direction is three numbers,** not an angle as in the sketch.
- The points for the Spread are at 0.8 of the length of the cone, so that a cone of 0 degrees can be opened too. With an Area of 0, its four corners are in one place, in the middle.

A review before the owner tried it changed this:

- A tool gets numbers that are outside of their limits as they are in the file. Before, it did not see them, and stored a 0 when it wrote the list. The game still leaves such a number out, and `gomeng check` reports it.
- Escape leaves a section from every control in it, also from a slider or a switch.
- The arrow keys stop at a limit, take smaller steps where the limits are close to each other, and bring a number that is outside back inside.
- The first view counts Stop After, and is as close in 3D as in 2D.
- Delete does nothing after a click on a point of a gizmo. Click the part on the left first. The same is true for **Effect > Delete**, which is the same command.
- `EnemyIDs` is shown as "Enemy IDs".

What is left open:

- Turning on In 3D keeps the Direction of a part, and up in 2D is down in 3D.
- The game does not check the limits of a script's fields in a scene that was changed by hand. For data and components it does.

### How to try it

In a game with effects, such as the one from the guide's chapter about explosions. Effects from before need the new names in `data/effects.toml`.

1. Click the arrow above the list, then **effects**, and the row of an effect in 2D. Click the button with the small window. The parts are on the left, the sections on the right, and the Inspector is closed. Cmd+2 opens its place.
2. Click a part on the left, then the title **Start**. A box and a cone are bright. Drag the tip of the cone, then a point at its side, then a corner of the box. The numbers on the right follow.
3. Click a field in **Movement**. The box and the cone are faint and cannot be dragged. Press Escape twice, once to leave the field and once to leave the section: they are bright again.
4. Click **Start**, and then another part on the left. **Start** is still selected, with the gizmos of the other part.
5. Drag the knob next to **Spread** to the end, and the cone is a circle. Click the knob and press an arrow key. Type a number, and drag the number itself.
6. Open **More** with the small arrow, and rest the mouse on the names of the fields.
7. Open an effect with **In 3D**. Its background is black. It has no gizmos yet.
8. Open the workbench of a tower with `mise run editor defense`. It has no sections, and works as before, with the Inspector closed.

### Review

**Step 1, 2026-12-31:** the owner tried it and likes it a lot, above all that each section has its own gizmos. They opened a 3D effect first and missed the gizmos there, so the section Start in 3D comes next, and the gizmos of the other sections after that.
