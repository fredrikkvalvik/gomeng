# Plan 015: Proof games (milestone 7)

**Goal:** four small games in different genres, each finished in about ten minutes, and one shared list of what the engine lacks.

## 1. The games

| Folder in `examples` | Genre | The game |
|---|---|---|
| `defense` | Deck-building tower defense | Cards, towers, a castle, and 6 waves with a boss |
| `quest` | RPG | A village and a cave, talking, items, turn-based fights, a boss |
| `climb` | Platformer | Three short levels with jumps, spikes, coins and enemies |
| `swarm` | Action | Survive ten minutes of growing swarms, and choose upgrades |

## 2. First, what they all need
- Keyboard input for scripts.
- Finding all entities with a name.

## 3. Then one agent per game, at the same time
- Each has a fresh context and its own worktree, and knows only its assignment and the docs. That also tests the guide.
- Each builds only its own folder and its own tests. Art and sounds from `cards` and `waves` may be reused.
- They do not change the engine, or there would be four solutions to the same problem. They write down what was missing and how they got around it.
- Each game has a start, a way to win and to lose, saving where it makes sense, and a test that plays it in both modes.

## 4. Then bring it together
- Review each game, try it in the real editor, and merge them one at a time.
- Combine the four lists. What several games ran into comes first. The owner decides what gets built, in a plan of its own.

## Not included
Physics, gamepads, and building for Linux and Windows.

## How the owner verifies
Play each game to the end, and say what feels wrong. Then go through the list together.

## Decided at sign-off
- Four agents in parallel, each in its own worktree. The tower defense is one of the four.
- Platformers and action games are now wanted as tests of the engine, although the brief ruled them out.

## Outcome

The four games are built and merged, and wait for the owner to play them. What they were missing is in [015-findings](015-findings/README.md).

- The keyboard and `FindAll` came first, as planned. No agent changed the engine.
- Each game has a test that plays it to the end in both modes. That of `swarm` is shortened: its ten minutes pass 8 times as fast.
- Checked: all tests, and a few seconds of each game in the real editor. Not checked: how they feel, how hard they are, and how they sound.
- Fixed while merging: hints in `climb` that could not be read in front of clouds.
