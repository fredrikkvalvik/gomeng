package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

// Typist writes down which keys are pressed, and counts how often it sees Left
// held. It also looks for others.
type Typist struct {
	Heard  []string
	Held   int
	Others int // entities with its own name
	Wrong  bool
	Group  string // what to look for
	Join   bool   // be in it, or else leave it
	Found  int    // how many are in it, with itself
}

func (y *Typist) ScriptName() string { return "Typist" }

func (y *Typist) Handlers() []script.Handler { return []script.Handler{script.On(y.Hear)} }

func (y *Typist) Hear(ctx script.Context, pressed script.KeyPressed) {
	y.Heard = append(y.Heard, string(pressed.Key))
	if pressed.Key == script.KeyEscape {
		ctx.SetSpeed(1 - ctx.Speed())
	}
}

func (y *Typist) Update(ctx script.Context, dt float64) {
	if ctx.KeyHeld(script.KeyLeft) {
		y.Held++
	}
	if y.Wrong {
		ctx.KeyHeld("Left")
	}
	if y.Group != "" {
		if y.Join {
			ctx.JoinGroup(y.Group)
		} else {
			ctx.LeaveGroup(y.Group)
		}
		y.Found = len(ctx.Group(y.Group))
		ctx.Find("Twin")
	}
	y.Others = 0
	for _, e := range ctx.FindAll(ctx.Name()) {
		if e.ID() != ctx.ID() {
			y.Others++
		}
	}
}
