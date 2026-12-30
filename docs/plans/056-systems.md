# Plan 056: Systems and components from packages

**Goal:** a Go package can bring its own components and a system that gives them a meaning. The context, the engine and the editor do not have to know it. A small `physics2d` is the first.

**Status:** signed off, except for `physics2d`: how physics engines and their APIs work is looked into first, also whether to build on an existing library. The owner sees that API before it is built. A trial in a copy and a review came before this plan. Plan 057 is sound, on top of this.

## Words

| Word | What it is |
|---|---|
| Component | Facts about an entity. It does nothing by itself. |
| System | Gives components a meaning, for all entities at once. One for each running game. It knows nothing of this particular game. |
| Script | What one thing does, and the rules of this game: score, gold, waves. |
| Package | Go code. It can have a system, components, both, or only functions that calculate. |

## What it looks like

```go
// scripts/scripts.go: what this game loads
func Host() *script.Host {
	return script.NewHost(physics2d.New(physics2d.Settings{Gravity: 900}))
}

// the bird
physics2d.Push(ctx, script.Vec2{Y: -300})
```

```go
// the package
func init() {
	script.RegisterComponent(func() Body { return Body{Weight: 1} }) // physics2d.Body in files and in the editor
	script.Compile(New, Push, Body{}, Settings{})                    // stays compiled in dev builds
}

func (w *World) AfterScripts(game script.Game, dt float64) {
	for e, b := range script.Each[Body](game) { ... }
}

func Push(on script.Subject, by script.Vec2) { script.Loaded[*World](on).push(on.ID(), by) }
```

## Systems

- The list in `Host` is all that runs, in that order. Using a system that is not in it stops the script with a message that says what to add.
- Systems and components are found by their Go type.
- `AfterScripts` runs after the scripts, in the time of the game, as often as they do. Other moments come when a system needs them.
- `SaveState` and `LoadState` are optional, as for scripts. Every reload of scripts makes the systems again and gives them back what they saved. They are made before anything old is thrown away, so a list that fails leaves the running game as it is.
- `Subject` is the context or any entity: its ID, and one way to the game. That is all a package needs from the context.
- `Game` has the entities, the components, the other systems and messages. What the engine has for one subject, such as sound, is a small interface that a package asks for. Scripts do not see those.
- Previews and tests have systems of their own.
- Finding components is a plain scan. There is no index until a game needs one.

## Components

- A component of a package has fields like those of the engine's own: no slices or maps. Limits are said where it is registered, and the engine and the editor both use them.
- The game sends the editor its components, with fields, limits and starting values. The editor has one catalogue of the engine's and the game's, and everything asks that.
- A new component gets all its starting values, so that the first change can be undone.
- Files that fields name are checked for every component in the same way.
- If the package is gone, the component stays in the file, and the editor says so. If the game has not run or does not build, only the fields in the file are shown, and nothing from packages can be added.

## Compiled packages

- A package that calls `script.Compile` is compiled in dev builds, also when it is in the game's own folder. The editor builds the game again when it changes. Everything else a script imports reloads live, as today.
- Two packages with the same name and the same component give a clear error.

## physics2d

A first idea, until the research is in. Small on purpose: `Body`, `Collider` as a box, gravity, landing on what does not move, `Push`, a `Landed` message. The example `bird` falls and flaps. Slopes, circles, bounce and stacks are a plan of their own.

## Decisions

- **No common interface for physics, sound or the like.** Each package has the API that suits it. A game that wants to swap one defines its own small interface. (Owner)
- **Settings of a system are a plain struct, and functions of its package change them.** Gomeng has no settings system and the editor no page for one. What the maker chooses is in `Host` or the game's data, what the player chooses is kept with `Store`. (Owner)
- To change more than the settings of a package, copy it. Improvements to the original then do not come along.
- Limits of components are sent to the editor, instead of being only in `engine/scene`.
- Systems are always compiled for now. Interpreted, 500 bodies took twice as long as a frame.

## Steps

1. Systems: the list, updates, saving, reloading, previews, `Compile`, also for a package in the game's folder.
2. Components from packages in the engine, scene files and saved games.
3. The editor's catalogue: adding, changing, undo, limits, a missing package.
4. After the owner has seen its API: `physics2d` and `bird`, guide, architecture and decisions.

Until then a small system in the tests stands in for physics. Each step is tested with compiled and interpreted scripts, and with two games in one program.

## Outcome

Steps 1 to 3 are built, with these differences and choices:

- **`New` of a package returns a `script.Loader`**, made with `script.NewLoader`. A list of the systems themselves would share them between previews, tests and games.
- **Limits are tags on the fields**, such as `above:"0"`, and not arguments of the registration. The engine's own components have them too, so they are said in one place.
- **Messages of a system** arrive in the next update, because it runs after the scripts.
- **What a package names and is not there** counts as for the engine's own: a missing sound or font is an error, and a missing image, model, sheet, template or scene a warning.
- **A package that both the scripts and a compiled package import** exists twice in a dev build, with variables of its own in each. Types of such a package cannot go between the two, and the message says so.
- **While the code of a game has never built,** the editor cannot open its scenes at all, as before. Only between opening a scene and hearing of the types does it show just the fields in the file. What the user changed by then stays.
- **`scene.Register` is gone.** A `scene.Catalogue` is passed in instead.

## How to try it

1. `mise run editor bird`: play, and flap.
2. Change `Gravity` in `scripts.go` while it runs. The bird keeps its speed.
3. Add `physics2d.Body` to a new entity, change its weight, and undo both.
4. Take `physics2d` out of the list, and read the message.
