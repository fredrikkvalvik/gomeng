package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/trajectory"
)

func init() {
	script.RegisterData("towers", func() TowerKind {
		return TowerKind{
			Look: script.Sprite{Sheet: "things"}, Does: shoots, Range: 2.5, Pause: 1,
			Shot: script.Sprite{Sheet: "shots"}, Projectile: "shot", Effect: "burst",
		}
	})
	script.RegisterPreview(func(p script.Preview, tower script.Ref[TowerKind]) {
		p.Send(p.Spawn("tower", script.Vec2{}), BeTower{Kind: tower})
		if kind := towerOf(tower); kind.Does == shoots {
			shootAgain(p, tower)
		}
	})
}

// shootAgain shoots at a handle in a preview, again and again.
func shootAgain(p script.Preview, tower script.Ref[TowerKind]) {
	const pause = 0.5 // seconds between two shots
	from, to := trajectory.Ends(p, script.Vec2{}, script.Vec2{X: 2.25, Y: 0.25})
	shot, target, wait := "", script.Vec2{}, 0.0
	p.Update(func(dt float64) {
		if _, flies := p.Entity(shot); flies {
			return
		}
		if shot != "" {
			shot, wait = "", pause
			if kind := towerOf(tower); kind.Splash > 0 {
				p.Send(p.Spawn(kind.Effect, target), Grow{Radius: kind.Splash, Cold: kind.Slow > 0})
			}
		}
		if wait -= dt; wait <= 0 {
			target = to.Place()
			shot = p.Spawn(towerOf(tower).Projectile, from.Place())
			p.Send(shot, Fly{Kind: tower, To: target})
		}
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
	Look script.Sprite
	Does deed

	Range  float64               `gizmo:"radius"` // how far it shoots, in units
	Pause  float64               // seconds between two shots
	Shot   script.Sprite         // what the projectile looks like
	Flight trajectory.Trajectory // how it flies; its tool in the editor is in packages/trajectory
	Damage int
	Splash float64 // units around the hit in which everything is hurt, or 0
	Slow   float64 // seconds that those who are hit walk at half speed

	Projectile script.TemplateName // what flies, with the script Shot
	Effect     script.TemplateName // what a splash looks like, with the script Burst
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
