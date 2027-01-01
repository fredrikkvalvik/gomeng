package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/trajectory"
)

func init() {
	script.RegisterData("towers", func() TowerKind {
		return TowerKind{Does: shoots, Range: 2.5, Pause: 1, Flight: trajectory.Trajectory{Speed: 11.25}}
	})
}

// What a tower does.
const (
	shoots deed = "shoots" // at enemies in range, which walk around it
	blocks deed = "blocks" // it only stands in the way
	bursts deed = "bursts" // it lies there until an enemy steps on it
)

type deed string

func (d deed) Choices() []string { return []string{string(shoots), string(blocks), string(bursts)} }

// TowerKind is everything there is to know about what a card can put on the map.
// They are in data/towers.toml.
type TowerKind struct {
	Look     script.Sprite
	Does     deed               // shoots at enemies, blocks their way, or bursts when one steps on it
	Template script.TemplateRef // what stands on the map, with the script Tower, or Trap if it bursts

	Range  float64               `gizmo:"radius"` // how far it shoots, in units
	Pause  float64               // seconds between two shots
	Shot   script.Sprite         // what the projectile looks like
	Flight trajectory.Trajectory // how the projectile flies
	Damage int                   // how much health a hit takes
	Splash float64               // units around the hit in which everything is hurt, or 0
	Slow   float64               // seconds that those who are hit walk at half speed

	Projectile script.TemplateRef `optional:"true"` // what flies, with the script Shot
	Effect     script.TemplateRef `optional:"true"` // what a splash looks like, with the script Burst
}

// reach is how far it does something, in units.
func (k TowerKind) reach() float64 {
	switch k.Does {
	case shoots:
		return k.Range
	case bursts:
		return k.Splash
	case blocks:
	}
	return 0
}

// towerOf returns the kind of tower with a key.
func towerOf(key script.Ref[TowerKind]) TowerKind {
	kind, _ := key.Get()
	return kind
}
