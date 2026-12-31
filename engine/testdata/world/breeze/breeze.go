// Package breeze is a small system for the engine's tests: a wind that carries things.
package breeze

import (
	"github.com/fredrikkvalvik/gomeng/engine/icon"
	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Compile(New, Carry, Blown, WhenBlown, Settings{}, Moved{}, Weather{}, Sail{})
	script.RegisterComponent(func() Sail { return Sail{Way: script.Vec2{X: 10}, Weight: 1} }, script.WithIcon(icon.Wind))
}

// Sail makes the wind move an entity from the beginning.
type Sail struct {
	Way    script.Vec2     `gizmo:"point"` // in a second
	Weight float64         `above:"0" most:"100"`
	Sound  script.SoundRef `optional:"true"` // of the cloth
	Far    float64         // how far the wind has moved it
}

// Settings are for the whole game.
type Settings struct {
	Strength float64 // of the wind; 0 is 1
	// Gust says how much stronger the wind is after some seconds.
	Gust func(seconds float64) float64
}

// Moved is sent to what the wind has moved.
type Moved struct{ Distance float64 }

// Weather is the wind of one game.
type Weather struct {
	settings Settings
	kept     kept
	then     []func()
}

type kept struct {
	Seconds float64
	Ways    map[script.EntityRef]script.Vec2 // by entity
}

// New makes a wind for every game.
func New(settings Settings) script.Loader {
	if settings.Strength < 0 {
		panic("the wind cannot be weaker than 0")
	}
	if settings.Strength == 0 {
		settings.Strength = 1
	}
	return script.NewLoader(func() *Weather {
		return &Weather{settings: settings, kept: kept{Ways: map[script.EntityRef]script.Vec2{}}}
	})
}

// Carry lets the wind move something from now on, by so much in a second.
func Carry(on script.Subject, way script.Vec2) { script.Loaded[*Weather](on).kept.Ways[on.Ref()] = way }

// Blown says for how many seconds the wind has blown.
func Blown(in script.InGame) float64 { return script.Loaded[*Weather](in).kept.Seconds }

// WhenBlown calls do once, in the next AfterScripts.
func WhenBlown(in script.InGame, do func()) {
	w := script.Loaded[*Weather](in)
	w.then = append(w.then, do)
}

// AfterScripts moves what is carried.
func (w *Weather) AfterScripts(game script.Game, dt float64) {
	w.kept.Seconds += dt
	then := w.then
	w.then = nil
	for _, do := range then {
		do()
	}
	strength := w.settings.Strength
	if w.settings.Gust != nil {
		strength *= w.settings.Gust(w.kept.Seconds)
	}
	for on, way := range w.kept.Ways {
		e, ok := game.Entity(on)
		if !ok {
			delete(w.kept.Ways, on)
			continue
		}
		by := way.Mul(strength * dt)
		e.SetPosition(e.Position().Add(by))
		game.Send(on, Moved{Distance: by.Length()})
	}
	for e, sail := range script.All[Sail](game) {
		by := sail.Way.Mul(strength * dt / sail.Weight)
		e.SetPosition(e.Position().Add(by))
		sail.Far += by.Length()
	}
	w.fan(game, dt)
}

// SaveState keeps what is carried where.
func (w *Weather) SaveState() ([]byte, error) { return script.Encode(w.kept) }

// LoadState goes on with it.
func (w *Weather) LoadState(data []byte) error { return script.Decode(data, &w.kept) }
