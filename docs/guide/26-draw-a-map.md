# Try it: draw a map

Many games have a map with places and paths between them. Here you make an editor for such maps, in a game of your own.

**What a map is**

1. Make a new game with the name `Map Maker`, as in [Your first own game](05-first-own-game.md), and leave it open in the editor.
2. A place on the map looks the same each time, so it is a template. Create the file `templates/place.toml`, with a square, a frame that shows when the place is selected, and a name:

```toml
format = 1

[[entity]]
id = "place1"
name = "Place"
layer = 1

[[entity.component]]
type = "Panel"
size = [24.0, 24.0]
color = "#c0503c"

[[entity.component]]
type = "Script"
name = "PlaceView"
fields = { Name = { entity = "name01" }, Ring = { entity = "ring01" } }

[[entity]]
id = "ring01"
name = "Ring"
parent = "place1"
hidden = true
layer = -1

[[entity.component]]
type = "Panel"
size = [32.0, 32.0]
color = "#f5be3c"

[[entity]]
id = "name01"
name = "Name"
parent = "place1"
position = [0.0, 26.0]

[[entity.component]]
type = "Text"
text = "Name"
size = 13.0
color = "#ffffff"
align = "center"
```

Its script has two fields that refer to the other two entities. In a file, that is the `id` of an entity.

3. A path is a thin line. Create `templates/path.toml`:

```toml
format = 1

[[entity]]
id = "path01"
name = "Path"

[[entity.component]]
type = "Panel"
size = [16.0, 4.0]
color = "#8a7a5c"

[[entity.component]]
type = "Script"
name = "PathView"
```

4. Create `scripts/maps.go`. A map is an entry of data with a list of places and a list of paths. The scripts at the end make a template look like its place or path:

```go
package scripts

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.RegisterData("maps", func() WorldMap { return WorldMap{} })
	script.Register(func() script.Script { return &PlaceView{} })
	script.Register(func() script.Script { return &PathView{} })
}

// WorldMap is an entry of the table maps.
type WorldMap struct {
	PlaceTemplate script.TemplateRef // what a place is made from
	PathTemplate  script.TemplateRef
	Places        []Place
	Paths         []Path
}

// Place is somewhere to go on a map.
type Place struct {
	Key  script.MarkName // what paths and the handles in the editor call it
	Name string
	Kind PlaceKind
	At   script.Vec2
}

// PlaceKind is what waits at a place.
type PlaceKind string

func (PlaceKind) Choices() []string { return []string{"fight", "shop", "boss"} }

// Path connects two places, by their keys.
type Path struct{ From, To script.MarkName }

// at returns where a place is.
func (m WorldMap) at(key script.MarkName) (at script.Vec2, ok bool) {
	for _, p := range m.Places {
		if p.Key == key {
			return p.At, true
		}
	}
	return at, false
}

// BePlace tells an entity which place it is.
type BePlace struct {
	Place    Place
	Selected bool // in the editor
}

// PlaceView is on the template place.
type PlaceView struct{ Name, Ring script.EntityRef }

func (v *PlaceView) ScriptName() string { return "PlaceView" }

func (v *PlaceView) Handlers() []script.Handler { return []script.Handler{script.On(v.be)} }

func (v *PlaceView) be(ctx script.Context, m BePlace) {
	ctx.SetPosition(m.Place.At)
	if panel, ok := script.Get[script.Panel](ctx); ok {
		panel.Color = map[PlaceKind]script.HexColor{"shop": "#3c8ac0", "boss": "#8a4cc0"}[m.Place.Kind]
		if panel.Color == "" {
			panel.Color = "#c0503c"
		}
		script.Set(ctx, panel)
	}
	if name, ok := ctx.Entity(v.Name); ok {
		name.SetText(m.Place.Name)
	}
	if ring, ok := ctx.Entity(v.Ring); ok {
		ring.SetHidden(!m.Selected)
	}
}

// Connect tells an entity which places it is the path between.
type Connect struct{ From, To script.Vec2 }

// PathView is on the template path.
type PathView struct{}

func (v *PathView) ScriptName() string { return "PathView" }

func (v *PathView) Handlers() []script.Handler { return []script.Handler{script.On(v.be)} }

func (v *PathView) be(ctx script.Context, m Connect) {
	way := m.To.Sub(m.From)
	ctx.SetPosition(m.From.Mix(m.To, 0.5))
	ctx.SetRotation(math.Atan2(way.Y, way.X) * 180 / math.Pi)
	if panel, ok := script.Get[script.Panel](ctx); ok {
		panel.Size.X = way.Length()
		script.Set(ctx, panel)
	}
}
```

5. Save. In the editor, click the arrow above the list. There is a table **maps** now. Click it, and then the plus above the table. Change the **Key** of the new entry on the right to `forest`, and press Enter. Choose `place` for **Place Template** and `path` for **Path Template**.

**Places**

6. Create `scripts/workbench.go`, and save:

```go
package scripts

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.RegisterPreview(showMap)
	script.RegisterWorkbench("Map", func(w *script.Workbench[WorldMap]) {
		w.Mode("Select", selectPlaces)
		w.Mode("Add", addPlaces)
		w.Panel("Place", placePanel)
	})
}

// showMap is the preview, which the workbench has on its surface.
func showMap(p script.Preview, of script.Ref[WorldMap]) {
	m, _ := of.Get()
	for _, path := range m.Paths {
		from, ok := m.at(path.From)
		to, too := m.at(path.To)
		if ok && too {
			p.Show(string(path.From+" to "+path.To), m.PathTemplate, from, Connect{From: from, To: to})
		}
	}
	for _, place := range m.Places {
		p.Show(string(place.Key), m.PlaceTemplate, place.At, BePlace{Place: place, Selected: slices.Contains(p.Selected(), place.Key)})
	}
}

func selectPlaces(t *script.Tool, m *WorldMap) {
	for i := range m.Places {
		m.Places[i].At = t.Handle(m.Places[i].Key, m.Places[i].At).At
	}
}

func addPlaces(t *script.Tool, m *WorldMap) {
	kind := PlaceKind(t.Choice("Kind", PlaceKind("").Choices()...))
	stroke, ok := t.Stroke()
	if !ok {
		return
	}
	key := m.newKey()
	m.Places = append(m.Places, Place{Key: key, Name: "Place " + string(key), Kind: kind, At: stroke.Way[len(stroke.Way)-1]})
	t.Select(key)
}

// placePanel has the fields of the place that is selected.
func placePanel(t *script.Tool, m *WorldMap) {
	for i := range m.Places {
		if p := &m.Places[i]; slices.Equal(t.Selected(), []script.MarkName{p.Key}) {
			t.Field(&p.Name)
			t.Field(&p.Kind)
			t.Field(&p.At)
			return
		}
	}
	t.Text(fmt.Sprintf("Places: %d", len(m.Places)))
	t.Text(fmt.Sprintf("Paths: %d", len(m.Paths)))
}

// newKey returns one that is higher than all others.
func (m WorldMap) newKey() script.MarkName {
	highest := 0
	for _, p := range m.Places {
		if n, err := strconv.Atoi(string(p.Key)); err == nil {
			highest = max(highest, n)
		}
	}
	return script.NewMarkName(strconv.Itoa(highest + 1))
}
```

`showMap` says what is there. It uses [`Show`](21-previews.md) once for each place and path. As long as the map is empty, the surface has the screen of the game. As for the others, `selectPlaces` gives each place a handle with its key as the name, `addPlaces` puts a new one where the stroke is, and `placePanel` has the fields of the place that is selected.

7. Click the row of `forest`, and then the button with the small window, on the right of the line **maps** in the inspector. The window shows the empty screen of the game, with **Select** and **Add** above it.
8. Click **Add**, and click three times on the surface. If you hold the button, the new place follows the pointer until you let go.
9. Click **Select**, and drag a place. Then drag over an empty part, so that the box touches two places. Both have a yellow frame. Drag one of them, and the other comes along.
10. Click a place that is not selected, and change its **Name** and **Kind** in the panel **Place**.
11. Press Cmd+Z a few times. Each press takes back one thing that you did. Press Cmd+Shift+Z to do them again.

**Paths**

12. To draw a path, one drags from a place to another. Add these two functions:

```go
func connectPlaces(t *script.Tool, m *WorldMap) {
	for _, p := range m.Places {
		t.Spot(p.Key, p.At)
	}
	for i, path := range m.Paths {
		from, _ := m.at(path.From)
		to, _ := m.at(path.To)
		if _, clicked := t.Line(string(path.From+" to "+path.To), []script.Vec2{from, to}); clicked {
			m.Paths = slices.Delete(m.Paths, i, i+1)
			return
		}
	}
	stroke, ok := t.Stroke()
	if !ok || stroke.From == "" {
		return
	}
	if !stroke.Done {
		t.Line("New path", []script.Vec2{stroke.Way[0], stroke.Way[len(stroke.Way)-1]})
	}
	if stroke.To != "" && stroke.To != stroke.From && !m.connected(stroke.From, stroke.To) {
		m.Paths = append(m.Paths, Path{From: stroke.From, To: stroke.To})
	}
}

func (m WorldMap) connected(a, b script.MarkName) bool {
	return slices.Contains(m.Paths, Path{From: a, To: b}) || slices.Contains(m.Paths, Path{From: b, To: a})
}
```

13. Add the mode below the other two, and save:

```go
w.Mode("Connect", connectPlaces)
```

14. Click **Connect**, and drag from one place to another. A line follows the pointer. Double-click a path to remove it.

**Copying and deleting**

15. Add two commands:

```go
// duplicatePlaces copies what is selected, with the paths in between.
func duplicatePlaces(t *script.Tool, m *WorldMap) {
	copies := map[script.MarkName]script.MarkName{} // the key of each, by the one that it is a copy of
	var added []script.MarkName
	for _, p := range m.Places {
		if slices.Contains(t.Selected(), p.Key) {
			key := m.newKey()
			copies[p.Key], added = key, append(added, key)
			p.Key, p.At = key, p.At.Add(script.Vec2{X: 40, Y: 40})
			m.Places = append(m.Places, p)
		}
	}
	for _, path := range m.Paths {
		if from, to := copies[path.From], copies[path.To]; from != "" && to != "" {
			m.Paths = append(m.Paths, Path{From: from, To: to})
		}
	}
	t.Select(added...)
}

// deletePlaces removes what is selected, and the paths to it.
func deletePlaces(t *script.Tool, m *WorldMap) {
	gone := func(key script.MarkName) bool { return slices.Contains(t.Selected(), key) }
	m.Places = slices.DeleteFunc(m.Places, func(p Place) bool { return gone(p.Key) })
	m.Paths = slices.DeleteFunc(m.Paths, func(p Path) bool { return gone(p.From) || gone(p.To) })
}
```

16. Add them below the panel, and save:

```go
w.Command("Duplicate", script.Shortcut{Key: "D"}, duplicatePlaces)
w.Command("Delete", script.Shortcut{}, deletePlaces)
```

17. Click **Select**, draw a box around two places that have a path, and press Cmd+D. The copies are selected, so you can drag them away at once. Press Delete, and they are gone. The menu bar has both in the menu **Map**.

**In the game**

18. A script puts the map into a scene. Add this to `scripts/maps.go`:

```go
// MapView shows a map in the game.
type MapView struct{ Map script.Ref[WorldMap] }

func (v *MapView) ScriptName() string { return "MapView" }

func (v *MapView) Start(ctx script.Context) { v.draw(ctx) }

// Preview is what the editor shows before you press Play.
func (v *MapView) Preview(p script.ScenePreview) { v.draw(p) }

func (v *MapView) draw(ctx script.Context) {
	m, _ := v.Map.Get()
	for _, path := range m.Paths {
		from, ok := m.at(path.From)
		to, too := m.at(path.To)
		if ok && too {
			ctx.Send(ctx.Spawn(m.PathTemplate, from), Connect{From: from, To: to})
		}
	}
	for _, p := range m.Places {
		ctx.Send(ctx.Spawn(m.PlaceTemplate, p.At), BePlace{Place: p})
	}
}
```

19. Register it in `init`, next to the others, and save:

```go
script.Register(func() script.Script { return &MapView{} })
```

20. In the main window, open the scene `main`. Add an entity with the **Script: MapView**, and choose `forest` next to **Map**. The map is in the scene at once, because the script has a [`Preview`](21-previews.md#see-what-a-script-makes-in-the-scene). Move a place in the workbench, and it moves here too.
21. Press Cmd+S, and click **Play**. Now `Start` has made the map.

Previous: [Making a workbench](25-workbenches.md) | Next: [Saving](27-saving.md)
