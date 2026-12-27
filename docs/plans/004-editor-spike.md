# 004: Editor spike (milestone 3)

**Goal:** `mise run editor` opens a window that launches the mover game, shows its entity tree, and changes `Speed` while the square is moving.

1. **Try the risky part first.** A throwaway FluidUI window with a tree and an inspector whose rows change with the selected entity. If FluidUI cannot do that well, stop and present options.
2. **Messages** in a new package, `protocol`. Typed Go structs sent with gob over TCP, one encoder and decoder per connection. The first message carries a version number. Game to editor: hello, the scene, the selected entity's values. Editor to game: select an entity, set a value, play, pause.
3. **Game side** in a new package, `engine/editorlink`. It connects if `GOMENG_EDITOR` holds an address. The game then starts paused: it draws, but scripts do not run. Messages are applied between frames. The selected entity's values go out 10 times a second, with script fields the scene file does not set. If the editor goes away, the game quits. Release builds contain none of this.
4. **Editor**, a new Go module in `editor/`.
   - `editor/session` has no UI. It builds the game, opens a port on `127.0.0.1`, launches the game, accepts one connection and closes the port to new ones. It holds the editor's copy of the scene.
   - `editor/ui` is the FluidUI window: tree on the left, inspector on the right, Play/Pause and a status line on top.
   - Each edit goes to both the scene copy and the running game. Bools, numbers, text and `Vec2` can be edited; lists and structs are only shown. Live updates do not overwrite a field while it is being typed in.
   - Build errors, version mismatches and crashes show in the status line, and the editor stays open.
5. **Tests and tasks.** Fast tests for messages, the game side without a window, and the session against a fake game. One slow test builds and connects to the real mover game. `mise run editor` is new, and the checks cover the editor module.

**Not included:** saving scenes, a Stop button, adding or deleting entities, a log panel, choosing a project, and reloading from the editor.

**The owner verifies:** `mise run check:full`, then `mise run editor`. Play: the square circles and its position updates. Change `Speed` and `Radius`: the movement changes right away. Pause and change the position: it jumps, and goes back on Play. Quit the game window: the editor stays open and says the game has stopped.

## Outcome

Built 2026-12-27. The owner moved on to milestone 4 without reporting problems.

- FluidUI does what the editor needs. One surprise: `BindValue` protects a text while it is typed in, but the next key starts over from the newest bound value. So `editor/ui` holds live values back itself while a field has focus.
- An edit counts on Enter or when leaving the field, not on every key, so half a number never reaches the game.
- Driven with real input events against the real game: select, play, change `Radius` while moving, pause, and kill the game. All worked.
