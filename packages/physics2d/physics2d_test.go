package physics2d_test

import (
	"math"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/gametest"
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/physics2d"
	"github.com/fredrikkvalvik/gomeng/packages/physics2d/testdata/yard/scripts"
)

func tileGroup(key string) script.TileGroupRef { return api.RefTo[script.TileGroupRef](key) }

// yard is a game with things to put in it. 32 units are a meter, and gravity is 900.
type yard struct {
	*gametest.Game
	t     *testing.T
	known map[script.EntityRef]string // names, also of what is gone
}

func newYard(t *testing.T, scene string) yard {
	t.Chdir("testdata/yard")
	y := yard{gametest.StartAt(t, scripts.Host(), scene), t, map[script.EntityRef]string{}}
	t.Cleanup(func() {
		assert.Empty(t, y.Problem())
		assert.Empty(t, y.Logs())
	})
	return y
}

func at(x, y float64) script.Vec2 { return script.Vec2{X: x, Y: y} }

// put adds a copy of a template, with other values in one of its components.
func put[T any](y yard, template string, place script.Vec2, change func(c *T)) script.Entity {
	y.t.Helper()
	e := y.Spawn(template, place)
	alter(y, e, change)
	return e
}

func alter[T any](y yard, e script.Entity, change func(c *T)) {
	y.t.Helper()
	c, ok := script.Get[T](e)
	require.True(y.t, ok)
	change(&c)
	script.Set(e, c)
}

// floor puts something fixed at y 100, 1000 wide. Its top is at 92.
func (y yard) floor() script.Entity {
	return put(y, "block", at(0, 100), func(c *physics2d.Collider) { c.Size.X = 1000 })
}

// heard returns the names of what an entity has touched and parted from.
func (y yard) heard(e script.Entity) (touched, parted []string) {
	for _, e := range y.Entities() {
		y.known[e.Ref()] = y.Name(e)
	}
	named := func(field api.FieldName) (names []string) {
		var refs []script.EntityRef
		y.Field(e, field, &refs)
		for _, ref := range refs {
			names = append(names, y.known[ref])
		}
		return names
	}
	return named("Touched"), named("Parted")
}

// again finds an entity after a reload, which makes all of them anew.
func (y yard) again(e script.Entity) script.Entity {
	all := y.Entities()
	i := slices.IndexFunc(all, func(other script.Entity) bool { return other.Ref() == e.Ref() })
	require.GreaterOrEqual(y.t, i, 0)
	return all[i]
}

func (y yard) names(all []script.Entity) (names []string) {
	for _, e := range all {
		names = append(names, y.Name(e))
	}
	return names
}

func bodyOf(t *testing.T, e script.Entity) physics2d.Body {
	body, ok := script.Get[physics2d.Body](e)
	require.True(t, ok)
	return body
}

func near(t *testing.T, want, is script.Vec2, delta float64) {
	t.Helper()
	assert.InDelta(t, want.X, is.X, delta, "%v", is)
	assert.InDelta(t, want.Y, is.Y, delta, "%v", is)
}

func TestACrateFallsAndRests(t *testing.T) {
	y := newYard(t, "")
	floor, crate := y.floor(), y.Spawn("crate", at(0, 0))
	y.Wait(0.2)
	assert.InDelta(t, 180, bodyOf(t, crate).Velocity.Y, 20)
	assert.False(t, physics2d.OnGround(crate))
	y.Wait(1)
	near(t, at(0, 84), crate.Position(), 0.1)
	assert.True(t, physics2d.OnGround(crate))
	touched, parted := y.heard(crate)
	assert.Equal(t, []string{"Block"}, touched)
	assert.Empty(t, parted)
	touched, _ = y.heard(floor)
	assert.Equal(t, []string{"Crate"}, touched)
	assert.Equal(t, []string{"Block"}, y.names(physics2d.Touching(crate)))
	var way script.Vec2
	y.Field(crate, "Way", &way)
	near(t, at(0, -1), way, 1e-6)
	y.Field(floor, "Way", &way)
	near(t, at(0, 1), way, 1e-6)
	var speed float64
	y.Field(floor, "Speed", &speed)
	assert.InDelta(t, math.Sqrt(2*900*84), speed, 30)

	crate.SetPosition(at(50, 0)) // a script moves it, so it is there at once
	y.Step()
	near(t, at(50, 0), crate.Position(), 1)
	y.Wait(0.1)
	_, parted = y.heard(crate)
	assert.Equal(t, []string{"Block"}, parted)
}

// Bodies under parents that are turned, scaled and moving.
func TestParents(t *testing.T) {
	y := newYard(t, "parents")
	ship, crate, lift := y.Find("Ship"), y.Find("Crate"), y.Find("Lift")
	y.Wait(0.2)
	assert.Greater(t, crate.Position().X, 12., "down is to the right in the ship")
	assert.InDelta(t, 0, crate.Position().Y, 1e-3)
	assert.InDelta(t, 90, bodyOf(t, crate).Velocity.X, 10, "of half the units")
	y.Wait(1)
	// The lift is 120 down, its half 4 and that of the crate 8, in units twice as large.
	near(t, at(54, 0), crate.Position(), 0.3)
	assert.InDelta(t, 0, crate.Rotation(), 0.1)

	// The lift moves with the ship and carries the crate, which has its own way.
	for range 60 {
		ship.SetPosition(ship.Position().Sub(at(0, 1)))
		y.Step()
	}
	near(t, at(60, 0), lift.Position(), 1e-6)
	near(t, at(54, 0), crate.Position(), 1)

	small, big := y.Find("Small"), y.Find("Big")
	near(t, at(-100, 0), big.Position().Add(small.Position().Rotated(big.Rotation())), 0.1)
	assert.Greater(t, big.Position().Y, 1000.)
}

func TestColliderOfAChild(t *testing.T) {
	y := newYard(t, "parents")
	y.Wait(1)
	cart, wheel := y.Find("Cart"), y.Find("Wheel")
	near(t, at(400, 67), cart.Position(), 0.2)
	near(t, at(0, 20), wheel.Position(), 0)
	for _, e := range []script.Entity{cart, wheel} {
		touched, _ := y.heard(e)
		assert.Equal(t, []string{"Floor"}, touched)
		assert.Equal(t, []string{"Floor"}, y.names(physics2d.Touching(e)))
	}
	assert.Equal(t, []string{"Wheel"}, y.names(physics2d.Touching(y.Find("Floor"))))

	cart.SetPosition(at(400, 0))
	cart.SetScale(at(1, 2)) // the circle takes the larger side: 16 around 40 down
	y.Wait(1)
	near(t, at(400, 39), cart.Position(), 0.3)

	y.Spawn("map", cart.Position().Add(at(0, 40)).Sub(at(56, 88)))
	y.Step()
	for _, e := range []script.Entity{cart, wheel} {
		assert.True(t, physics2d.InTiles(e, tileGroup("spike")))
		assert.False(t, physics2d.InTiles(e, tileGroup("plank")))
		assert.False(t, physics2d.InTiles(e, script.TileGroupRef{}))
	}
}

func TestThrough(t *testing.T) {
	y := newYard(t, "")
	floor := y.floor()
	through := func(e script.Entity, number int) {
		c, _ := script.Get[physics2d.Collider](e)
		c.Through = number
		script.Set(e, c)
	}
	through(floor, 1)
	ghost := put(y, "crate", at(0, 60), func(c *physics2d.Collider) { c.Through = 1 })
	other := put(y, "crate", at(50, 60), func(c *physics2d.Collider) { c.Through = 2 })
	both := put(y, "crate", at(100, 60), func(c *physics2d.Collider) { c.Through = 1 })
	y.Wait(0.5)
	assert.Greater(t, ghost.Position().Y, 120.)
	assert.InDelta(t, 84, other.Position().Y, 0.1)
	assert.Greater(t, both.Position().Y, 120.)
	touched, _ := y.heard(ghost)
	assert.Empty(t, touched)

	// A script can change it.
	both.SetPosition(at(100, 60))
	alter(y, both, func(b *physics2d.Body) { b.Velocity = script.Vec2{} })
	through(floor, 0)
	y.Wait(0.5)
	assert.InDelta(t, 84, both.Position().Y, 0.1)
	through(floor, 1)
	y.Wait(0.5)
	assert.Greater(t, both.Position().Y, 120.)
	assert.InDelta(t, 84, other.Position().Y, 0.1)

	hero := put(y, "hero", at(0, 60), func(c *physics2d.Collider) { c.Through = 1 })
	y.Wait(0.5)
	assert.Greater(t, hero.Position().Y, 120.)
	hero.SetPosition(at(0, 60))
	assert.Equal(t, []string{"Crate"}, y.names(physics2d.Near(hero, 100)))
	_, there := physics2d.Ray(hero, at(0, 200))
	assert.False(t, there)
}

func TestWalk(t *testing.T) {
	y := newYard(t, "")
	y.Spawn("map", at(0, 0))
	hero := y.Spawn("hero", at(20, 70))
	y.Wait(0.5)
	near(t, at(20, 84), hero.Position(), 0.01)
	assert.True(t, physics2d.OnGround(hero))
	y.SetField(hero, "Going", at(120, 0))
	last := hero.Position().X
	for range 80 {
		y.Step()
		if x := hero.Position().X; x < 170 {
			require.InDelta(t, 2, x-last, 1e-6, "it trips over nothing")
			last = x
		}
		require.InDelta(t, 84, hero.Position().Y, 0.01)
	}
	near(t, at(171, 84), hero.Position(), 0.01)
	var right bool
	var on script.EntityRef
	y.Field(hero, "Right", &right)
	y.Field(hero, "On", &on)
	assert.True(t, right)
	assert.Equal(t, y.Find("Map").Ref(), on)

	touched, _ := y.heard(hero)
	assert.Equal(t, []string{"Map"}, touched)
	y.SetField(hero, "Going", at(-600, 0))
	y.Wait(1)
	near(t, at(5, 84), hero.Position(), 0.01) // the side of the map
}

func TestLedges(t *testing.T) {
	y := newYard(t, "")
	y.Spawn("map", at(0, 0)) // its ledge is at 32, from 96 to 144
	ledge := put(y, "block", at(300, 40), func(c *physics2d.Collider) { c.Size, c.Ledge = at(50, 16), true })
	y.floor()
	for _, x := range []float64{120, 300} {
		hero := y.Spawn("hero", at(x, 80))
		y.Wait(0.2)
		y.SetField(hero, "Going", at(0, -480))
		highest := 1000.
		for range 60 {
			y.Step()
			highest = min(highest, hero.Position().Y)
		}
		assert.Less(t, highest, -10., "it jumps through")
		near(t, at(x, 20), hero.Position(), 0.01)
		assert.True(t, physics2d.OnGround(hero))
		hero.SetHidden(true)

		crate := y.Spawn("crate", at(x, 80))
		alter(y, crate, func(b *physics2d.Body) { b.Velocity, b.Upright = at(0, -480), true })
		y.Wait(1.2)
		near(t, at(x, 24), crate.Position(), 0.1)
		crate.SetHidden(true)
	}
	// Ledges stop nothing from the side.
	crate := put(y, "crate", at(220, 40), func(b *physics2d.Body) { b.Velocity, b.Gravity = at(300, 0), 0 })
	y.Wait(0.5)
	assert.Greater(t, crate.Position().X, 350.)
	touched, _ := y.heard(ledge)
	assert.Equal(t, []string{"Hero", "Crate"}, touched)
	touched, _ = y.heard(crate)
	assert.Empty(t, touched)
}

// What something feels with, such as the reach of a hero, is no part of its body.
func TestWalkWithASensor(t *testing.T) {
	y := newYard(t, "")
	y.Spawn("map", at(0, 0)) // its floor is at 96, and its ledge at 32, from 96 to 144
	hero := y.Spawn("reacher", at(20, 84))
	y.SetField(hero, "Going", at(120, 0))
	y.Wait(1)
	near(t, at(140, 84), hero.Position(), 2.1)
	assert.True(t, physics2d.OnGround(hero))

	lift := put(y, "lift", at(500, 0), func(c *physics2d.Collider) { c.Size = at(60, 8) })
	hero = y.Spawn("reacher", at(500, -20))
	y.Wait(0.3)
	for range 10 {
		lift.SetPosition(lift.Position().Sub(at(0, 2)))
		y.Step()
	}
	assert.InDelta(t, lift.Position().Y-16, hero.Position().Y, 0.01, "it rides up")
}

func TestSomethingFixedIsMoved(t *testing.T) {
	y := newYard(t, "")
	floor := y.floor()
	crate := y.Spawn("crate", at(0, 84))
	y.Wait(0.5)
	near(t, at(0, 84), crate.Position(), 0.2)
	floor.SetPosition(at(0, 200))
	y.Wait(1)
	near(t, at(0, 184), crate.Position(), 0.2)
}

func TestLifts(t *testing.T) {
	y := newYard(t, "")
	lift := put(y, "lift", at(0, 0), func(c *physics2d.Collider) { c.Size = at(60, 8) })
	hero, crate := y.Spawn("hero", at(-15, -20)), y.Spawn("crate", at(15, -13))
	y.Wait(0.3)
	move := func(by script.Vec2, times int) {
		for range times {
			lift.SetPosition(lift.Position().Add(by))
			y.Step()
			require.InDelta(t, lift.Position().Y-16, hero.Position().Y, 0.01)
		}
	}
	move(at(0, -3), 60)
	near(t, lift.Position().Add(at(-15, -16)), hero.Position(), 0.01)
	near(t, lift.Position().Add(at(15, -12)), crate.Position(), 1)
	move(at(0, 3), 60)
	move(at(2, 0), 60)
	near(t, lift.Position().Add(at(-15, -16)), hero.Position(), 0.01)
	near(t, lift.Position().Add(at(15, -12)), crate.Position(), 2)

	// A wall stops who rides, and not the lift.
	put(y, "block", hero.Position().Add(at(20, 0)), func(c *physics2d.Collider) { c.Size.Y = 24 })
	x := hero.Position().X
	crate.SetHidden(true)
	move(at(1, 0), 20)
	assert.InDelta(t, x+7, hero.Position().X, 0.01)

	// It gets under somebody who hardly falls.
	hero.SetPosition(lift.Position().Add(at(-15, -17)))
	y.SetField(hero, "Going", at(0, -10))
	y.SetField(hero, "Falls", false)
	for range 10 {
		lift.SetPosition(lift.Position().Sub(at(0, 3)))
		y.Step()
	}
	assert.InDelta(t, lift.Position().Y-16, hero.Position().Y, 0.6)
}

func TestSteeredThingsNotice(t *testing.T) {
	y := newYard(t, "")
	lift, other := y.Spawn("lift", at(0, 0)), y.Spawn("lift", at(40, 0))
	wall := y.Spawn("block", at(-40, 0))
	coin := put(y, "block", at(0, 40), func(c *physics2d.Collider) { c.Sensor = true })
	y.Step()
	alter(y, lift, func(b *physics2d.Body) { b.Velocity = at(240, 0) })
	y.Wait(0.15)
	near(t, at(36, 0), lift.Position(), 1e-6)
	y.Step()
	touched, _ := y.heard(lift)
	assert.Equal(t, []string{"Lift"}, touched)
	touched, _ = y.heard(other)
	assert.Equal(t, []string{"Lift"}, touched)
	var way script.Vec2
	var speed float64
	y.Field(lift, "Way", &way)
	y.Field(lift, "Speed", &speed)
	near(t, at(-1, 0), way, 1e-6)
	assert.InDelta(t, 240, speed, 1)

	alter(y, lift, func(b *physics2d.Body) { b.Velocity = script.Vec2{} })
	lift.SetPosition(at(-30, 0))
	y.Wait(0.1)
	touched, parted := y.heard(lift)
	assert.Equal(t, []string{"Lift", "Block"}, touched)
	assert.Equal(t, []string{"Lift"}, parted)
	touched, _ = y.heard(wall)
	assert.Equal(t, []string{"Lift"}, touched)

	lift.SetPosition(at(0, 40))
	y.Wait(0.1)
	y.Field(coin, "Way", &way)
	assert.Equal(t, script.Vec2{}, way)
	touched, _ = y.heard(coin)
	assert.Equal(t, []string{"Lift"}, touched)
	lift.SetHidden(true)
	y.Wait(0.1)
	_, parted = y.heard(coin)
	assert.Equal(t, []string{"Lift"}, parted, "it is gone")
}

func TestMapsThatChange(t *testing.T) {
	y := newYard(t, "")
	tiles, ok := y.Spawn("map", at(0, 0)).Map()
	require.True(t, ok)
	crate, hero := y.Spawn("crate", at(88, 80)), y.Spawn("hero", at(24, 80))
	y.Wait(0.3)
	near(t, at(88, 88), crate.Position(), 0.1)
	spike := tileGroup("spike")
	assert.False(t, physics2d.InTiles(hero, spike))
	hero.SetPosition(at(40, 84))
	assert.False(t, physics2d.InTiles(hero, spike))
	hero.SetPosition(at(44, 84))
	assert.True(t, physics2d.InTiles(hero, spike))
	assert.False(t, physics2d.InTiles(hero, tileGroup("ground")), "it only stands on that")

	touched, _ := y.heard(crate)
	require.Equal(t, []string{"Map"}, touched)
	tiles.SetTile(script.Cell{X: 0, Y: 0}, 1)
	y.Wait(0.2)
	touched, parted := y.heard(crate)
	assert.Equal(t, []string{"Map"}, touched, "it has not moved")
	assert.Empty(t, parted)
	near(t, at(88, 88), crate.Position(), 0.1)

	for x := 4; x < 7; x++ {
		tiles.SetTile(script.Cell{X: x, Y: 6}, 0)
	}
	y.Wait(0.5)
	assert.Greater(t, crate.Position().Y, 120.)
	hero.SetPosition(at(88, 84))
	y.Wait(0.5)
	assert.Greater(t, hero.Position().Y, 120.)
}

func TestHalfSpeed(t *testing.T) {
	fall := func(dt float64) script.Vec2 {
		y := newYard(t, "")
		defer t.Chdir("../..")
		put(y, "block", at(0, 300), func(c *physics2d.Collider) { c.Size.X = 1000 })
		crate := put(y, "crate", at(0, 0), func(b *physics2d.Body) { b.Velocity = at(60, -200) })
		stack := []script.Entity{y.Spawn("crate", at(-100, 284)), y.Spawn("crate", at(-100, 267)), y.Spawn("crate", at(-100, 250))}
		for range int(math.Round(0.6 / dt)) {
			y.StepBy(dt)
		}
		for i, e := range stack {
			near(t, at(-100, 284-16*float64(i)), e.Position(), 0.5)
		}
		return crate.Position()
	}
	near(t, fall(1./60), fall(1./120), 1.5)
}

func TestPushAndWeight(t *testing.T) {
	y := newYard(t, "")
	still := func(b *physics2d.Body) { b.Gravity = 0 }
	light, heavy := put(y, "crate", at(0, 0), still), put(y, "crate", at(0, 100), still)
	alter(y, heavy, func(b *physics2d.Body) { b.Weight = 4 })
	lift, wall := y.Spawn("lift", at(0, 200)), y.Spawn("block", at(0, 300))
	for _, e := range []script.Entity{light, heavy, lift} {
		physics2d.Push(e, at(120, 0))
	}
	y.Wait(1)
	near(t, at(120, 0), light.Position(), 0.1)
	near(t, at(30, 100), heavy.Position(), 0.1)
	near(t, at(0, 200), lift.Position(), 0)
	near(t, at(0, 300), wall.Position(), 0)
	near(t, at(120, 0), physics2d.Velocity(light), 1e-3)

	physics2d.SetGravity(y.Game.Game(), 0)
	alter(y, light, func(b *physics2d.Body) { b.Gravity = 1 })
	physics2d.SetVelocity(light, at(0, 0))
	y.Wait(0.5)
	assert.InDelta(t, 0, light.Position().Y, 1e-3)
	assert.PanicsWithValue(t, "physics2d: the push is NaN", func() { physics2d.Push(light, at(math.NaN(), 0)) })
	assert.PanicsWithValue(t, "physics2d: Walk needs a Body with Steered on", func() { physics2d.Walk(light, at(1, 0)) })
	for function, call := range map[string]func(){
		"Push":        func() { physics2d.Push(wall, at(1, 0)) },
		"Velocity":    func() { physics2d.Velocity(wall) },
		"SetVelocity": func() { physics2d.SetVelocity(wall, at(1, 0)) },
		"Walk":        func() { physics2d.Walk(wall, at(1, 0)) },
	} {
		assert.PanicsWithValue(t, "physics2d: "+function+" needs a Body", call)
	}
	assert.PanicsWithValue(t, "physics2d: Settings.Meter must be more than 0, not 0", func() { physics2d.New(physics2d.Settings{}) })
}

// Box2D panics if it gets bad numbers.
func TestBadNumbers(t *testing.T) {
	y := newYard(t, "")
	y.floor()
	for _, bad := range []float64{math.NaN(), math.Inf(1), 1e300, -1e12} {
		crate := put(y, "crate", at(0, 0), func(b *physics2d.Body) {
			b.Velocity, b.Spin, b.Gravity = at(bad, bad), bad, bad
		})
		y.Step()
		crate.SetPosition(at(bad, 0))
		y.Step()
		crate.SetPosition(at(0, 0))
		crate.SetRotation(bad)
		y.Step()
		crate.SetScale(at(bad, bad))
		y.Step()
		crate.SetHidden(true)
		lift := put(y, "lift", at(0, 0), func(b *physics2d.Body) { b.Velocity, b.Spin = at(bad, bad), bad })
		y.Step()
		lift.SetPosition(at(0, bad))
		y.Step()
		lift.SetHidden(true)
	}
	small := put(y, "crate", at(0, 0), func(c *physics2d.Collider) { c.Size = at(1e-9, 1e-9) })
	small.SetScale(at(0, 0))
	y.Wait(0.1)
	small.SetHidden(true)
}

func TestNearAndRay(t *testing.T) {
	y := newYard(t, "")
	y.Spawn("map", at(0, 0))
	hero := y.Spawn("hero", at(80, 84))
	y.SetField(hero, "Falls", false)
	a, b := y.Spawn("block", at(120, 80)), put(y, "block", at(50, 80), func(c *physics2d.Collider) { c.Sensor = true })
	assert.Equal(t, []script.EntityRef{b.Ref(), a.Ref()}, []script.EntityRef{physics2d.Near(hero, 40)[0].Ref(), physics2d.Near(hero, 40)[1].Ref()})
	assert.Len(t, physics2d.Near(hero, 25), 1)
	assert.Empty(t, physics2d.Near(hero, 10))

	hit, ok := physics2d.Ray(hero, at(200, 84))
	require.True(t, ok)
	assert.Equal(t, a.Ref(), hit.Entity.Ref())
	near(t, at(112, 84), hit.At, 1e-3)
	near(t, at(-1, 0), hit.Normal, 1e-6)
	hit, ok = physics2d.Ray(hero, at(80, 200))
	require.True(t, ok)
	assert.Equal(t, "Map", y.Name(hit.Entity))
	near(t, at(80, 96), hit.At, 1e-3)
	_, ok = physics2d.Ray(hero, at(20, 84))
	assert.False(t, ok, "a sensor is in the way")
	_, ok = physics2d.Ray(hero, at(80, 84))
	assert.False(t, ok)
}

// Every update looks at all components, also when most things rest.
func BenchmarkUpdate(b *testing.B) {
	for name, tumble := range map[string]bool{"500 at rest": false, "500 that tumble": true} {
		b.Run(name, func(b *testing.B) {
			b.Chdir("testdata/yard")
			g := gametest.Start(b, scripts.Host())
			for i := range 25 {
				floor := g.Spawn("block", at(float64(i)*40, 1000))
				for j := range 20 {
					crate := g.Spawn("crate", at(float64(i)*40, 984-17*float64(j)))
					if tumble {
						c, _ := script.Get[physics2d.Body](crate)
						c.Gravity = 0
						c.Velocity = at(float64(i%5-2)*10, float64(j%7-3)*10)
						script.Set(crate, c)
					}
				}
				c, _ := script.Get[physics2d.Collider](floor)
				c.Size.X = 40
				script.Set(floor, c)
			}
			g.Wait(3)
			for b.Loop() {
				g.Step()
			}
		})
	}
}

func TestReload(t *testing.T) {
	y := newYard(t, "")
	y.floor()
	crate, hero := y.Spawn("crate", at(0, 80)), y.Spawn("hero", at(50, 70))
	flying := put(y, "crate", at(100, 0), func(b *physics2d.Body) { b.Velocity, b.Spin = at(50, -300), 30 })
	physics2d.SetGravity(crate, 800)
	y.Wait(0.5)
	before, place := bodyOf(t, flying), flying.Position()
	y.Reload()
	for _, e := range []*script.Entity{&crate, &hero, &flying} {
		*e = y.again(*e)
	}
	assert.Equal(t, before, bodyOf(t, flying))
	assert.Equal(t, place, flying.Position())
	assert.True(t, physics2d.OnGround(crate))
	assert.True(t, physics2d.OnGround(hero))
	assert.False(t, physics2d.OnGround(flying))
	assert.Equal(t, []string{"Block"}, y.names(physics2d.Touching(crate)))
	y.Step()
	assert.InDelta(t, before.Velocity.Y+800./60, bodyOf(t, flying).Velocity.Y, 1e-2)
	y.Wait(0.2)
	for _, e := range []script.Entity{crate, hero} {
		touched, parted := y.heard(e)
		assert.Equal(t, []string{"Block"}, touched, "it does not hear it again")
		assert.Empty(t, parted)
	}
	crate.SetPosition(at(0, 0))
	y.Wait(0.05)
	_, parted := y.heard(crate)
	assert.Equal(t, []string{"Block"}, parted)
}

// The entities of a scene that starts over have the same IDs as before, but have touched nothing.
func TestASceneThatStartsOver(t *testing.T) {
	for name, reload := range map[string]bool{"at once": false, "after a reload": true} {
		t.Run(name, func(t *testing.T) {
			y := newYard(t, "pit")
			y.Wait(1)
			for _, name := range []string{"Crate", "High"} {
				touched, _ := y.heard(y.Find(name))
				require.Equal(t, []string{"Floor"}, touched, name)
			}
			if reload {
				y.Reload()
			}
			y.SetField(y.Find("Floor"), "Next", "pit")
			y.Step()
			assert.False(t, physics2d.OnGround(y.Find("High")))
			assert.Empty(t, physics2d.Touching(y.Find("High")))
			if reload {
				y.Reload()
			}
			y.Wait(0.1)
			touched, parted := y.heard(y.Find("Crate"))
			assert.Equal(t, []string{"Floor"}, touched)
			assert.Empty(t, parted)
			assert.True(t, physics2d.OnGround(y.Find("Crate")))
			touched, parted = y.heard(y.Find("High"))
			assert.Empty(t, touched)
			assert.Empty(t, parted, "it has not touched it in this run")
			touched, parted = y.heard(y.Find("Floor"))
			assert.Equal(t, []string{"Crate"}, touched)
			assert.Empty(t, parted)
		})
	}
}

// The crate touches the floor in the very update in which the scene starts over.
func TestTouchedInTheLastUpdateOfAScene(t *testing.T) {
	y := newYard(t, "pit")
	y.SetField(y.Find("Floor"), "Next", "pit")
	y.Step()
	y.Wait(0.1)
	for name, other := range map[string]string{"Crate": "Floor", "Floor": "Crate"} {
		touched, parted := y.heard(y.Find(name))
		assert.Equal(t, []string{other}, touched, "only in this run")
		assert.Empty(t, parted)
	}
}

func TestWhatWasTouchedIsGone(t *testing.T) {
	for name, reload := range map[string]bool{"at once": false, "after a reload": true} {
		t.Run(name, func(t *testing.T) {
			y := newYard(t, "")
			floor, crate := y.floor(), y.Spawn("crate", at(0, 84))
			y.Wait(0.2)
			touched, _ := y.heard(crate)
			require.Equal(t, []string{"Block"}, touched)

			y.SetField(floor, "Leaves", true)
			y.Step()
			if reload {
				y.Reload()
				crate = y.again(crate)
			}
			y.Wait(0.1)
			_, there := y.Game.Game().Entity(floor.Ref())
			assert.False(t, there)
			_, parted := y.heard(crate)
			assert.Equal(t, []string{"Block"}, parted)
			assert.Empty(t, physics2d.Touching(crate))
		})
	}
}
