# Making your own tools

The editor has fields for numbers and names, but your game may need more: a brush that plants trees, a button that makes a harder level out of an easy one, or lines that you drag. You can add such a **tool** to the editor yourself. It is a function in your scripts. You see it in the inspector as a button with its name, and a click on that opens it.

`script.RegisterTool` connects a function to a type. The editor shows the tool wherever that type is:

- **a script:** with the component of an entity that has the script,
- **a type of data:** with each entry of its table,
- **the type of a field:** next to each field of that type. That is how **Way** comes to every trajectory.

## Try it: how strong is a tower

A tower with a long pause needs more damage. This tool says how much damage a tower does in a second.

1. Open the game with `mise run editor defense`, click the arrow above the list, then **towers** under **Data**, and click the row of the cannon.
2. Leave the editor open. In `examples/defense/scripts/towers.go`, add `"fmt"` to the imports, and this at the start of `init`:

   ```go
   script.RegisterTool("Balance", func(t *script.Tool, k *TowerKind) {
   	by := t.Slider("By", 1, 1, 10)
   	if t.Button("Stronger") {
   		k.Damage += int(by)
   	}
   	if k.Pause > 0 {
   		t.Text(fmt.Sprintf("%.1f damage in a second", float64(k.Damage)/k.Pause))
   	}
   })
   ```

3. Save. After a moment there is a button **Balance** in the inspector. Click it, and it says 2.8 damage in a second.
4. Click **Stronger**. The value **Damage** goes up, and so does the text. Cmd+Z takes it back.
5. Change the name of the button in the code, and save. The tool in the editor changes too.

## What a tool can show

The function runs whenever the tool has to be shown, and once for everything that you do with it. It gets a copy of the value. Change that, and the editor stores what is different, as one step that Cmd+Z takes back. So a tool keeps nothing in variables of its own: a slider remembers its number itself.

| In the inspector | What it does |
|---|---|
| `t.Field(&k.Damage)` | Shows the usual row for a field, also for one deep inside, such as `&k.Levels[0].Count` |
| `t.Slider("By", 1, 0, 10)` | A number from 0 to 10, which begins at 1 |
| `t.Switch("Mirror", false)` | On or off |
| `t.Choice("Kind", "oak", "pine")` | A menu that remembers what is chosen |
| `t.Menu("Shape", "Arc", "Straight")` | A menu that does something once |
| `t.Button("Stronger")` | Is true when it was clicked |
| `t.Text("…")` | A line of text |
| `t.Row("wave 1", "Bats")` | A row that says Bats. A click selects the name `wave 1`, as a click on a handle does. It returns if that is selected, and `t.Selected()` has it too. |
| `t.Group("Wave 1", func() { … })` | A **section**: a title with controls below it. Two sections can have controls with the same name. |
| `t.FoldedGroup("More", func() { … })` | The same, but at first only the title shows. The small arrow in it opens the section. |

`t.SetData("hard", level)` stores a whole entry of data under a key, which can be a new one, and returns a reference to it. `script.NewEntryKey(text)` makes a key of text that your code has put together.

A tool can also show things in the scene, for a script, or in the [preview](21-previews.md), for data. Places count from the entity, or from the middle of the preview.

| In the scene or preview | What it does |
|---|---|
| `t.Handle("End", at)` | A place to drag. It returns where that is now, and if it is selected or was deleted. |
| `t.HandleOn("Top", plane, at, false)` | The same on a tilted or stretched plane, such as the wall of a house. In 3D, it is not there while you see the plane from its side. |
| `t.Turn("Side", plane, angle, 2)` | A handle to turn around the middle of a plane, here 2 units away from that. It returns the new angle in degrees, and if the user drags it. Circles show where it stops, as when you turn an entity. |
| `t.HandleAlong("Speed", from, way, 3)` | An arrow to drag along a line, which begins at `from` and goes in the direction `way`. Here it is 3 units along. It returns how far along it is now, and if the user drags it. In 3D, it is not there while the line leads to you. |
| `t.HandleAlongOn("Width", plane, way, 3)` | The same arrow on a plane. It begins in the middle of that. |
| `t.Line("Way", places)` | A line. It returns where it was double-clicked. |
| `t.LineOn("Frame", plane, places)` | A line on a plane, whose places count in the steps of that |
| `t.Dots(places)` | Small dots |
| `t.Stroke()` | What the user draws, from the press to where the pointer is now, see below |
| `t.Spot("Gate", at)` | A place that a stroke can begin or end at, and that cannot be dragged |
| `t.Brush(2)` | A brush that is 2 units wide. It returns the places of a stroke when that is done. |
| `t.Selected()`, `t.Select("End")` | The names of the selected handles, and another selection |
| `t.Spawn(g.Tree, at)` | Adds a template below the entity. `Tree` is a field with a `script.TemplateRef` |
| `t.Children()`, `t.Move`, `t.Remove` | What is below the entity, and changing that |
| `t.PreviewPlace("Target")` | Where a handle of the preview is |

The name of a handle, a spot or a row is a `script.MarkName`, and that is also what `t.Selected()`, `stroke.From` and `stroke.To` have. A text in quotes can be one as it is. `script.NewMarkName(text)` makes one of text that your code has put together, such as `script.NewMarkName(fmt.Sprint("Point ", i))`. If you use a name in more than one place, make it a constant: `const end script.MarkName = "End"`. Then you cannot mistype it in one of them.

`script.FacingPlane(middle)` is a plane that always faces the user, from whatever side they look at the 3D world. X goes to the right for them, and Y up. One step on it is one unit, so a frame of 2 by 2 on it fits around a picture of that size that faces the camera. It works in 2D too, and there Y also goes up:

```go
badge := script.FacingPlane(script.Vec3{Y: 3})
t.LineOn("Frame", badge, []script.Vec2{{X: -1, Y: -1}, {X: 1, Y: -1}, {X: 1, Y: 1}, {X: -1, Y: 1}, {X: -1, Y: -1}})
if far, moved := t.HandleAlongOn("Width", badge, script.Vec2{X: 1}, k.Width/2); moved {
	k.Width = 2 * far
}
```

`t.HandleOn` and `t.Turn` take such a plane too. The tool does not know where the user looks from, so the methods `At` and `Steps` of this plane say nothing useful.

`t.In3D()` says if the entity or the preview is in 3D. There, use `Handle3D`, `Line3D`, `Dots3D`, `Brush3D` and `Spawn3D`. `Brush3D` and `Stroke3D` draw on what is under the pointer, such as a hill. `Spot3D` is there too.

`t.HandleOver("tower 1", at)` is a handle in 3D that goes over what is under the pointer: drag it to the top of a hill, and it is on top of that. Where nothing is, it goes over the ground. Use it for things that stand on something. If the preview shows the thing itself with `p.Show3D`, give that the same name as the handle. Then the thing that you drag is not in its own way:

```go
p.Show3D("tower 1", m.Tower, m.At, nil) // in the preview
m.At = t.HandleOver("tower 1", m.At).At // in the tool
```

On the steep side of something, the place is just inside of it. So on a map of tiles, pointing at the side of a raised tile gives that tile.

Handles, lines, spots and dots that are made inside of a `t.Group` belong to that section. A click on the title of a section, or on one of its fields, selects it. What the other sections draw is then faint and cannot be dragged. Escape makes all of it bright again. What is made outside of any section is always bright. In a tool with many handles, this shows which of them belong to which values.

`stroke, ok := t.Stroke()` is for anything that one draws. While the button is down, the function runs again and again, each time with the value as it was before the press. So change the value as if the stroke were finished: the picture shows that, and only the end is stored, as one step to undo. Escape cancels.

- `stroke.Way` has all places so far, without gaps. After a click it has one.
- `stroke.From` and `stroke.To` are the names of the handle or spot where it began and where it is now. They are empty if there is none.
- `stroke.Done` is true when the button is up.

If a tool stops with an error, the panel shows it. One that never ends is stopped, and your game goes on. While the game plays, what a tool shows in the scene is hidden.

## Try it: a brush in a package

A tool that is useful for more than one game goes into a package of its own. Whoever imports that has the tool. Here you make a brush, and use it in two games.

1. Create `examples/ferry/scatter/scatter.go`:

```go
// Package scatter has a brush that places copies of a template.
package scatter

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Scatter{Wide: 2} })
	script.RegisterTool("Paint", paint)
}

// Scatter is for an entity that has what is painted below it.
type Scatter struct {
	Template script.TemplateRef
	Wide     float64 // how wide the brush is, in units
}

func (s *Scatter) ScriptName() string { return "Scatter" }

func paint(t *script.Tool, s *Scatter) {
	if t.In3D() {
		if stroke, ok := t.Brush3D(s.Wide); ok {
			for _, at := range stroke {
				t.Spawn3D(s.Template, at)
			}
		}
	} else if stroke, ok := t.Brush(s.Wide); ok {
		for _, at := range stroke {
			t.Spawn(s.Template, at)
		}
	}
	if t.Button("Remove all") {
		for _, child := range t.Children() {
			t.Remove(child.ID)
		}
	}
}
```

2. A game has the tool as soon as its scripts import the package. Create `examples/ferry/scripts/tools.go`:

```go
package scripts

import _ "github.com/fredrikkvalvik/gomeng/examples/ferry/scatter"
```

3. Open the game with `mise run editor ferry`, and go to the scene `day`. Add an entity with a `Transform3D` and the **Script: Scatter**. Set its **Template** to `rock` and **Wide** to 4.
4. Click **Paint**, and draw a line over the water. A dot shows where each rock will be. They appear when you let go.
5. Press Cmd+Z, and the whole stroke is gone. Escape cancels one that you have not finished, and pressed again it puts the brush away.
6. Now create the same file `tools.go` in `examples/bird/scripts`, and open that game with `mise run editor bird`. In the scene `main`, add an entity with the **Script: Scatter**, the **Template** `pipes` and **Wide** 80. Paint a row of pipes from left to right. It is the same tool, in 2D.

To share a package with others, put it in a Go module of its own, for example on GitHub. They add it with `go get`. The templates and images that it uses have to be in the game, which is why **Scatter** asks for a template and does not bring one.

`packages/trajectory` is made the same way. Its tool is in `tool.go`, and is a good one to read next.

Previous: [Explosions, fire and smoke](22-explosions.md) | Next: [Components and systems of a package](24-components-and-systems.md)
