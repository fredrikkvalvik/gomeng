# Plan 059: A small context

**Goal:** the context of a script is about the script, entities and the game itself. Other features are in packages, and a new one adds no method to it.

**Status:** signed off, being built.

**The owner's idea:** at its core, a system is logic with some state. The engine stores the state for each game, and has a way to run the logic.

## The model

1. **A system is any state that the engine keeps for each game.** What it does is optional, by the methods it has:
   - `AfterScripts`: the time of the game passes, as now.
   - `AfterUpdate`: the player's time passes, also in a pause.
   - `Hear`: the engine tells it what it tells scripts, such as `Pressed`. Messages between scripts stay between scripts.
   - `Sounds`: what is to be heard now. The engine joins the lists of all systems and plays them.
   A method with one of these names and other parameters is reported when the game loads.
2. **The engine's own parts are found like a system,** by small interfaces: input, view, and a place to keep bytes on disk. So `Context` and `Game` do not grow, and any package can use them. (Tried in both builds.)
3. **Scripts call functions of packages,** as with physics2d: `sound.Play(ctx, b.Wings)`.

A feature gets a package if it has state or rules of its own, or if other packages need it. Compiled packages cannot ask for keys, the pointer or what is at a place today.

## What goes where

- **`packages/sound`**: a system. Sounds, music, the sound of buttons, and the player's volume. A game can leave it out or have another.
- **`packages/input`**: `Held`, `Axis`, `Direction`, `KeyHeld`, `Pointer`.
- **`packages/view`**: what the camera shows, what is at a place, and places from one entity to another.
- **`packages/saves`**: a small library that writes data of the game to disk and reads it back.
- **On the entity**: `SelectButton`, beside `SetDisabled`.
- **Stays on the context**: entities, messages, timers, animations, `Log`, scenes, speed and quitting. About 17 methods in place of 46.

## Sound

- The package keeps the books. The engine plays, and says how long a file is.
- `Music` becomes a component of the package, and `ButtonSound` of `Theme` becomes `sound.Buttons`.
- **Groups go.** No example uses them, and they are the last names of data in code. Music keeps a volume of its own.
- A reload has no gap.
- Systems learn which run of a scene an entity is in, the speed, and whether an entity is `Realtime`. Otherwise a loop lives on when a scene starts over.
- The package keeps the volume on disk with the same part of the engine as `saves`.

## State and saves

These are two things. (Owner)

- **The state of the running program** is for development: it survives a reload. It is a matter of the engine, and scripts do not see it.
- **A saved game** is data that the game chooses, such as a level and gold, written to disk. That is a library, and a game can write its own on the same part of the engine.

So `SaveGame`, `LoadGame` and what belongs to them go, and `Store` and `Recall` become the package. A game that saves in the middle of a battle says itself what matters, and builds the scene from that.

## Existing games

Saved games from before cannot be loaded. The volume that a player has set is forgotten once. A scene with `Music` or `ButtonSound` gets a message that says what to do.

## Steps

1. Systems without a required method, `AfterUpdate` and `Hear`, runs of scenes, and the engine's own parts through `Game.System`.
2. `sound`.
3. `input`.
4. `view`.
5. `saves`.
6. The guide, and a look at the whole.

Every step changes engine, examples, tests and architecture together, so nothing is there in two ways.

## Later

Renaming files in the editor (now plan 060), fullscreen, groups of sounds when a game needs them.
