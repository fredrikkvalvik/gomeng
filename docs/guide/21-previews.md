# Seeing an entry while you edit it

The numbers and names of a card say little about how it looks. The editor can show a **preview** of the selected entry, above its values: a small scene that has only that entry in it. Your game makes the scene, so you say what belongs in it. This is how `examples/defense` does that for its enemies:

```go
func init() {
	script.RegisterPreview(func(p script.Preview, enemy script.Ref[EnemyKind]) {
		kind, _ := enemy.Get()
		p.Show("enemy", kind.Template, script.Vec2{}, BeEnemy{Kind: enemy})
	})
}
```

`enemy` is the selected entry, and `Template` a field of it: the template that the game makes such an enemy from. `Show` says what there is to see, with four things:

- **an ID** of your choice, which each thing in the preview has for itself,
- **the template** that it is a copy of,
- **the place**: `script.Vec2{}` is the middle,
- **a message** that the copy gets, here the one that says which enemy it is, as in the game. Without one, write `nil`.

The scripts on the copy do the rest. You can show several things, and a template with a ground or a wall gives them surroundings.

The function runs again whenever the entry changes, also while you drag a value. What has the same ID stays the same entity, and gets the message again. What the function does not show any more goes away.

- Look around in it as in [the scene](30-editor-scene-and-values.md#looking-around): pinch or turn the wheel to zoom, and drag to move. The view stays as you left it, also when you select another entry. Cmd+0 goes back to the first view, and Shift+F shows everything.
- The buttons at the top pause it, slow it down and start it over. It also starts over whenever you save a script, and when nothing is left to see.
- Drag the edge below it to make it higher. To see it in a panel of its own, click the name at the top of one, such as **Files** at the bottom, and choose **Preview**.
- Its scripts run, also while the game is paused. An enemy walks on the spot, for example.
- Nothing else of your game is there: no map, no player, and no scripts of the global scene. Only its `Theme` counts. A message that nobody gets is therefore fine here, but a script that cannot go on without another entity stops.
- If a script stops, if there is any warning or if there is nothing to see, the reason is shown instead of the picture.
- There is no sound, `p.Store` forgets everything afterwards, and the preview cannot go to another scene.

A preview is in 3D as soon as something in it is. It has a light, unless you put one there. Dragging then turns the view around the middle. The isles of `examples/ferry` have such a preview, made with `p.Show3D`.

`p.Dark()` makes everything behind the preview black, in 2D and in 3D. That is good for what gives light, such as a fire.

Something that is laid out in pixels, such as a card with a text and a picture on it, needs the component `Fixed` on its topmost entity. If it is a child of something fixed in your game, it does not need that there, but in a preview it is alone.

## A preview of something that happens

A tower that shoots is more than a picture: something happens, one step after the other. For that, make the entities with `Spawn`, which works as in [any script](06-scripts-that-work-together.md#making-and-removing-entities). `p` can do everything that the `ctx` of a script can, for an entity in the middle of an empty scene. A preview that uses `Spawn` starts over when the entry changes. It has either `Show` or `Spawn`, not both.

## Try it: a wounded enemy

In `examples/defense`, an enemy has a small bar for its health, which shows only when it has been hit. Let the preview hit it.

1. Open the game with `mise run editor defense`, click the arrow above the list, then **enemies** under **Data**, and click the row of the ogre. It walks in the picture on the right.
2. Leave the editor open. In `examples/defense/scripts/enemies.go`, change the preview to this, and save:

   ```go
   script.RegisterPreview(func(p script.Preview, enemy script.Ref[EnemyKind]) {
   	kind, _ := enemy.Get()
   	walker := p.Spawn(kind.Template, script.Vec2{})
   	p.Send(walker, BeEnemy{Kind: enemy})
   	p.Send(walker, Hit{Damage: kind.Health / 2})
   })
   ```

3. After a moment, the ogre has a bar over its head that is half full.
4. Next to **Walk**, choose **wolf/walk**. The picture changes at once. Press Cmd+Z to get the ogre back.

## Trying things out in a preview

Some things only make sense together with something else: a shot needs a target. A **handle** is a place in the preview that you can drag, to try things out. It is not part of your data, but the editor remembers where you put it until you close the game.

`p.Handle("Place", script.Vec2{X: 1})` makes one with a name and the place where it begins. Its method `Place` says where it is now. In 3D, use `p.Handle3D`. A preview made with `Show` runs again when a handle moves, so it can show something at `place.Place()`.

With `Spawn`, look at the handle in every update: `p.Update` takes a function that is called then, with the seconds that have passed. `p.StartOver()` begins the preview again, for example when a shot has landed.

To try it, go on with the wounded enemy, and add this at the end of the function:

```go
place := p.Handle("Place", script.Vec2{X: 1})
p.Update(func(dt float64) {
	if e, ok := p.Entity(walker); ok {
		e.SetPosition(place.Place())
	}
})
```

The enemy is on a small circle now. Drag that, and the enemy comes along.

## Changing a value while the preview runs

A preview made with `Show` follows by itself. One with `Spawn` starts over with every step of a drag, unless it has `p.Update`: then read the entry inside that function, with `enemy.Get()`, and the change shows while you drag.

## See and drag a value in the preview

A [gizmo](04-settings-and-overlays.md#show-a-setting-in-the-scene) works for data too, in the preview. The tags are the same, and they can also be on the fields of a block. In `examples/defense`, this is how far a tower shoots:

```go
Range float64 `gizmo:"radius"` // how far it shoots, in units
```

The shape is drawn around the origin of the preview. In 3D, it lies on the ground.

- Click into the field, and the preview zooms out until its shape fits, unless you have moved the view yourself. Shift+F in the preview shows all shapes at once.
- Drag the shape to change the value. The preview shows it at once, and the rest of the game gets the new value when you let go. Escape cancels, and Cmd+Z takes it back afterwards.
- A dashed shape is a value that is not in the file: it is what an entry starts with. Dragging it puts it in the file.
- The preview has only the values of the entry itself. For those of an entry that it refers to, click the arrow next to that value.
- A circle is always round here, also if your game shows it as an oval because of a `Projection`.

## See what a script makes in the scene

A script that makes something in `Start`, such as a map, leaves the scene empty until you press **Play**. Give it the method `Preview`, and the editor shows that before:

```go
func (v *Forest) Start(ctx script.Context) { v.plant(ctx, random.NewSeed()) }

// Preview is only called by the editor.
func (v *Forest) Preview(p script.ScenePreview) { v.plant(p, p.Seed()) }

func (v *Forest) plant(ctx script.Context, seed int) {
	luck := random.New(seed, "trees")
	for range v.Trees {
		ctx.Spawn(v.Tree, script.Vec2{X: luck.Between(-5, 5), Y: luck.Between(-3, 3)})
	}
}
```

- **The fields of the script say what there is to see.** The editor calls `Preview` again when you change one of them, the data or the code. Nothing shows while a field is empty that must not be.
- **The same values always look the same.** `p.Seed()` is the same number each time, for [`random.New`](09-moving-and-luck.md). If the things that you spawn need luck as well, send them a seed in a message. Do not use `math/rand` here: it gives other numbers every time. Previews of data have `p.Seed()` too.
- **Nothing of it is in the scene file.** A click on a tree selects the entity with the script. With **Play**, the preview goes away, and the game begins with `Start`.
- **It stands still.** No time passes, and there is no sound. `Preview` sees its own entity and all data, but no other entities of the scene.
- **Use `p.Show` for many things.** It works as for data: what has the same ID stays, and only gets its message again. What you make with `Spawn` is made anew at each change.

[Draw a map](26-draw-a-map.md) has an example to follow.

## More scripts in a preview

Some things need more than a target. A tower of `examples/defense` asks who is in range, and the script `Horde` of the game answers: it sends the enemies, and knows where they are. An empty scene has no `Horde`, so the preview of a tower adds one. `p.Add` makes an entity with a script, straight from code:

```go
horde := &Horde{Coming: []script.Ref[EnemyKind]{enemy}}
p.Send(p.Add(horde, script.Vec2{}), WayFound{Way: []script.Vec2{from, {}}})
```

It takes the script with its fields filled in and a place, and returns the reference to the new entity. Here, one enemy is to come, and the message tells the horde which way it walks: from `from` to the middle, where the tower is.

The tower, the shot, the enemy and the horde are the ones of the game, so what you see is what the player gets. You can also add a script that only previews need: write it like any other, but do not `Register` it, and the editor does not offer it for entities. All of this preview is in `examples/defense/scripts/range.go`.

## Try it: how far a fireball reaches

A fireball hurts everything around it. How far is the value **Splash**.

1. Open the game with `mise run editor defense`, click the arrow above the list, then **towers** under **Data**, and click the row of the fireball.
2. Leave the editor open. In `examples/defense/scripts/towers.go`, add the tag to the field `Splash`, and save:

   ```go
   Splash float64 `gizmo:"radius"` // units around the hit in which everything is hurt, or 0
   ```

3. After a moment, there is a circle around the fireball. Click into the field **Splash** to see all of it. The dashed circle is its **Range**, which a fireball does not use.
4. Drag the inner circle. The number next to the pointer is the new value.
5. Press Cmd+Z to get the old one back.

## Draw how something flies

A **trajectory** says how something gets from one place to another: an arrow, a cannon ball, a coin that goes to the counter. It has a shape, which you draw in the preview, a speed, and a pace, which says when it is fast. It comes from the package `trajectory`, in `packages/trajectory`, which scripts import like any other. This is the field of the towers in `examples/defense`:

```go
import "github.com/fredrikkvalvik/gomeng/packages/trajectory"

type TowerKind struct {
	Flight trajectory.Trajectory
	// …
}
```

It fits any two places, so a script asks it where to be:

```go
takes := kind.Flight.Time(from, to) // in seconds
part := s.Flown / takes             // how much of that has passed, from 0 to 1
ctx.SetPosition(kind.Flight.At(part, from, to))
ctx.SetRotation(kind.Flight.Heading(part, from, to).Angle())
```

`Heading` is the direction in which it goes at that moment. `Time` divides the straight distance by the speed, so a high arc takes as long as a straight way. Without a speed it is 0, and the thing is there at once. You can also decide yourself how long it takes, such as half a second for every coin, and leave the speed empty. `to` can be another place each time, so a shot can follow an enemy that walks: ask for the time once, when it sets out. In 3D, use `Time3D`, `At3D` and `Heading3D`. An empty trajectory goes straight.

To see and draw it, the entry needs a [preview](#seeing-an-entry-while-you-edit-it) with two places to go between. `trajectory.Ends` puts two handles there:

```go
from, to := trajectory.Ends(p, script.Vec2{}, script.Vec2{X: 2})
```

In 3D, that is `trajectory.Ends3D`. If what shoots is always in the middle of the preview, `target := trajectory.Target(p, script.Vec2{X: 2})` makes only the second one. In the inspector, click **Way** next to the field. The preview then has a line, with a dot at equal times: where they are far apart, it is fast.

- Double-click on the line to add a point, and drag a point to move it. The preview shows it while you drag, and Escape cancels.
- Click a point to select it. Its place is then in the inspector too, with a switch that makes it a **Corner**, as where something bounces. Delete removes it.
- **Shape** has ready-made shapes.
- **Sideways** is for a game that is seen from above: the arc turns with the direction. Without it, an arc always goes up.
- **Fixed** makes an arc as high for a short way as for a long one. Its points then count in units, and otherwise in parts of the distance.
- **Speed** is in units per second, for a script that uses `Time`.
- **Pace** is a [curve](12-time.md#drawing-a-change). It says how far along the way it is, and has to begin with 0 and end with 1. Steep is fast.

## Try it: an arrow in an arc

The towers in `examples/defense` have a trajectory, `Flight`. The balls of the cannon fly in an arc, and the arrows of the archer straight.

1. Open the game with `mise run editor defense`, click the arrow above the list, then **towers** under **Data**, and click the row of the cannon. It shoots at a goblin, and whenever that is beaten, the next one comes. Click the turtle in the preview to see it more slowly.
2. Click **Way** next to **Flight**, and drag the point at the top of the arc. The next balls take the new way.
3. Click the row of the archer. Its line is straight. Click **Shape**, and choose **Arc**. The arrow points ahead all the way.
4. Click the line next to **Pace**, and double-click in the middle of the large picture. Drag the new point down. The dots on the way are now close together at the start, and the arrow gets faster and faster.
5. Change **Speed** to 4, and the arrow takes almost three times as long.
6. Drag the handle on the goblin. The arc gets larger with the distance. Outside of the circle, the goblin is too far away, and the archer waits.
7. Press Cmd+Z until the line is straight again.

## The workbench of an entry

A preview above the values is small, and it goes away when you select something else. So every entry also has a **workbench**: a window for working on that one entry, next to the main window of the editor. To open it, select the entry and click the button with a small window on it, to the right of the name of its table in the inspector, or press Cmd+E. That also works in [Go to anything](29-editor.md#go-to-anything), without selecting the entry first.

In the middle of a workbench is its **surface**, which shows the preview, large. Around it are **panels**. One of them is the **Inspector**, with the values and tools of the entry. If the table has no preview, the inspector is in the middle. A game can have [panels of its own](25-workbenches.md) for a type of data. The towers of `examples/defense` do.

- While the workbench is open, you change the entry there. The main window shows every change at once, but its fields for that entry are locked. The button there brings the workbench to the front.
- The workbench also gets the entries that only this one refers to, and every other entry that you change in it.
- Cmd+Z takes back what you did in the window that you are in, but not the making of the entry itself. After you close a window, the main one can take back what was done there.
- Cmd+S saves the whole project, from any window.
- Cmd+W closes a workbench. Closing the main window, or opening another project, closes them all.
- A new key for the entry can only be typed in the main window, while the entry is not open elsewhere.

## Try it: aim the cannon in a large picture

1. Open the game with `mise run editor defense`, click the arrow above the list, then **towers** under **Data**, and click the row of the cannon.
2. Click the button on the right of the line **towers** in the inspector. Its workbench opens, with the cannon in the middle.
3. Click **Way** next to **Flight** in the panel **Parts** there, and drag the point at the top of the arc.
4. Click the main window. The row of the cannon is faded and its values cannot be changed. Select the archer, and drag the number next to **Range**.
5. Go back to the workbench of the cannon and press Cmd+Z. The arc is as it was, and the archer keeps its new range. Press Cmd+Z in the main window, and that is as before too.
6. Close the workbench of the cannon with Cmd+W. Its values can be changed in the main window again.

Previous: [What goes inside an entry](20-inside-an-entry.md) | Next: [Explosions, fire and smoke](22-explosions.md)
