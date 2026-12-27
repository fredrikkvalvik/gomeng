package engine

import (
	"fmt"
	"math"
	"slices"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	climb "github.com/fredrikkvalvik/gomeng/examples/climb/scripts"
)

// climber plays the climb example with the keyboard. It sees where things are,
// as a player does, and dying fails the test.
type climber struct {
	*hand
	held map[api.Key]bool
	eyes bool    // it checks what the camera shows
	last float64 // where the hero was in the update before
	fast float64 // how far it went in one update
}

// climbGame is the game, which the tests share because loading its scripts takes
// time.
var climbGame = sync.OnceValues(func() (*game, error) {
	return newGame(Config{Width: 320, Height: 180, PixelArt: true, Scripts: climb.Host(), Scene: "scenes/menu.toml", Global: "scenes/global.toml"})
})

// newClimber returns the game at the start of a scene.
func newClimber(t *testing.T, sceneName string) *climber {
	t.Chdir("../examples/climb")
	g, err := climbGame()
	require.NoError(t, err)
	g.saves = &saves{dir: t.TempDir(), values: map[string]api.Value{}}
	clear(g.warned)
	g.pointer, g.sounds = pointer{}, newSounds()
	require.NoError(t, g.Load(fromFile(t, "scenes/"+sceneName+".toml")))
	c := &climber{hand: &hand{t: t, g: g}}
	c.tick()
	return c
}

// tick lets one update pass with some keys down.
func (c *climber) tick(keys ...api.Key) {
	now := typing{held: map[api.Key]bool{}}
	for _, key := range keys {
		now.held[key] = true
		if !c.held[key] {
			now.pressed = append(now.pressed, key)
		}
	}
	c.held = now.held
	c.g.typed(now)
	c.g.step(1. / 60)
	if hero := named(c.g, "Hero"); hero != nil {
		at := hero.Transform.Position.X
		c.fast, c.last = at-c.last, at
		if c.eyes && !c.shown("Curtain") {
			c.sees(hero)
		}
	}
}

// sees checks that the camera shows the hero, on whole pixels, and nothing beyond
// the edges of the map.
func (c *climber) sees(hero *scene.Entity) {
	c.t.Helper()
	at := named(c.g, "Camera").Transform.Position
	columns, rows := c.tiles().Size()
	require.True(c.t, at.X >= 160 && at.X <= float64(columns)*16-160 && at.Y >= 90 && at.Y <= float64(rows)*16-90, "the camera is at %v", at)
	require.Equal(c.t, api.Vec2{X: math.Round(at.X), Y: math.Round(at.Y)}, at)
	if !c.dead() {
		require.InDelta(c.t, at.X, hero.Transform.Position.X, 160)
		require.InDelta(c.t, at.Y, hero.Transform.Position.Y, 90)
	}
}

func (c *climber) waits(seconds float64) {
	for range int(seconds * 60) {
		c.tick()
	}
}

func (c *climber) at() api.Vec2 {
	c.t.Helper()
	hero := named(c.g, "Hero")
	require.NotNil(c.t, hero)
	return hero.Transform.Position
}

// picture is the row of the hero's sheet that shows.
func (c *climber) picture() int { return scriptEntity{named(c.g, "Hero"), c.g}.Sprite().First }

func (c *climber) stands() bool { return c.picture() == 0 || c.picture() == 2 }

func (c *climber) dead() bool { return c.picture() == 8 }

func (c *climber) all(name string) (found []*scene.Entity) {
	for _, e := range c.g.current.scene.Entities() {
		if e.Name == name {
			found = append(found, e)
		}
	}
	return found
}

func (c *climber) tiles() api.Map {
	tiles, ok := scriptEntity{named(c.g, "Map"), c.g}.Map()
	require.True(c.t, ok)
	return tiles
}

// enters waits for the next scene, and for the curtain to open.
func (c *climber) enters(sceneName string) {
	c.t.Helper()
	for range 3 * 60 {
		if c.g.current.file == "scenes/"+sceneName+".toml" && !c.shown("Curtain") {
			return
		}
		c.tick()
	}
	require.Fail(c.t, "the scene did not come", sceneName)
}

func (c *climber) shown(name string) bool {
	e := named(c.g, name)
	return e != nil && !e.IsHidden()
}

func (c *climber) words(name string) string {
	e := named(c.g, name)
	require.NotNil(c.t, e, name)
	return scriptEntity{e, c.g}.Text()
}

// clicks presses a button with the mouse.
func (c *climber) clicks(button string) {
	c.t.Helper()
	e := named(c.g, button)
	require.NotNil(c.t, e, button)
	at := c.g.View(e).Mul(e.World()).Apply(api.Vec2{})
	c.moves(at.X, at.Y)
	c.presses(at.X, at.Y)
	c.releases(at.X, at.Y)
}

// run returns the fields of the script Run.
func (c *climber) run() map[string]api.Value {
	fields, err := c.g.ScriptFields(named(c.g, "Run").Components[0])
	require.NoError(c.t, err)
	run := map[string]api.Value{}
	for _, f := range fields {
		run[f.Name] = f.Value
	}
	return run
}

func column(x int) func() float64 { return func() float64 { return float64(x)*16 + 8 } }

// towards returns the key that brings the hero to x, and lets go in time to stop.
func (c *climber) towards(x float64) []api.Key {
	speed := c.fast * 60
	switch off := x - c.last - speed*math.Abs(speed)/2700; {
	case off > 2:
		return []api.Key{"ArrowRight"}
	case off < -2:
		return []api.Key{"ArrowLeft"}
	}
	return nil
}

// until lets updates pass until something is so.
func (c *climber) until(what string, so func() bool, keys func() []api.Key) {
	c.t.Helper()
	for range 20 * 60 {
		if so() {
			return
		}
		c.tick(keys()...)
		cell := c.tiles().CellAt(c.at())
		require.False(c.t, c.dead(), "died at %d, %d: %s", cell.X, cell.Y, what)
	}
	cell := c.tiles().CellAt(c.at())
	require.Fail(c.t, "it takes too long", "at %d, %d: %s", cell.X, cell.Y, what)
}

func (c *climber) waitFor(what string, so func() bool) {
	c.t.Helper()
	c.until(what, so, func() []api.Key { return nil })
}

// runs goes to a column on foot, and falls if there is no ground.
func (c *climber) runs(x int) {
	c.t.Helper()
	to := column(x)()
	c.until(fmt.Sprintf("run to %d", x), func() bool { return math.Abs(to-c.last) < 5 && c.stands() }, func() []api.Key { return c.towards(to) })
}

// leaps jumps and comes down at x. It holds the key for so many updates.
func (c *climber) leaps(what string, x func() float64, hold int) {
	c.t.Helper()
	up := 0
	c.until(what, func() bool { return up > 1 && c.stands() }, func() []api.Key {
		keys := c.towards(x())
		if up++; up <= hold {
			keys = append(keys, "Space")
		}
		return keys
	})
}

// high and low are for how long the key is held in a jump.
const high, low = 30, 3

func (c *climber) on(x, y int) {
	c.t.Helper()
	cell := c.tiles().CellAt(c.at())
	require.Equal(c.t, y, cell.Y, "it is at %d, %d, and should be at %d, %d", cell.X, cell.Y, x, y)
	require.InDelta(c.t, x, cell.X, 1)
}

func (c *climber) jumps(x, y int) {
	c.t.Helper()
	c.leaps(fmt.Sprintf("jump to %d, %d", x, y), column(x), high)
	c.on(x, y)
}

func (c *climber) hops(x, y int) {
	c.t.Helper()
	c.leaps(fmt.Sprintf("hop to %d, %d", x, y), column(x), low)
	c.on(x, y)
}

// springs goes to a spring, and lands somewhere else.
func (c *climber) springs(spring, x, y int) {
	c.t.Helper()
	c.until(fmt.Sprintf("go to the spring at %d", spring), func() bool { return c.picture() == 6 }, func() []api.Key { return c.towards(column(spring)()) })
	c.until(fmt.Sprintf("fly to %d, %d", x, y), c.stands, func() []api.Key { return c.towards(column(x)()) })
	c.on(x, y)
}

// beats jumps on the closest goblin when that comes near.
func (c *climber) beats(hold int) {
	c.t.Helper()
	beaten := func(e *scene.Entity) bool { return e.Transform.Scale.Y < 1 }
	goblins := slices.DeleteFunc(c.all("Goblin"), beaten)
	require.NotEmpty(c.t, goblins)
	far := func(e *scene.Entity) float64 { return math.Abs(e.Transform.Position.X - c.last) }
	goblin := slices.MinFunc(goblins, func(a, b *scene.Entity) int { return int(far(a) - far(b)) })
	near := 52.
	if hold == low {
		near = 38
	}
	c.waitFor("wait for a goblin", func() bool { return far(goblin) < near })
	c.leaps("jump on a goblin", func() float64 { return goblin.Transform.Position.X }, hold)
	require.True(c.t, beaten(goblin), "it missed the goblin")
}

// boards jumps on a lift when that is in a place.
func (c *climber) boards(lift int, when func(api.Vec2) bool) {
	c.t.Helper()
	e := c.all("Lift")[lift]
	x := func() float64 { return e.Transform.Position.X }
	c.waitFor(fmt.Sprintf("wait for lift %d", lift), func() bool { return when(e.Transform.Position) })
	c.leaps(fmt.Sprintf("jump on lift %d", lift), x, high)
	require.InDelta(c.t, e.Transform.Position.Y-12, c.at().Y, 0.01, "it is not on the lift")
}

// rides stands on a lift until that is in a place.
func (c *climber) rides(lift int, until func(api.Vec2) bool) {
	c.t.Helper()
	e := c.all("Lift")[lift]
	c.waitFor(fmt.Sprintf("ride lift %d", lift), func() bool { return until(e.Transform.Position) })
	require.InDelta(c.t, e.Transform.Position.Y-12, c.at().Y, 0.01, "it is not on the lift")
}

// steps goes to the left (-1) or right (1) end of a lift.
func (c *climber) steps(lift int, side float64) {
	c.t.Helper()
	e := c.all("Lift")[lift]
	to := func() float64 { return e.Transform.Position.X + side*22 }
	c.until(fmt.Sprintf("go to the end of lift %d", lift), func() bool { return (to()-c.last)*side < 3 }, func() []api.Key { return c.towards(to()) })
}

// dodges waits until an urchin goes away from where it is in its way.
func (c *climber) dodges(urchin int, clear func(at api.Vec2) bool) {
	c.t.Helper()
	e := c.all("Urchin")[urchin]
	before := clear(e.Transform.Position)
	c.waitFor(fmt.Sprintf("wait for urchin %d", urchin), func() bool {
		now := clear(e.Transform.Position)
		defer func() { before = now }()
		return now && !before
	})
}

// These say that something is on one side of a column or row.
func leftOf(x float64) func(api.Vec2) bool  { return func(at api.Vec2) bool { return at.X < x*16 } }
func rightOf(x float64) func(api.Vec2) bool { return func(at api.Vec2) bool { return at.X > x*16 } }
func above(y float64) func(api.Vec2) bool   { return func(at api.Vec2) bool { return at.Y < y*16 } }
func below(y float64) func(api.Vec2) bool   { return func(at api.Vec2) bool { return at.Y > y*16 } }

// arrives goes to the goal and into the next scene.
func (c *climber) arrives(x int, next string) {
	c.t.Helper()
	c.runs(x)
	c.enters(next)
}

func (c *climber) climbsLevel1() {
	c.t.Helper()
	c.runs(13)
	c.jumps(16, 14)
	c.jumps(19, 12)
	c.runs(21)
	c.jumps(26, 16)
	c.jumps(27, 15)
	c.beats(high)
	c.runs(41)
	c.jumps(43, 15)
	c.runs(44)
	c.jumps(50, 16)
	c.runs(52)
	c.jumps(56, 16)
	c.jumps(57, 15)
	c.beats(high)
	c.runs(61)
	c.jumps(63, 15)
	c.runs(65)
	c.jumps(69, 16)
	c.jumps(74, 15)
	c.jumps(79, 13)
	c.runs(80)
	c.jumps(84, 11)
	c.runs(87)
	c.beats(high)
	c.runs(94)
	c.jumps(96, 10)
	c.springs(99, 102, 6)
	c.jumps(103, 5)
	c.beats(high)
	c.beats(high)
	c.runs(112)
	c.runs(115)
	c.runs(117)
	c.jumps(118, 15)
	c.runs(120)
	c.beats(high)
	c.runs(128)
	c.boards(0, leftOf(131.5))
	c.rides(0, rightOf(136.5))
	c.jumps(141, 16)
	c.arrives(146, "level2")
}

func (c *climber) climbsLevel2() {
	c.t.Helper()
	c.runs(9)
	c.dodges(0, above(23))
	c.runs(18)
	c.boards(0, leftOf(21.5))
	c.rides(0, rightOf(28.5))
	c.jumps(32, 25)
	c.beats(low)
	c.runs(37)
	c.beats(low)
	c.springs(46, 44, 19)
	c.runs(45)
	c.jumps(49, 16)
	c.runs(55)
	c.jumps(56, 15)
	c.dodges(1, leftOf(60))
	c.jumps(61, 16)
	c.runs(64)
	c.jumps(65, 15)
	c.beats(high)
	c.beats(high)
	c.runs(74)
	c.jumps(75, 15)
	c.boards(1, below(16))
	c.rides(1, above(13))
	c.boards(2, above(14))
	c.rides(2, above(14))
	c.boards(3, above(14))
	c.steps(3, 1)
	c.rides(3, above(12))
	c.jumps(97, 10)
	c.dodges(2, above(8))
	c.runs(102)
	c.dodges(3, above(8))
	c.runs(108)
	c.runs(112)
	c.springs(116, 121, 19)
	c.runs(122)
	c.jumps(126, 25)
	c.jumps(127, 24)
	c.beats(high)
	c.beats(high)
	c.runs(133)
	c.jumps(134, 23)
	c.dodges(4, above(23))
	c.runs(139)
	c.jumps(140, 24)
	c.arrives(145, "level3")
}

func (c *climber) climbsLevel3() {
	c.t.Helper()
	c.runs(8)
	c.jumps(10, 74)
	c.runs(12)
	c.jumps(15, 71)
	c.runs(18)
	c.jumps(21, 68)
	c.runs(24)
	c.jumps(27, 66)
	c.beats(high)
	c.runs(32)
	c.jumps(33, 65)
	c.springs(36, 33, 60)
	c.runs(31)
	c.boards(0, rightOf(26.5))
	c.rides(0, leftOf(13.5))
	c.leaps("leave lift 0", column(8), high) // the next lift can be in between
	c.runs(8)
	c.on(8, 56)
	c.runs(5)
	c.runs(9)
	c.boards(1, below(56))
	c.rides(1, above(47.5))
	c.jumps(16, 46)
	c.runs(18)
	c.jumps(21, 46)
	c.dodges(1, above(45))
	c.runs(25)
	c.jumps(28, 44)
	c.runs(30)
	c.beats(high)
	c.springs(36, 34, 35)
	c.dodges(2, rightOf(33))
	c.springs(32, 29, 29)
	c.runs(26)
	c.boards(2, rightOf(22.5))
	c.steps(2, -1)
	c.rides(2, leftOf(13.5))
	c.jumps(8, 24)
	c.runs(3)
	c.runs(8)
	c.boards(3, below(24))
	c.rides(3, above(15.5))
	c.boards(4, leftOf(16.5))
	c.steps(4, 1)
	c.rides(4, rightOf(24.5))
	c.jumps(29, 13)
	c.runs(31)
	c.jumps(34, 10)
	c.arrives(35, "won")
}

// Plays the whole game with the keyboard, from the main menu to the best time.
func TestClimbExample(t *testing.T) {
	skipIfShort(t)
	logs := logged(t)
	c := newClimber(t, "menu")
	c.eyes = true
	assert.False(t, c.shown("Best"))
	c.clicks("Continue")
	assert.NotNil(t, named(c.g, "Continue"), "there is no saved game")
	c.clicks("How to play")
	assert.True(t, c.shown("Help"))
	c.tick("Escape")
	assert.False(t, c.shown("Help"))
	c.clicks("Play")
	c.enters("level1")
	c.climbsLevel1()
	c.climbsLevel2()
	c.climbsLevel3()
	c.waits(0.5)
	assert.Equal(t, "Deaths: 0", c.words("Deaths"))
	assert.Equal(t, "A new best time!", c.words("Best"))
	run := c.run()
	assert.EqualValues(t, 96, run["Most"].Int)
	assert.Equal(t, fmt.Sprintf("Coins: %d of 96", run["Coins"].Int), c.words("Coins"))
	assert.Equal(t, 5+run["Coins"].Int/25, run["Lives"].Int, "25 coins give a life")
	t.Log(c.words("Time"), c.words("Coins"))

	c.clicks("Main menu")
	c.enters("menu")
	assert.Contains(t, c.words("Best"), "Best time: ")
	c.tick("Enter")
	c.enters("level1")
	assert.Zero(t, c.run()["Coins"].Int, "there was nothing to go on with, so it is a new run")
	assert.Empty(t, c.g.ScriptProblem())
	assert.Empty(t, logs.String())
}

// puts places the hero somewhere, standing still.
func (c *climber) puts(x, y float64) *scene.Entity {
	hero := named(c.g, "Hero")
	hero.Transform.Position = api.Vec2{X: x, Y: y}
	c.last, c.fast = x, 0
	return hero
}

// However long an update takes, the hero does not get through anything solid.
func TestClimbWallsStopEverything(t *testing.T) {
	logs := logged(t)
	c := newClimber(t, "level1")
	tiles := c.tiles()
	for y := range 21 { // a room of 12 by 6 cells, with a ledge in it
		for x := range 20 {
			tile := 0
			if x == 3 || x == 16 || y == 10 || y == 17 {
				tile = 2
			}
			tiles.SetTile(api.Cell{X: x, Y: y}, tile)
		}
	}
	tiles.SetTile(api.Cell{X: 8, Y: 15}, 9)
	const floor, ceiling, left, right = 17*16 - 8, 11*16 + 6, 4*16 + 5, 16*16 - 5
	for _, seconds := range []float64{1. / 60, 0.1, 0.5, 2} {
		moves := func(updates int, keys ...api.Key) {
			c.held = map[api.Key]bool{}
			for _, key := range keys {
				c.held[key] = true
			}
			c.g.typed(typing{held: c.held})
			for range updates {
				c.g.step(seconds)
				at := c.at()
				require.True(t, at.X >= left && at.X <= right && at.Y >= ceiling && at.Y <= floor, "it is at %v after an update of %v", at, seconds)
			}
		}
		long := int(math.Ceil(2 / seconds))
		c.puts(100, 200)
		moves(long)
		assert.EqualValues(t, floor, c.at().Y)
		moves(long, "ArrowRight")
		assert.EqualValues(t, right, c.at().X)
		moves(long, "ArrowLeft", "Space")
		assert.EqualValues(t, left, c.at().X)
		c.puts(8*16+8, 200)
		moves(long)
		assert.EqualValues(t, 15*16-8, c.at().Y, "it lands on the ledge")
	}
	assert.Empty(t, logs.String())
}

func TestClimbLedgesLetTheHeroUp(t *testing.T) {
	logs := logged(t)
	c := newClimber(t, "level1")
	c.puts(35*16, 17*16-8)
	c.waits(0.1)
	c.jumps(35, 13)
	c.waits(0.5)
	c.on(35, 13)
	c.runs(38)
	assert.Equal(t, 16, c.tiles().CellAt(c.at()).Y, "it walks off the end")
	assert.Empty(t, logs.String())
}

// The hero and its lift move in the same update, so there is no gap or slipping.
func TestClimbLiftsCarry(t *testing.T) {
	logs := logged(t)
	c := newClimber(t, "level2")
	for _, i := range []int{0, 1} { // one goes sideways, one up and down
		lift := c.all("Lift")[i]
		at := lift.Transform.Position
		c.puts(at.X+10, at.Y-14)
		c.waits(0.2)
		aside := c.at().X - lift.Transform.Position.X
		for range 200 {
			c.tick()
			require.InDelta(t, lift.Transform.Position.X+aside, c.at().X, 0.001)
			require.InDelta(t, lift.Transform.Position.Y-12, c.at().Y, 0.001)
		}
		assert.NotEqual(t, at, lift.Transform.Position)
	}
	assert.Empty(t, logs.String())
}

func TestClimbForgivesAJump(t *testing.T) {
	logs := logged(t)
	c := newClimber(t, "level1")
	const ground = 17*16 - 8
	stand := func() {
		c.puts(100, ground)
		c.waits(1) // it may still have been on its way up
	}
	// top returns how high the hero gets with the key held for so many updates.
	top := func(hold int) float64 {
		stand()
		highest := 0.
		for i := range 60 {
			if i < hold {
				c.tick("Space")
			} else {
				c.tick()
			}
			highest = max(highest, ground-c.at().Y)
		}
		return highest
	}
	stand()
	c.tick("Space")
	assert.Less(t, c.at().Y, float64(ground), "it jumps in the update in which the key goes down")
	assert.InDelta(t, 56, top(40), 1)
	assert.InDelta(t, 22, top(1), 3)
	assert.Greater(t, top(8), top(1)+10)
	assert.Less(t, top(8), 50.)

	// late returns if it can still jump so many updates after it left an edge.
	late := func(updates int) bool {
		stand()
		c.puts(21*16+13, 13*16-8) // at the end of the ground, above a pit
		c.waits(0.1)
		for c.stands() {
			c.tick("ArrowRight")
		}
		for range updates - 1 {
			c.tick("ArrowRight")
		}
		c.tick("ArrowRight", "Space")
		return c.picture() == 6
	}
	assert.True(t, late(1))
	assert.True(t, late(4))
	assert.False(t, late(7))

	// early returns if it jumps when it lands so many updates after the key.
	early := func(updates int) bool {
		stand()
		c.puts(100, ground-60)
		c.tick()
		for landing := 0; ; landing++ { // it falls 60 pixels in 23 updates
			if landing == 23-updates {
				c.tick("Space")
			} else {
				c.tick()
			}
			if c.picture() == 6 {
				return true
			}
			if landing > 40 {
				return false
			}
		}
	}
	assert.True(t, early(2))
	assert.True(t, early(5))
	assert.False(t, early(12))
	assert.Empty(t, logs.String())
}

func TestClimbEnemies(t *testing.T) {
	logs := logged(t)
	c := newClimber(t, "level2")
	goblin := c.all("Goblin")[0]
	at := goblin.Transform.Position
	c.puts(at.X, at.Y-24)
	for range 60 {
		c.tick()
	}
	assert.Nil(t, c.g.Entity(goblin.ID()))
	assert.EqualValues(t, 5, c.run()["Lives"].Int)

	goblin = c.all("Goblin")[0]
	c.puts(goblin.Transform.Position.X-8, goblin.Transform.Position.Y)
	c.tick()
	assert.True(t, c.dead(), "from the side, it hurts")
	assert.EqualValues(t, 4, c.run()["Lives"].Int)
	c.waits(1.2)
	assert.False(t, c.dead())

	urchin := c.all("Urchin")[0]
	at = urchin.Transform.Position
	c.puts(at.X, at.Y-20)
	c.waits(0.5)
	assert.True(t, c.dead(), "an urchin hurts from above too")
	assert.Empty(t, logs.String())
}

func TestClimbDyingAndSaving(t *testing.T) {
	logs := logged(t)
	c := newClimber(t, "menu")
	c.clicks("Play")
	c.enters("level1")
	start := c.at()
	pit := func() {
		c.puts(23*16, 15*16)
		c.waits(0.7)
		assert.True(t, c.dead())
	}
	c.puts(10*16+8, start.Y)
	c.waits(0.2)
	assert.EqualValues(t, 1, c.run()["Coins"].Int)
	pit()
	c.waits(1.2)
	assert.InDelta(t, start.X, c.at().X, 0.1, "it is back at the start")
	assert.Equal(t, "4", c.words("Lives"))

	flag := c.all("Checkpoint")[0].Transform.Position
	c.puts(flag.X, flag.Y)
	c.waits(1)
	pit()
	c.waits(2)
	assert.InDelta(t, flag.X, c.at().X, 0.1, "it is back at the checkpoint")
	coins := len(c.all("Coin"))

	c.tick("Escape")
	assert.True(t, c.shown("Pause menu"))
	before := c.run()["Seconds"]
	c.tick("ArrowRight")
	c.waits(0.5)
	assert.InDelta(t, flag.X, c.at().X, 0.1, "nothing moves in a pause")
	assert.Equal(t, before, c.run()["Seconds"])
	c.tick("Escape")
	assert.False(t, c.shown("Pause menu"))
	c.runs(84)
	c.tick("Escape")
	c.clicks("Main menu")
	c.enters("menu")
	c.waits(1.5)

	c.clicks("Continue")
	c.enters("level1")
	c.waits(0.1)
	assert.InDelta(t, flag.X, c.at().X, 0.1, "it goes on from the checkpoint")
	assert.Len(t, c.all("Coin"), coins)
	run := c.run()
	assert.EqualValues(t, 1, run["Coins"].Int)
	assert.EqualValues(t, 3, run["Lives"].Int, "lives do not come back")
	assert.Equal(t, "3", c.words("Lives"))

	for range 2 {
		pit()
		c.waits(1.2)
	}
	pit()
	c.enters("over")
	assert.False(t, c.g.saves.has("run"), "there is nothing to go on with")
	assert.Equal(t, "Deaths: 5", c.words("Deaths"))
	c.clicks("Play again")
	c.enters("level1")
	run = c.run()
	assert.EqualValues(t, 5, run["Lives"].Int)
	assert.Zero(t, run["Coins"].Int)
	assert.Empty(t, c.g.ScriptProblem())
	assert.Empty(t, logs.String())
}

// What is on the screen in every scene must be all there.
func TestClimbFitsOnTheScreen(t *testing.T) {
	logs := logged(t)
	c := newClimber(t, "menu")
	fits := func(name string) {
		t.Helper()
		e := named(c.g, name)
		require.NotNil(t, e, name)
		for _, area := range c.g.Areas(e) {
			place := c.g.View(e).Mul(e.World())
			first, last := place.Apply(area.Min), place.Apply(area.Max)
			assert.True(t, first.X >= 0 && first.Y >= 0 && last.X <= 320 && last.Y <= 180, "%s is from %v to %v", name, first, last)
		}
	}
	fits("Main menu")
	c.clicks("How to play")
	fits("Window")
	c.clicks("Got it")
	c.clicks("Play")
	c.enters("level1")
	c.tick()
	fits("Hud")
	fits("Banner")
	for _, name := range []string{"level2", "level3", "won", "over"} {
		require.NoError(t, c.g.switchScene(name))
		c.waits(0.1)
		if name == "won" || name == "over" {
			fits("Results")
		} else {
			fits("Banner")
		}
	}
	assert.Empty(t, logs.String())
}
