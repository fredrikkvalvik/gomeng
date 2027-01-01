# The editor connection

1. The editor listens on `127.0.0.1` and launches the game with the address in `GOMENG_EDITOR`. The game connects, sends `Hello`, with the protocol version, and waits. The editor reads the settings and the scene itself. `Begin` has the `scene.GameState` to start from. The game answers `Ready` and runs.
2. A game with an editor starts paused, unless `Begin` says that the one it replaces was playing. Paused, it draws and reloads scripts, but does not run them.
3. `Link.Update` runs at the start of each tick, so edits never land in the middle of a frame. Network work happens in goroutines beside the loop.
4. `Change` has a `scene.Edit`, which the editor has made in its own scene already. `game.Apply` makes it in the running one, passes a changed field on to its script, loads new images, and starts and removes scripts so that they match the scene. If that fails, the game sends `Refused`, and the editor takes the edit back.
5. The game sends the selected entity's `EntityState`, with script fields read from the script itself: when it has changed, at most ten times a second, and once more after each message from the editor, which can have dropped the last one. While the editor stands still, changes wait.
6. `Scripts` has the names of the scripts and says what is wrong with them, each time that changes.
7. `Others` lists the entities that run but are not in the editor's scene, and names the current scene if it is another one. It is sent when that changes, at most ten times a second.
8. `Log` has what the game logs. `editorlink` makes its `logHandler` the default for `slog`, and sends at once, so that the last messages before a crash arrive.
9. `Show` asks for a `Picture` of any part of the scene at any size, see below. `Measure` asks how large the scene is, and `Measured` has its `scene.Extent`.
10. `Pick` asks what is at a point on the game's screen, and `Picked` answers with a `Placement`: where the entity is on that screen, where its parent is, and what it covers. That is all the editor needs to drag it.
11. `ShowPreview` asks for pictures of an entry of data by itself, and `PreviewPicture` has one, or says why there is none. Each window of the editor has a preview with an ID of its own. The scene needs none, because only the main window shows it. See [Previews](05-previews-and-tools.md#previews).
12. `DrawThumbnail` asks for a small picture of a model or a template, and `Thumbnail` has it. See [Thumbnails](05-previews-and-tools.md#thumbnails).
13. `UseTool` lets a tool of the game act, and `ToolUsed` has its answer. `Touch` and `Touched` are about places under the pointer. See [Tools of a game](05-previews-and-tools.md#tools-of-a-game).
14. When the connection is lost, the game quits.

`editedGame` in `window.go` runs a game that has an editor. Its window shows only while it plays, and closing it pauses the game and sends `Paused`. The window takes the focus when it shows, except in a game that replaced one that was playing: the user has just saved a file in another program. That one floats for a moment to get in front.

## Pictures

- `editedGame.sendPicture` draws the scene into an image of its own, at the size of the panel, whatever the game's resolution is.
- A picture is sent when the last one may be wrong: after every message from the editor, after new scripts or images, and after every tick while the game plays, unless the scene stands still. `Link.WantsPicture` decides.
- `StandStill` says if what the editor shows stands still. The scene then sends no pictures of what only moves, and `WantsPreviews` gives every preview the speed 0, as its pause button does. `shared.followFocus` in the editor decides: when no window of the editor has the focus, unless the user has chosen `update-unfocused`. `Run` in `editor/ui/window.go` asks all windows at each event about the focus, so going from one to another changes nothing. The session tells each new version of the game.
- The game never waits for the editor. There are two buffers for pixels, and without a free one the picture is left out.
- While pictures follow each other closely, they have at most `movingPixels`. When the scene has been still for `stillTime`, one of the full size follows.
- `protocol.Conn` writes the pixels right after the gob message, as they are. That is four times as fast as gob for a 4K picture.
- `Show.Look` says which part of the scene the editor wants: the point in the middle, and how many pixels of the picture one pixel of the game's screen has. `picture.draw` in `picture.go` draws any part at any scale, for the scene and for previews. `Picture.Corner` and `Picture.Scale` say what was drawn, and the panel uses those for the mouse, so both always fit what the user sees.
- `Show.Eye` is the editor's own camera in 3D. With one, `game.drawFor` draws only the 3D world, without fog, and a grid. `Picture.Eye` returns it, as `Corner` does.
- `Picture.Scene` and `Picture.World` are the matrices from the scene and from the 3D world to the game's screen. With them, the editor finds the place that the pointer is at. `Matrix3D.On` gives it for a plane, such as the ground.
- For a 3D entity, `Placement.Outline` has the lines around it, made by `game.Outline`. The editor only draws them.
- Each picture has the `Placement` of the selected entity, so the outline always fits the picture.

With `GOMENG_WINDOWLESS` set, a game with an editor runs its loop without a window and draws nothing. The slow test of `editor/session` uses that, so it cannot catch faults in drawing or in showing and hiding the window.

Previous: [In-game UI and input](14-ui-and-input.md) | Next: [The session of the editor](16-editor-session.md)
