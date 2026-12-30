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
	Does     deed
	Template script.TemplateRef // what stands on the map, with the script Tower, or Trap if it bursts

	Range  float64               `gizmo:"radius"` // how far it shoots, in units
	Pause  float64               // seconds between two shots
	Shot   script.Sprite         // what the projectile looks like
	Flight trajectory.Trajectory // how it flies; its tool in the editor is in packages/trajectory
	Damage int
	Splash float64 // units around the hit in which everything is hurt, or 0
	Slow   float64 // seconds that those who are hit walk at half speed

	Projectile script.TemplateRef // what flies, with the script Shot
	Effect     script.TemplateRef // what a splash looks like, with the script Burst

	// TriedOn stands in for the map in the preview, with the script FiringRange. The game does
	// not use it. It is here because a preview has nothing else that could say it.
	TriedOn script.TemplateRef
}

// reach is how far it does something, in units.
func (k TowerKind) reach() float64 {
	switch k.Does {
	case shoots:
		return k.Range
	case bursts:
		return k.Splash
	}
	return 0
}

// towerOf returns the kind of tower with a key.
func towerOf(key script.Ref[TowerKind]) TowerKind {
	kind, _ := key.Get()
	return kind
}
