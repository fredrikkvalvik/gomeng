# Plan 026: Previews

**Goal:** while you edit a card, an enemy or a tower, a picture of it is next to its values, drawn by the game itself, and it changes as you type.

I tried it on all 25 cards, enemies and towers of `defense`. Each was ready in about 15 ms, with the same scripts as in the game. It also showed that the name "Second Wind" is too long for its card.

A fresh agent reviewed the draft and tried it on `swarm` too. It found what a preview counts as failing, how the picture must be framed, and that the second game may share neither files nor file watchers with the real one.

## In scripts
1. **A game says how to show a type of data, with a function:**

   ```go
   func init() {
   	script.RegisterPreview(func(ctx script.Context, kind script.Ref[EnemyKind]) {
   		ctx.Send(ctx.Spawn("enemy", script.Vec2{}), BeEnemy{Kind: kind})
   	})
   }
   ```

   It makes what the game would make and sends what the game would send. It can also make several things.
   - A card is laid out in pixels, so its template gets a `Fixed` component. In the game it had that from the hand it is in.
2. **It is optional.** A type without such a function has a form and no picture, as today.
3. **Only the editor calls it.** A game that runs on its own never does.

## In the editor
4. **The picture is above the form** of the selected entry. The game chooses the part to show and the size: whatever is visible at first, as large as fits, and only whole steps for pixel art. Small things stay smaller than large ones. The part stays the same until the preview starts over, so nothing jumps.
5. **It moves.** Animations play, also while the game is paused. A click starts it over, and so does a preview in which nothing is left to see.
6. **Every change to the data starts it over with the new values,** also before you save. So do undo and a saved script.
7. **If the preview fails,** the reason is shown in its place. It does not disturb the game or fill the log. Failing means a script that stops, any warning or error, or nothing to see. A message that nobody handles is fine, because most of the game is not there.

## How it works
8. **A second, small game inside the running one,** with its own copy of the scripts. Messages of a preview therefore never reach the real game.
9. **It has the `Theme` of the global scene,** so texts and buttons are right, and nothing else of it. It is silent, what it stores is forgotten, and it cannot go to another scene.
10. **It starts when you first select an entry with a preview,** in the background. That takes about 0.6 s and 90 MB. Nothing runs while no preview is shown. Saved scripts are loaded once more for it, after the real game has them.

## Trying it on real games
11. `defense` gets previews for cards, enemies and towers, and `swarm` for enemies. Of a tower and of an enemy in `swarm`, few fields can be seen; the others change nothing in the picture. The name of Second Wind is made to fit.
12. A test opens the preview of every entry in all examples and fails if one has a problem. It runs in dev builds only, like the editor's side of a game.
13. **Guide:** a chapter, with an exercise: let the preview of an enemy show it wounded, so that its health bar is visible.

## Not included
- Small pictures in the rows of the table, and previews of templates and scenes.
- Clicking on things inside a preview.

## How you verify
1. `mise run editor defense`: open **enemies**, select the wolf, and choose another sheet. The picture follows at once.
2. Open **cards**, change a name and a cost, and undo it.
3. Follow the exercise in the guide.

## Outcome

Built as planned. The owner has tried it: "The preview looks really good".

- A test shows all 25 entries of `defense` and the enemies of `swarm`. In a real window, I tried an edit and undo, a sheet that does not exist, a new and a broken version of the script, a new version of the game, playing, `swarm`, and the exercise of the guide.
- Twelve new versions of the scripts in a row took no more memory than one. A preview that is running takes 6 µs per update, without drawing.
- Not measured: what drawing it and reading the picture back costs while a large scene plays.
- A type with a preview of which little can be seen, such as the enemies of `swarm`, still gets the whole picture. There is no way to hide it.
