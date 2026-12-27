# Go Game Engine and Editor: Project Brief

A small, opinionated 2D game engine and visual editor, written in Go. This file is the brief for whoever (or whatever agent) starts development. The project has no name yet.

Items marked **[Decided]** were chosen by the project owner. Items marked **[Proposed]** are suggested defaults: follow them unless there is a good reason not to, and raise it before changing course. Items under "Open questions" need an answer from the owner.

## 1. Goals

- **[Decided]** Build our own engine, partly to learn how one works. Clear, readable code matters more than cleverness.
- **[Decided]** Provide a simple editor that makes it easy to create certain kinds of games. This is not a Swiss Army knife like Unity or Unreal.
- **[Decided]** Develop on a Mac. Never require a Windows machine for development.
- **[Decided]** Ship games to Linux first, and Windows as well.
- **[Decided]** Write everything in Go: engine, editor, game code and scripts.

### Target games

The guiding example is a **roguelike deck builder tower defense**. Small RPGs are the second target. Other click-driven or turn-based games (tactics, puzzle, visual novel, management) should fit naturally.

### Non-goals for now

- Physics. Keep it possible to add later (see section 9).
- Twitch genres such as platformers, shooters and racing.
- **[Decided]** 3D. The engine is 2D only. Fake 3D looks (isometric views, parallax, scaled or skewed sprites) are fine and can be built on 2D drawing.
- Multiplayer.

## 2. Architecture

Three parts, with a hard process boundary between editor and game.

| Part | What it is |
|---|---|
| Engine | A Go library that games import |
| Game | A normal Go module with a tiny `main` that calls `engine.Run(...)` |
| Editor | A separate program, pointed at a game project directory |

The editor **never loads game code into its own process**. It builds the game with a dev build tag, launches it, and talks to it over a local connection. If the game crashes, the editor survives and shows the error.

```
Editor (Wails)  <--- local WebSocket --->  Game process (dev build)
  watches files                              engine + compiled code
  builds and launches                        Yaegi running scripts/
  scene tree, inspector                      live scene
```

## 3. Technology

| Area | Choice | Status |
|---|---|---|
| Language | Go | Decided |
| Editor UI | Wails 3.2 with FluidUI | Decided |
| Scripting in dev | Yaegi (a Go interpreter) | Decided |
| Game window, drawing, input | Ebitengine (2D) | Decided |
| File watching | fsnotify | Proposed |
| Editor protocol | JSON messages over a localhost WebSocket | Proposed |
| Scene format | JSON | Proposed |

Notes:

- **FluidUI is new and experimental.** It draws the UI on the GPU from Go, with no web view, and includes trees, data grids and docking panels. Read its current docs before coding against it, pin the version, and keep editor logic separate from UI code so the UI layer could be replaced.
- **Constructor**, the visual editor shipped with Wails 3.2, is built with FluidUI. Study it as a reference.
- **Cross-compiling:** Ebitengine builds for Windows from a Mac without a C compiler. Linux builds need cgo and Linux libraries, so plan to build those in a Linux container or CI. Verify against current Ebitengine docs.

## 4. Entity model

**[Decided]** Unity-style composition: entities with components attached. No pure ECS and no deep class hierarchies.

- An entity has a stable ID, a name, a transform, an optional parent, and a list of components.
- Position lives only in the transform component.
- Built-in components include sprite, text, clickable/draggable area, and audio source.
- A script is a component too, with exported fields that the inspector can edit.
- Component types are registered by name, so they can be created from a scene file and listed in the editor.

An illustrative shape, not a final API:

```go
type Script interface {
    Start(ctx Context)
    Update(ctx Context, dt float64)
}
```

## 5. Scripts

Scripts are plain Go files in the game's `scripts/` directory.

- **Dev build:** the game interprets them with Yaegi, so a saved script reloads without a rebuild.
- **Release build:** a build tag compiles the same files into the binary, and Yaegi is left out entirely.

Both modes must behave the same. To protect that:

- Scripts talk to the engine only through one small, defined API package.
- Keep scripts simple: plain structs and functions. Avoid generics, `unsafe` and heavy reflection.
- Run the same script tests in both modes, in CI. Any difference is a bug.
- A script error or panic must be caught and reported to the editor without killing the game where possible.

Things to prove early, because they shape the design:

- Exposing the engine API to Yaegi, including generated symbols.
- Interpreted types satisfying compiled interfaces such as `Script`.
- Reading and writing exported fields on an interpreted script from the inspector.
- Which Go language version Yaegi currently supports.

## 6. Change handling

The editor owns the file watcher. There are two paths:

| What changed | What happens |
|---|---|
| A file in `scripts/` | Editor tells the running game to reload that script |
| Compiled Go code | Dump state, rebuild, restart, restore state |

- If a build fails, keep the old game running and show the compiler errors.
- Debounce file events, since editors often write a file several times per save.
- On script reload, keep exported field values where the name and type still match.

## 7. Serialization

Build this once and use it for three things: **scene files, state across restarts, and save games**.

- Entities and components convert to JSON and back.
- References between entities use stable IDs, never pointers.
- Include a format version from the start.
- Unknown components or fields produce a clear warning, not silent data loss.
- Keep output stable and readable so scene files work well in git.

## 8. What the engine provides, and what the game provides

The test: if both the RPG and the deck builder need it, it belongs in the engine. If only one does, it belongs in the game.

**Engine**

- Game loop and time
- Sprites, text, draw order and a camera
- Input: click, hover, drag and drop, with hit testing
- Scenes and switching between them
- In-game UI: buttons, panels, menus, basic layout
- Tweens and timers
- Sound and music
- Asset loading
- Serialization and saving
- A simple grid and pathfinding helper

**Game**

- Card definitions, effects, decks, hands and draw rules
- Towers, enemies, targeting and waves
- Run structure, rewards and progression
- RPG stats, dialogue content and quests

## 9. Leaving room for physics

Physics would be an optional component that moves the transform each frame. Pure Go 2D candidates to evaluate at that point: `cp` (a Chipmunk port), a Box2D port, and `resolv` for simple collision checks. Do nothing now beyond keeping position in the transform.

## 10. Editor

First version:

- Open a project directory
- Build, run, stop and restart the game
- Scene tree of entities
- Inspector for components and script fields, with live edits
- Add, rename, reparent and delete entities
- Attach components and scripts
- Save and load scenes
- Log and error panel

**[Proposed]** The game runs in its own window at first. Embedding its view inside the editor is a later problem.

### Protocol

Start with a small message set: handshake with protocol version, list entities, get entity, set field, create/delete/reparent entity, add/remove component, reload script, dump state, load state, pause/resume, and log/error events from the game. Bind to localhost only, and include it only in dev builds.

## 11. Suggested project layout

```
engine/            the library games import
  api/             the small surface scripts may use
  scene/           entities, components, serialization
  devserver/       editor connection (dev builds only)
  scripting/       Yaegi loader (dev) and compiled registration (release)
editor/            the Wails application
protocol/          message types shared by engine and editor
examples/          small sample games
```

A game project:

```
mygame/
  go.mod
  main.go
  scripts/
  scenes/
  assets/
```

## 12. Milestones

Each one ends with something that runs.

1. **Script spike.** A window with one sprite moved by a script. It reloads on save under Yaegi, and the same file compiles into a release build. This is the riskiest assumption, so do it first.
2. **Scene core.** Entities, components, transform, and a JSON round trip with tests.
3. **Editor spike.** A FluidUI window that launches the game, connects, shows the entity tree and edits a value live.
4. **Full change loop.** File watcher, both update paths, and state preserved across a restart.
5. **Usable editor.** Everything in section 10.
6. **Genre features.** Drag and drop, in-game UI, tweens, timers, sound, grid and pathfinding.
7. **Proof game.** A tiny deck builder tower defense: one map, a few cards, a few waves. Use it to find what the engine is missing.
8. **Release builds.** Linux and Windows binaries, tested on real machines.

## 13. Open questions for the owner

1. What are the engine and its Go module called?
2. Should the engine and editor live in one repository? One is assumed here.
3. Is it open source, and under which license?

## 14. Instructions for the development agent

- Start with milestone 1 only. Report what worked and what did not before moving on.
- Check current documentation for Wails, FluidUI, Yaegi and Ebitengine rather than relying on memory.
- If Yaegi cannot support the script design, stop and present options. Do not quietly switch approach.
- Prefer small packages, few dependencies and plain Go.
- Write tests for serialization, the protocol, and script behavior in both modes.
- Do not add features outside the current milestone.
