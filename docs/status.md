# Status

**Now:** milestone 1 (script spike) is done. See [plan 001](plans/001-milestone-1.md).

**Next:** milestone 2 (scene core). It needs a plan first.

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
- A reload takes about 0.5 s, mostly loading and type-checking.
- `mise run check:full` takes over 20 s, mostly in `TestReloadMemory`.
- `engine.Entity` is a stand-in until milestone 2.

## Open questions

- `api.Field` carries values as JSON text. Gob cannot replace it directly, because the editor does not have the Go types that scripts define. Decide in the milestone 3 plan; a small self-describing value type is one option.
- The brief proposes JSON for scene files, which should stay readable in git. Decide the format in the milestone 2 plan.
