package settings

import "maps"

// Overlays says which overlays the user sees over the game: lines that players do not see, such as
// those around colliders.
type Overlays struct {
	On           bool            `toml:"on"` // the others count only then
	HidePictures bool            `toml:"hide-pictures"`
	Chosen       map[string]bool `toml:"chosen"` // by name, never changed in place, because views share it
}

// Any says if there is something to turn on.
func (o Overlays) Any() bool { return o.HidePictures || len(o.Chosen) > 0 }

// Equal says if they show the same.
func (o Overlays) Equal(other Overlays) bool {
	return o.On == other.On && o.HidePictures == other.HidePictures && maps.Equal(o.Chosen, other.Chosen)
}

// With returns them with one that is chosen or not. Choosing one turns them on.
func (o Overlays) With(name string, chosen bool) Overlays {
	o.Chosen = maps.Clone(o.Chosen)
	if !chosen {
		delete(o.Chosen, name)
		return o
	}
	if o.Chosen == nil {
		o.Chosen = map[string]bool{}
	}
	o.Chosen[name], o.On = true, true
	return o
}
