# Plan 045: Previews are small scenes

**Goal:** a preview is a small scene of its own that a game sets up with one function. One looks around in it with the same controls as in any scene, in 2D and in 3D. Everything that one wants to look at while designing can then have a preview: a tower, a projectile in flight, a model, a particle effect.

It is the owner's idea. Today a preview is a picture with its own rules for what is in view, it leaves out 3D, and one cannot look around in it. A fresh agent tried the idea in a copy of the project: 3D with light, shadow and surroundings worked with today's drawing, and the scene and a preview together take less than half of the time that a frame has.

## In a game

```go
script.RegisterPreview(func(p script.Preview, key script.Ref[TowerKind]) {
	p.Spawn3D("range", script.Vec3{})                    // surroundings: a template
	target := p.Handle("Target", script.Vec2{X: 6})      // dragged in the preview, not saved
	p.Update(func(dt float64) {
		aim(p, key.Get(), target.Place())
	})
})
```

1. **One function for each type of data, as now.** It gets a `Preview`: all that a script's context can do, and three things more.
2. **`Handle`** is a place that the user can drag, to try things out, in 2D and in 3D. The editor remembers it by its name.
3. **`Update`** is called in every update, so the function can follow a handle and read its entry again.
4. **`StartOver`** begins again, for example when a shot has landed. A preview in which nothing is left to see starts over by itself, as now.
5. **Surroundings are a template,** such as a ground with a wall and a light, made in the editor like any other.
6. **It is in 3D as soon as something in it is.** Without a light of its own it gets a default one, and the first view is from the side and a little above.
7. What happens in a preview changes nothing in the game.

## In the editor

8. **Zoom, move and look around work as in the scene panel,** with the same keys, and with the same code: what looks around is taken out of the scene panel first, so that both can have it.
9. **The first view fits what is seen,** as now. Once the user has moved the view it stays, also for the next entry, until they press the key for "show everything".
10. **Play, pause, slower and start over** are buttons on it.
11. **While a field is dragged, the change shows at once,** without starting over. Letting go is one step to undo, and starts it over.
12. **The preview is a view of its own,** which can also be large at the side or at the bottom, like the others of plan 040. To begin with it is small, above the fields, as now.

## Steps, each useful alone

- Take looking around out of the scene panel. Nothing changes for the user.
- Previews with zoom, looking around, 3D and the buttons.
- `Handle`, `Update` and `StartOver`, and changes that show during a drag.
- The previews of the examples use it, `ferry` gets one with a model, and the guide describes it.

## Not included

Thumbnails and previews of a template or a model by itself (plan 047, but the message to the game has room for them), selecting and moving the entities of a preview, and drawing or clicking with a tool of the game.

## How you verify

1. Run `mise run editor defense`, select a tower, zoom and move in its preview, and pause it.
2. Run `mise run editor ferry`, select an entry with a model, and look around it.
3. Drag a value and see the preview follow at once.

## Outcome

Built. It waits for the owner's review. It is as planned, with these details:

- The preview is one of the views that every panel can show, from the menu on the panel's name. While one does, the small one above the values is gone.
- Clicking a preview no longer starts it over, since a drag looks around now. The button does. "Show all gizmos" is gone too: Shift+F shows everything, as in the scene.
- The time buttons are at the top left, and those for the view at the bottom right, so that they do not overlap in a narrow panel.
- Handles are remembered by table and name, until the editor closes the game.
- A preview without `Update` starts over during a drag, but keeps its view. In a pause, a drag shows as well.
- A drag in the curve editor shows in the preview at once, like that of a gizmo.
- The isles of `ferry` got the fields `Model` and `Animation` for their preview. The scene still has its own, so the two can differ.
- Measured on an M1 Max: the scene of `ferry` at 1600×900 takes 4.7 ms with reading its pixels back, and its preview 1.4 ms at 900×340 or 3 ms at 1600×900. A frame has 16.7 ms. An update of a preview takes 0.025 ms.
- `After` and other waiting is not possible in the preview's function itself. Use `Update`, or a script on an entity.
- Later, the owner asked for a preview that can be resized. The edge below it can be dragged, and the editor remembers the height with the sizes of the panels.
