# The session of the editor

## Projects and games

- `session.Workspace` has the open project and remembers the recent ones, in the folder for state of `settings.Folders`. `Open` checks that a folder is a game before it closes the last one.
- `session.Session` lives as long as a project is open, and a `game` as long as one process. `Session.run` is the only goroutine that starts and replaces games: it builds, launches, and waits for changed code, the end of the game or Run.
- To replace a game, the session launches the new one, gets the old one's state with `Save`, sends it in `Begin`, and ends the old one when the new one is `Ready`. Edits made in between are sent to the new one afterwards. If any step fails, the old game stays.
- Every change calls `changed` with a complete `View`, one at a time and in order.
- The session's scene is the one in the scene file, plus the user's edits. `View.Selected` is the game's live state, or comes from the session's scene when there is none. A state from before an edit that adds or removes components is ignored, so that no edit lands on the wrong one.
- Four times a second, the session compares the files with what it last read or wrote. A changed file is loaded if its document has no unsaved edits. Otherwise the view says so.
- Entities from `Others` are in the `View` with `Running` set. The window shows them dimmed and read-only; `treeNodes` groups them by scene, and those that scripts have made by name.
- `pictures.go` passes on the pictures and the answers to `Pick`. They do not go through `View`, which would be too slow for 60 a second.
- `workspace.go`: `Create` makes a new game but does not open it. The workspace remembers where it went, for the next one.
- `export.go`: `Export` takes the files as they are on disk, so the window asks about unsaved edits first. `Close` waits for it.
- `ShowEntry` is kept, like `ShowPictures`, and sent to every new game.
- `Preview` makes an edit in the running game only. Dragging uses it, and ends with an `Edit`, so a drag is one step in the history.
- If the game cannot load a scene, it is `behind`: it still has the last one. Then every edit makes it load the whole scene again, so that an edit can repair it.
- `builds.go`: where the binaries of games go, in the user's cache directory. Each editor has a folder there with the ID of its process, and removes those of editors that no longer run. `Cache.Clear`, for the button in the settings, also removes everything else in `gomeng` there, but not what the editor remembers, which Windows has in the same folder.
- `log.go`: a `Log` keeps the latest 1,000 lines and lives as long as the editor. What the game logs with `slog` comes as `protocol.Log` messages, with the script and entity. Everything else it prints, and Go's report of a crash, is read from its output. Both go to the terminal too.

## Settings and folders

These are in `editor/settings`, which does not know the session. The session and the window both use it.

- `setting.go` has what a feature declares its settings with, next to its own code: `New`, or `NewFamily` for one that there is for each name that a game or a person chooses, with a `*` in its own name. Each says its start value, its meaning and the `Files` that it may be in. What not every setting has is an `Option`, such as `Between`. A new setting also gets its place in a `List`: those of the session are in `session.Settings`, and those of the window in `AllSettings` in `editor/ui/allsettings.go`, which joins the lists of all packages. The session exports only the list of what it alone may change, so that the window cannot do that without the game hearing of it. `List.Check` in `list.go` holds the rules for names and start values, and tests in `allsettings_test.go` run it and find a declaration that is in no list.
- `keeping.go`: `Settings.Keep` writes choices, made with `To`, in the local file: all of them or none, and only what differs from the files before it. `Settings.Share` writes them in the file of the project instead, returns an error, and takes them out of the local file. `Unset` takes a setting out of the file. Files in `.gomeng` are written anew, but one with a mistake is never replaced, and what is not declared stays in it.
- `reading.go` reads the files. They are `places`, and a later one wins: `config.toml` of the user, `.gomeng/editor.toml` of the game, and `editor.local.toml` next to it. `readPlace` is the only way that values get out of a file. It leaves out what is not declared, does not fit or is in the wrong file, and `Problems` returns that for the log and for `gomeng config`. `session.CodeCommand`, the command that opens code, may only be in the user's own file, because whoever makes a game must not choose what runs on the computers of others. `TestAGameCannotChooseTheCodeCommand` holds that, for its old name too.
- `ownfile.go`: `Settings.KeepInEveryGame` writes choices in `config.toml`. People write that by hand, so `setLine` changes only the line of each setting. It reads the result, and refuses if anything else has changed. It cannot write a setting that is in a table.
- `oldnames.go`: `oldNames` has what settings were called before. They get their new names as soon as a file is read, so nothing else knows the old ones, except that `ownfile.go` looks for the line with one. A file gets the new names when the editor writes it.
- `settings.go` has `Settings`, which is where the files for one game are. `names.go` of the session declares what scenes and templates are listed under, and `Session.readNames` notices when another program has changed that.
- `folders.go`: `UserFolders` returns the folders of the user for settings and for state, by the rules of each system, and the first time copies what older versions had elsewhere. The sign for that is that `recent` is missing. Its caller gives it the setting for the command that opens code, which is one of those things. What the editor remembers, such as `RecentGames`, is read and written here too; what that means is up to the `Workspace`. `session.EditConfig` opens `config.toml`, because commands that open code are in `code.go` of the session.

Previous: [The editor connection](15-editor-connection.md) | Next: [Documents, undo and uses in the editor](17-editor-documents.md)
