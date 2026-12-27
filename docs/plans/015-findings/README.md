# What the proof games were missing

The four reports beside this file, put together. The number says how many of the four games it concerns. Nothing was blocking, and nobody found a bug that stops a game.

## Missing

| What | Games | What they did instead |
|---|---|---|
| Finding out who is near or touching whom | 4 | Lists of sizes, a grid, or enemies that announce where they are on every update |
| Testing a game from its own folder, and getting a picture of it without a window | 4 | Tests inside package `engine`, prefixes on all script names, a home-made renderer each |
| Moving without going through walls | 3 | 70 to 100 lines each |
| Keys for menus: a `Button` knows only the mouse, and a key goes to every script, also behind a window | 3 | Own menus and an own rule for which window is on top |
| A bar that fills, because scripts cannot change the size of a `Panel` | 3 | A stretched sprite, or a sheet of frames |
| Finding entities by kind, and quickly by ID | 3 | The same name for many entities |
| A camera that follows and stops at the edge of the map; how large the screen is | 2 | A script in each game |
| Drawing what is lower on the screen in front | 2 | The layer set from the position, or not at all |
| Copies of a template in a scene, with settings of their own | 2 | Copied entities, or marker tiles |
| The place of an entity as seen from another, or in the whole scene | 2 | Adding positions |
| Changing the music, how loud one sound is, cancelling an `After`, random numbers that can be saved, making a sprite lighter, lists that scroll, when a sprite with `Once` is done | 1 each | See the reports |

## Slow

- `Destroy` went through the whole scene for each entity. **Fixed:** the scripts of removed entities are cleaned up once per update. Removing 40 of 300 entities at once took 6.2 ms and now takes 1.0 ms, so `swarm` no longer spreads it over several updates.
- `ctx.Entity` goes through the list: 40 % of an update in release with 300 enemies.
- The first time a sound plays, it is decoded inside the update. Files that do not have 48,000 Hz take 30 ms or more.

Apart from these, speed was no problem. 300 enemies take 3.3 ms per update with interpreted scripts and 0.6 ms compiled.

## Surprising

- A `KeyPressed` arrives after all scripts have updated, so a jump comes one update late. **The owner decided: input is handed to the scripts before they update.**
- Scripts update in the order of the scene, and entities from `Spawn` come last. A lift must be above the hero in the list.
- A new scene is drawn once before its scripts have started.
- An answer to a message comes a round later, so messages that take different ways can overtake each other.
- An announcement that nobody handles gives a warning, also when that is fine.

## Missing in the guide

The order of updates and messages, that every script gets key presses, how to test a game, what costs time, and that sounds should have 48,000 Hz.
