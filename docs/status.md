# Status

**Now:** milestone 4 (full change loop) is being built. See [plan 005](plans/005-full-change-loop.md).

**Next:** milestone 5 (usable editor). It needs a plan first.

## Milestones

- [x] 1. Script spike
- [x] 2. Scene core
- [x] 3. Editor spike
- [ ] 4. Full change loop
- [ ] 5. Usable editor
- [ ] 6. Genre features
- [ ] 7. Proof game
- [ ] 8. Release builds

## Owner's feedback to act on

For milestone 5, unless the owner says sooner:

- **The editor looks bad, with far too much air.** It should be compact, like other editors: small rows, tight spacing.
- **Text fields do not behave like native ones.** Holding backspace ignores the key repeat speed set in the OS. Check the other habits too: repeat delay, word and line movement, selection, undo, Tab and Escape. Find out whether FluidUI can do this or needs a fix.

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
