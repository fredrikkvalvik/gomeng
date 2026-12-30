# Plan 055: One place for commands

**Goal:** everything one can do to a thing is registered once, and is then in its right-click menu, the menu bar, the shortcuts and Go to Anything.

**Status:** built, waits for the owner's review. Reviewed before it was built; the review tried the finder and the shortcuts in a copy.

"Command" stays the word in the code and the guide. An action is what a player does.

## The idea

A `command` says what it works on, and gets that as an argument, instead of asking what is selected or has the focus.

- What it works on is a `session.Place` where that fits (scene, template, table, entry, entity). Added to that: a row of a list, an animation, a heading or group in the project, a file, a script, and empty space (for Add).
- The kind decides if a command is listed. `can` decides if it is grey: read-only, locked by another window, only in the running game.
- The label can depend on the thing, as in "Take off the List".
- A command can ask for a name. The place it is used from supplies the field.
- `commandsFor(thing)` returns all of them in one order. Every menu is made from it.

| Where | What the command is about |
|---|---|
| Right click | what is under the pointer |
| Menu bar, shortcuts, buttons above lists | what has the focus, or else what is selected |
| Go to Anything | the highlighted row |

A command for the thing with the focus wins over one for the whole window. That replaces `lists`, `focusedList`, `inTableOrScene` and the exceptions by ID. Entry windows share the commands for lists.

## Registering

One registry for each window. Names below are a sketch.

```go
var remove = verb{id: "delete", label: "Delete", key: plainKey("Backspace")}

m.commands.on(entity, remove.with(m.canEdit, m.removeEntity))
m.commands.on(scene, remove.with(m.canDelete, m.askToDelete))
m.commands.on(wholeWindow, command{id: "save", label: "Save", key: mainKey("S"), do: m.save})
```

- A verb has the name and the shortcut of what many kinds of things have in common: Add, Duplicate, Delete, Rename, Move Up, Move Down.
- A shortcut is part of the command, and optional. Every command has an ID that stays the same.
- What a workbench of a game registers with `w.Command` goes into the same registry.

Tests go through the whole registry:

- Two commands for the same thing never share a shortcut, and none takes a key that text fields need, on any system.
- A command that changes the project is one step that Undo takes back completely. One that cannot be undone, such as deleting a scene, says so where it is registered, and always asks first.

## Go to Anything

- Enter goes there, as today.
- A shortcut runs on the highlighted row. The finder stays open, with its list up to date.
- Tab lists all commands for the row, with their shortcuts. Typing searches them, Enter runs one, Escape goes back.
- Rename turns the search field into the name.
- What needs a question closes the finder first, and opens it again after. A refusal shows in the finder.
- The menu bar of macOS gets shortcuts first, so both ways lead to the open finder.

## Shortcuts

- Duplicate: main key+D, as today.
- Rename: main key+R, in the main window.
- Delete: Backspace in lists and the scene, as today. In the finder, main key+Shift+Backspace, because plain Backspace and main key+Backspace edit the text there.
- Menus show the shortcuts, with the names that keys have on the system it runs on.

Commands name keys, never a system. The main key is Command on macOS and Ctrl on Windows and Linux, and only one place knows that. A shortcut may not take what text fields use on any of the three. The tests of shortcuts run with the keys of macOS and with those of Windows and Linux, on every computer.

## Renaming an entity

In the tree, Rename puts a text field in the row, as for a new scene.

## Steps

1. Commands know what they work on: menu bar, shortcuts, entities, entries, inspector lists and animations. Nothing looks different.
2. The project list and the buttons above lists use them. Sheets and templates in the Files panel get their usual menu. Menus show shortcuts.
3. The finder: shortcuts on a row, and Tab.
4. Rename, in the tree and in the finder.

## Not in this plan

- Renaming scenes, templates and files, which has to change what refers to them.
- Commands that a game registers for its own things, outside of its workbenches.
- Shortcuts of one's own in `config.toml`.

## Outcome

Built as planned, in four steps, with these differences and choices:

- **Only Rename uses the search field of the finder.** New scenes, copies, templates and groups get their name in a row of the project list, so the finder closes for them and does not come back.
- **What has the focus counts, always.** With the project list in focus, main key+N, D and Backspace are about the scene, template or table that is highlighted there, also from the menu bar, and never about an entity that is still selected inside the scene.
- **Empty space** has the whole menu, with everything grey except Add. Put in a New Group is grey where it does not fit.
- **A table in the project list** has Add. If the table is not open, adding an entry opens it.
- **What cannot be done says why** when a shortcut asks for it.
- **Files and scripts have no commands** of their own in the finder, only Enter. In the Files panel, the menu is for sheets and templates.
- **Ctrl+N, J, K and P do not move the highlight** in the finder on any system. Ctrl+N is Add on Windows and Linux; the arrow keys move.
- **After a rename in the finder** the search is as it was before. If the new name does not match it, the row is gone from the list.
- **Renaming an entry that is not selected** now asks too if something uses it.
- **F, Shift+F, Space and Escape** stay with the views, and the points of a curve and the buttons of blocks and components stay with those. They are not commands for a thing.
- **An entry window** registers its own commands, and shares those for the rows of lists.
- Part of the changes were made with short scripts, not with the edit tool.

**Tests:** shortcuts are pressed with the keys of macOS, Windows and Linux. One test goes through the registry for the keys, and one does every command of the main window and undoes it.

**Not tried:** anything by hand in a real window. So also not how the menus and the field over a row look, whether the menu bar of macOS leads to the open finder there, and the editor on Windows and Linux.
