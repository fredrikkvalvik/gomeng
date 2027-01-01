# Working in the editor

## Projects

- **File > New Project…** makes a game, see [Your first own game](05-first-own-game.md).
- **File > Open Project…** (Cmd+O) opens a game: choose the folder that has its `game.toml`. **File > Open Recent** has the last ones.
- `gomeng edit`, in the folder of a game or in any folder inside of it, opens that game. `gomeng edit <folder>` opens the one in that folder. Elsewhere, `gomeng edit` opens the last one that you had open, and says which.
- In the folder of Gomeng, `mise run editor` opens the first example. Add a name to open another, as in `mise run editor bird`; [The examples](01-install.md#the-examples) lists them.

When you open a game, the editor first builds it, which means that Go turns its code into a program, and then starts it. The middle of the window says which of the two it is doing and for how many seconds. The first time takes longest. If the code has a mistake, the message of Go is there instead. Repair the code and save it, and the editor builds the game again by itself. **Try Again** does that too, and the button with the pencil opens the code at the first mistake. You can look at tables of data meanwhile. A click on a scene or template in the project brings the message back, and the game then opens with that one.

Shortcuts are written for a Mac. On other systems, use Ctrl where it says Cmd, and Alt where it says Option.

A right click on something in a list, a table or the project opens a menu with all that can be done to it, with the shortcuts that your system has for that. What cannot be done now is gray. A shortcut is about what you last clicked: with Cmd+D you duplicate an entity after a click in the scene, and a row after a click in a list.

## The project

The view on the left has two levels: the project, and what is inside the open scene or template.

- The project lists every scene, template and table of data. Click one to see it in the middle. The arrow at the end of the row of a scene or template shows its entities, and so does a double click. **Game settings**, at the top, shows [what counts for the whole game](03-first-script.md#the-settings-of-a-game) on the right.
- The plus makes a scene or template: type its name in the new row and press Enter, or Escape to change your mind. A right click on a row does the same, and lists the new one under it. **New Copy** there begins with everything that the scene has now.
- **Delete**, in the menu of a right click, deletes a scene or template and its file. Cmd+Z brings it back. What something refers to cannot be deleted, such as the scene that the game starts with, or a template that is placed somewhere: a message says where it is used. To delete the start scene, let the game start with another one first.
- **Used by…**, in the same menu, lists every place that refers to a scene, a template or a file. Choose one to go there.
- To keep many scenes in order, drag one onto another. It is then listed under that one, such as the encounters of a map under the map. Drag it onto the heading **Scenes** to take it out again. **Put in a New Group**, in the menu of a right click, puts it under a name of your choice. All this works for templates too. It changes only the list: the game does not know it, and the files stay where they are.
- The arrow above the entities leads out to the project again, and so does Escape. The scene stays open in the middle.
- Scenes are blue, templates purple and data yellow. The house is the scene that the game starts with, and the globe is [the global scene](06-scripts-that-work-together.md#going-to-another-scene), which is always there. A template also has a purple frame in the middle, so you see that you are changing all its copies.
- The path above the middle says what is open. Its arrows go back to where you were before, and forward again, with what you had selected there.

## Entities

- Inside a scene, the list shows its entities. An entity with a parent is listed under it.
- The buttons above the list add, duplicate and delete. A new entity is in the middle of what you see. A right click on an entity offers the same, and **Add Child**, which makes a new entity with this one as its parent.
- **Rename**, in that menu, lets you type another name in the list. Enter keeps it, and Escape leaves the name as it was.
- Type in **Search**, above the list, to see only the entities whose name has that, and what they are under. You can type parts of several words in any order: `sq old` finds `Old Square`. Capital letters do not matter. Every search in the editor works like this. Escape or the cross shows all of them again. While you search, entities cannot be dragged.
- Drag an entity onto another to make that its parent, or between two others to move it there. It stays where it is on the screen.
- Entities further down the list are drawn on top of those above, unless their `Layer` is lower or [a `DepthSort`](08-text-camera-and-input.md#further-down-is-in-front) decides.
- Deleting, duplicating and moving an entity include its children.
- **Make Template**, in the menu that a right click on an entity opens, [makes a template of it](07-larger-games.md#placing-a-template-many-times). Placed templates have an icon in front of their name, or a warning sign if the template is missing or broken.
- If two entities next to each other have the same name, the list also shows what tells them apart: their script, or their first component.
- Hidden entities are dimmed.
- So are entities that are not in the scene you are editing. They are grouped by the scene they belong to, or under **Made by scripts**. You can look at their values, but not change them.

## Panels

What is open is in the middle. Around it are three panels: left, right and below.

- The menu in the corner of a panel chooses what it shows: **Project**, **Inspector**, **Files**, **Log**, or one of your tables of data. With `towers` below the scene, for example, you see both at once. If another panel shows that already, the two swap.
- Drag the edge of a panel to resize it. The cross hides it, and so do the three buttons in the lower right corner of the window, Cmd+1, Cmd+2 and Cmd+3. The same buttons bring it back.
- **View > Reset the Panels** goes back to how they were at first.

The editor remembers this for each game, in the folder `.gomeng` of the game:

| File | Has | In git |
|---|---|---|
| `editor.toml` | What everyone who works on the game gets: what scenes and templates are listed under, and the panels of the project | Yes |
| `editor.local.toml` | What is only yours: your panels, the steps of **Snap**, and which scene was open | No |

Where both say something, the local file counts. **View > Use These Panels for the Project** writes yours to `editor.toml`. What you want in every game goes in [a file of your own](32-commands-and-settings.md#your-settings-for-every-game).

## Files

**Files** has what is in the `assets` folder of the game. A file that you put there shows up by itself. Images, models and templates have a small picture, which follows when you change them.

- Type in **Search** to find a file in any folder, or choose a kind in the menu next to it. The menu also has the game's [sheets](14-images-that-move.md) and [templates](06-scripts-that-work-together.md#making-and-removing-entities).
- Drag an image, a sheet or a model into the scene. That makes an entity that shows it, where you let go. A model needs a scene [in 3D](17-3d.md), and lands on the ground.
- Drag a template to [place it](07-larger-games.md#placing-a-template-many-times), or double-click it to place it in the middle of the view. One with a `Transform3D` needs a 3D scene too.
- Click the triangle on a sound to hear it, and again to stop it. Clicking a sheet opens it.
- Right-click a sheet or a template for the same menu that it has in its table or in the project, for example to delete it. **Used by…** in the menu of any file lists the places that refer to it.

## Opening scripts

The button with the pencil next to the name of a script, on the right, opens its code at the right line. A double click on the name does the same. If an error at the bottom or in the middle names a line of code, there is such a button too, and a click on that line in the log does the same.

Gomeng starts the code editor that you use. The first time, it asks for the command that does that. You can change it later under **File**, **Settings…**, and it counts for all games on this computer. It is the setting `code_command` in [your own settings](32-commands-and-settings.md#your-settings-for-every-game). These parts are filled in:

| Part | Becomes |
|---|---|
| `{file}` | the whole path of the script; it comes last if you leave it out |
| `{line}` | the number of the line |
| `{project}` | the whole path of the game's folder |
| `{name}` | the name of that folder |

For VS Code, that is `code -g {file}:{line}`. An editor that runs in a terminal needs a command that starts the terminal with it. For Helix in a new window of the terminal Rex, that is:
```
rex run -c {project} -- hx {file}:{line}
```

Put quotes around a part that has spaces of its own. For anything longer, write a small script and use that as the command. **Try It** opens a script with what you have typed, and shows what is wrong if that fails. The log has each command that was started. If one is there and you see no editor, look for it in another window or session of your terminal.

## Playing

- **Play** opens the game in its own window, where the mouse and keyboard are the game's. **Pause** and **Stop** hide that window again, and so does closing it, which pauses.
- The editor keeps showing the game while it plays, and you can still select entities there and change their values. The scene in the editor stands still while another program has the focus, such as the game: click in the editor, and it moves again. So do the previews of data. With **Update while not focused** under **File**, **Settings…**, both go on all the time, which takes more of the computer. To move entities, pause first: while the game plays, the scripts decide where things are.
- **Overlays**, next to these, shows and hides [what players do not see](04-settings-and-overlays.md#seeing-what-players-do-not-see), such as colliders, in both pictures.
- **Stop** puts the scene back the way you edited it. Whatever the scripts did is gone, and the global scene starts over too.
- If the game goes to another scene, the line at the bottom says which. The list keeps showing the scene you are editing, and **Stop** takes the game back to it.

## The log

- Click **Log** in the lower right corner of the window to see what the game reports: messages, warnings and errors. The button counts the errors.
- To write a message of your own, call `ctx.Log("hello")` in a script. The line shows which script it is from, and a click on it selects the entity.
- What the game prints, for example with `fmt.Println`, shows up too.
- If the game crashes, Go's report of what happened is here.
- **Only problems** leaves out everything but warnings and errors.

## Go to anything

Press Cmd+P and type a part of the name of a scene, template, table, entry, entity, script, file or command. A word can also be about what is on the right of a row, such as the table of an entry. The arrow keys move through what is found, and Enter goes there.

You can also do things to what is found, without going there:

- The shortcuts of the menus work on the highlighted row, such as Cmd+D to duplicate it. To delete it, press Shift+Cmd+Backspace. The list stays open, so you can go on with the next one.
- Cmd+R renames an entity or entry: its name is then in the search field. Change it and press Enter, or Escape to go back.
- The line at the bottom has the keys for the highlighted row, as far as there is room.
- Tab lists everything that can be done to the highlighted row. Type to search that list too, press Enter to do one of them, or Escape to go back.

If something cannot be done, the reason is below the list.

## Undo and save

| Shortcut | What it does |
|---|---|
| Cmd+Z | Undoes your last edit. While you type in a field, it undoes typing. |
| Shift+Cmd+Z | Makes the edit again |
| Cmd+S | Saves all scenes, templates and data |
| Cmd+N | Adds one of what you last clicked: an entity, an entry of a table, a row of a list, or a scene or template in the project |
| Shift+Cmd+N | Adds a child to the selected entity |
| Cmd+D | Duplicates what is selected: an entity, an entry, a row of a list, or a scene |
| Cmd+R | Renames the selected entity or entry |
| Cmd+E | Opens the [workbench](21-previews.md#the-workbench-of-an-entry) of the selected entry |
| Cmd+P | Goes to anything, see above |
| Cmd+F | Goes to the search field above the list |
| Option+Cmd+Left, Option+Cmd+Right | Goes back to where you were, and forward again |
| Escape | Leaves the inside of a scene or template, when you last clicked in the list |
| Cmd+1, Cmd+2, Cmd+3 | Hides or shows the left, bottom and right panel |
| F | Shows what is selected, when you last clicked in the list or the scene |
| Shift+F | Shows everything, when you last clicked in the scene |
| Cmd+0 | Shows the whole screen of the game again |
| Backspace or Delete | Deletes what is selected in the list, the scene, the table or the project that you last clicked in. |

Edits to scenes, templates and data are undone in the order you made them. The editor goes to what it changes, so you always see it. While an entry is open in its [workbench](21-previews.md#the-workbench-of-an-entry), its edits are undone there.

You can go to another scene without saving. The project has a dot after each one with unsaved edits. When you edit a template, the scenes that have it show that at once in the editor. The game makes new ones as they were last saved.

Only your own edits are saved, never what the scripts did. The window's title says when there is something to save, and the editor asks before it closes without saving. Saving rewrites every file that you have changed something in, so comments in it are lost.

## What happens when you save a file

| You save | What happens |
|---|---|
| A script | The game loads it within about a second and carries on. |
| Other Go code, such as `main.go` | A new version of the game takes over after a few seconds, with everything where it was. |
| Code with a mistake in it | The editor shows the error, and the game carries on with the old code. |
| The scene, or a file with data | The editor loads it. If you have edits to it that are not saved, it asks which of the two to keep when you save. |
| An image | The game shows the new one at once. If the file is broken, it keeps the old one. |

If a script crashes, only that script stops. Fix it and save, and it starts working again. If the whole game stops, click the round arrow at the top to run it again.

Previous: [Testing and exporting](28-testing-and-exporting.md) | Next: [The scene and values in the editor](30-editor-scene-and-values.md)
