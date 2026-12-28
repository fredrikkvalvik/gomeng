package scripts

import (
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.RegisterData("isles", func() Isle { return Isle{Radius: 5} })
	script.RegisterData("trips", func() Trip { return Trip{} })
}

// Isle is a place where the boat can stop. The entity with the same name as the entry has
// its Model, and a child Jetty.
type Isle struct {
	Radius float64 // as far as the boat cannot come
	Icon   int     // the frame that stands for it
}

// keyOf returns the entry that belongs to the entity of an isle.
func keyOf(isle script.Entity) string { return strings.ToLower(isle.Name()) }

// Trip is somebody who wants to go somewhere.
type Trip struct {
	From  script.Ref[Isle]
	To    script.Ref[Isle]
	Look  int     // which of the figures it is
	Comes float64 // when, in seconds since the day began. It is earlier if nobody else is there
}

// iconOf returns the frame for where a trip goes.
func iconOf(trip script.Ref[Trip]) int {
	to, _ := trip.Get()
	isle, _ := to.To.Get()
	return isle.Icon
}
