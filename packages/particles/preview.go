package particles

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// The editor plays an Effect again and again.
func init() {
	script.RegisterPreview(func(p script.Preview, ref script.Ref[Effect]) {
		effect := EffectRef{ref}
		swarmOf(p).show(p.Ref(), effect)
		e, _ := effect.Get()
		around := script.Vec3{X: e.reach(), Y: e.reach()}
		if e.In3D {
			around.Z = around.X
		}
		p.Around(around)
	})
}

// reach returns how wide and high the effect gets at most.
func (e *Effect) reach() (size float64) {
	for i := range e.Parts {
		p := &e.Parts[i]
		area := p.Area
		if !e.In3D {
			area.Z = 0
		}
		largest := 0.
		for _, point := range p.Scale {
			largest = max(largest, point.Value)
		}
		if len(p.Scale) == 0 {
			largest = 1
		}
		s := preparedPart{Part: p}.step(max(p.Life, 0), e.In3D)
		size = max(size, area.Length()+2*math.Abs(p.Speed)*s.goes+2*s.fall.Length()+largest*max(p.Size.X, p.Size.Y))
	}
	return size
}
