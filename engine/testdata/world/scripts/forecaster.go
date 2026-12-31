package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/engine/testdata/world/breeze"
)

func init() {
	script.Register(func() script.Script { return &Forecaster{} })
	script.RegisterData("days", func() Day { return Day{} })
	script.RegisterBlock("aside", func() Aside { return Aside{} })
}

// Aside has the methods of a breeze.Change, but a package has only its own.
type Aside struct{}

// Of returns nothing.
func (Aside) Of(script.Vec2) script.Vec2 { return script.Vec2{} }

// Day is data of the game with something of a package in it.
type Day struct {
	Gust  breeze.GustRef
	Extra breeze.Part
}

// Forecaster looks at the data of a package.
type Forecaster struct {
	Gust  breeze.GustRef
	Day   script.Ref[Day]
	Parts int     // of the Gust
	Times float64 // how much stronger it says to be
	Way   script.Vec2
	Later script.Vec2 // the way of the gust of the Day
	All   []string
	Blows int  // how often a Fan has moved it
	Same  bool // and that was with the Gust
}

func (f *Forecaster) ScriptName() string { return "Forecaster" }

func (f *Forecaster) Handlers() []script.Handler { return []script.Handler{script.On(f.blow)} }

func (f *Forecaster) blow(ctx script.Context, b breeze.Blew) {
	f.Blows++
	f.Same = b.Gust == f.Gust
}

func (f *Forecaster) Update(ctx script.Context, dt float64) {
	gust, _ := f.Gust.Get()
	f.Parts, f.Way = len(gust.Parts), breeze.WayOf(f.Gust)
	for _, change := range gust.Changes {
		if s, ok := change.(breeze.Stronger); ok {
			f.Times = s.Times
		}
	}
	day, _ := f.Day.Get()
	f.Later = breeze.WayOf(day.Gust)
	f.All = nil
	for _, ref := range breeze.Gusts() {
		f.All = append(f.All, ref.String())
	}
	if fan, ok := script.Get[breeze.Fan](ctx); ok && day.Gust.IsSet() {
		fan.Gust = day.Gust
		script.Set(ctx, fan)
	}
}
