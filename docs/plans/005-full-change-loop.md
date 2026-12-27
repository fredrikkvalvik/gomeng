# 005: Full change loop (milestone 4)

**Goal:** change anything while the editor is open, and the game carries on from where it was. The game can also be stopped, which brings the scene back.

1. **Rebuild a running scene.** The engine can remove running scripts and build a scene again from its data, with or without running state: every entity's current values, and each script's `api.Snapshot`. Stop, restarts and later level switching share this.
2. **Stop and Run.** Stop goes back to the scene as edited, paused. Run starts the game again after it has closed or crashed, from the editor's copy of the scene.
3. **Script changes.** The game keeps watching its own scripts and tells the editor how each reload went. Compiler errors and script crashes show in the editor, and clear after a good reload.
4. **Compiled code changes.** The editor watches the game's other Go files, and the engine's when it is a local copy. It builds the new version while the old one keeps running, then moves the running state over, with Play or Pause. If anything fails, the old game carries on. The new window opens in the same place without taking focus.
5. **Refused edits.** An edit the game refuses is undone in the editor, and the reason is shown.
6. **Tests.** Fast: scene rebuild and state round trip in both modes; the session against a fake game for Stop, Run, failed builds, restarts and refused edits. Slow: one that changes compiled code in a temporary copy of the game and checks that the state survives.

**Not included:** saving scenes, a log panel, reloading images or scene files changed on disk, and letting scripts restart, switch scenes or pause.

**The owner verifies:**

1. Play, then Stop: the square goes back to its start, and an edited `Radius` stays.
2. While playing, change the movement in `mover.go`: it updates. Break it: the error shows in the editor, and the square keeps moving.
3. While playing, change `Title` in `examples/mover/main.go`: the game restarts with the new title, and the square carries on from the same place.
4. Break `main.go`: the error shows, and the old game keeps running.
5. Close the game and click Run.
6. Set the sprite's image to a file that does not exist: the old path comes back, with a reason.

## Outcome

Built 2026-12-27. The owner changed the direction of the rotation while the game ran: "works like a charm!"

- The new game starts beside the old one and waits. Only when it is ready does it get the state and open its window, so a new version that crashes on start does not cost the running game.
- Tested with real input events against a copy of the game: replaced while playing, broken and fixed, a refused edit, Stop, a killed game and Run. Replacing took about 3 s.
- Enter now leaves the text field. Otherwise it would go on showing an edit the game refused.
- While building, the owner said that the editor looks bad and that text fields do not feel native. That is written down in `docs/status.md` for milestone 5.
