package breeze

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Compile(Gust{}, GustRef{}, Gusts, WayOf, Part{}, (*Change)(nil), Around{}, Stronger{}, Fan{}, Blew{})
	script.RegisterData("gusts", func() Gust { return Gust{} })
	script.RegisterBlock("around", func() Around { return Around{} })
	script.RegisterBlock("stronger", func() Stronger { return Stronger{Times: 2} })
	script.RegisterComponent(func() Fan { return Fan{} })
}

// Gust is a wind of several parts, which data describes.
type Gust struct {
	Parts   []Part
	Changes []Change
	On      script.TemplateRef `optional:"true"` // what the preview shows it with
	Wrong   bool               // the preview does something that it cannot
}

// GustRef points to a Gust.
type GustRef struct{ script.Ref[Gust] }

// Gusts returns all there are.
func Gusts() (all []GustRef) {
	for _, ref := range script.AllData[Gust]() {
		all = append(all, GustRef{ref})
	}
	return all
}

// Part is one part of a Gust.
type Part struct {
	Way     script.Vec2 // in a second
	Seconds float64
}

// Change is a block that makes a gust another one.
type Change interface {
	Of(way script.Vec2) script.Vec2
}

// Around makes it blow the other way.
type Around struct{}

// Of turns it.
func (Around) Of(way script.Vec2) script.Vec2 { return way.Mul(-1) }

// Stronger makes more of it.
type Stronger struct{ Times float64 }

// Of makes it longer.
func (s Stronger) Of(way script.Vec2) script.Vec2 { return way.Mul(s.Times) }

// WayOf returns how far a gust carries something.
func WayOf(gust GustRef) (way script.Vec2) {
	g, _ := gust.Get()
	for _, part := range g.Parts {
		way = way.Add(part.Way.Mul(part.Seconds))
	}
	for _, change := range g.Changes {
		way = change.Of(way)
	}
	return way
}

// Fan moves its entity as far as a gust does, in every second.
type Fan struct {
	Gust GustRef
}

// Blew is sent to what a Fan has moved.
type Blew struct{ Gust GustRef }

func (w *Weather) fan(game script.Game, dt float64) {
	for on, fan := range script.All[Fan](game) {
		on.SetPosition(on.Position().Add(WayOf(fan.Gust).Mul(dt)))
		game.Send(on.Ref(), Blew{Gust: fan.Gust})
	}
}
