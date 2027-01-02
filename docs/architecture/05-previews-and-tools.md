# Previews, tools and thumbnails

## Previews

`script.RegisterPreview` has a function that makes what there is to see of an entry. `api.DataType.Preview` tells the editor which types have one.

- `previewer` in `engine/preview.go` runs a second, small `game` inside the real one, from `game.Update`, also while that is paused. There is one for each `ShowPreview.ID` that the editor asks for, all in `previews`. The last one that is no longer shown is kept, without running, for the next preview.
- Each has its own `Manager`, made by `Manager.Copy`, so that messages, scripts and timers of the two cannot meet. Interpreting the scripts takes about 0.6 s and 90 MB, so it happens beside the loop. The copy does not watch files: when the real game has new scripts, the previewer makes a new one. If that fails, the last one stays.
- Each start is a new `game` with the loaded images and fonts of the last one. Its scene is one entity with the script `api.PreviewScript`, which calls the function and has its handles. That script is in every `Host`, but not among its `Names`.
- `script.Preview` is a `Context` with `Show`, `Add`, `Handle`, `Around`, `Update` and `StartOver`. `Add` makes an entity with a script from code: `Game.Add` plans the entity, and `Host.given` keeps the script until `Create` asks for the one on that entity. `previewer` reads the handles from the script, and tells it where the user has dragged them.
- `noDisk` keeps nothing after the start, `game.alone` ignores wishes for other scenes and the end of the game, nothing calls `hear`, and `lookOf` takes only the `Theme`s from the global scene.
- Each `game` and `Manager` has its own logger. That of a preview is a `problemLog`, which keeps the first warning or error, and that is what the editor shows. A copied `Manager` does not mind messages that nobody handles.
- `PreviewPicture.First` is how far everything went at first, and `Now` how far it goes, both as a `scene.Extent`. `Extent.LookAll` makes the first view of it, in the game and in the editor. After that, the editor says with `Look` and `Eye` what it wants, as for the scene. `picture.take` draws both.
- `ShowPreview` always has all that the editor wants: the entry, the view, the speed, the handles and `Try`, an edit that is shown but not made. Another `Round` starts over. A script with `Update` sees a try in its next update; without one, the preview starts over but keeps its first view.
- In a pause, a drag still counts: `previewer` then steps by `moment`, because scripts are not updated with no time at all.
- A preview that plays sends 30 pictures a second, because the editor draws a whole window for each: `previewer.waits`. What the user does, such as a drag, is sent at once, and so is the last moment before a pause.
- The real game waits while a preview updates, so `Manager.Within` stops its scripts after `previewLimit`. All calls in one update share that time. The preview then stands still until other data is stored or the scripts change; a try in a drag does not start it again.
- `game.daylight` gives a preview in 3D a sun, if it has no `Light`.
- `Preview.Dark` puts black behind everything, in 2D and in 3D. The previewer tells `picture.black` and `game.dark`, and `surround` in `space.go` makes the sky black if nothing has `Surroundings`.
- `Preview.Version` goes up when the editor asks for another round, and `Preview.Data` when it changes data. The previewer starts over then.
- A preview made with `Show` does not start over for data, a try, a dragged handle or something remembered: the script gets `Changed`, and calls the function again. Its handles and its `step` are collected anew each time. `Repeats` says that this is possible, because nothing came from `Spawn`.
- `BenchmarkPreview` in `engine/preview_speed_test.go` measures one change of an entry whose preview shows 108 or 225 things, and how long each part of it takes: run it in both modes after a change here.
- `ShowPreview.Surface` says that a preview is on the surface of a workbench. There it may be empty, as long as nothing came from `Spawn`. It then shows the game's screen, so the user can put the first thing there.
- `Preview.Around` says how much there is to see at least. `previewer.extent` counts it, also before there is anything to see, and the preview does not start over while it is empty. When the size changes, the first view does too. In 3D it is only about how far things go to each side: the eye makes no room for the corners of a box of that size.

## Previews of scripts in a scene

A script with the method `Preview` shows in the open scene what it will make. `api.ScriptType.Preview` says which scripts have one.

- `scenery` in `engine/scenery.go` runs them, in one second `game` for all of them. It is there only while the editor is connected and does not play, and only if a script in the scene has a preview. `scriptCopy`, in `scriptcopy.go`, is what it has in common with a `previewer`.
- That game has a **stand-in** for each entity with such a script, and for those above it, with the same ID. `standIns` makes them. A script that has started has none, so in a pause one sees the game. Neither has one with a field that lacks something, which `lacks` says.
- `Manager.AttachPreview` makes a script of which only `Preview` runs: `Host.CreatePreview` gives its `instance` an `inScene`. What `Show` does is in `showing`, which previews of data use too.
- Nothing is asked in every update. `Apply`, `Load` and a change of the data set `scenery.stale`, and the next update compares the stand-ins with the last ones. If only fields are different, the scripts get those. Otherwise it starts over.
- After a change, the game has a few steps of `moment`, so that new things get their messages and look like themselves. Then it stands still.
- `order` and `arrange` take the entities of the scenery along with those of the scenes, so the real game draws them, with its own images and models. Nothing else knows them: they are not in `worlds`, so they are not saved, and no script finds them. Lights and cameras among them do not count.
- `game.makers` has the stand-in that each entity comes from. `At` returns that one's entity for a click.
- If anything goes wrong, nothing of it is shown, and `ScriptProblem` says why.

## Tools of a game

A **tool** is a function in the scripts that the editor shows as a panel, and as handles, lines and other marks in the scene or in a preview. `script.RegisterTool` keeps them by the type that they are for: a script, a type of data, or the type of a field. `api.DataType`, `api.ScriptType` and `api.Shape` list the tools of theirs.

- A tool is called anew each time, and keeps nothing. `api.ToolCall` has all it needs: the fields of the value, what its controls are set to, what is selected, the entities below its own, the handles of the preview, and what the user did. `Host.RunTool` calls it once to act, compares the value with what it was, and calls it once more to see what it looks like then. Both are in the `api.ToolAnswer`.
- `protocol.UseTool` asks the game, which only calculates. The session makes one step of the answer in `takeOverTool`, with edits like any others, so undo takes back all of it. During a drag it is only tried: the answer is shown in the running game or the preview, and not stored.
- An edit to several things in a scene is a `scene.Together`: if one part is refused, none is made.
- A tool that calls `Stroke` gets what the pointer draws where no handle is. The act is a `ToolStroke` with all places since the press, and with `GoesOn` until the button is up. Meanwhile it is only tried, always from the value before the press, and the marks are those of the call that acted. `Brush` is made with it. `ToolAct.From` and `To` are the names of the handles or spots at both ends.
- What is selected belongs to the editor: each `toolbox` has the names of handles and spots, so it is not in the data or in undo. `ToolCall.Selected` and `ShowPreview.Selected` tell the game. A name has no mode or panel in it, so all parts of a workbench share the selection, and it may be of something that is gone. A `ToolRow`, made by `Tool.Row`, is a row of a panel that selects a name: the editor does that by itself, and the next call has it. A tool can `Select` before it calls `Row`, so that there is always one selected. A drag of a selected handle says with `ToolAct.By` how far, and `Tool.handle` moves the others by that.
- A `Group` of a tool is a **section**. The IDs of the controls and marks made inside of it begin with its own, and that is all that says what belongs to it. `ToolControl.Folded` says that it starts folded. Which section is selected belongs to the editor, and the game does not know it.
- Only the game knows what is under the pointer in 3D. `Touch` asks it about points in a scene, and `TouchPreview` about points in a preview. `Touched` answers both, with places in the space of the entity or in the world of the preview. `game.surfaceIn` finds them for both, or else the ground. In a 2D preview the editor calculates them itself.
- A handle from `HandleOver` is a `gizmoOver`, which `gripped.followSurface` moves with the same question, one at a time. The answer can come after the button is up, and the drag is stored then. `TouchPreview.Through` leaves out what the user drags: `preview.Held` has what `Show` has shown by a name that is selected.
- `gripped.rounded` shortens the places. In 3D it takes the next step in the direction that the user looks in, because a place on the side of something is exactly between that and what is beside it.
- The pointer can mean several things on a surface. The first of these that fits counts: moving the view, a handle, a line, a stroke or a box, and then what the surface itself does. `gripped.draw` has the stroke, whose places `roundedPlaces` shortens, and `selectWith` the box, which there is only in a 2D workbench with modes. `workbench.dropGestures` ends one without storing it, for undo and new code.
- A tool that fails shows its error in the panel. The interpreter stops an endless loop after its usual limit, and one that waits after `toolLimit`.
- `script.RegisterWorkbench` has what a game adds to the workbench of a type, which `api.DataType.Workbench` describes. All its panels are one tool, run by one call, so that they agree: `api.ToolControl.Panel` says where a control goes, and the IDs of its controls and handles begin with that. `Tool.showPart` catches a panic, which becomes a `ToolProblem` in that panel, and the others go on. If it was the panel that the user did something in, nothing of that call counts.
- `api.WorkbenchType.Modes` are what the pointer can be for on the surface. The editor keeps which one is in use and sends it as `ToolCall.Mode`; only that one runs, before the panels. Its controls have no `Panel`, and `modesElement` puts them in a corner of the surface.
- The surface of a workbench has the preview of the type. Modes need one, so a workbench that has modes and no preview is reported as a problem.
- `script.Remember`, in `remember.go`, has what the editor keeps for the tools and the preview of a type. It comes with `ToolCall.Remembered` and `ShowPreview.Remembered`, and a tool that changes it says so in `ToolAnswer.Remembered`. The row for a field of it is a `ToolField` with a name in `Remembered`, and brings its own `Shape` and `Value`, because the types of data do not have it. `toolboxes.remember` in the editor keeps it for each window, by table. In a preview that has an `Update`, the pointer that `Remember` returned gets the new value before each step.
- Nothing in the engine or the editor knows any tool. `packages/trajectory` is made with what every game can use.

## Thumbnails

- `engine/thumbnail.go` draws a model or a template as it is in its file. Each one gets a `game` of its own from `bareGame`, without scripts, which is gone after the picture. So nothing of it can stay in the real game. It has the data and the global scene's themes of the real one.
- Its files come through `notedFiles`, which writes down what was asked for, also files that are not there. The editor gets that list with the picture.
- `closeUp` draws up to three times: what it sees in one picture tells how to fit the next.
- The answer has no pixels if there is nothing to see. While the game plays, the question waits.
- `thumbnails` in the editor's `thumbnails.go` asks for one at a time, when a card is first painted. It makes those of images itself. A thumbnail remembers when the files it used were written, and `View.Changed` tells when they are now. One from the game is also made again when the sheets change.

Previous: [Values and data](04-values-and-data.md) | Next: [Scenes and templates](06-scenes.md)
