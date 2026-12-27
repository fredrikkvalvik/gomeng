# Status

**Now:** milestone 4 (full change loop) is built and waits for the owner to test it. See [plan 005](plans/005-full-change-loop.md).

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
- Edits made while the game is stopped are checked only when it runs again. If one is bad, the game does not start, and the editor says why.
- After compiled code changes, it takes about 3 s until the new game runs: noticing the save, building, linking and loading the scripts. The old game runs meanwhile.
- When a new game takes over, the old one goes on for a moment after its state was saved, so things can jump back a few frames.
- Once the editor has its copy of the scene, changes to the scene file on disk do not reach it until the editor is restarted.
- FluidUI has no font to measure without a window, so tests of `editor/ui` use the keyboard, not the mouse.
