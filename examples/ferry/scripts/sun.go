package scripts

import (
	"fmt"
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Sun{} })
}

// Sun moves the Light over the sky while the day goes by, and colors it.
type Sun struct{}

// sky is the light at a time of the day: that of the sun, and that from everywhere.
type sky struct {
	part        float64
	sun, around script.Color
	strength    float64
}

func shade(r, g, b float64) script.Color {
	return script.Color{R: r / 255, G: g / 255, B: b / 255, A: 1}
}

func skies() []sky {
	return []sky{
		{0, shade(255, 200, 144), shade(164, 160, 196), 0.75},
		{0.2, shade(255, 232, 196), shade(170, 176, 204), 0.8},
		{0.5, shade(255, 246, 224), shade(162, 172, 198), 0.78},
		{0.75, shade(255, 206, 140), shade(168, 162, 200), 0.8},
		{0.92, shade(255, 138, 84), shade(136, 120, 172), 0.8},
		{1, shade(214, 92, 84), shade(98, 92, 152), 0.45},
	}
}

func (s *Sun) ScriptName() string { return "Sun" }

func (s *Sun) Update(ctx script.Context, dt float64) {}

func (s *Sun) Handlers() []script.Handler { return []script.Handler{script.On(s.Shine)} }

func (s *Sun) Shine(ctx script.Context, day DayChanged) {
	now := skyAt(day.Part)
	place, _ := script.Get[script.Transform3D](ctx)
	// It comes up on the right and goes down on the left, and never shines away from the
	// camera, or everything would show its dark side.
	place.Rotation = script.Vec3{X: -24 - 32*math.Sin(math.Pi*day.Part), Y: script.Mix(62, -62, day.Part)}
	script.Set(ctx, place)
	light, _ := script.Get[script.Light](ctx)
	light.Color, light.Strength = written(now.sun), now.strength
	script.Set(ctx, light)
	if e, ok := ctx.Find("Surroundings"); ok {
		around, _ := script.Get[script.Surroundings](e)
		around.Light = written(now.around)
		script.Set(e, around)
	}
}

func skyAt(part float64) sky {
	all := skies()
	for i := 1; i < len(all); i++ {
		a, b := all[i-1], all[i]
		if part > b.part {
			continue
		}
		t := (part - a.part) / (b.part - a.part)
		return sky{part, script.MixColor(a.sun, b.sun, t), script.MixColor(a.around, b.around, t), script.Mix(a.strength, b.strength, t)}
	}
	return all[len(all)-1]
}

// written returns a color as the fields of components have it.
func written(c script.Color) string {
	return fmt.Sprintf("#%02x%02x%02x", int(255*c.R), int(255*c.G), int(255*c.B))
}
