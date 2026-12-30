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
		w.Mode("Connect", connectPlaces)
		w.Panel("Place", placePanel)
		w.Command("Duplicate", script.Shortcut{Key: "D"}, duplicatePlaces)
		w.Command("Delete", script.Shortcut{}, deletePlaces)
	})
}

// showMap is the preview, which the workbench has on its surface.
func showMap(p script.Preview, of script.Ref[WorldMap]) {
	m, _ := of.Get()
	for _, path := range m.Paths {
		from, ok := m.at(path.From)
		to, too := m.at(path.To)
		if ok && too {
			p.Show(path.From+" to "+path.To, m.PathTemplate, from, Connect{From: from, To: to})
		}
	}
	for _, place := range m.Places {
		p.Show(place.Key, m.PlaceTemplate, place.At, BePlace{Place: place, Selected: slices.Contains(p.Selected(), place.Key)})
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
	m.Places = append(m.Places, Place{Key: key, Name: "Place " + key, Kind: kind, At: stroke.Way[len(stroke.Way)-1]})
	t.Select(key)
}

func connectPlaces(t *script.Tool, m *WorldMap) {
	for _, p := range m.Places {
		t.Spot(p.Key, p.At)
	}
	for i, path := range m.Paths {
		from, _ := m.at(path.From)
		to, _ := m.at(path.To)
		if _, clicked := t.Line(path.From+" to "+path.To, []script.Vec2{from, to}); clicked {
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

// placePanel has the fields of the place that is selected.
func placePanel(t *script.Tool, m *WorldMap) {
	for i := range m.Places {
		if p := &m.Places[i]; slices.Equal(t.Selected(), []string{p.Key}) {
			t.Field(&p.Name)
			t.Field(&p.Kind)
			t.Field(&p.At)
			return
		}
	}
	t.Text(fmt.Sprintf("Places: %d", len(m.Places)))
	t.Text(fmt.Sprintf("Paths: %d", len(m.Paths)))
}

// duplicatePlaces copies what is selected, with the paths in between.
func duplicatePlaces(t *script.Tool, m *WorldMap) {
	copies := map[string]string{} // the key of each, by the one that it is a copy of
	var added []string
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
	gone := func(key string) bool { return slices.Contains(t.Selected(), key) }
	m.Places = slices.DeleteFunc(m.Places, func(p Place) bool { return gone(p.Key) })
	m.Paths = slices.DeleteFunc(m.Paths, func(p Path) bool { return gone(p.From) || gone(p.To) })
}

// newKey returns one that is higher than all others.
func (m WorldMap) newKey() string {
	highest := 0
	for _, p := range m.Places {
		if n, err := strconv.Atoi(p.Key); err == nil {
			highest = max(highest, n)
		}
	}
	return strconv.Itoa(highest + 1)
}

func (m WorldMap) connected(a, b string) bool {
	return slices.Contains(m.Paths, Path{From: a, To: b}) || slices.Contains(m.Paths, Path{From: b, To: a})
}
