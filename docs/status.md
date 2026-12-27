# Status

**Now:** milestone 7. The four proof games are built and merged, and wait for the owner to play them, see [plan 015](plans/015-proof-games.md). [Plan 016](plans/016-units-groups-and-packages.md) builds the first part of [what they were missing](plans/015-findings/README.md): units, input before updates, groups, tests in a game's own folder, and the package `collision`. It is built and waits for the owner's review.

[Plan 017](plans/017-menus-with-the-keyboard.md) adds windows that take the input, and menus with the keyboard. It is built too, and waits for the owner's review.

[Plan 018](plans/018-bars-cameras-and-small-gaps.md) lets scripts size panels, change the music, see what the camera shows, convert positions and cancel timers, and adds the package `camera`. It is built as well, and waits for the owner's review.

[Plan 019](plans/019-an-open-api.md) opens the API to scripts: any component, the family of an entity, and the raw mouse. It came from a [comparison with other engines](reports/engine-comparison.md), and waits for the owner's review too.

**Next:** plan 020, sound. Then milestone 8.

Milestone 6, genre features, had five parts with a plan each:

1. Scripts control the scene: create and remove entities, talk to each other, switch scenes. Done, see [plan 010](plans/010-scripts-control-the-scene.md).
2. See and touch: text, a camera, draw order, and clicking, hovering and dragging in the game. Done, see [plan 011](plans/011-see-and-touch.md).
3. Pixel art and in-game UI: buttons, panels and menus. Done, see [plan 012](plans/012-pixel-art-and-ui.md).
4. Time and sound: timers, animations, game speed and pause, sound effects and music. Done, see [plan 013](plans/013-time-and-sound.md).
5. Maps and saving: a grid, pathfinding, animated sprites and save games. Done, see [plan 014](plans/014-maps-and-saving.md).

**Wanted later in the scene panel:** zooming, handles for rotating and scaling, snapping to a grid, and an image picker. For tile maps: filling an area, and borders that choose their tiles.

## Milestones

- [x] 1. Script spike
- [x] 2. Scene core
- [x] 3. Editor spike
- [x] 4. Full change loop
- [x] 5. Usable editor
- [x] 6. Genre features
- [ ] 7. Proof games
- [ ] 8. Release builds

## Known problems and limits

- There is no gamepad or touch input. An `Area` hears only of the left mouse button.
- Scripts cannot add or remove components while a game runs, or change an entity's parent. See plan 019 for why.
- Scripts cannot read typed text, only keys.
- An `Area` is a rectangle. `touched` in `visual.go` is the place for other shapes.
- Something that moves away from under the pointer when it is pointed at comes back at once, again and again. In `cards`, a card rises only until its lower edge is at the edge of the screen.
- A color is typed as text, and so are the alignment, the direction of a `Stack` and the side of an `Anchor`. The inspector has no picker for them. A wrong word is refused, with the ones that are allowed.
- A camera's rotation does not count.
- The editor's scene does not know what the layout does. An entity that is moved out of a `Stack` in the list goes to its stored position, which may be somewhere else.
- An animation jumps to its end when scripts reload or the game is rebuilt. Something that should go on for ever is best started by a timer.
- Fading an entity whose children lie on top of it lets the entity show through them, because each is faded by itself.
- Saving makes the animations that are running jump to their end. `cards` therefore waits a second before it saves.
- A saved game keeps its scenes as they were. After a change to a scene, old saves still have the old one.
- Tile groups belong to one map. Two maps with the same sheet each have their own.
- A game that runs in the editor saves to the same place as outside of it.
- Sound is tried on macOS only. On Linux it needs PulseAudio or ALSA when the game runs, but nothing extra to build it.
- A `Theme` in the global scene has nothing to show it while that scene is open, because it then runs alone.
- While the global scene is open in the editor, it runs alone.
- While no `Window` is open, the scripts of hidden windows get key presses too. They have to look at `ctx.Hidden()`.
- `Find`, `Group`, `Child` and `Entity` look through all entities, so scripts should not call them hundreds of times in one update.
- `mise run check:full` takes about 50 s, because each game's tests are a program of their own and run side by side.
- A test cannot run a game with two different `Config`s: the tests of a game share its loaded scripts.
- In `climb`, the title of a level covers the first sign for two seconds.
- Nothing stops a template from getting a second entity at the top. Then `Spawn` fails, and the log says why.
- An endless loop in a script hangs a release build. Only the interpreter can stop one.
- New defaults for exported fields do not show after a reload, because live values are kept.
- Yaegi v2.0.1 loses changes made in place to a slice inside a compiled struct (`sort.Slice(v.Fields, ...)` on an `api.Value`). Scripts' own types are fine. Keep slices out of the structs scripts get from `engine/api`, or check this first.
- A reload takes about 0.5 s, mostly loading and type-checking.
- A game must run from its own directory, in release builds too: scenes and images are read from disk, not from the binary. Decide how to ship them by milestone 8.
- Changes a script makes to its own fields are not in the editor's scene. That is on purpose: only edits are.
- Edits made while the game is stopped are checked only when it runs again. If one is bad, the game does not start, and the editor says why.
- After compiled code changes, it takes about 3 s until the new game runs: noticing the save, building, linking and loading the scripts. The old game runs meanwhile.
- When a new game takes over, the old one goes on for a moment after its state was saved, so things can jump back a few frames.
- An entity whose parent is both rotated and stretched can be skewed, which a `Transform` cannot store. Moving it to another parent then changes its shape a little.
- What the game writes to its error output counts as a warning in the log. That includes the built-in `println` and remarks by macOS.
- With unsaved edits, ending the editor with a signal (`kill`) also asks first, so it does not stop until someone answers.
- Undoing the removal of an entity or script starts its script over, because its state is gone.
- Held keys repeat after 400 ms and then 30 times a second, whatever the OS is set to. That is fixed in FluidUI (`internal/fluidui/stage/timing.go`, also in the 3.3.0 nightly of 2026-12-26). The owner does not want to patch the library; look again when Wails is updated.
- A double click in a text field selects all of it; in a native field it selects a word. That is FluidUI too. The keyboard shortcuts for moving, selecting, deleting and undoing work like native ones.
- The scene panel shows as much as fits on the game's screen, also when it is panned. It cannot zoom out.
- Each press of an arrow key in the scene panel is an undo step of its own.
- Showing and hiding the game's window, and the scene panel, are tried on macOS only.
- FluidUI has no font to measure without a window, so tests of `editor/ui` use the keyboard, not the mouse.
