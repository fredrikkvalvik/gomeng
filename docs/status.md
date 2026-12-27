# Status

**Now:** milestone 2 (scene core) is built and waiting for the owner's review. See [plan 003](plans/003-scene-core.md).

**Next:** milestone 3 (editor spike). It needs a plan first.

## Milestones

- [x] 1. Script spike
- [ ] 2. Scene core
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
- Changes a script makes to its own fields are not in what `Scene.Save` writes. The editor will need a way to get them.
