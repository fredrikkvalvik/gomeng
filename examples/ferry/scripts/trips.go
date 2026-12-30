package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.RegisterData("isles", func() Isle { return Isle{Radius: 5} })
	script.RegisterData("trips", func() Trip { return Trip{} })
	script.RegisterPreview(func(p script.Preview, key script.Ref[Isle]) {
		isle, _ := key.Get()
		p.Show3D("isle", isle.Template, script.Vec3{}, BeIsle{Model: isle.Model, Animation: isle.Animation})
	})
	script.Register(func() script.Script { return &IsleView{} })
}

// BeIsle tells an entity what the isle that it stands for looks like.
type BeIsle struct {
	Model     script.ModelRef
	Animation script.ModelAnimationRef
}

// IsleView is on the template isle, which is for the preview.
type IsleView struct{}

func (v *IsleView) ScriptName() string { return "IsleView" }

func (v *IsleView) Handlers() []script.Handler { return []script.Handler{script.On(v.be)} }

func (v *IsleView) Update(ctx script.Context, dt float64) {}

func (v *IsleView) be(ctx script.Context, m BeIsle) {
	model, _ := script.Get[script.Model](ctx)
	model.File, model.Animation = m.Model, m.Animation
	script.Set(ctx, model)
}

// Isle is a place where the boat can stop. A Port says which entity it is.
type Isle struct {
	Radius float64 `gizmo:"radius"` // as far as the boat cannot come
	Icon   int     // the frame that stands for it

	// What its preview in the editor shows. In the game, its entity has them.
	Template  script.TemplateRef // with the script IsleView
	Model     script.ModelRef
	Animation script.ModelAnimationRef `optional:"true"`
}

// Port is an isle in the game, and what belongs to it there.
type Port struct {
	Isle  script.Ref[Isle]
	Place script.EntityRef // the isle itself
	Jetty script.EntityRef
	Sign  script.EntityRef // on the chart
	Waits script.EntityRef // the dot on the sign, for when somebody waits
}

// Waiter is somebody who waits for the boat.
type Waiter struct {
	At  script.Ref[Isle]
	Who script.EntityRef
}

// waitingAt counts who waits on an isle.
func waitingAt(all []Waiter, isle script.Ref[Isle]) (count int) {
	for _, waiter := range all {
		if waiter.At == isle {
			count++
		}
	}
	return count
}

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
