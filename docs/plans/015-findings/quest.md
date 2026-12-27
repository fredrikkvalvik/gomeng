# Findings: quest

A small RPG in `examples/quest`: a village, a cave, talks, items, fights in turns, saving. No change to the engine was needed. File names below are in `examples/quest/scripts`, unless they say otherwise.

## 1. Missing in the engine

| What I wanted | What I did instead | Hurt | Other genres? |
|---|---|---|---|
| **Keyboard control of menus.** A `Button` knows only the mouse: it cannot be selected, and nothing says which one Enter presses. | `menu.go` has the names of its buttons in a field, moves a selection, and sends `script.Pressed` itself. `option.go` is on every button to tell it about the mouse. A script cannot choose the look of a button, so the selected one stands out because the others are tinted darker. The theme's click sound has to be played by hand. | Awkward: 180 lines, and a script on every button | Yes, all with a menu |
| **One receiver for a key.** Every script with a handler gets `KeyPressed`, so the Enter that closes a talk would also start the next one with the person in front. | `focus.go` is the only one that handles `KeyPressed`. It keeps a list of open windows, passes keys to the last one, and pauses the game while there is any. All windows have to tell it when they open and close. | Awkward | Yes. The mouse already has this rule: what is on top takes it |
| **Walls.** There is nothing for "move, but not through walls or people". | `ground.go`: four corners of a box against the groups of the map, and the distance to every solid entity. The hero and the foes try each direction by itself, to slide along walls. | Awkward: 70 lines that are easy to get wrong | Yes, platformers and action games most of all |
| **Finding entities by kind.** `FindAll` goes by name only. | Entities that can be used are all called `Person`, `Thing` or `Chest`, so the editor's list has six of the same name. Who it is, is in a field. | Awkward | Yes: tags, or finding by script |
| **Changing the music from a script.** A script cannot reach a `Music` component, and the current scene's music comes first. | `jukebox.go` destroys and spawns a child from a template for each tune. It works well, but I found it only by reading `layout.go`. | Awkward | Yes |
| **Drawing by height**, so that who stands further down is in front. | `stand` in `ground.go` sets the layer to the Y position. All windows therefore need layers above 1000. | Small | Everything seen from above |
| **Going over the children of an entity.** | Names in fields, or `"1"`, `"2"` and so on, as `cards` does. | Small | Yes, lists |
| **Lists that grow or scroll.** | The bag has 8 fixed slots, and the game has exactly 8 items. A ninth kind would not show. | Small here, blocking for a larger game | Games with many items |
| **Knowing that a saved game was just loaded.** Timers are saved too, so "The game is saved" would show again after Continue. | `saver.go` keeps a `Store`d value beside it, which is not in the saved game. | Small, but took thought | Games that save |
| **A bar that fills.** A script cannot change the size of a `Panel`. | `bar.go` scales a sprite and moves it, because a sprite scales from its middle. | Small | Yes |
| **More than one layer of tiles.** A tree is a tile with grass painted in, and nobody can walk behind a roof. | Did without. | Small | Everything with maps |
| **Going to a scene at a certain place, with a fade.** `SwitchScene` takes a name only. | `journey.go` in the global scene remembers the entrance, and `place.go` asks for it when its scene starts. | Small | Games with doors |

For whoever builds a game without a window, as I did: **there is no way to get a picture of a game from a test.** I wrote 180 lines, kept outside of the repo, that draw a running game to a PNG file without a graphics card. They showed me what no test had: a notice that covered a button, text that touched its frame, and a guard drawn twice. For agents this was the most useful tool of all.

## 2. Awkward or surprising, and bugs

- **Two games cannot have scripts with the same name in one program.** `script.Register` has one list for everything that is linked in, and the tests of `engine` link in all examples. `Bar`, `Help`, `MainMenu`, `PauseMenu` and `Saver` were taken by `cards`. All my scripts are therefore called `Quest…` in scenes. **The other new games may clash with each other when they are merged**, though each passes by itself. It happens only in release mode. To reproduce: change `QuestBar` to `Bar` in `bar.go` and run `go test ./engine`. The result is `panic: script: two scripts are named Bar`.
- **Names are easy to mix up between scenes.** `Find` also looks in the global scene, and in windows that are hidden. A text called `Hero` in the bag, in the global scene, would have made `ctx.Find("Hero")` succeed in the main menu. I noticed in time and renamed it. A test of mine fell for the same thing: the button `Main menu` and the window `Main menu`.
- **Windows for all scenes belong in the global scene**, and that works very well: one talk window, bag, pause menu and fight for the whole game. But the file is 1,900 lines long, almost all of it default values, and the whole scene is one list.
- A `Text` is centred from top to bottom, so a text that gets longer moves up. An `Anchor` with `top left` on the text solves it, which I found late.
- A script on the camera that follows the hero has its turn before a hero that was spawned later, and would be one update behind. `camera.go` is therefore a function that the hero calls.

I found no other bugs in the engine.

## 3. The guide

- It does not say that every script with a handler gets `KeyPressed`, also when a window is open. A newcomer would let each window handle it, and run into the problem above.
- It does not say in which order scripts update.
- It does not say that a script can send `script.Pressed` itself. That is what makes menus work with the keyboard.
- It does not say what happens with several `Music` components, or how to change the music within a scene.
- It does not say that script names must differ between examples.
- `Anchor` is explained for the sides of a window. That it also keeps the top of a text in place deserves a line.
- Nothing I tried was wrong.

## 4. What worked well

- Messages. The story is in one script, everybody else announces what `Happened`, and doors, chests, foes and the bag follow `StoryChanged`. New people and quests need no new scripts, only lines in `talks.go`.
- Saving. One call keeps the place, the bag, the chests, the foes and even running timers. I wrote no code for any of it, apart from `SaveState`.
- `Realtime` with speed 0: windows live on, and the world stands still.
- `Path`, which also let the simulated player find its way through the maps in the tests.
- The same tests pass in both modes, and nothing worked in only one of them. The whole quest takes the simulated player 143 seconds of game time, and the test 0.7 s compiled and 2.8 s interpreted.
- Clear error messages, and `Decode` with `Encode` to complete scene files that have only the values that matter.
