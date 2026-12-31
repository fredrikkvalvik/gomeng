package particles

import (
	"cmp"
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// The editor plays an Effect again and again. It is dark there, because most effects give light.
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
		p.Dark()
	})
}

// mainShare is how much of an effect its main part is.
const mainShare = 0.9

// reach returns how wide and high the main part of the effect gets, so that a few quick sparks do
// not make a large cloud look small.
func (e *Effect) reach() float64 {
	type extent struct{ size, covers float64 }
	var parts []extent
	all := 0.
	for i := range e.Parts {
		p := &e.Parts[i]
		largest := 0.
		for _, point := range p.SizeOverLife {
			largest = max(largest, point.Value)
		}
		if len(p.SizeOverLife) == 0 {
			largest = 1
		}
		area, size := p.Area, p.Size.Mul(largest)
		if !e.In3D {
			area.Z = 0
		}
		s := preparedPart{Part: p}.step(p.Lifetime, e.In3D)
		coming := p.Lifetime // those that are there together have come in this many seconds
		if p.StopAfter > 0 {
			coming = min(coming, p.StopAfter)
		}
		covers := (float64(p.AtOnce) + p.PerSecond*coming) * size.X * size.Y
		parts = append(parts, extent{area.Length() + 2*p.Speed*s.goes + 2*s.fall.Length() + max(size.X, size.Y), covers})
		all += covers
	}
	slices.SortFunc(parts, func(a, b extent) int { return cmp.Compare(a.size, b.size) })
	seen := 0.
	for _, p := range parts {
		if seen += p.covers; seen >= mainShare*all {
			return p.size
		}
	}
	return 0
}
