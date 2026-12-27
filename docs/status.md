# Status

**Now:** projects, scenes and logs in the editor, the last part of milestone 5, are built and wait for the owner's review. See [plan 008](plans/008-projects-scenes-and-logs.md).

**Next:** editing scenes visually, proposed as plan 009, starting with a prototype. See below. Then milestone 6, genre features, which needs a plan first. Switching scenes from a script and creating entities while playing come early there, because most other features need them.

## Wanted: editing scenes visually

The owner wants to see the scene inside the editor's window, click an entity to select it and drag it to move it. Typing positions stays possible.

- **Preferred direction:** Ebitengine does all the drawing, so there is one renderer. The game draws to an offscreen image, copies it out with `ReadPixels` and sends it to the editor, which shows it in a panel. Clicks and drags go to the game, which works out what was hit. The editor then makes a normal `scene.Edit`. The game draws outlines, handles and a grid, in dev builds only.
- **Fallback:** clicking and dragging in the game's own window.
- **Ruled out:** painting the scene with FluidUI (a second renderer), sharing the picture on the graphics card (probably needs library patches), and running Ebitengine inside the editor (both want the main loop, and a crash would take the editor down).
- **Found in the libraries, not tried yet:** FluidUI's `NewEmbeddedSurface` is made for showing another renderer and passes on pointer and keys. Its `Bitmap` cannot change, so every frame needs a new one. Ebitengine has `SetWindowVisible(false)`, and `ReadPixels` works only inside its loop, so the windowless mode cannot draw.
- **To measure:** how long `ReadPixels` holds up the game, whether the panel is smooth, and what high-resolution screens cost. An estimate: 800×600 is about 2 MB a frame, or 115 MB/s at 60 frames a second, and four times that at 2x.
- **For later:** snapping to a grid, a tilemap component with a tile painter, and an image picker.

## Milestones

- [x] 1. Script spike
- [x] 2. Scene core
- [x] 3. Editor spike
- [x] 4. Full change loop
- [ ] 5. Usable editor
- [ ] 6. Genre features
- [ ] 7. Proof game
- [ ] 8. Release builds

## Known problems and limits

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
- FluidUI has no font to measure without a window, so tests of `editor/ui` use the keyboard, not the mouse.
