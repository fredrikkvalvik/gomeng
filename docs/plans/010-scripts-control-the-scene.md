# 010: Scripts control the scene (milestone 6, part 1 of 5)

**Goal:** a small wave of enemies appears by itself, a tower removes them one by one, and when they are gone the game goes to another scene and remembers the score.

## 1. Measure first
- Interpreted scripts are slower than compiled ones, and I don't know yet how many we can run. I measure 100, 500 and 2,000 moving entities with a script each, in both modes. I also measure what creating and removing entities costs. If that is too slow, the engine can reuse removed ones behind `Spawn` (pooling), without changes to scripts.
- If dev builds can't keep 60 updates a second with 500, I stop and show you the numbers and options.

## 2. Templates
- A **template** is an entity with its components and children, stored in a file of its own to make copies from. Other engines call it a prefab.
- It has the same format as a scene, and lives in a `templates` folder. You open and edit it in the editor like a scene, from the same menu.
- The one rule: a template has exactly one entity at the top.

## 3. What scripts can do
- `ctx.Spawn("enemy", position)` makes a copy of a template, and `Destroy` removes an entity and its children. These are only the basic building blocks: when to remove something, such as after its effects are done, is up to the game.
- `ctx.Entity(id)` and `ctx.Find("Base")` get another entity, to read and set its position. Scripts keep the ID, not the entity, so this survives a code reload.
- Scripts talk to each other with **messages**, see section 4.
- `ctx.SwitchScene("battle")` goes to another scene.
- A game can have a **global scene** that is always there, under whichever scene is open. Its scripts keep running and keep their state when the scene switches, so this is where gold, the deck and the score live.
- New and removed entities and scene switches take effect at the end of the update, so a script never sees the scene change halfway through, and an entity can still be used by everyone during the update that removes it.

## 4. How scripts talk to each other
Every script will depend on this, so it is decided on its own, before the rest is built.
- **Decoupled:** a script sends a message to an entity and doesn't know which script handles it, or if any does. A tower can hurt anything that understands damage.
- **Easy to trace:** a message is a Go type, such as `Damage{Amount: 5}`, not a text like `"damage"`. The compiler finds typos, and your code editor finds everyone who sends or handles it.
- **Two directions:** send to one entity ("take damage"), or announce to whoever listens ("an enemy died"). The one who announces doesn't know the listeners.
- **State in one place:** a script in the global scene listens for announcements and is the only one that changes the game's state. An enemy announces `EnemyDied{Reward: 5}`, the global script adds the gold and announces `GoldChanged{Gold: 55}`, and whatever shows the gold listens to that. No other script can write to that state.
- **Predictable:** messages arrive at one fixed moment in the update, in the order they were sent. A message to an entity that is gone is dropped, and one that nobody handles gives a warning in the log.
- I first try this in both modes, because I don't know yet if such types pass safely through the interpreter. Then I show you the tower and enemy scripts written this way, and you decide before I go on.

## 5. In the editor
- Entities made by scripts appear dimmed in the list and can be selected. Their live values show, but can't be edited, and they are never saved.
- If the game goes to another scene, the status bar says which. The scene you have open stays, and edits to it reach the game after **Stop**.
- The global scene is opened and edited like any other.
- **Stop** brings back the open scene, and the global scene as you edited it.
- Spawned entities, the global scene's state and the current scene survive a change to compiled code, like everything else does now.

## 6. Example, tests and docs
- A new example, `examples/waves`, does what the goal says. `mover` stays the smallest example.
- Script behaviour is tested by the same tests in both modes. Fast tests cover spawning, removing during an update, messages to something that is gone, the global scene's state, and Stop after a scene switch.
- The guide gets a chapter on templates and on scripts that work together. The working docs follow the code.

## Not included
Placing copies of a template in a scene that follow later changes to it, searching by distance or tag, loading screens, and everything in parts 2 to 5.

## How you verify
1. Open `examples/waves` and press Play: enemies appear, the tower removes them, and the next scene shows.
2. While it plays, change the enemy's speed in its script: the ones on screen follow.
3. Select an enemy in the list, then press Stop: all enemies are gone, and the scene is as you left it.
4. Open the enemy template, change its image and save. The next Play uses it.

## Decided at sign-off

Templates are files of their own, and part 1 comes first. The owner signed off without objections to either.

## Outcome

Done 2026-12-27. The owner tested it: it all works.

**Measured first, 2026-12-27, on an M1 Max.** `Manager.Update` with the `Mover` script on every entity, without drawing. An update has 16.7 ms.

| Scripts | Compiled | Interpreted |
|---|---|---|
| 100 | under 0.01 ms | 0.3 ms |
| 500 | 0.01 ms | 1.4 ms |
| 2,000 | 0.06 ms | 5.7 ms |

Making or removing a script takes a few microseconds, so there is no pooling.

**Message trial, 2026-12-27.** A tower, two enemies, a bank and a label talked with Go types as messages, with the same result in both modes. The messages stay inside `script.Host`, so they never cross between interpreted and compiled code. 500 announcements at once among 505 scripts took 28 ms interpreted, because each looked at every script.

**Decided, 2026-12-27.** The owner preferred the way Laravel for Go does events: a method per message, wrapped in `script.On`, and chosen by its argument's type. It takes 0.3 ms for the same 500 announcements. It also needed generics in interpreted code, which turned out to work, so the rule against them is gone.

**Added while building.** The owner saw the list of entities fill up with coins, so what scripts make is grouped by name, with a count, and entities of other scenes by scene.

**Checked.** The example `waves` plays to the end in both modes, and a test does the guide's boss exercise with the real game. In the real window, with simulated input: playing, selecting running entities in the list and the scene, switching scenes, a change to `main.go` while in another scene, and Stop.
