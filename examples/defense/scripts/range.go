package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/trajectory"
)

func init() {
	script.Register(func() script.Script { return &FiringRange{Pause: 0.5} })
	script.RegisterPreview(firingRange)
}

// firingRange tries out a tower in the editor. It is in the middle, with the scripts of the
// game, and has an enemy that the user can drag.
func firingRange(p script.Preview, tower script.Ref[TowerKind]) {
	const after = 1.5 // seconds until there is another trap
	kind := towerOf(tower)
	template := script.TemplateName("tower")
	if kind.Does == bursts {
		template = "trap"
	}
	built := p.Spawn(template, script.Vec2{})
	p.Send(built, BeTower{Kind: tower})
	if kind.Does == blocks {
		return
	}
	target := trajectory.Target(p, script.Vec2{X: 2.25, Y: 0.25})
	ground := p.Spawn("range", script.Vec2{})
	now := func() Rehearsal {
		return Rehearsal{Enemy: script.AllData[EnemyKind]()[0], At: target.Place(), Walks: kind.Does == bursts}
	}
	told := now()
	p.Send(ground, told)
	gone := 0.0
	p.Update(func(dt float64) {
		if next := now(); next != told {
			told = next
			p.Send(ground, told)
		}
		if _, there := p.Entity(built); there {
			gone = 0
		} else if gone += dt; gone > after {
			p.StartOver()
		}
	})
}

// FiringRange stands in for the map, which the shots are on, and for its horde. It has one
// enemy at a time, for as long as one likes.
type FiringRange struct {
	Pause float64 // seconds until the next enemy

	now   Rehearsal
	enemy string // an ID, or nothing if none is there
	at    script.Vec2
}

func (r *FiringRange) ScriptName() string { return "FiringRange" }

func (r *FiringRange) Handlers() []script.Handler {
	return []script.Handler{
		script.On(r.Rehearse), script.On(r.Send), script.On(r.Watch), script.On(r.Aim), script.On(r.Burst), script.On(r.Lose),
	}
}

func (r *FiringRange) Update(ctx script.Context, dt float64) {}

func (r *FiringRange) Rehearse(ctx script.Context, now Rehearsal) {
	other := now.Enemy != r.now.Enemy
	r.now = now
	enemy, there := ctx.Entity(r.enemy)
	if there && !other {
		r.at = now.At
		enemy.SetPosition(now.At)
		return
	}
	if there {
		ctx.Destroy(r.enemy)
	}
	r.Send(ctx, EnemyDue{})
}

func (r *FiringRange) Send(ctx script.Context, due EnemyDue) {
	be := BeEnemy{Kind: r.now.Enemy}
	if r.now.Walks {
		be.Way = []script.Vec2{{}}
	}
	r.at, r.enemy = r.now.At, ctx.SpawnUnder(ctx.ID(), "enemy", r.now.At)
	ctx.Send(r.enemy, be)
}

func (r *FiringRange) Watch(ctx script.Context, walked Walked) { r.at = walked.At }

func (r *FiringRange) Aim(ctx script.Context, asked AimAsked) {
	if r.enemy != "" && near(r.at, asked.From, asked.Range) {
		ctx.Send(asked.Who, Aimed{Enemy: r.enemy})
	}
}

func (r *FiringRange) Burst(ctx script.Context, blast Blast) {
	burst := ctx.SpawnUnder(ctx.ID(), blast.Effect, blast.At)
	ctx.Send(burst, Grow{Radius: blast.Radius, Cold: blast.Hit.Slow > 0})
	if r.enemy != "" && near(r.at, blast.At, blast.Radius) {
		ctx.Send(r.enemy, blast.Hit)
	}
}

func (r *FiringRange) Lose(ctx script.Context, gone EnemyGone) {
	r.enemy = ""
	ctx.After(r.Pause, EnemyDue{})
}
