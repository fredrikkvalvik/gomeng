# The scene and values in the editor

This is how you change what is in a scene, and the values of entities and data.

## The scene

The middle of the editor shows the running game. You can work in it while the game is paused:

- Click an image to select its entity. If several are on top of each other, you get the one in front. Click an empty place to select nothing.
- Drag it to move it. The whole drag is one step for undo, and Escape takes you back to before it.
- The arrow keys move the selected entity by 1 pixel on the screen, or by 10 if you hold Shift. Presses that quickly follow each other are one step for undo.
- For a map, see [Painting](15-maps.md#painting).
- The small handles around the selected entity change its size. A corner keeps the proportions, and a handle in the middle of a side changes one direction.
- Drag the round handle above the entity to turn it around its position. How far away the pointer is decides where it stops, see "Stopping at steps" below.
- One component at a time has the handles, and its header on the right is a little bluer. Until you choose another, it is **Transform**, which moves, turns and stretches the entity. Click the header of a component, or one of its fields, to choose it. Escape goes back to **Transform**.
- A `Panel`, a `Button`, an `Area` and a `physics2d.Collider` have handles for their `Size`. There, a corner changes both directions freely, and the middle stays where it is.
- Lines in another color belong to [settings](04-settings-and-overlays.md#show-a-setting-in-the-scene) of components and scripts. Those of the chosen one are bright: point at one to see its name and value, and drag it to change that. For scripts and components of packages, this works while the game plays, too.
- Lines can also be an [overlay](04-settings-and-overlays.md#seeing-what-players-do-not-see), which only shows something.
- Handles need some room, so things that look very small have none. Neither do maps and cameras. What a `Stack` or an `Anchor` places can be resized if it has a `Size`, but not scaled or turned.
- An entity without an image has nothing to click on. Select it in the list, and a small diamond shows where it is. You can drag that.

Moving an entity moves its children too.

## Looking around

This works in the scene and in the picture of a sheet. It never changes the scene, and the camera of your game stays where it is.

| To | Do this |
|---|---|
| zoom | pinch on a touchpad, turn the wheel of a mouse, or press `+` or `-` |
| move the picture | click the hand in the lower right corner and drag, or hold Space and drag. Another click on the hand puts it away. |
| see what is selected | press F, also in the list of entities |
| see everything | press Shift+F |
| go back to the start | press Cmd+0 |

Two fingers on a touchpad move the picture on a Mac, and zoom when you hold Command. On other systems they zoom, like the wheel of a mouse.

- The keys work after a click on the picture. The buttons in its lower right corner do the same with the mouse. The number between them is the zoom: at 200%, a pixel of the game is two pixels wide on your display. Click it to go back to the start.
- The start shows the game's screen as large as it fits. A line shows where that screen ends, and what is outside is darker.
- "Everything" leaves out what is hidden.
- The editor remembers the view of each scene until you close it.

## The scene in 3D

If something in the scene is [in 3D](17-3d.md), you look at it with a camera of your own while the game is paused. What is 2D on the screen is left out.

- Click **2D** at the top to see the scene as the player does, with everything 2D. You can zoom in there to work on a menu. **3D** goes back.
- Drag to turn around the middle of the picture.
- To zoom and move, see "Looking around" above. Zooming goes towards the middle, and moving the picture goes over the ground. The house in the corner goes back to the start.
- With nothing selected, the arrow keys move over the ground too. Q and E go down and up. Hold Shift to go faster.
- Click something to select it. Lines show how large it is, and these handles change it:
  - The square in the middle moves it over the ground.
  - An arrow moves it along one axis: red is X, green is Y, which goes up, and blue is Z.
  - The ring turns it around. How far away the pointer is decides where it stops, see "Stopping at steps" below.
  - The squares on the box around it change its `Scale`. A corner keeps the proportions, and one on a side changes one direction.
- For the `Size` of a `Shape`, click its header on the right first. The squares then change that.
- The axes are those of its parent, so an arrow changes one number on the right.
- The arrow keys move what is selected over the ground by 0.1 meters, or by 1 if you hold Shift. With nothing selected, they move the view.
- What is [flat](17-3d.md#flat-things-in-the-3d-world) on a 3D entity has the same handles as in 2D, and a square in its middle to move it.
- From the side you cannot see how far away something is, so the square and the ring are gone. Look at it from higher up to get them back.
- The grid on the ground has squares of one meter. The red line is X and the blue one Z.

## Stopping at steps

Switch on **Snap** at the top to place things in line with each other. What you drag, drop or move with the arrow keys then stops at every step. The field next to the switch has the step:

- In a 2D scene, it counts in the units of the game. It starts as one unit, or as 16 pixels in a game that has no unit of its own.
- In the 3D world, it counts in meters and starts as half a meter.
- What is fixed to the screen moves by the same length, though its position is in pixels.

Only the numbers that you change stop at a step. The editor remembers the switch and the steps for each game, on this computer.

Turning needs no switch. While you turn something, circles show around it:

| The pointer is | It stops at every |
|---|---|
| near the middle | 90 degrees |
| inside the ring, or closer than the handle | 15 degrees |
| around the ring or the handle | 5 degrees |
| further out | degree, and the further out, the finer |

The marks on the circle that you are in show where it stops.

## Components

- **Add component** opens a dialog with all [components](31-components.md) in groups. Those of a [package](24-components-and-systems.md) are in a group with its name, such as `physics2d`, and the game's own scripts are in **Scripts**. The menu next to the search shows only one group.
- The search looks in names, groups and the [comments in the code](03-first-script.md#say-what-a-setting-means), so `mouse` finds `Area`. The arrow keys highlight a component, and a search highlights the first that it finds. The line at the bottom says what that one is for, and Enter adds it.
- The inspector shows a component with its group in front, such as `2D.Sprite` or `physics2d.Body`. In files and in code, those of the engine have no group: `Sprite`.
- Rest the mouse on a component, in the dialog or on its name in the inspector, to read all of its comment.
- **New Script…**, the last one in **Scripts**, makes a script. Type its name and press Enter, or press Escape to make none. The entity gets the script as soon as the game has loaded it, and its file opens in your code editor. If another script has a mistake at that moment, only the file is made: correct the mistake, and then add the script with **Add component**.
- Undo takes the script off the entity. The file stays.
- The cross on a component's header removes it.

## Values

- Rest the mouse on the name of a value to read what it means, if [its comment in the code](03-first-script.md#say-what-a-setting-means) says so.
- Press Enter, or leave the field, to make an edit count. The game follows at once.
- Press Escape to cancel an edit.
- Drag a number to the left or right to change it. The scene, or the preview of an entry, follows while you drag. The whole drag is one step for undo, and Escape puts the old number back. Large numbers change faster than small ones.
- Click a number to type another one.
- Tab goes to the next value. The up and down arrow keys change a number by 1, or by 10 if you hold Shift. If a number can only be from 0 to 1, for example, the steps are 0.1 and 1. Here too, presses that quickly follow each other are one step for undo.
- Click a header, such as **Transform**, to give that component [the handles](#the-scene) in the scene. Click it again to fold what is below it.
- A script's field gets a menu if it [points at an entry](19-data.md#pointing-at-another-entry) of the game's data, or is [a choice between a few words](20-inside-an-entry.md#a-choice-between-a-few-words).

## Choosing what a field refers to

Many fields refer to something in the game: an entity, an entry of [data](19-data.md), an animation, a scene, a template, or a file such as an image or a sound. In the inspector, such a field is a button with an icon and a name. Click it, and a window opens with everything that fits:

- Type to search. Enter takes the first one that is found, and Escape closes the window without a change.
- Images, models, templates, and entries with a picture show what they look like. Click the triangle on a sound to hear it.
- **None** leaves the field empty.
- For an entry of data, **New** makes a new one and takes that.
- Entities are listed as in the scene. You can also drag one from the list on the left onto the button, without opening the window.

A mark next to the button says that the field is empty but needs something, or that what it refers to is not there. In the list, an entity with such a field has a mark too. The arrow next to an entity, an entry, a scene or a template goes to it.

What something refers to cannot be deleted. The editor says where it is used, so that you can change that first.

## Data

If the game has [data](19-data.md), the project lists its tables under **Data**. The number next to each says how many entries it has.

- Click a table in the project to open it. The arrow above the table goes back to where you were.
- The inspector on the right has the values of what you clicked last: an entry, or an entity in the scene. You can change them there or in the table.
- To change a cell, double-click it, or select it with the arrow keys and press Enter. Numbers and text can be typed, a cell with a choice opens a menu, a cell with a color opens the picker, a cell that refers to something opens the window to choose it, and a cell with yes or no changes to the other.
- Write a list of words with commas between them. A cell of any other list, or of a group of values, says what is in it, such as "3 levels". Change those in the panel on the right.
- A `script.Vec2` has two numbers. Change them in the panel on the right.
- A gray value is not in the file: it is what an entry starts with. To take a value out of the file again, right-click its line in the inspector and choose **Clear**. For a number or a text, you can also empty the field.
- The buttons above the table add, duplicate and delete an entry, and move it up or down. A right click on a row offers the same, and **Rename**. The order in the table is the order in the file.
- Click the header of a column to sort by it. That changes only what you see. To move entries, click the header until its arrow is gone.
- **Used by**, below the values of an entry, lists everything that refers to it in the data, the scenes and the templates. Click a line to go there.
- The arrow next to a value that refers to an entry goes to that entry. After following such a link, the arrow above the table takes you back to where you were.
- A list shows what is in it as a small table in the panel, with a row for each. The buttons above it add, duplicate, delete and move rows. What does not fit in a cell, such as a picture or another list, is below the table, for the row that you clicked.
- A list that refers to entries is such a table too, with the fields of the entries. A change in there counts for the entry itself. **Also used by** says which others have it too. Another button above it goes to the entry. Taking an entry off a list does not delete it.
- A curve shows as a small picture. Click it to [draw it](12-time.md#drawing-a-change).
- A color shows as a small box, with its code. Click the box to [pick another](12-time.md#picking-a-color).
- A list of blocks shows each block with its kind and its fields. **Add** has the kinds that fit. The buttons next to a kind move, duplicate and remove the block.
- Above the values can be a small scene with the entry, if the game [has a preview](21-previews.md) for this type. You can look around in it. If it has [shapes](21-previews.md#see-and-drag-a-value-in-the-preview), you can drag those.
- When you rename an entry, everything that refers to it follows, after a question. Scenes and templates that refer to it change too, and are saved with everything else.
- If you duplicate an entry with a list of things that nothing else uses, the editor asks whether to copy those too. If the two share them, a change to one of those things counts for both.
- An entry that something refers to cannot be deleted.
- Changes count in the running game at once, the next time a script asks for them.
- If a value in a file does not fit its field, the cell is marked in red. So is a cell that refers to something that is not there. If a file cannot be read at all, its table can only be looked at until the file is repaired.

## Which field can be edited where

The type of a field decides that. It is the same for all games:

| Type of the field | In the inspector, for a script | In the inspector, for an entry | In a cell of the table |
|---|---|---|---|
| Number, text, `bool`, a [choice](20-inside-an-entry.md#a-choice-between-a-few-words), a [color](12-time.md#picking-a-color) | yes | yes | yes |
| A [reference](04-settings-and-overlays.md#show-a-setting-in-the-scene), such as `script.Ref[T]` or `script.ImageRef` | yes | yes | yes |
| `script.EntityRef` | yes | no: an entry has no scene | no |
| A list of words | yes, with commas | the same | the same |
| `script.Vec2`, `script.Vec3` | yes | yes | no |
| Another struct | yes, field by field | the same | no |
| `script.Sprite`, `script.Curve` | yes, as a picture | the same | no |
| A list of structs, numbers, colors or files | yes, as a small table | the same | no |
| A list of `script.Ref` | as a small table | the same, with the fields of the entries | no |
| [Blocks](20-inside-an-entry.md#things-that-each-have-their-own-fields) | no, only entries can have them | yes | no |
| A map, a pointer or a function | no | no: an entry cannot have one | no |

- Only fields that start with a capital letter show up.
- A struct, a list or a block can have any of these inside, at any depth.
- A [tool](23-tools.md) can change every field, also one that has no row.
- What entries look like in the file is shown in [A type and its file](19-data.md#a-type-and-its-file). You can always change that by hand.

Previous: [Working in the editor](29-editor.md) | Next: [The components](31-components.md)
