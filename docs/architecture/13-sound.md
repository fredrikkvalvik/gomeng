# Sound

Two sides share the work. `packages/sound` keeps the books: what plays, how far it is, how it fades, and what the player's volume does to it. The engine makes that audible, and knows nothing of scenes, entities or music.

**Between them** is a list. After each update of the real game, `game.hear` asks every system that has `Sounds` for its list of `api.Voice`, joins them, and gives the result to `sounds.follow` in `sound.go`.

- A voice with an ID that was not in the last list begins, at the place `At` in its file. After that it plays on by itself, and only its volume, pitch, side and `Held` are followed.
- A voice that is no longer there is stopped. If it was at the end of its file, it is heard to that end, because what is heard is a little behind the list.
- So a system that is stopped falls silent. Over a reload, the new system lists the same IDs, and nothing is interrupted. `game.Load` cuts all sounds, and the next list starts them again where they were.
- Previews run `step` and not `play`, so nobody asks for their lists. Time passes for their sounds all the same.
- `check` refuses what is wrong with a voice, and the log says it once. The others play on.
- `script.Audio` is the part of the engine that tells a package how long a file is.

**The device.** Only if `sounds` is `audible` does it open the computer's sound device, at the first sound. Tests and windowless games are not, and follow the lists all the same. Nor is a game whose device fails: `follow` asks it for its error. The device is that of `oto`, of which there can be only one. An `oto` player goes silent when nothing refers to it any more, so `sounds.last` keeps those whose voice is over until they have played what they had read.

- **`mixer`** in `mixer.go` turns voices into what is heard. All loops share one, because players of their own would start up to a buffer apart. Every other sound has its own, so that it starts at once. The sound device reads them from its own goroutine. `mixer.set` hands over all changes of an update together; a `tape` belongs to that goroutine from then on.
- **No jumps.** A tape glides to a new volume and pitch, and takes 5 ms to stop or go on. All tapes take the same number of frames for that, so layers stay together.
- **`buffered`** is 100 ms. At 40 and 60 ms there were gaps on a busy computer. A change is heard after 0.1 to 0.3 s.
- Files up to `longFile` seconds are decoded once and kept. Longer ones are decoded while they play. `soundfile.Open` gives a stream with the rate of the device for both.

**`packages/sound`** has one system, `Mixer` in `mixer.go`. `sound.go` is what games use.

- In `AfterUpdate`, all goes by the player's time. A loop leaves when `Running.Run` of its entity is no longer what it was: the entity is gone, or its scene has ended or started over. It stands still while `Running.Speed` of its entity is 0.
- A `Music` component is a voice without an entity, so it never stands still, and does not count among the loops. `followMusic` finds it by its file: the same music in the next scene plays on.
- `Hear` gets every `Pressed` from the engine, and plays the closest `Buttons`.
- A sound that started less than `apart` ago, or that can be heard `mostAlike` times already, is left out.
- A voice does not move on in the update in which it begins, or its first moment would never be heard.
- `SaveState` has all voices and the volumes. The volumes are also on the disk, as `sound/volume`, half a second after their last change.

Previous: [Physics](12-physics.md) | Next: [In-game UI and input](14-ui-and-input.md)
