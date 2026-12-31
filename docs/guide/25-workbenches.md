# Making a workbench

Every entry has a [workbench](21-previews.md#the-workbench-of-an-entry). For a type of data, you can give it panels of your own, and more: everything that one needs to design such an entry.

The towers of `examples/defense` have one. Open the game with `mise run editor defense`, click the arrow above the list, then **towers** under **Data**, and click the row of the cannon. Then click the button with the small window in the inspector:

- In the middle, the cannon shoots at an enemy. Drag the enemy, or the circle to change how far the cannon reaches.
- **Parts**, on the left, has what the cannon is made of. Click a picture to choose another one. Click **Way** to change how the ball flies.
- **Stats**, on the right, has its numbers, and says how many shots each enemy takes. Choose there which enemy the cannon shoots at.

This is all of the code that describes it, in `examples/defense/scripts/workbench.go`:

```go
script.RegisterWorkbench("Tower", func(w *script.Workbench[TowerKind]) {
	w.Panel("Parts", towerParts)
	w.Panel("Stats", towerStats)
})
```

- The surface always shows the [preview](21-previews.md) of the type. It is the same as the small one in the inspector.
- `Panel` gets a function like that of a tool, and can do all that a tool can. All panels get the same value, so a change in one shows in the others at once.
- `t.Field` with a field that has a tool of its own shows a button for that tool, such as **Way**.

The first panel starts on the left, the second on the right and the third at the bottom. After those come three that every workbench has: the **Inspector**, with all values of the entry, **Files** and the **Log**. The place with the Inspector is closed at first, because your panels have the values that matter most. Cmd+1, Cmd+2 and Cmd+3 open and close the places on the left, at the bottom and on the right. Click the name at the top of a panel to put another one there. The editor remembers where you had them, for all entries of the type.

If a panel stops with an error, it says so, and the other ones go on.

Two more functions are useful in a workbench, and work in any tool:

- `t.Entry[TowerKind]()` is a reference to the entry. With it, a panel can find what refers to the entry, or make it: the button **Make a card** of a new tower does that, with `t.SetData`.
- `script.Remember(t, "Enemy", start)` keeps something that is not part of the entry, such as what you try it on. It returns a pointer, and `t.Field` shows a row for that. Call it with the same name in another panel, or in the preview with `script.Remember(p, "Enemy", start)`, and that has the same value. It is gone when you close the window.

Three more things turn the surface into a place to draw in:

- `w.Mode("Connect", connect)` is a **mode**: a tool that works on the surface while it is chosen. A bar at the top of the surface has a button for each mode. What a mode shows with `t.Field` and the like is right below the bar.
- `w.Command("Duplicate", script.Shortcut{Key: "D"}, duplicate)` is a **command**: something that is done once. It is in the menu bar, in a menu with the name of the workbench. The shortcut is a letter or a digit, together with Cmd on a Mac and Ctrl elsewhere. `Shift: true` adds Shift, and `script.Shortcut{}` is for none. If the editor needs the same shortcut, the command has none, and the log says so. A command called `Delete` also runs with the key Delete.
- The **selection** is a list of names of handles and of rows in a panel, made with `t.Row`. All modes, panels and commands have the same one, with `t.Selected()`, and the preview has it with `p.Selected()`. Click a handle to select it, and hold Shift to add another. Drag over an empty place to select everything in a box, unless the mode uses `t.Stroke`. If you drag a handle that is selected, all that are selected come along.

## Try it: a workbench for the enemies

An enemy should be tough enough for the towers that it meets. This window says how often each tower has to hit it.

1. Open the game with `mise run editor defense`, and leave it open. Create `examples/defense/scripts/enemybench.go`, and save:

```go
package scripts

import (
	"fmt"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.RegisterWorkbench("Enemy", func(w *script.Workbench[EnemyKind]) {
		w.Panel("Strength", enemyStrength)
		w.Panel("Worth", func(t *script.Tool, e *EnemyKind) {
			t.Field(&e.Price)
			t.Field(&e.From)
			t.Field(&e.Hurts)
		})
	})
}

func enemyStrength(t *script.Tool, e *EnemyKind) {
	t.Field(&e.Health)
	t.Field(&e.Speed)
	if t.Button("Tougher") {
		e.Health += e.Health / 2
	}
	tower := script.Remember(t, "Tower", script.AllData[TowerKind]()[0]) // the archer
	t.Field(tower)
	if damage := towerOf(*tower).Damage; damage > 0 {
		t.Text(fmt.Sprintf("%d hits", (e.Health+damage-1)/damage))
	}
}
```

2. Click the arrow above the list, then **enemies** under **Data**, and click the row of the ogre. Click the button on the right of the line **enemies** in the inspector. The ogre walks in the middle, because enemies have a preview.
3. An archer needs 28 hits. Choose **cannon** next to **Tower**, and it is 11.
4. Click **Tougher**. The ogre has a health of 82 now, and the cannon needs 17 hits. Press Cmd+Z to take that back.
5. Click **Worth** at the top of the panel on the right, and choose **Files**. Close the window with Cmd+W, and open the one of the wolf. It has the files on the right too.
6. Change the text `"%d hits"` in the code to `"%d hits to beat it"`, and save. After a moment, the open window has the new text.

## Try it: gusts for the wind

A package can bring data too, with a preview, tools and a workbench, just as your scripts can. Whoever puts the package in a game has all of it in the editor. Here [the wind](24-components-and-systems.md#try-it-a-wind) gets gusts.

1. Open Coin Hunt in the editor, and leave it open. Create `wind/gust.go`, next to `wind.go`:

```go
package wind

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.RegisterData("gusts", func() Gust { return Gust{Way: script.Vec2{X: 100}, Seconds: 1} })
	script.RegisterPreview(preview)
	script.RegisterWorkbench("Gust", func(w *script.Workbench[Gust]) {
		w.Mode("Aim", aim)
		w.Panel("Strength", strength)
	})
}

// Gust is an entry of the table gusts: a short, strong wind.
type Gust struct {
	Way     script.Vec2        // units per second
	Seconds float64            `above:"0"`
	Shown   script.TemplateRef // what flies in the preview; it needs a Sail
}

// GustRef is how scripts and data say which gust they mean.
type GustRef struct{ script.Ref[Gust] }

// Blow lets a gust begin.
func Blow(in script.InGame, ref GustRef) {
	gust, _ := ref.Get()
	w := script.Loaded[*Weather](in)
	w.gust, w.left = ref, gust.Seconds
}

// preview lets the gust blow again and again.
func preview(p script.Preview, entry script.Ref[Gust]) {
	gust, _ := entry.Get()
	p.Spawn(gust.Shown, script.Vec2{})
	Blow(p, GustRef{entry})
	left := gust.Seconds + 1
	p.Update(func(dt float64) {
		if left -= dt; left < 0 {
			p.StartOver()
		}
	})
}

func aim(t *script.Tool, g *Gust) {
	g.Way = t.Handle("Way", g.Way).At
	t.Line("Path", []script.Vec2{{}, g.Way})
}

func strength(t *script.Tool, g *Gust) {
	t.Field(&g.Seconds)
	t.Field(&g.Shown)
	if t.Button("Stronger") {
		g.Way = g.Way.Mul(1.5)
	}
}
```

2. The game cannot be built until the wind knows about a gust that blows. In `wind/wind.go`, put `Blow`, `Gust` and `GustRef` in the list of `Compile`:

   ```go
   script.Compile(New, Turn, Blow, Settings{}, Sail{}, Gust{}, GustRef{})
   ```

   Give `Weather` two more fields:

   ```go
   gust GustRef
   left float64 // how many seconds the gust still blows
   ```

   And in `AfterScripts`, add this before the loop:

   ```go
   if w.left > 0 {
   	gust, _ := w.gust.Get()
   	way = way.Add(gust.Way)
   	w.left -= dt
   }
   ```

3. Let the leaf choose a gust. In `scripts/leaf.go`, change the type and the last method to this:

```go
// Leaf lets a gust blow when the player presses Enter.
type Leaf struct{ Gust wind.GustRef }

func (l *Leaf) press(ctx script.Context, pressed script.KeyPressed) {
	if pressed.Is(script.ActionConfirm) {
		wind.Blow(ctx, l.Gust)
	}
}
```

4. Create `data/gusts.toml`. The editor builds the game again, and then has the table:

```toml
format = 1

[[entry]]
key = "squall"
way = [100.0, 0.0]
```

5. In the scene `main`, select the entity `Leaf`. Next to **Gust**, choose `squall`. Then click **Make a template of it** above the list, type `leaf`, and press Enter.
6. Click the arrow above the list, then **gusts** under **Data**, and click the row of the squall. Next to **Shown**, choose `leaf`. The leaf flies in the picture.
7. Click the button on the right of the line **gusts** in the inspector. In the workbench, click **Aim** and zoom out until you see a circle at the end of a line. Drag it, and the leaf flies that way.
8. Click **Stronger** in the panel **Strength**. Press Cmd+Z to take it back.
9. In the main window, go back to `main` and press **Play**. Press Enter, and the gust takes the leaf along.

`GustRef` is the reference to a gust that everybody uses. A package names the references to its data like this, and lists them in `Compile`. In your scripts and your data, write `wind.GustRef`. `script.Ref[wind.Gust]` is refused, and the message says what to write.

Three rules are for a package that calls `Compile`:

- It has components, systems, data, blocks, tools, previews and workbenches, but no scripts. Those go into another package.
- It names the references to its data. If games need all entries, the package has a function that returns them, made with `script.AllData`.
- Its previews use `Show`, `Spawn` and `Send`, but not `Add` or `Announce`.

If the data of a package has [blocks](20-inside-an-entry.md#things-that-each-have-their-own-fields), all kinds of them come from the package.

When you change the package, the editor builds the game again, which takes a few seconds. Your changes to `data/gusts.toml` count at once.

Previous: [Components and systems of a package](24-components-and-systems.md) | Next: [Try it: draw a map](26-draw-a-map.md)
