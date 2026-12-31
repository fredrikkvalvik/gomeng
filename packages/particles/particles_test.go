package particles_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/gametest"
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/particles"
	"github.com/fredrikkvalvik/gomeng/packages/particles/testdata/fair/scripts"
)

func effect(key string) particles.EffectRef { return api.RefTo[particles.EffectRef](key) }

// fair starts the 2D scene, without its torch.
func fair(t *testing.T) *gametest.Game {
	g := withTorch(t)
	g.Find("Torch").SetHidden(true)
	return g
}

func withTorch(t *testing.T) *gametest.Game {
	t.Chdir("testdata/fair")
	g := gametest.Start(t, scripts.Host())
	t.Cleanup(func() { assert.Empty(t, g.Problem()) })
	return g
}

func room(t *testing.T) *gametest.Game {
	t.Chdir("testdata/fair")
	g := gametest.StartAt(t, scripts.Host(), "room")
	t.Cleanup(func() { assert.Empty(t, g.Problem()) })
	return g
}

func near(t *testing.T, want, got script.Vec2, what ...any) {
	t.Helper()
	assert.InDelta(t, 0, want.Distance(got), 1e-6, "%v is not %v %v", got, want, what)
}

func near3D(t *testing.T, want, got script.Vec3, what ...any) {
	t.Helper()
	assert.InDelta(t, 0, want.Distance(got), 1e-6, "%v is not %v %v", got, want, what)
}

// An explosion goes on where it began, when what made it is gone, until all of it is over.
func TestPlay(t *testing.T) {
	g := fair(t)
	g.SetField(g.Find("Rocket"), "Lit", true)
	g.Step()
	require.Empty(t, g.All("Rocket"))
	require.Len(t, g.Pictures(), 10)
	one := g.Pictures()[0]
	near(t, script.Vec2{X: 50, Y: 60}, one.Position)
	assert.False(t, one.Under.IsSet(), "it is in the scene")
	assert.Zero(t, one.Offset)
	assert.Equal(t, 6, one.Layer, "that of the rocket, the cart and the effect")
	assert.Equal(t, script.Vec2{X: 4, Y: 2}, one.Size)
	assert.Equal(t, script.Color{R: 1, A: 1}, one.Tint)

	g.Find("Cart").SetPosition(script.Vec2{})
	g.Wait(0.5)
	one = g.Pictures()[0]
	near(t, script.Vec2{X: 50, Y: 60}, one.Position, "it stays behind")
	near(t, script.Vec2{Y: 50}, one.Offset, "it is turned as the cart is")
	g.Wait(0.25)
	all := g.Pictures()
	assert.InDelta(t, 15, len(all), 1)
	last := all[len(all)-1]
	assert.True(t, last.Glow, "the later part is in front")
	assert.InDelta(t, last.Tint.A, last.Size.X/8, 1e-6, "it gets smaller as it fades")
	assert.Less(t, last.Size.X, 8.)
	g.Wait(1.2)
	assert.InDelta(t, 10, len(g.Pictures()), 1, "all of the second part have come, and the first are over")
	g.Wait(1.2)
	assert.Empty(t, g.Pictures())
	assert.Empty(t, g.Logs())
}

func TestMovement(t *testing.T) {
	g := fair(t)
	particles.Play(g.Find("Clock"), effect("fall"))
	g.Step()
	assert.Equal(t, 0, g.Pictures()[0].Sprite.Frame)
	g.Wait(1)
	one := g.Pictures()[0]
	near(t, script.Vec2{Y: 50}, one.Offset)
	assert.InDelta(t, 90, one.Rotation, 1e-6)
	assert.Equal(t, 1, one.Sprite.Frame, "10 frames on, of 3")
	// The number of updates does not matter.
	g.StepBy(1)
	near(t, script.Vec2{Y: 200}, g.Pictures()[0].Offset)
}

func TestSprayed(t *testing.T) {
	g := fair(t)
	particles.PlayAt(g.Find("Clock"), effect("spray"), script.Vec2{X: 7, Y: 8}, 180)
	g.Step()
	left, right, turned := 0., 0., map[float64]bool{}
	for _, p := range g.Pictures() {
		near(t, script.Vec2{X: 7, Y: 8}, p.Position)
		left, right = min(left, p.Offset.X), max(right, p.Offset.X)
		assert.LessOrEqual(t, max(p.Offset.Y, -p.Offset.Y), 10.)
		turned[p.Rotation] = true
	}
	assert.InDelta(t, -4.5, left, 0.5)
	assert.InDelta(t, 4.5, right, 0.5, "they begin all over the area")
	assert.Len(t, turned, 200)
	before := g.Pictures()[0].Offset
	g.StepBy(0.1)
	way := g.Pictures()[0].Offset.Sub(before)
	assert.Less(t, way.X, 0., "it is turned around")
	assert.LessOrEqual(t, way.Mul(-1).Angle(), 30.)
	assert.GreaterOrEqual(t, way.Mul(-1).Angle(), -30.)
	assert.InDelta(t, 7.5, way.Length(), 2.5, "some are slower")
	g.Wait(0.7)
	some := len(g.Pictures())
	assert.Greater(t, some, 0)
	assert.Less(t, some, 200, "some are over earlier")
}

func TestToAllSides(t *testing.T) {
	g := fair(t)
	particles.Play(g.Find("Clock"), effect("ring"))
	g.Step()
	g.StepBy(0.5)
	corners := map[[2]bool]int{}
	for _, p := range g.Pictures() {
		assert.InDelta(t, 50, p.Offset.Length(), 1e-6)
		corners[[2]bool{p.Offset.X > 0, p.Offset.Y > 0}]++
	}
	assert.Len(t, corners, 4)
	for _, n := range corners {
		assert.Greater(t, n, 20, "as many to each side")
	}
}

func TestEmitter(t *testing.T) {
	g := withTorch(t)
	torch := g.Find("Torch")
	g.Wait(1)
	assert.InDelta(t, 50, len(g.Pictures()), 3, "as many come as go")
	for _, p := range g.Pictures() {
		assert.InDelta(t, -90, p.Rotation, 1e-6, "they look where they go")
	}
	old := g.Pictures()[len(g.Pictures())-1].Offset
	torch.SetPosition(script.Vec2{X: 20})
	g.StepBy(0.1)
	first, last := g.Pictures()[0], g.Pictures()[len(g.Pictures())-1]
	near(t, script.Vec2{X: 150, Y: 80}, first.Position, "those that were there stay behind")
	near(t, script.Vec2{X: 20}, last.Position)
	assert.NotEqual(t, old, last.Offset)

	torch.SetHidden(true)
	g.Wait(0.25)
	assert.InDelta(t, 30, len(g.Pictures()), 5, "nothing new comes")
	torch.SetHidden(false)
	g.Wait(1)
	assert.InDelta(t, 50, len(g.Pictures()), 3)
	script.Set(torch, particles.Emitter{Effect: effect("fall")})
	g.Wait(0.55)
	assert.Len(t, g.Pictures(), 1, "it has another effect now")
	g.SetField(g.Find("Clock"), "Gone", torch.Ref())
	g.Wait(1)
	assert.Len(t, g.Pictures(), 1, "what is there lives on")
	assert.Empty(t, g.Logs())
}

func TestTimeAndScenes(t *testing.T) {
	g := fair(t)
	particles.Play(g.Find("Cart"), effect("fall"))
	particles.Play(g.Find("Clock"), effect("fall"))
	g.SetField(g.Find("Clock"), "Speed", 0.)
	g.Step()
	g.StepBy(1)
	require.Len(t, g.Pictures(), 2, "they can be seen in a pause")
	near(t, script.Vec2{}, g.Pictures()[0].Offset)
	near(t, script.Vec2{Y: 50}, g.Pictures()[1].Offset, "what is Realtime goes on")
	g.SetField(g.Find("Clock"), "Next", api.RefTo[script.SceneRef]("main"))
	g.Step()
	g.Find("Torch").SetHidden(true)
	g.Wait(0.6)
	assert.Empty(t, g.Pictures(), "they end with their scene")
	g.Wait(0.5)
	particles.Play(g.Find("Cart"), effect("fall"))
	g.Step()
	require.Len(t, g.Pictures(), 1)
	g.Reload()
	g.Step()
	for _, p := range g.Pictures() {
		assert.Equal(t, script.Vec2{X: 150, Y: 80}, p.Position, "a reload drops all but the torch")
	}
}

// What is on the screen or among things that are sorted stays there.
func TestPlaces(t *testing.T) {
	g := fair(t)
	for name, want := range map[string]struct {
		under string
		at    script.Vec2
	}{
		"Child": {"Crowd", script.Vec2{X: 30, Y: 40}},
		"Digit": {"Score", script.Vec2{X: 5, Y: 5}},
		"Score": {"Score", script.Vec2{}},
		"Crowd": {"", script.Vec2{X: 20}},
	} {
		particles.Play(g.Find(name), effect("boom"))
		g.Step()
		last := g.Pictures()[len(g.Pictures())-1]
		near(t, want.at, last.Position, name)
		if want.under == "" {
			assert.False(t, last.Under.IsSet(), name)
		} else {
			assert.Equal(t, g.Find(want.under).Ref(), last.Under, name)
		}
	}
}

func TestIn3D(t *testing.T) {
	g := room(t)
	gun := g.Find("Gun")
	particles.Play(gun, effect("blast"))
	g.Step()
	require.Len(t, g.Pictures3D(), 100)
	assert.Empty(t, g.Pictures())
	near3D(t, script.Vec3{X: 3, Y: 2, Z: 3}, g.Pictures3D()[0].Position)
	assert.Equal(t, 1, g.Pictures3D()[0].Layer)
	g.StepBy(0.1)
	for _, p := range g.Pictures3D() {
		way := p.Position.Sub(script.Vec3{X: 3, Y: 2, Z: 3})
		assert.InDelta(t, 1, way.Length(), 1e-6)
		assert.Greater(t, way.Y, 0.86, "the gun looks up")
		assert.InDelta(t, 0, way.Unit().Distance(p.Along.Unit()), 1e-6)
	}
	g.Wait(1)
	require.Empty(t, g.Pictures3D())

	for _, way := range []script.Vec3{{X: 1}, {Y: -1}, {X: 1, Y: 2, Z: -3}} {
		particles.PlayAt3D(g.Find("Wagon"), effect("blast"), script.Vec3{Z: 5}, way)
		g.Step()
		g.StepBy(0.1)
		sum := script.Vec3{}
		for _, p := range g.Pictures3D() {
			sum = sum.Add(p.Position.Sub(script.Vec3{Z: 5}))
		}
		assert.Greater(t, sum.Unit().Dot(way.Unit()), 0.98)
		g.Wait(1)
	}
	particles.Play(gun, effect("stone"))
	g.Step()
	g.StepBy(1)
	near3D(t, script.Vec3{X: 3, Y: -3, Z: 3}, g.Pictures3D()[0].Position, "it falls down")
	assert.Empty(t, g.Logs())
}

// The log says once what is wrong, and the rest goes on.
func TestProblems(t *testing.T) {
	g := fair(t)
	cart := g.Find("Cart")
	for range 2 {
		for _, key := range []string{"flame", "blast", "missing"} {
			particles.Play(cart, effect(key))
		}
		particles.Play(cart, particles.EffectRef{})
		g.Step()
	}
	assert.Empty(t, g.Pictures())
	for _, problem := range []string{"so it would never end", "it is for the 3D world", "there is no such effect"} {
		assert.Equal(t, 1, strings.Count(g.Logs(), problem), problem)
	}
	g.Wait(1)
	particles.Play(cart, effect("crowd"))
	particles.Play(cart, effect("crowd"))
	g.Step()
	assert.Len(t, g.Pictures(), 5000, "there is a highest number")
	g.Wait(1)
	assert.Empty(t, g.Pictures())
	particles.Play(cart, effect("fresh"))
	g.Step()
	assert.NotEmpty(t, g.Pictures(), "a new effect can be seen")
}

func Test2DIsNotFor3D(t *testing.T) {
	g := room(t)
	particles.Play(g.Find("Wagon"), effect("boom"))
	g.Step()
	assert.Empty(t, g.Pictures())
	assert.Contains(t, g.Logs(), "turn In3D on")
	particles.Play(g.Find("Label"), effect("boom"))
	g.Step()
	require.Len(t, g.Pictures(), 10)
	assert.Equal(t, g.Find("Wagon").Ref(), g.Pictures()[0].Under, "it is on the plane of the wagon")
	near(t, script.Vec2{X: 3, Y: 4}, g.Pictures()[0].Position)
}
