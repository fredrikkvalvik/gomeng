package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/trajectory"
)

func init() { script.RegisterPreview(firingRange) }

// firingRange tries out a tower in the editor, with the scripts of the game. It is in the
// middle. A Horde sends one enemy, which walks from where the user can drag it to the middle.
func firingRange(p script.Preview, tower script.Ref[TowerKind]) {
	const after = 1.5 // seconds from when the enemy is gone until it starts over
	kind := towerOf(tower)
	built := p.Spawn(kind.Template, script.Vec2{})
	p.Send(built, BeTower{Kind: tower})
	if kind.Does == blocks {
		return
	}
	target := trajectory.Target(p, script.Vec2{X: 2.25, Y: 0.25})
	enemy, from := *rehearsed(p), target.Place()
	horde := &Horde{Coming: []script.Ref[EnemyKind]{enemy}}
	p.Send(p.Add(horde, script.Vec2{}), WayFound{Way: []script.Vec2{from, {}}})
	gone := 0.0
	p.Update(func(dt float64) {
		if len(horde.Coming) == 0 {
			gone += dt
		}
		if gone > after || *rehearsed(p) != enemy || target.Place() != from {
			p.StartOver()
		}
	})
}
