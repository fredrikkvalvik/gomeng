package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.RegisterData("enemies", func() EnemyKind {
		return EnemyKind{Health: 10, Speed: 1, Radius: 0.375, Weight: 1}
	})
	script.RegisterPreview(func(p script.Preview, enemy script.Ref[EnemyKind]) {
		kind, _ := enemy.Get()
		p.Show("enemy", kind.Template, script.Vec2{}, nil)
	})
}

// EnemyKind is one sort of enemy. They are in data/enemies.toml. To add one, make a
// template with an entity called Enemy, whose sheet has the animations walk and
// walk-white. Then add it there and to the plan.
type EnemyKind struct {
	Template script.TemplateName
	Health   float64
	Speed    float64 // units per second
	Damage   float64 // when it touches the hero
	Radius   float64 `gizmo:"radius"` // units
	Weight   float64 // how little a push moves it; 1 is normal
	Worth    int     // of the gem it leaves
	Heart    float64 // how likely it leaves a heart, on top of what Gems says; 1 is always
	Flies    bool    // over trees and stones
	Sway     float64 // how fast it goes from side to side, in units per second
	Dash     float64 // seconds from one dash to the next, or 0
	Boss     bool    // beating it wins the run
	Range    float64 `gizmo:"radius"` // how close it comes, for those that shoot
	Darts    int     // how many it shoots at once, or 0
	Spread   float64 // degrees between two darts
	Pause    float64 // seconds between two shots
	DartHit  float64 // the damage of a dart
}
