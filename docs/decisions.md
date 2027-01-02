# Decisions

Choices made after [the brief](brief.md). Where they differ, this file wins.

| Decision | Why |
|---|---|
| The engine is called Gomeng; engine and editor share one repository. | Owner's choice. |
| Scripts run on Yaegi v2, pinned. | It uses Go's own type checker, so dev and release agree. It is experimental; we fix things as they come up. Only `engine/scripting` may import it. |
| Yaegi finds packages with `go list`, not with its default loader. | The default loader looks only in the game's module and its `vendor` folder, so a game in a module of its own does not find the engine. The price is about 0.65 s and 90 MB per load, nearly all of it for the standard library, against about 5 MB. Only dev builds pay it. |
| `script.Host` owns script instances and is the same source in both modes. | Only plain data and `Context` cross into the interpreter, so optional interfaces and reflection work normally. |
| A game's scripts are in the package `scripts`, one per file, and in packages below it that it imports. All are reloaded together. | Scripts can share code, and a large game can be split by subject, such as enemies and towers. |
| A script names itself with `ScriptName()`. | The name in a scene survives renaming the Go type. |
| Exported fields survive a reload. Other state survives through `SaveState`/`LoadState`, usually with gob. | Gob skips unexported fields, so private state goes in a struct with exported fields. |
| `Start` is not called again after a reload. | It would reset the entity. |
| Scripts talk through messages, which are Go types of the game's own. A script lists the methods that take them in `Handlers`, and the argument's type says which. | Owner's choice, after Laravel's events for Go. Scripts need not know each other, and one search finds everyone who sends or handles a message. |
| Messages are delivered after all scripts have updated. | Nothing changes halfway through an update. |
| Messages stay inside `script.Host`. | They never cross between interpreted and compiled code, so they can be of any type. |
| Interpreted code may use generics, where the brief says to avoid them. | They work the same in both modes, and `TestGenerics` keeps an eye on it. |
| Entities come and go, and scenes switch, at the end of an update. | A script never sees the scene change halfway through, and what is being removed can still be used by everyone. |
| `Spawn` and `Destroy` are only the basics: a game decides when to remove something. There is no pooling. | Making a script takes microseconds. If it ever matters, reuse can go behind `Spawn`. |
| Templates are scene files of their own, with one entity at the top. | They can be used in every scene, and edited like one. |
| A template placed in a scene will stay linked to it: a change to the template changes every placed one. | The owner's choice. Sizes, models and scripts are then changed in one place. |
| A value follows the template until it is set on the placed one, also if it is set to the same value. Position and rotation never follow. | One rule for every value, and what the user typed is never lost. |
| A placed template cannot get, lose or reorder parts or components. | The file stays small and a change to the template always fits. **Unlink** is there for the rest. |
| Links are filled in when a file is read, not while playing. | The engine, scripts and saved games need to know nothing about them. |
| State that outlives a scene lives in scripts of a global scene, which change it when they hear a message. | Owner's idea: the state changes in one place, and other scripts cannot write to it. |
| Entities that only the running game has cannot be edited. | They are in no file, so an edit would be lost. |
| One walk from the topmost entity down decides who gets what the mouse does, in the order things are drawn. An `Area` takes it, and hides it from what is behind. | Owner's idea: a click in a window must never reach something hidden behind it. Scripts cannot get this wrong, because they only hear about it. |
| An entity needs an `Area` to react to the mouse. | The editor shows what is clickable, and text on a card is not in the way. |
| The engine moves nothing in a drag; scripts do. | A card, a map and a slider all follow the pointer differently. |
| Positions in messages about the mouse are relative to the parent. | They mean the same as the entity's own position, so a script need not know about the camera or its parent. |
| What stays on the screen has a `Fixed` component, instead of being in another scene or a UI layer. | It is one mechanism, for one card as for a whole menu, and works with parents. |
| Layers are whole numbers that add up along the parents. | Raising a card raises what is on it. |
| The window is drawn at the display's resolution, and positions stay in the game's own pixels. | Text is sharp, and scripts work the same on every display. |
| What a game looks like is several separate choices: `Filter`, `SmallScreen`, `WholeSteps` and the font. A single `PixelArt` setting was tried and removed. | It decided too much at once. The owner wants art with hard pixels that moves smoothly, and Godot and Unity separate these choices too. |
| `Crisp` on the full resolution is the default. | It is the look the owner chose from three. The strict look of old games is `SmallScreen` with `WholeSteps`. |
| The pixel font is misc-fixed in 8 and 10 pixels. | It is in the public domain and has æ, ø and å. |
| In-game UI is retained: panels and buttons are entities in the scene. | The editor can show and change them, and they work with layers, parents, templates and messages. |
| Layout writes to the ordinary position, and only runs when something has changed. | Everything else works without knowing about layout. Laying out too often is a known cause of slow UI. |
| `Pressed` goes up to the closest parent that handles it. Other messages about the mouse do not. | One script can handle a whole menu. |
| A `Theme` counts for what is below it, or for the whole game in the global scene. | One place to change the look, with exceptions where they are needed. |
| `Hidden` is in the transform. | Like the layer, every entity has it and it counts for the children. |
| UI has no sliders, text input or scrolling lists yet. | Owner's choice: wait until a game needs them. |
| A failing script is skipped until the next reload. | One bad script must not stop the game or flood the log. |
| A mistake in code stops the script. A mistake in data, or a failure of the computer, is logged, and the game goes on. | One rule for all packages. |
| The game watches its own scripts by polling, also when an editor is open. The editor watches only compiled code. | The same mechanism works with and without the editor, so a second one would only add code. |
| mise provides the tools and runs the tasks. | Owner's choice. One pinned set of versions and one place for commands. |
| Tests use testify's `require` and `assert`, without suites or mocks. | Owner's choice. |
| Slow tests skip under `go test -short`; everyday checks run only fast ones. | The full sweep is for milestones, refactors and changes to script loading. |
| Work goes plan, sign-off, build, review, and `docs/` is updated at each step. | Owner's choice. The docs are the agent's long-term memory. |
| The editor and the game talk over a TCP socket on `127.0.0.1` with gob, not JSON over a WebSocket. | Both ends are Go, so there is no browser to please. One encoder per connection, and a version check first. |
| Gob is the default for data. JSON only where nothing else fits. The pixels of pictures are sent as they are. | Owner's choice: JSON wastes space and blurs types (null, missing, numbers). For 33 MB of pixels, gob takes 22 ms and raw bytes 6 ms. |
| Fields are stored and sent as `api.Value`, a self-describing value of our own. | Components, scripts, scene files and the editor share one mechanism, and no JSON is left. |
| Scene files are TOML, in a fixed order. | Readable in git, allows comments, keeps ints and floats apart. Comments added by hand are lost when a scene is saved. |
| Entity IDs are six random characters. | Counting up would clash when two git branches both add an entity. |
| Rotation is in degrees, clockwise. | Easier to read and write in scene files than radians. |
| The editor listens and launches the game, which connects back. The port takes one connection per launch, and there is no token. | The editor can pick a free port. A single connection avoids mix-ups; a token would add little on one machine. |
| An edit changes both the editor's copy of the scene and the running game. | Edits are not lost when the game stops, and what scripts do never ends up in the scene file. |
| With an editor, the game process always runs and starts paused. | The game draws the scene for the editor, so there is one renderer. |
| An edit in the inspector counts on Enter or when leaving the field. | Half a number or path should never reach the game. |
| A new version of the game is started beside the old one, which ends only when the new one has taken over. | Whatever goes wrong, a game keeps running. |
| The game judges edits; the editor undoes what it refuses. | Only the game knows if an image exists or a script accepts a value. `Scene.Apply` returns the undo, which the history uses too. |
| Every change to a scene is an edit as plain data, one type per kind. | The editor and the game apply the same code, undo works for all of them, and gob can send them. |
| The editor reads and writes the scene file itself; the game only says where it is. | The file keeps what is in it, and only the user's edits are saved. |
| A scene file that changes on disk is loaded at once, unless there are unsaved edits. | Neither side may lose work without a question. |
| The scenes of a game are the files next to its start scene. | There is nothing to list or keep up to date by hand. |
| The game draws the scene for the editor, and sends pictures over the TCP connection. | One renderer, so the editor shows exactly what the game does. It is fast enough up to 4K, so there is no shared memory. |
| Outlines and handles are drawn by the editor. | They are not part of the game, and the protocol stays small: a picture, what is at a point, and where the selected entity is. |
| Large pictures are smaller while something moves. | Reading a 4K picture back from the graphics card takes 17 ms, too long for 60 a second. A sharp one follows when the scene is still. |
| While no window of the editor has the focus, the scene of a game that plays and all previews stand still. | Owner's idea. The user looks at something else then, such as the game's own window, and a second moving picture of that costs more than half a processor core. |
| A setting of the user, `update_unfocused`, lets them go on. It is off at first, and one for both. | Owner's choice. Somebody with two screens can want to see both move. |
| Play opens the game's own window; the editor's panel is for editing. | Owner's choice. Playing gets the real mouse, keyboard and speed, and input need not be passed on. |
| Animations are functions of the game that the engine calls with a number from 0 to 1. | Owner's idea. One function covers everything that can change, also what the engine has never heard of. |
| When scripts reload, animations jump to their end, while timers go on. | A function belongs to the interpreter that made it. A message is plain data. |
| One `Tint` for color and opacity, on every entity. | Owner's idea. They are channels of the same thing, and it works for whole windows. Masks and shaders wait until a game needs them. |
| A higher speed means more updates, not longer ones. | Nothing flies through a wall at double speed, and scripts need not think of it. |
| Music plays on while a script has paused the game. | Owner's choice. The editor's Pause silences everything. |
| A script has its sounds by ID, and changes a copy of a `Sound` as it does a component. The engine does the fades. | One function per setting closes off what nobody has thought of. A fade must also go on when its script or scene is gone. |
| All loops are mixed into one stream. | Separate players start up to a buffer apart, so layers of music would not stay in time. |
| A loop belongs to an entity and stands still with it. Other sounds play to their end. | It is as with timers and animated sprites. A coin that goes away should still be heard. |
| The volumes of groups belong to a scene, and the player's setting to the computer. | A scene that makes music quiet must not leave it like that, or change what the player has chosen. |
| The entity is at the top left corner of its `Tilemap`. | The map can grow to the right and down without moving. |
| A map uses a sheet, and groups belong to the sheet. | One way to cut an image, with its gaps, filter and animations. A wall is a wall in every map. |
| A tile plays the animation that begins with its frame. | No setting is needed, and scripts see the same number all the time. |
| Tiles larger than a cell stand on its lower edge. | Trees and pillars need no entities of their own, and where one can walk still goes by cells. |
| A slanted view is a `Projection` on one entity of a scene, not a setting of the game. | A game can have an isometric world, a flat menu and a fight seen from the side, also at the same time. |
| Positions stay on a square grid, and the `Projection` only places them on the picture. | Speed, ranges, walls and paths are the same in every direction, and work without knowing how the game looks. |
| A `Projection` is two steps in units, not a choice such as isometric. | Other angles need no code. It also stays right when the art gets another size. |
| Only a map passes its grid on to its children. | Things are put on a map by its cells. A health bar below a hero should be straight above them. |
| `DepthSort` is a component on what everything moves with, and layers count before it. | A game that is seen from the side leaves it out, and scripts need no code for it. |
| Depth is how far down the screen something is, after all parents. | It fits maps with other shapes of cells, and nobody has to know whose position is meant. |
| Tiles have groups with names, and a path has rules as plain data. The engine gives no group a meaning. | It fits every type of game, and two walkers can have different rules. The review of plan 014 asked for this. |
| Paths are found by compiled code, also in dev builds. | Interpreted, it would be too slow. |
| A saved game is the state that also moves a running game to a new version. | One mechanism, and scripts write nothing extra. An old save keeps the old scene. |
| Values that outlive a saved game are stored one by one, with `Store`. | Records and unlocked things must not go back when an old game is loaded. |
| Saves are named after `Config.ID`, not the title. | The title may change. |
| The engine is tried on four genres, also a platformer and an action game. | Owner's choice, against the brief. Different games show better what is missing. |
| Agents that build a game do not change the engine. They report what is missing. | Otherwise the same problem would be solved in several ways. |
| What the user does reaches the scripts before they update. | Owner's idea, after the proof games: a jump must not come one update late. |
| Making things faster waits until a game needs it. | Owner's choice, after the proof games: 300 enemies take a fifth of the time there is. What is slow is listed in [the findings](plans/015-findings/README.md). |
| Systems in the engine are optional. A game that needs something else leaves one out and writes its own in scripts, with what the engine's own could use too. | Owner's principle. No system fits every game, and a game must never have to work against the engine. |
| Game logic has its own units, apart from the pixels of images and of the screen. | Owner's choice. Redrawing the art at another size must not change how a game plays. |
| The engine has what only it can know or do, what the editor must show without running scripts, and what is far too slow as a script. Whatever is ready-made is built from things that scripts can use too. | Owner's principle. That something can be left out is not enough: a game must be able to build its own. |
| Optional help is a Go package in `packages/`, which the engine never imports. | Owner's idea. A game can ignore it, or copy and change it. |
| Sizes in components, and what is fixed to the screen, stay in pixels. | They belong to the images and the screen. Only places in the world are game logic. |
| `Find` is for one entity and warns if there are several; `Group` is for many. There is no search for all with a name. | A name says which one, a group says what kind. A script should not depend on what things are called. |
| The tests of a game are in its own folder, with `engine/gametest`. | Each game is its own program, so script names cannot clash, and any game can be tested the way ours are. |
| An open `Window` takes keys and mouse; moving between buttons is a component of its own, `Menu`. | A game can have its own way through its menus and still keep keys from what is behind them. |
| The engine has no bar for health or progress. Scripts size a `Panel` instead. | A bar is a few lines in the game, and sizes are useful for more. |
| Scripts reach every component with `script.Get` and `script.Set`, by its type. They get a copy and set it whole. | A method for each component closed off what nobody had thought of. A whole component can be checked at once. `SetText`, `SetDisabled` and `Map` stay beside it: the first two are what games do most, and a map is changed cell by cell. |
| The buttons of the mouse are keys. | One way to ask what is held and to hear what is pressed. A game can put an action on either. |
| An entity says which corners it covers, not only its size. | A text can be beside its position, so a size is not enough to place something next to it. |
| Moving a camera is a package, `packages/camera`; the engine only says what is visible. | Every game wants its own way to follow, and most of it is a line of arithmetic. |
| `Convert` takes the IDs of two entities, not matrices. | A script thinks of who sees a position. It never has to know about cameras and parents in between. |
| A key press is a message, and a held key is a question. | Messages arrive once at any speed and in a pause, as those of the mouse do. |
| Things such as cards and enemies are data: their type is Go in the scripts, their entries are files. | Owner's idea. The editor can show all games' data in one way, and a script has real types. |
| An entry has a key that stays, and titles that can change. | Scenes, saved games and other entries refer to it. |
| Scripts cannot change data. | Everything refers to the same entry, so a change would reach all of them. What changes in play belongs to a script's state. |
| A `Ref` is a string with a type, not a struct. | It is the key itself in files, saved games and code, and the editor still knows what it may refer to. |
| What does not fit in a data file is left out with a warning, and kept in the file. | While a type changes, code and files are never quite in step. Nothing may get lost, and the game should go on. |
| The scene and all data share one history, and undo goes to what it changes. | The user thinks of what they did last, not of where. An undo that nobody sees is confusing. |
| The editor checks edits to data; the game cannot refuse them. | Data can be edited while the game does not run or compile. |
| An entry that is used cannot be deleted, also not by undo. | Nothing should point at an entry that is gone. |
| Deleting a scene or template deletes its file after a question, and cannot be undone. One that is used cannot be deleted. | The history is about edits inside files. Nothing should point at a file that is gone. |
| A type of data without a file is an empty table. | A new type can be filled in the editor at once. |
| Renaming an entry changes its uses in data and in all scenes and templates. | They stay open with their edits, so undo can take everything back. |
| Lists of things with their own numbers, such as effects, become blocks: their kind decides the fields. | Owner's idea. A reference says which thing, not how much. It works like the scripts on an entity. |
| The interface of a field decides which kinds of blocks fit it. | A new kind needs no list to be added to, and its behaviour is a method next to its numbers. |
| The game draws the preview of an entry, with the scripts and templates that it plays with. | The editor cannot know what a card looks like, and a picture made in another way would soon be wrong. |
| A preview is a second game inside the running one, with its own copy of the scripts. | In the same scripts, its messages would reach the real game. Another process would take seconds to start. |
| In a preview, any warning counts as a failure, except for a message that nobody handles. | A picture that is only partly right misleads. Most of the game is not there, so many messages have no one to go to. |
| What a scene shows but is not there gives a warning; only a change that causes it is refused. | Sheets and images change without the scenes that use them. |
| Saved games have a format number of their own. | A change to components must not cost players their records and volumes. |
| `Play` starts with a whole first frame. Setting `Animation` keeps the frame. | A new animation always looks the same, and a hero can flash without missing a step. |
| `docs/guide/` explains the project to outsiders; the other docs are for whoever works on it. | Owner's choice. The two readers need different things, so each has its own text. |
| A tag on a field asks for a gizmo, and the field keeps its plain type. | Nothing changes for the script, and other engines do the same. What a tag cannot say, a tool of the game draws. |
| A gizmo is always measured from its own entity. A setting that is around another place goes on an entity there, with what moves as its children. | Owner's idea, after trying tags that count from where an entity started, from its parent or from another field. An entity can also be named, moved and shared. If a child entity ever handles a case badly, the option is called `anchor`, with the words of the `Anchor` component. |
| Moving, turning and scaling have no modes: the transform shows all its handles at once. | In the examples, 5 of 490 entities are turned or scaled, so modes would mostly be in the way. |
| Values of data have their gizmos in the preview, around its entity. The preview shows a change during a drag, and the game gets it when the drag ends. | The preview is where the entry is edited. One drag is one step to undo. |
| The preview begins close up. It makes room for a gizmo when the user goes into its field, and never moves again once the user has moved the view. | At the size where a long range fits, the thing itself is tiny. A view that moves by itself is in the way. |
| A preview is a small scene, made by one function that gets a `Preview`: a `Context` that can also have handles, updates and a new start. | Owner's idea. One looks around in it with the same controls and the same code as in any scene, in 2D and 3D. |
| A handle of a preview is not saved. | It is for trying things out, such as where a target is, and says nothing about the entry. |
| Corners keep proportions and sides change one direction. No key changes what a drag does. | FluidUI does not say which keys are held while the mouse is down. |
| A size has the same handles in every component, and changes both directions freely at a corner. The scale belongs to the transform. | Scaling a panel would also stretch its borders and text. |
| `around:"Offset"` on a size names the field that has its middle. | The handles of a collider are then where the collider is, and the editor knows no component by name. |
| `Filter` is set for the game, and a sheet can have its own. | One scene can mix pixel art with painted pictures, and the art is what decides. |
| `View.Pixel` is 0 without a small screen. | A pixel of the window there would make scripts depend on the size of the window. |
| A shader of our own draws crisp and smooth images. | The filter of a graphics card reads pixels next to a frame and leaves seams between tiles. Putting tiles together in another image first was slower. |
| FluidUI is used as it is, without patches. | Owner's choice. What it cannot do is listed in `status.md`. |
| The engine and the editor are one Go module. This replaces the editor as a module of its own. | They always have the same version, also when installed. Games do not depend on Wails either way, because Go adds only what a game uses. |
| Export packs everything in the four folders, with a generated file that only `go build -overlay` sees. | Nobody has to list files or keep code for it in the game. Files that code names in pieces are there too. |
| Export checks names by how a text ends, and stops at the first run with problems. | A missing file on Linux is otherwise found by a player. Looking at texts covers the types of every game without knowing them. |
| Releases are for Linux and Windows on amd64, and for the computer at hand to try. | That is where the owner's game goes. The rest waits until somebody needs it. |
| Games are built without cgo, on any computer. | raylib comes as a finished library for each system. The brief expected to need a container for Linux. |
| Sound uses `oto` directly, not raylib. | A game must go on when a computer has no sound, and our mixer keeps loops in time. `oto` needs no C compiler. |
| Only release builds write a log file. | While developing, the terminal and the editor show the log. |
| `Config.Version` is a whole number that the owner of the game raises. | It only has to say which of two versions is newer. |
| Old saves are not converted. | Owner's agreement to plan 033. It waits until a game needs it. |
| A new game names the engine's repository on GitHub in its `go.mod`. | Owner's choice. It works like any Go library, on every computer that has access. |
| There is one kind of new project, with a small example that runs. | The view belongs to a scene, so there is nothing to choose up front. An empty black window would not show that it works. |
| raylib draws, and opens the window. This replaces the brief's choice, Ebitengine. | The owner wants to mix 2D and 3D into a look of their own, with control over how it is drawn. Ebitengine has no depth, no textures for shadows and no 3D models. See the [trial](reports/raylib-trial.md). |
| Only `engine/graphics` and `engine/window` import raylib. | It can be replaced again. This time it took changes in many files. |
| Drawing is written down and sent to the graphics card in one go. | One call for hundreds of images is what makes it fast. Tests and games without a window can draw without a graphics card, as long as nobody looks. |
| raylib's own drawing functions are not used. | They draw one image at a time with one filter, and know nothing of our edges and seams. |
| Text and sound files have small packages of our own. | raylib draws text without kerning or shaping. It can read sound files, but its audio part comes with a sound device of its own. |
| Linux games carry `libffi`, taken from Debian 12, and prefer the one of the system. | Debian 11 does not have it. The packed one works wherever raylib itself does, on systems since about 2019. |
| Emojis are not drawn, unless the font has them as plain shapes. | Colored letters need three more ways to draw, and no game uses them. |
| 3D stands beside 2D in the same scene, and any mix is possible. This replaces "2D only" in the brief. | Owner's choice: the main draw is options, to match 2D and 3D into an interesting look, and to have control over the tool and understand it. |
| What makes an entity 3D is one component, `Transform3D`. | There is one kind of entity, one tree and one editor. A 2D game never meets it. |
| Y is up and a unit is a metre, as in glTF. 2D keeps Y down. | Models come out right without turning them. `Facing` "ground" says how the two meet. |
| 3D things only move with 3D things, and what is 2D on one is flat there. | A model inside a sprite would have no depth. `View3D` is the way for 3D in 2D. |
| All 2D on one 3D entity is one picture, with the order it has in 2D. | Panels and texts at the same depth would flicker, and authors would have to move them apart. |
| `Facing` turns only the picture, and starts as `upright`. | What moves with a figure should not swing around it. Figures are what most sprites in 3D are. |
| Figures that turn to the camera take the light of the ground, and throw their shadow as seen from the sun. | They would otherwise change their color, and lose their shadow, as the camera turns. |
| The sun and the light from everywhere multiply colors. Together at 1, art keeps its colors. | Pixel art is painted in the colors that it should have. |
| A higher `Layer` is in front in 3D too, for the eye and the mouse. | It means the same in both worlds, and is how a marker shows through a wall. |
| There is one sun. Lamps come later. | It needs one shadow map, and gives most of the look. |
| The 3D world is drawn at twice the size against jagged edges. | It also works for shadows and pixel art inside of it, and needs nothing from the graphics card. Above 2560 by 1600 it is left out. |
| Models are read in Go, with `qmuntal/gltf`. | raylib reads only from disk, and draws at once. Games without a window need the size of a model too, and exported ones have it inside. |
| Skins are bent on the processor. | 50 animated foxes take 5 ms for a picture, which is enough for now. |
| `Shape` in scripts is `Shape3D` in `engine/api`. | `api.Shape` was taken by the shapes of data. |
| `Shading` and other parts of 3D need a `Transform3D` on the same entity. | On a 2D child they would silently do nothing. |
| The mouse in 3D gets the entities with an `Area` only; other things do not block it. | It works the same way in 2D. |
| A `View3D` passes the mouse on to what it shows. | A model in a menu can be clicked like one in the world. |
| The editor has a camera of its own in 3D, but only while the game is paused. | One wants to look at the scene from all sides. While playing, what the player sees is what counts. |
| In the editor, a click selects a 3D thing, and only its handles move it. Dragging elsewhere turns the view. | A drag on the thing itself would have to guess the direction, and large things leave no room to turn the view. |
| The handles go by the axes of the parent. | An arrow then changes one number, and the ground is level in nearly all scenes. |
| Views zoom and move the same way everywhere, and the buttons for it are on the picture. | The owner did not find out how to zoom. One way to learn is enough. |
| The editor does not explain itself with text on the screen. Tooltips and the guide do that. | Owner's choice: it is a tool, and would soon be nothing but text boxes. |
| A plain drag never moves the picture in 2D; Space with a drag does. | A plain drag moves things. FluidUI does not tell a surface about the other mouse buttons. |
| Panels have no content of their own: views register, and a menu in each panel chooses one. | Owner's idea. A table can be below the scene, and a view of a game's own has a place to go later. |
| There are three panels around the middle, and no free docking. | Figma tried floating panels and went back, because they were in the way of daily work. |
| Scenes and templates are organised only for people, in `.gomeng/editor.toml`. | Folders would change the names that scripts use, and tidying up must not break a game. |
| Something new gets a row in the list, and its name is typed there. No dialog asks for it. | It appears where it will be, and what is right-clicked decides what it goes under. |
| Any `name.toml` in `.gomeng/` can have a `name.local.toml` that git ignores. | Owner's choice. One rule for all files, as in other tools. |
| The command that opens code is never read from a game's folder. | A game from somewhere else could run anything. |
| Code opens with a command that the user types, and Gomeng suggests none. | Owner's choice. Any editor works, also in a terminal, and there is no list to keep up to date. |
| Places snap with a switch, and turning by how far the pointer is from the middle. | The owner likes how PrusaSlicer turns things: free far out, small steps closer in, quarters near the middle. A place has no such middle. |
| The step in 2D counts in units of the game, and is the same length for what is fixed to the screen. | One step has to fit tiles and menus. |
| The art and sounds of `ferry` were made by scripts, which are not kept. | It is like that for the other examples. |
| In `ferry`, one pixel of the art is one pixel of the screen, and the camera moves by whole ones. | It makes models and sprites look alike, and nothing trembles. |
| Calculations with places are methods of `Vec2` and `Vec3`, and those with numbers are functions in `engine/script`. | Go has no operators for them, and methods read from left to right. |
| Angles in 2D are in degrees and clockwise, also in the helpers. In 3D there is `Transform3D.Front` in their place. | It is how `Rotation` works. In 3D, a larger `Rotation.Y` turns the other way. |
| `script.Clamp` returns the middle if low is above high. | It is what a camera needs when the map is smaller than the view. |
| Random numbers that have to be repeated are a package, `packages/random`, with a seed and a name for each use. | Go's own cannot be saved. Without the name, everything with the same seed would roll the same. |
| Busy loops in `swarm` calculate by hand. | A method of `Vec2` takes up to 0.5 µs in a dev build. |
| Tests of the editor use its real window and session, with a fake game. | Only the game is slow and out of reach of a test. Mistakes between the window and the session show up. |
| Tests go into things with functions, such as `Entity(name, func)`. | Owner's idea. What a test asks for must be there, and it can be used by itself without repeating its name. |
| A kind of thing in tests is a struct with a `Scope` in it. There are no interfaces. | Owner's choice. They share what works anywhere, and a new kind, such as graphs, adds what only it has. |
| All tests of the editor that need a window use `editortest`, also those of exact numbers and of the order of messages. Only plain functions are tested by themselves. | One way to test, and no stand-in for the session that can differ from it. The tests of the panels had one, and missed a mistake that every user would have met. |
| "Clear Build Cache…" empties only Gomeng's own cache, never Go's. | All Go projects on the computer share that one. |
| An action is a name with a list of keys, in data. There are no kinds of actions; `Direction` and `Axis` combine them. | One simple thing to list, show and change. It works for buttons of controllers too. |
| Every game has the actions `left`, `right`, `up`, `down`, `confirm` and `back`. | A `Menu` works without any set-up, and games and guide use the same names. |
| A press is one message with all that it means, not a message for each action. | Escape is both "pause" and "back". With two messages it would open a menu and close it at once. |
| In a `Menu`, the arrows, Enter and Tab always work. | No choice of keys can lock a player out. |
| A click on a `Button` is no action, but one on an `Area` is. | Pressing "Pause" must not shoot. An `Area` can cover a whole map that the player shoots at. |
| A curve goes smoothly through its points and never past them. A point has no handles for its slope. | A size that dips below 0 between two points is a surprise. More points give the same control. |
| `Animate` ends with what its curve gives for 1, not with 1. | A drawn curve can end anywhere, such as at 0 for something that fades. |
| A trajectory only says where something is between two places. Following, missing and hitting are code. | Games differ in those, and the end can be another place in every update. |
| The pace of a trajectory is how far along it is, not how fast. | It always arrives, whatever one draws. |
| A trajectory is drawn between two handles of the preview, which `trajectory.Ends` makes, or from the middle to the one of `trajectory.Target`. | The game decides what is there, and the editor needs no scene of its own. |
| The game draws the thumbnails of models and templates, always from the same side. | They look as they do in the game, and nobody has to choose an angle. |
| A thumbnail shows a template as it is saved, without its scripts. | It is quick, and nothing in it can happen. |
| Thumbnails are not kept on disk. | A whole project takes a fraction of a second. |
| The speed of a trajectory counts along the straight way. | A higher arc then does not change when something hits, and the same speed is as good for all shapes. |
| A field or a function that takes a file has a type for its kind, such as `script.SoundFile`. This replaces tags on strings. | Owner's idea. The game and the editor read the same type, and the compiler finds a sound where a template belongs. |
| `TemplateName` and `SceneName` hold a name, and the others a path. | It is what `ctx.Spawn` and `ctx.SwitchScene` take, and what files had before. |
| A file that data names and that is not there is a warning, not a mistake in the data. | One can type the name of a template before making it. |
| One drags the number itself, not its name. While one types in it, a drag selects text. | Blender and Godot do so too. The names of X and Y are too small to grab. |
| Each point of a drag changes a number by about a hundredth of what it was when the drag began: the largest of 1, 2 and 5 with zeros that is not more. So 0.05 goes by 0.0005, 2 by 0.02 and 500 by 5. | One rule fits all sizes, and the results are short. The speed stays the same during a drag, so going back brings the old number back. |
| A 0 is dragged as if it were as large as the largest number in its vector, or what the field starts with. If all are 0, it goes by 0.1. | A 0 does not say how large it is meant to be. |
| Small whole numbers take 10 points for each step. | At one for each point, a 3 would be a 30 at once. |
| The limits of numbers are tags on their fields, such as `least:"0"`, for components, scripts and data. The game sends them to the editor. | One place says them. The game refuses what is outside, and the editor stops a drag there without asking. |
| A field has a slider if it has both a lowest and a highest value. There is no tag for a slider. | A slider needs two ends, and one that shows less than what is allowed would need a second pair of numbers. |
| Components have no lists, maps or pointers. The engine's `Tilemap` is the exception. | Scripts get copies, and what such a field points to would be shared. |
| Editors of a game's own are tools: functions that the scripts register for a type. The editor has no other way to be extended. | Owner's idea. Whoever imports a Go package has its tools, and nothing has to be installed. |
| A tool returns what it changes, and the editor stores that. It never changes a file or the game itself. | Undo, saving and showing a drag then work for every tool, without a line of code in it. |
| A tool can be for the type of a field. | A package can bring a type together with its editor. |
| Trajectories are a package and not a part of the engine. | Owner's choice. Only some games need them, and it shows that a tool of a package can be as good as one that is built in. |
| What is as it starts is left out of a struct in a data file. | A tool changes one part of a value, and the file should not list all others. |
| A tool that waits is stopped after two seconds. | The game goes on, so nothing has to be started again. |
| "Editor" is Gomeng's app, a "tool" a small helper in the inspector, and a "workbench" a window for working on one thing. | Owner's choice. Each word means one thing. |
| Today's editor is the first workbench, and made of the same type as all others. | Owner's idea. What it has, the others get too. |
| Every thing has one workbench that owns it, and only that one changes it. | Owner's idea. Two windows can then not change the same thing. |
| There is one list of steps, and a workbench undoes the newest one about what it owns. | Separate lists, or one step for all that was done in a workbench, could leave an undo that never works. |
| How the protocol may change between versions is not settled yet. | Owner's choice. The editor and the game are built from the same version for now. |
| A shortcut of a game names one key, and always goes with the main key of the system: Command on a Mac, Ctrl elsewhere. | Owner's wish. Nothing that a game or a package describes is for one system only. |
| A tool is told what the user does, such as select, drag or draw, and not with which button or key. | It then works with any pointer, and other ways of input can come later. |
| A game makes a workbench out of a preview and tools. | There is nothing new to learn, and what works in the inspector works there. |
| All panels of a workbench are run by one call. | They always agree, and two of them cannot store changes that contradict each other. |
| Every workbench also has the panels Inspector, Files and Log, after those of the game. | A game need not show every field, and a mistake in its panels never keeps one from the values. |
| The place of the panels is kept by the name of the workbench, not for each entry. | One arranges a window for a kind of work. |
| What `script.Remember` keeps is held by the editor for each window. It is not in the data or in undo, and is gone with the window. | It is what one tries an entry on, and no part of the game. It has to survive new code. |
| The scripts of a preview have two seconds for one update. After that they are not run again before something is stored or the code changes. | The game goes on, like after a tool that waits. Trying again for each step of a drag would stop it for two seconds each time. |
| A picture that data can choose is a `script.Sprite`, and its picker shows the frames and animations of sheets. | A number such as `look = 1` says nothing to who reads or changes it. |
| The preview of a tower in `defense` is its real scripts, with a template that answers in place of the map. | What one designs is then what the player gets, and no second version of the rules can differ. |
| `Show` says what a preview has now, and `Spawn` makes something once. A preview uses one of them. | A map that is drawn has to follow every change without starting over. Mixed, nobody could say what goes away. |
| Everything in a workbench shares one selection, by the names of handles. It is not in the data or in undo. | Modes, panels and commands work on the same things. What undo brings back is selected again. |
| For each step of a stroke, the tool gets the value from before the press. | A tool writes only what the finished stroke does, and the picture shows that all the time. |
| Only a workbench with modes in 2D has a box to select with. | Everywhere else, a drag on an empty place already moves or turns the view. |
| A shortcut that the editor needs is not given to a command of a game, and it is the same list on all systems. | An older game keeps working with a newer editor, and acts the same everywhere. |
| Undo in the workbench of an entry never takes back the making of that entry. | One Cmd+Z too many would close the window. The main window can still do it. |
| What a workbench does from the menu is a command. An action is what a player does. | Owner's choice. Each word means one thing. |
| Every command of the editor is registered once, with what it works on. Menus, shortcuts, buttons and Go to Anything are made from that. | Owner's wish. Nothing is missing in one place, and new parts of the UI only hook into it. |
| A command that changes the project is one step for Undo, or says that it cannot be undone and asks first. | One rule that a test can check for all of them. |
| Commands name the main key, never a system, and take no key that text fields use on macOS, Windows or Linux. | Owner's wish. The editor is for all three. |
| A type has one preview: small in the inspector, and large on the surface of its workbench. | Two ways to say what an entry looks like did half of the same job each. |
| What belongs to one entry goes inside it, and what several share is referred to. Things of different kinds are blocks. | A level of a weapon means nothing without the weapon. Sheets, curves and maps are made this way too. |
| The inspector shows every list as one kind of table, and below it what does not fit in a cell, for the selected row. | One thing to learn, for structs and references, in data and in scripts. A game needs no tool to edit what it can describe. |
| `gomeng` is one installed program with the editor in it, made with Cobra. | Owner's choice. A game is made, edited and played from its own folder. |
| A setting is yours, the game's, or yours for one game, and the later one wins. What just happened, such as recent projects, is not a setting. | Owner's choice: how somebody opens the editor is personal, and how scenes are listed is not. |
| Settings are read by our own code, not by Viper. | Viper ignores the case of names, and writes what it merged into one file. |
| Only your own `config.toml` can name a command to run. | Both files in a game's folder can come from somebody else. |
| `gomeng new` starts a game. Everything that writes files from a pattern inside a game is under `gomeng generate`. | Owner's choice. `new` is where a project begins, and one other place says that it writes files. |
| In the editor, a new script goes to the entity it was made for, when the game has loaded it. If the scripts have a mistake by then, nobody gets it. | A component that comes long after, when the mistake is corrected, would surprise. It is in the list by then. |
| A new script has only what every script needs, in a file named in small letters without underscores. | Owner's choice. Underscores can give a file an ending that makes Go leave it out, such as `_test` or `_windows`. |
| What `gomeng` prints is one short line with the result. Reasons and next steps are in the guide. | Owner's wish: it is a tool, not a tutorial. |
| Features that need to know something about entities, or run all the time, are systems: packages with components of their own, which a game lists in `Host`. A system knows nothing of one particular game; its rules stay in scripts. | The context had 78 methods and grew with every feature. As packages they can be left out, copied or replaced. Compiled, physics is about 60 times faster in a dev build than as a script. |
| There is no common interface for physics, sound or the like. | Owner's choice. Different engines are different programs, and what they share is too little. A game that wants to swap one can define its own interface. |
| Settings of a system are a plain struct, changed by functions of its package. The editor has no page for them. | Owner's choice. A menu or a tool is a UI on top of that, and games can make both. |
| Code never names data. A script declares a field with a type, and a scene, a template or data says what it points to. Data refers to data, and code to code. | Owner's rule. The editor then knows every reference, so all of them can follow a rename. |
| `physics2d` is built on `github.com/dhannyell/box2d-go`, a port of Box2D to Go, and its types do not show in our API. | It needs no C, stacks stand still and fast things do not pass through walls. It is young, so it must be possible to replace it. |
| Physics has fixed, free and steered things. A game with its own rules for moving uses the steered ones; there is no second package for what touches what. | All large engines have these three. Two packages would do the same job. |
| In `physics2d`, components are the truth, and Box2D is told what changed. | Scenes, undo, reloading and saved games then work as for everything else. |
| Sizes and speeds in `physics2d` are in units. | They are game logic, unlike the sizes of images. |
| What a field refers to is chosen in one dialog, the same for data, scenes, templates and files. Nobody types a path. | Owner's wish. A typed path can be wrong, and one had to know it. |
| Each kind of thing that the engine knows has a type of reference, such as `SoundRef` and `EntityRef`. `Ref[T]` is for data of the game. All are structs that no text fits in, with one interface. This replaces `Ref` as a string, and types such as `SoundFile` and `TemplateName`. | Owner's idea: the same for everything, and checked by the compiler. One generic type for all was not equal in compiled and interpreted code. |
| Entities are referred to by their fixed ID, never by name. Scripts find others by type with `Find[T]` and `All[T]`. Groups of entities go away. | Owner's choice. A name may change, and a type already says what something is. |
| Input actions are fields too. Only the six of the engine are constants. | Owner's choice. Their keys are data. |
| An empty reference is a mistake unless its field is optional, and an entity in use cannot be deleted. | Owner's wish: no script that breaks later because something is gone. |
| The settings of a game, such as its title, screen and start scene, are in `game.toml` and changed in the editor. `main.go` only starts the game with its scripts. | Owner's wish. They are data, and `main.go` named a scene. |
| No table of data has a single entry with settings for code. The script that uses something has the field itself, and an entry says which template shows it. | Owner's question what a "kit" is. Such a table is a global variable, and nobody sees what it is for. |
| Deleting a scene or template is a step to undo, and asks nothing. | What is used cannot be deleted anyway, and undo is better than a question. |
| A preview runs the code of the game. It may add a helper script from code, but never has its own copy of a rule. If a preview needs a trick, the engine lacks something, and that is built or reported. | Owner's wish. A copy goes on showing the old rule when the game changes, and nobody notices. |
| There are few examples, about five, in 2D and 3D. A new one must show something that none of the others does. | Owner's wish. Every change of the API has to be made in all examples, and many showed the same. |
| Scripts prefer events. One script handles an event, and any number can send it, with a reference to themselves if that helps. | Owner's choice. It is the easiest way to connect scripts, and does not tie them to each other. |
| `Update` of a script is optional, like `Start`. One with other parameters is reported when the scripts load. | Owner's choice. With events, most scripts have nothing to do all the time. Other engines do the same. |
| A system is any state that the engine keeps for each game. When it runs, what it hears and what it sounds like are optional methods. | Owner's idea. The first version was made for physics, and forced a method on all others. |
| The engine's own parts, such as input and view, are found like a system. The context has only what is about scripts, entities and the game itself. | A new feature adds no method to the context, and packages of anybody can use the same parts. |
| The state of the running program and a saved game are two things. The first is for reloads and belongs to the engine. The second is data that the game chooses, written by a library. This replaces `SaveGame` and `LoadGame`. | Owner's choice. There is no single way to save, and a dump of everything breaks when the game changes. |
| Sounds have no groups. | No example used them, and their names were data in code. They can come back when a game needs them. |
| A package is compiled in dev builds only if it brings components or a system. `saves`, `input` and `view` are interpreted. | Compiled code cannot look into the types of an interpreted script, so `Store` could not take them. |
| A package brings its data, tools and workbench with the same API as the scripts of a game. | It can be plugged in and out, and the editor knows no package by name. |
| A package that calls `script.Compile` names the references to its data, as in `type EffectRef struct{ script.Ref[Effect] }`, and has no scripts. | `script.Ref` exists twice in a dev build, and a named type only once. Interpreted code would not find a script of compiled code. |
| Between compiled and interpreted code go only functions that take and return types of `engine/api`. There is no second host for packages. | One host describes everything, so the protocol and the editor see no difference between a package and the game. |
| Scripts stay interpreted in dev builds, although that needs a border to compiled code. | Owner's choice. A script changes while the game runs, without a build. The sharp corners are for the engine to handle, not for games. |
| What a system draws is no entity. It lists pictures, as it lists sounds, and the engine draws them. | An entity is what a person made and can see in the editor. A system can keep thousands of its own in any form. |
| The folder on the player's computer is the `PlayerFolder` of the settings, and not an ID. The editor does not show it. | Owner's choice. It has the log and what packages keep, not only saved games. Nobody needs to change it, and players would lose what is there. |
| Gomeng is under the MPL 2.0. The examples, and the files that a new game begins with, are under the MIT License. | Owner's choice. Changes to the engine stay open, and what people make with it is theirs. |
| A particle effect is data with a workbench, in a package. | Effects belong to a game. One makes them by looking at them. |
| Particles read their effect again in every update, and keep only what is their own, such as how much of the `Speed` each has. | A change in the editor shows at once in those that are in the air. |
| A row that a user adds is one that works at once: a copy of the last one, or what a new entry has. | With only zeros, there is nothing to see and nothing to start from. |
| A game has at most 5000 particles. | It stops an effect that has gone wrong. How fast a game is depends more on how much of the screen they cover, which no number of particles can limit. |
| Particles that go everywhere have a `Spread` of 180. | Owner's choice. A `Direction` of zero for that was a rule one had to know, and made the `Spread` do nothing. |
| Only numbers with natural ends have a highest value, such as a `Spread`. A `Lifetime` or a `Speed` has none, and so no slider. | A limit that is only there for a slider would stop somebody. |
| Particles are in the scene, and not under what made them. | They stay behind when it moves, and live on when it is gone. |
| `gomeng new --example` takes the example out of the engine that the game gets, and `gomeng` has none inside. | The two always fit, and no list of names has to be kept. |
| The small game of `gomeng new` is a real game in `project/newgame`, copied the same way as an example. | One way for both, and Go checks and tests its code here. |
| Overlays, such as the outlines of colliders, are drawn by the game and switched in the editor. Playing stays in the game's own window, with all input for the game. | Owner's choice. The window and the panel show the same, and a package brings its own overlays without the editor knowing it. |
| An overlay cannot change the game. If it fails, it stays off until the scripts reload. | A game does the same with and without it. |
| The overlays of the selected entity show in the editor even when they are off, but not in the game's window. | One sees the collider of what one works on, and playing stays as the switch says. |
| The code of overlays is in a release build too, but nothing there turns one on. | The engine stays the same in both modes, and what is off costs one comparison for each picture. |
| Overlays with the same name are one in the editor. | A game chooses by name, and a package can split its overlay over several systems. |
| One component of the selected entity has its gizmos at a time: the transform, until one clicks another. | Owner's choice. Two in one place cannot be told apart, and turning kinds of them on and off would take more clicks. |
| The editor explains a field with its comment in the Go code, which the editor reads from the source. | Owner's choice. One sentence helps in both places, and there is no tag to keep in step with it. The game would have to read every package again at each start and reload, and send texts that only the editor shows. |
| A field that only takes some words has a type with `Choices`, also in the engine. | Owner's wish. The editor then has a menu for it, and nobody has to know the words. |
| A color in a field is a `HexColor`, a text such as `#ffcc00`, everywhere. `Color` is what code computes with. | One way for the engine, packages, scripts and data, and files stay short and easy to read. An empty text can say "not set", which four numbers cannot. |
| The picker shows numbers as RGBA or HSLA, and remembers which for each game on this computer. | Owner's choice: the two are enough to begin with. It is a setting like the steps of snapping. |
| The editor writes the name of a field in words, "End Color" for `EndColor`. Code and files keep the name of the Go field. | It is easier to read, and it works for every field without a tag. |
| The Inspector starts closed in a workbench that has panels of its own. | Both have the same values, and seeing them twice is confusing. It is one key away. |
| A preview asks for a dark background with `Preview.Dark`. It is black, in 2D and in 3D. | The code that makes the picture knows what can be seen on it, and the small preview in the inspector then looks the same. |
| The groups of a tool are sections: one can be selected, and only its marks are then bright and can be dragged. | Owner's wish. It works like the components of an entity, and every tool that has groups gets it without a change. |
| At first no section is selected, and all marks are bright. | The groups of many tools are the items of a list, and one wants to drag any of them. |
| A tool can put marks on a plane that always faces the user, and only the editor knows where that is. | Particles face the camera, so a frame around one must too. The tool does not run again when the view turns, and a game does not need to know how the editor looks at it. |
| No more work on particles until something else uses what was made for them: a game, and a workbench for a tower. | With one user, nobody can know if sections, handles and planes are general. (Owner) |
| The components of a package are in a group with its name. | A package needs to say nothing for it, and those without a system have a group too. It can change later. (Owner) |
| What is optional when something is registered is an option at the end, such as `script.WithIcon(icon.Wind)`. | What does not use it stays as it is, and more can come later without a change to any game. (Owner) |
| An icon is a variable of `engine/icon`, whose type cannot be made from a text. | A text that only works for some values is a mistake that nobody sees. With a type like `type Icon string`, Go would still take any text. (Owner) |
| A value has a type of its own, not `string`. No literal is used where such a value belongs, and a type with a fixed set of values is an enum. A checker enforces it. | The compiler finds the mistake, not the user of the game. It is more code, but changes are faster and safer. (Owner) |
| Text for people, such as labels, titles and errors, stays a plain `string`. That holds if any text is valid there, and no code depends on how it is spelled. What the code refers to has a type, and is a constant if it is used in more than one place. | A wrong label does no harm, and ends on the screen or in the log. A reference that is typed twice breaks when only one of them changes. (Owner) |
| The checker looks for literals and conversions in every file, and for plain strings in all but those of a list. The list only gets shorter, but does not have to become empty. | Most of the plain strings in those files are text for people. The checker cannot tell that from a reference without a mark at about 500 places. |
| `golangci-lint` runs with a short list of checks that find mistakes. None are about style. A switch over an enum names each value or has a `default`. | A check that is often wrong or picky gets ignored, and makes work slower. A new value of an enum should show where it is forgotten. |
| `editor/ui` stays one package. `editor/session` is split where the map of plan 069 shows narrow borders. | Almost all files of the window depend on each other, so packages there would export hundreds of names and most changes would cross them. |
| A search in the editor finds what has each of the typed words, in any order, in upper or lower case. | It works in the same way in every list, so nobody has to remember which one they are in. |
| A feature of the editor declares its own settings, and one visible list has them all. Each says which files it may be in. | A new setting is one declaration and one line. A game that somebody else has made cannot choose what runs on the computer. |
| The name of a setting has letters, digits and `_`, in at most three parts. | It fits other formats than TOML too, and a window for settings needs no deeper nesting than a page, a heading and a row. |
| The parts of the editor's window work together by shared values for what is, commands for what somebody wants, and typed events for what has happened. Each feature adds itself, from one visible list. | A feature is in one place, and others need not know it. The compiler finds mistakes, and the order is easy to see. |
| Listeners to an event run one after another on the thread of the window. Slow work goes to the background by itself. | They are quick, and in parallel they would need locks everywhere and could show half of the old project. |
| The repository builds with a fork of Wails that has our fixes, from `go.work`, until a release has them. Each fix goes to Wails as a pull request. | Text fields were hardly usable. In `go.mod`, the fork would break `go install`, which is how others install Gomeng. |
| A tool gets places on what is under the pointer from the engine, and not the line of sight to calculate them from. | Scenes and previews work the same way, and no game has to find out again what its hills look like. |
| A mesh from code is ordinary: points with a normal, a color and a place in an image, and triangles. The engine has no grid, terrain or noise. | Owner's choice. Unity and Godot have the same, and it is good for more than one kind of game. What a game needs on top, it can make. If that comes up again and again, it can become a package. |
| A script fills the lists of a mesh itself. | In interpreted code that is fast enough. Slow is a call into the engine for each triangle. |
| `MeshShape.Show` copies the mesh. | The script can go on changing its own, and nothing half done is ever seen. |
| What a script shows in a scene before Play is a method of its own, `Preview`, that only the editor calls. | Owner's choice. Running `Start` in the editor would also start music or send enemies, and it has to be clear what is for the editor. |
| `Seed` of a preview is always 0. | Owner's choice. A preview may only change when something that it is made from does. |
| A preview in a scene stands still. | It is there to place things by. What moves can be seen with Play. |
