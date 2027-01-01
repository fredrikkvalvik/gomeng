# How it works inside

## When things happen

The engine does the same things in the same order, 60 times a second:

1. **Input.** Clicks and key presses arrive as messages.
2. **Update.** Every script updates, in the order of the entities in the list. Entities that scripts have made come last.
3. **New entities** that scripts have asked for appear, and their scripts run `Start`.
4. **Messages** from `Send` and `Announce` arrive. Whatever is sent in answer arrives right after them, until nobody has anything more to say. If a message makes a new entity, that appears and starts before the next messages arrive.
5. **Changes.** Entities to be destroyed go away, and the scene changes if a script asked for it.
6. **Drawing.**

That has some consequences:

- `Update` can already use what a key press has changed.
- You can send a message to an entity right after `Spawn`, with the reference that you got. It arrives in the same update, after the `Start` of that entity. So `Start` does not know yet what the message will say.
- If something moves along with something else, such as a hero on a lift, put the one that leads higher up in the list.
- The key that closes a window does nothing behind it, even if the player keeps it down. A key that was down since before the window opened, such as the one to walk with, counts again as soon as it closes.
- The scripts of a new scene run `Start` before the scene is drawn for the first time.

### What takes time

All of an update has to fit into 16 milliseconds. Interpreted scripts are several times slower than the ones players get, so if a game runs well while you make it, it runs well for them.

- Every script takes a little time, even without an `Update`. Hundreds are fine. For thousands of things, let one script move them all.
- `script.Find` and `script.All` look through all entities. Call them a few times per update, not once for every enemy. `ctx.Entity` finds its entity at once.
- Paths in `ctx.Map()` are found quickly. Even so, ask again only when something has changed.
- Save sounds with 48,000 Hz. Others are converted while they play. That is no problem for a few, but many long loops at once would leave gaps in the sound.

## Scripts run in two ways

While you develop, scripts are *interpreted*: a Go interpreter called [Yaegi](https://github.com/traefik/yaegi) reads the source files and runs them directly. That is why a change shows up without rebuilding the game.

In the version you give to players, the same files are compiled into the program like any other Go code. They run faster, and the interpreter is left out.

## Changing code without starting over

When you save a script, or a file in another package of your game that the scripts import, the engine loads all the scripts into a fresh interpreter in the background. If that works, it asks each running script for its settings and its saved state, hands them to the new version, and carries on from there. If it fails, the old scripts never notice.

Other Go code has to be compiled, so the editor builds a whole new game and starts it next to the old one. When the new game is ready, it receives the scene and the state of every script, and the old one closes.

## The editor and the game are two programs

The editor starts the game as a separate program, and the two talk over a network connection that never leaves your computer. If the game crashes, the editor keeps your scene and shows what went wrong.

The editor has a copy of the scene of its own. Everything you change is a small message, such as "set Radius to 60" or "remove this entity". It is carried out on that copy and sent to the running game, which carries it out too. Each change has an opposite, and that is what undo uses. This is how Stop can bring your scene back after the scripts have moved everything around.

What you see in the editor is a picture of the running game. The game draws the scene the way it draws it for players, and sends the picture over the same connection, up to 60 times a second while things move. The editor adds only the outline around what you have selected. When you click, it asks the game what is at that point.

## Where the code is

| Folder | What it does |
|---|---|
| `engine` | Runs the game: what is seen, heard and touched |
| `engine/scene` | Scenes, entities, components and their files |
| `engine/window` | Opens the window, and reads the keys and the mouse |
| `engine/graphics`, `engine/draw` | Draw images, crisp, smoothly or pixel by pixel |
| `engine/space` | The 3D world: what is in it, and in which order it is drawn |
| `engine/model` | Reads 3D models |
| `engine/letters` | Turns text into images |
| `engine/soundfile` | Reads sounds |
| `engine/data` | Reads and checks data files |
| `engine/script` | What you import to write a script |
| `engine/scripting` | Loads, runs and reloads scripts |
| `engine/gametest` | Plays a game from a test |
| `packages` | [Go packages that scripts can use](07-larger-games.md#the-packages-of-the-engine), such as `input` and `sound` |
| `protocol` | The messages between editor and game |
| `editor` | The editor |
| `project` | Makes, runs, tests, checks and exports games |
| `cmd` | The program `gomeng` |
| `examples` | Games to try and learn from |

To work on the engine itself, continue with [Architecture](../architecture/README.md), which goes into detail.

Previous: [Commands and settings](32-commands-and-settings.md) | Next: [All pages](README.md)
