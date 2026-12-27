# Status

**Now:** milestone 3 (editor spike) is built and waits for the owner to test it. See [plan 004](plans/004-editor-spike.md).

**Next:** milestone 4 (full change loop). It needs a plan first.

## Milestones

- [x] 1. Script spike
- [x] 2. Scene core
- [ ] 3. Editor spike
- [ ] 4. Full change loop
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
- The game checks more than the editor does. If it refuses an edit (an image that does not exist, a script value that does not fit), it logs a warning, but the editor's copy has the edit. Settle this before scenes can be saved, in milestone 5.
- Once the game has stopped, the editor has to be restarted to run it again.
- FluidUI has no font to measure without a window, so tests of `editor/ui` use the keyboard, not the mouse.
