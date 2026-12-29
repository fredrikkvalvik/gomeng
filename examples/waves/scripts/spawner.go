package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script {
		return &Spawner{Template: "enemy", Count: 5, Pause: 1, Next: "won"}
	})
}

// Spawner makes a wave of enemies, and goes to the next scene when all of them
// are gone.
type Spawner struct {
	Template string `file:"template"`
	Count    int
	Pause    float64 // seconds between two enemies
	Next     string  // the name of a scene

	// How far the wave is.
	Made int
	Died int
}

func (s *Spawner) ScriptName() string { return "Spawner" }

func (s *Spawner) Handlers() []script.Handler {
	return []script.Handler{script.On(s.Make), script.On(s.CountDead)}
}

func (s *Spawner) Start(ctx script.Context) { s.Make(ctx, EnemyDue{}) }

func (s *Spawner) Update(ctx script.Context, dt float64) {}

func (s *Spawner) Make(ctx script.Context, due EnemyDue) {
	if s.Made >= s.Count {
		return
	}
	s.Made++
	ctx.Spawn(s.Template, ctx.Position())
	ctx.After(s.Pause, EnemyDue{})
}

func (s *Spawner) CountDead(ctx script.Context, died EnemyDied) {
	s.Died++
	if s.Died == s.Count {
		ctx.SwitchScene(s.Next)
	}
}
