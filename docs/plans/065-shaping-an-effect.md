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

Step 1 is built, with the gizmos of the section Start in 2D, and the owner has reviewed it. Of step 2, Start in 3D is built and reviewed too. Look and Movement are built in 2D and 3D, and the owner approved them. The guide, architecture and decisions have all of that.

**On hold since 2026-12-31:** step 3, the buttons on rows, images of packages and the menu **Add**. What steps 1 and 2 brought to every workbench, such as sections, handles that turn or go along a line, and planes that face the user, has no user but particles. A game and a workbench for something else have to show if it is as general as it is meant to be.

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

**Start in 3D** was built after the review, with these choices:

- **A corner of the box, and at first the tip of the cone, are the handles that an entity in 3D has,** with an arrow for each direction and a square for the ground. A flat mouse says only two directions, and with these the user picks which. Nothing new has to be learned.
- **The Spread has four points,** two on each of two planes through the middle of the cone. An angle needs a plane that the pointer can go around on, and one of the two always faces the user, unless they look right along the cone.
- **Changed after the owner tried it:** the tip has one arrow along the cone for the Speed, and two points beside it turn the cone. Moving the end by X, Y and Z felt bad: one thinks of a cone as something to turn and to stretch.
- **The box has one corner to drag,** not eight, or the arrows would cover the effect. It is a lower one at the back right, half a particle outside of the box. With an Area and a Speed of 0, as for a flash, it would otherwise be in one place with the tip.
- **The Direction stops at steps,** as the Spread does. While only the Speed changes, it stays the same.
- **For every workbench:** a handle on a plane is not there while the plane is seen from its side. A drag of a few points moved one by twenty times the length of its path. The editor's own gizmos for the ground have had this rule.

**Movement and Look**, in 2D and 3D, with these choices:

- **Paths are dots at equal times:** 16 in the middle, and 8 at each side of the Spread, two sides in 2D and four in 3D. With a Spread of 180 there are no sides, and the paths are 120 degrees apart.
- **Gravity has one arrow,** at the end of the middle path. It turns around when the path goes up, or it would cover the path of a flame. It stops at 0 within a twentieth of the length of the path without Gravity.
- **Without a Lifetime, Movement shows nothing,** and both frames of Look are where the particles begin.
- **Look has arrows, not squares on the frames:** one to the side, one up, and one to the opposite corner for the end. They are apart when both frames are in one place, and when a particle is only a few points large on the screen.
- **In 3D the frames always face the user,** as particles do. Tools of every game got a plane for it, `script.FacingPlane`, with `HandleAlongOn` and `LineOn`. Before that, each frame was there twice, as a cross, and the owner found that too much.
- **The frames are upright,** also for a part whose Facing is any or flight.
- **The number beside an arrow** while it is dragged is how far it is from the middle of its line, so half of the width for a side.

What is left open:

- A tool that gets another entry with `Ref.Get`, changes it and stores it with `SetData` loses its numbers that are outside of their limits: they become what a new entry has. The tool's own entry is safe. A tool can only get what the game has, so mending this means keeping all data a second time, also for compiled packages. No tool in the examples or packages does it.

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
7. Open an effect with **In 3D**. Its background is black. Click a part and then **Start**. If the cone is out of sight or small, zoom.
   - Drag the arrow at the tip of the cone, and **Speed** follows. Drag the two points on curved lines beside it, and **Direction** follows.
   - Drag a point at the side of the cone until it is a ball, and back until it is a line.
   - Drag the arrows at the corner of the box. Each changes one number of **Area**, and at 0 it stops.
   - Turn the view and do the same from the other side, from above, and from as low as the ground.
   - Select a part with a **Speed** and an **Area** of 0, such as a flash. The handles of the box and the cone are beside each other.
   - Click **Look**: the box and the cone are faint, and a drag on them turns the view.
8. Click **Movement**, in 2D and in 3D. Drag the arrow at the end of the middle path up and down, and **Gravity** follows. Back at the end of the line it stops at 0. Change **Slowdown**, and the dots move closer together towards the end.
9. Click **Look**. Drag the arrow at the side of the first frame and the one above it, and **Size** follows. Drag the arrow at the corner of the second frame, and the end of **Size over Life** follows. Do it for a flash too, where both frames are in one place, and in 3D from other sides and from above.
10. Open the workbench of a tower with `mise run editor defense`. It has no sections, and works as before, with the Inspector closed.

### Review

**Step 1, 2026-12-31:** the owner tried it and likes it a lot, above all that each section has its own gizmos. They opened a 3D effect first and missed the gizmos there, so the section Start in 3D comes next, and the gizmos of the other sections after that.

**Start in 3D, 2026-12-31:** the owner asked for steps on the Spread, with circles that show them, and for turning and stretching the cone instead of moving its end. They like all three. The two points that turn the cone looked unclear in a picture, but the circles that come with the pointer explain them at once.

**Look and Movement, 2026-12-31:** in 3D, Look first had each frame twice, as a cross, which was hard to read in pictures. So tools got a plane that always faces the user. The owner then asked if all this is only useful for particles, approved the round, and put the rest of the plan on hold.
