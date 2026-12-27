package engine

import (
	"bytes"
	"fmt"
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	swarm "github.com/fredrikkvalvik/gomeng/examples/swarm/scripts"
)

// survivor plays the swarm example.
type survivor struct {
	*hand
	t       testing.TB // instead of that of the hand, so that it can play in benchmarks too
	logs    *bytes.Buffer
	keys    map[api.Key]bool // those it holds
	updates int
	learned []string // what it has chosen
}

// newSurvivor opens a scene of the example.
func newSurvivor(t *testing.T, name string) *survivor {
	t.Helper()
	logs := logged(t)
	s := openSwarm(t, name)
	s.hand.t, s.logs = t, logs
	return s
}

func openSwarm(t testing.TB, name string) *survivor {
	t.Helper()
	t.Chdir("../examples/swarm")
	g, err := newGame(Config{Width: 320, Height: 180, PixelArt: true, Scripts: swarm.Host(), Scene: "scenes/" + name + ".toml", Global: "scenes/global.toml"})
	require.NoError(t, err)
	g.saves = &saves{dir: t.TempDir(), values: map[string]api.Value{}}
	return &survivor{hand: &hand{g: g}, t: t}
}

// newRun begins a run that is the same every time, because the scripts get a
// seed.
func newRun(t *testing.T) *survivor {
	s := newSurvivor(t, "main")
	s.seed(1)
	return s
}

func (s *survivor) seed(seed int) {
	for _, script := range []string{"Swarm", "SwarmGems", "SwarmGrowth"} {
		s.set(script, "Seed", count(seed))
	}
}

func count(n int) api.Value { return api.Value{Kind: api.KindInt, Int: int64(n)} }

// set changes a field of a script in the current scene.
func (s *survivor) set(script, name string, v api.Value) {
	s.t.Helper()
	for _, e := range s.g.current.scene.Entities() {
		for i, c := range e.Components {
			if data, ok := c.Data.(*scene.Script); ok && data.Name == script {
				require.NoError(s.t, s.g.setScriptField(s.g.current, scene.SetField{Entity: e.ID(), Component: i, Field: name, Value: v}))
				return
			}
		}
	}
	require.Fail(s.t, "no script "+script)
}

// types lets one update pass with keys that go down, and those that are held.
func (s *survivor) types(pressed ...api.Key) {
	s.g.point(pointing{at: api.Vec2{X: 5, Y: 100}})
	s.g.typed(typing{pressed: pressed, held: s.keys})
	s.g.step(1. / 60)
	s.updates++
}

func (s *survivor) waits(updates int) {
	for range updates {
		s.types()
	}
}

func (s *survivor) all(name string) (found []*scene.Entity) {
	for _, e := range s.g.current.scene.Entities() {
		if e.Name == name {
			found = append(found, e)
		}
	}
	return found
}

// enemies returns those that are alive.
func (s *survivor) enemies() (alive []*scene.Entity) {
	for _, e := range s.all("Enemy") {
		if !e.IsHidden() {
			alive = append(alive, e)
		}
	}
	return alive
}

func (s *survivor) shown(name string) bool {
	e := named(s.g, name)
	return e != nil && !e.IsHidden()
}

func (s *survivor) words(name string) string { return scriptEntity{named(s.g, name), s.g}.Text() }

// within returns the text of what moves with an entity.
func (s *survivor) within(entity, name string) string {
	child, ok := scriptEntity{named(s.g, entity), s.g}.Child(name)
	require.True(s.t, ok, name)
	return child.Text()
}

// plays lets one update pass the way a player would: it keeps away from
// enemies, collects gems and chooses upgrades.
func (s *survivor) plays() {
	if s.shown("Choice") {
		s.chooses()
		return
	}
	if s.updates%6 == 0 {
		s.thinks()
	}
	s.types()
}

// wanted are the upgrades that the player likes best, in that order.
var wanted = []string{"Bolt", "Blades", "Lightning", "Blast", "Might", "Haste", "Heart", "Shield", "Boots", "Magnet"}

func (s *survivor) chooses() {
	best, key, name := len(wanted), "1", ""
	for _, button := range []string{"1", "2", "3"} {
		offer := s.within(button, "Name")
		for i, w := range wanted {
			if w == offer && i < best {
				best, key, name = i, button, offer
			}
		}
	}
	s.learned = append(s.learned, name)
	s.types(api.Key("Digit" + key))
}

// thinks looks for the best of nine ways to go.
func (s *survivor) thinks() {
	hero := named(s.g, "Hero").Transform.Position
	var enemies, darts, gems []api.Vec2
	for _, e := range s.g.current.scene.Entities() {
		at := e.Transform.Position
		if e.IsHidden() || math.Hypot(at.X-hero.X, at.Y-hero.Y) > 150 {
			continue
		}
		switch e.Name {
		case "Enemy":
			enemies = append(enemies, at)
		case "Dart":
			darts = append(darts, at)
		case "Gem", "Heart":
			gems = append(gems, at)
		}
	}
	best := math.Inf(-1)
	for x := -1.; x <= 1; x++ {
		for y := -1.; y <= 1; y++ {
			score := 0.
			for _, far := range []float64{12, 28} {
				length := max(math.Hypot(x, y), 1)
				// Behind the wall is no way out.
				at := api.Vec2{X: min(max(hero.X+x/length*far, 22), 938), Y: min(max(hero.Y+y/length*far, 22), 698)}
				for _, e := range enemies {
					d := math.Hypot(e.X-at.X, e.Y-at.Y)
					score -= 900 / (d*d + 30)
				}
				for _, e := range darts {
					d := math.Hypot(e.X-at.X, e.Y-at.Y)
					score -= 300 / (d*d + 20)
				}
				closest := 150.
				for _, e := range gems {
					closest = min(closest, math.Hypot(e.X-at.X, e.Y-at.Y))
				}
				score -= closest * 0.03
				score -= math.Hypot(at.X-480, at.Y-360) * 0.004
				if at.X < 60 || at.Y < 60 || at.X > 900 || at.Y > 660 {
					score -= 5
				}
			}
			if score > best {
				best = score
				s.keys = map[api.Key]bool{"ArrowLeft": x < 0, "D": x > 0, "W": y < 0, "ArrowDown": y > 0}
			}
		}
	}
}

// isFine checks that no script has failed and that nothing is in the log.
func (s *survivor) isFine() {
	s.t.Helper()
	assert.Empty(s.t, s.g.ScriptProblem())
	assert.Empty(s.t, s.logs.String())
}

func (s *survivor) clicks(e *scene.Entity) {
	require.NotNil(s.t, e)
	at := s.g.View(e).Mul(e.World()).Apply(api.Vec2{})
	s.moves(at.X, at.Y)
	s.presses(at.X, at.Y)
	s.releases(at.X, at.Y)
}

// part returns how full a bar is, from 0 to 1.
func (s *survivor) part(bar string) float64 {
	fill, ok := scriptEntity{named(s.g, bar), s.g}.Child("Fill")
	require.True(s.t, ok)
	return fill.Scale().X / (named(s.g, bar).Components[1].Data.(*scene.Panel).Size.X - 2)
}

// fits checks that everything that belongs to an entity can be seen whole, and
// that the texts on a button are not wider than it.
func (s *survivor) fits(name string) {
	s.t.Helper()
	window := named(s.g, name)
	for _, e := range s.g.entities() {
		if !e.MovesWith(window) {
			continue
		}
		place := s.g.View(e).Mul(e.World())
		for _, area := range s.g.Areas(e) {
			least, most := place.Apply(area.Min), place.Apply(area.Max)
			assert.True(s.t, least.X >= 0 && least.Y >= 0 && most.X <= 320 && most.Y <= 180, "%s of %s is at %v to %v", e.Name, name, least, most)
			if parent := e.Parent(); parent != nil && scene.Has[scene.Button](parent) {
				size := scene.ComponentsOf[scene.Button](parent)[0].Size
				at := e.Transform.Position
				assert.True(s.t, at.X+area.Min.X >= -size.X/2+3 && at.X+area.Max.X <= size.X/2-3 && at.Y+area.Max.Y <= size.Y/2, "%q does not fit", scriptEntity{e, s.g}.Text())
			}
		}
	}
}

// A whole run takes 36,000 updates. Here, the plan and the growth of the hero go
// eight times as fast, so all of it happens, but with fewer enemies in all. The
// player gets more health, because the two modes round numbers differently, and
// a run is soon a very different one.
func TestSwarmIsWon(t *testing.T) {
	skipIfShort(t)
	s := newSurvivor(t, "menu")
	s.waits(2)
	assert.False(t, s.shown("Best"))
	s.fits("Main menu")
	s.clicks(named(s.g, "How to play"))
	assert.True(t, s.shown("Help"))
	s.fits("Help")
	s.clicks(named(s.g, "Got it"))
	assert.False(t, s.shown("Help"))
	s.clicks(named(s.g, "Play"))
	require.NotNil(t, named(s.g, "Hero"))
	assert.Equal(t, "assets/music.wav", s.g.music.File)

	s.set("SwarmDirector", "Pace", number(8))
	s.set("SwarmGrowth", "Gain", number(8))
	s.set("SwarmHero", "Health", number(1500))
	seen, most, sounds := map[string]bool{}, 0, map[string]bool{}
	for range 15000 {
		if s.shown("End") {
			break
		}
		s.plays()
		require.NoError(t, s.g.sounds.update(1./60, nil))
		enemies := s.enemies()
		most = max(most, len(enemies))
		for _, e := range enemies {
			seen[scene.ComponentsOf[scene.Sprite](e)[0].Image] = true
		}
		for _, v := range s.g.sounds.voices {
			sounds[v.path] = true
		}
	}
	require.True(t, s.shown("End"))
	s.waits(20)
	s.fits("End")
	assert.Equal(t, "You have beaten the Reaper!", s.within("End", "Title"))
	assert.Equal(t, "That is your best run!", s.within("End", "Best"))
	assert.Len(t, seen, 6, "every kind of enemy came")
	assert.Greater(t, most, 40)
	assert.Greater(t, len(s.learned), 20)
	assert.Greater(t, len(sounds), 10)
	assert.Empty(t, s.enemies(), "the others flee")
	assert.Empty(t, s.all("Dart"))

	s.clicks(s.g.find(func(e *scene.Entity) bool { return e.Name == "Main menu" && e.Parent().Parent().Name == "End" }))
	s.waits(2)
	assert.True(t, s.shown("Best"))
	assert.Contains(t, s.words("Best"), "Best: won in 1")
	s.isFine()
}

// A player who does nothing in the middle of the plan does not last long.
func TestSwarmIsLost(t *testing.T) {
	skipIfShort(t)
	s := newRun(t)
	dies := func(at float64) {
		s.set("SwarmDirector", "Time", number(at))
		s.set("SwarmGrowth", "Gain", number(0))
		for range 6000 {
			if s.shown("End") {
				break
			}
			s.types()
		}
		require.True(t, s.shown("End"))
		assert.Zero(t, s.part("Health bar"))
		assert.Equal(t, "The swarm got you", s.within("End", "Title"))
		assert.Nil(t, named(s.g, "Blades"))
	}
	dies(300)
	assert.Equal(t, "That is your best run!", s.within("End", "Best"))
	assert.Contains(t, s.within("End", "Result"), "Time 5:")
	assert.Contains(t, s.within("End", "Result"), "Level 1\nBeaten ")
	at := s.words("Clock")
	s.waits(60)
	assert.Equal(t, at, s.words("Clock"), "the time stands still")

	s.types("Enter")
	assert.False(t, s.shown("End"), "it begins again")
	assert.Equal(t, 1., s.g.speed)
	dies(200)
	assert.Contains(t, s.within("End", "Best"), "Best: 5:", "it was a worse run")
	s.isFine()
}

// The bolt goes to the closest enemy, which leaves a gem, which flies to the
// hero and brings the next level.
func TestSwarmBoltsAndGems(t *testing.T) {
	skipIfShort(t)
	s := newRun(t)
	hero := named(s.g, "Hero")
	bolts, gemsFlew := map[string]bool{}, false
	last := map[string]api.Vec2{}
	for range 3600 {
		if s.shown("Choice") {
			break
		}
		closest, to := math.Inf(1), api.Vec2{}
		for _, e := range s.enemies() {
			at := e.Transform.Position
			if d := math.Hypot(at.X-hero.Transform.Position.X, at.Y-hero.Transform.Position.Y); d < closest {
				closest, to = d, at
			}
		}
		from := hero.Transform.Position
		s.plays()
		for _, bolt := range s.all("Bolt") {
			if bolts[bolt.ID()] {
				continue
			}
			bolts[bolt.ID()] = true
			aim := math.Atan2(to.Y-from.Y, to.X-from.X) * 180 / math.Pi
			off := math.Abs(math.Remainder(bolt.Transform.Rotation-aim, 360))
			assert.Less(t, off, 5., "the bolt flies at the closest enemy")
			assert.Less(t, closest, 135.)
		}
		for _, gem := range s.all("Gem") {
			at := gem.Transform.Position
			if before, ok := last[gem.ID()]; ok && before != at {
				gemsFlew = true
				d := math.Hypot(before.X-from.X, before.Y-from.Y)
				assert.Less(t, d, 60., "only a hero who is near gets it")
			}
			last[gem.ID()] = at
		}
	}
	require.True(t, s.shown("Choice"))
	assert.Greater(t, len(bolts), 5)
	assert.True(t, gemsFlew)
	assert.NotEqual(t, "0", s.words("Tally"))
	assert.Contains(t, s.within("Level bar", "Level"), "Level 2")

	// Nothing goes on until the player has chosen, and Escape does not help.
	s.waits(20)
	s.fits("Choice")
	time, enemy := s.words("Clock"), s.enemies()[0].Transform.Position
	s.types("Escape")
	s.waits(90)
	assert.Zero(t, s.g.speed)
	assert.False(t, s.shown("Pause menu"))
	assert.Equal(t, time, s.words("Clock"))
	assert.Equal(t, enemy, s.enemies()[0].Transform.Position)
	s.clicks(named(s.g, "2"))
	s.waits(1)
	assert.False(t, s.shown("Choice"))
	assert.Equal(t, 1., s.g.speed)

	s.types("Escape")
	s.waits(20)
	assert.True(t, s.shown("Pause menu"))
	s.fits("Pause menu")
	s.types("Digit1")
	assert.Zero(t, s.g.speed, "there is nothing to choose")
	s.types("Escape")
	assert.False(t, s.shown("Pause menu"))
	assert.Equal(t, 1., s.g.speed)
	s.isFine()
}

// walks returns how far the hero comes to the right in half a second.
func (s *survivor) walks() float64 {
	from := named(s.g, "Hero").Transform.Position.X
	s.keys = map[api.Key]bool{"D": true}
	s.waits(30)
	s.keys = nil
	return named(s.g, "Hero").Transform.Position.X - from
}

// takesAll lets the first gem count for all levels there are, and returns how
// often each thing was chosen.
func (s *survivor) takesAll() map[string]int {
	s.set("SwarmGrowth", "Gain", number(30000))
	s.set("SwarmHero", "Health", number(1e6))
	taken := map[string]int{}
	for range 6000 {
		if s.shown("Choice") {
			break
		}
		s.plays()
	}
	s.set("SwarmGrowth", "Gain", number(0))
	for s.shown("Choice") {
		offers := []string{s.within("1", "Name"), s.within("2", "Name"), s.within("3", "Name")}
		s.fits("Choice")
		assert.True(s.t, offers[0] != offers[1] && offers[1] != offers[2] || offers[2] == "Rest", "%v", offers)
		taken[offers[0]]++
		s.types("Digit1")
	}
	return taken
}

func TestSwarmUpgrades(t *testing.T) {
	skipIfShort(t)
	s := newRun(t)
	s.waits(2)
	slow := s.walks()
	assert.InDelta(t, 34, slow, 2)
	taken := s.takesAll()
	assert.Positive(t, taken["Rest"], "there is nothing else left")
	delete(taken, "Rest")
	assert.Equal(t, map[string]int{
		"Bolt": 5, "Blades": 6, "Blast": 6, "Lightning": 6,
		"Boots": 4, "Heart": 5, "Magnet": 4, "Might": 5, "Haste": 5, "Shield": 4,
	}, taken, "each as often as there are levels, and the hero has the first bolt already")
	assert.Greater(t, s.walks(), slow*1.3)
	assert.Len(t, s.all("Blade"), 6)
	seen := map[string]bool{}
	for range 200 {
		s.types()
		for _, name := range []string{"Bolt", "Blast", "Lightning", "Number", "Poof"} {
			seen[name] = seen[name] || len(s.all(name)) > 0
		}
	}
	assert.Len(t, seen, 5)
	assert.NotContains(t, fmt.Sprint(seen), "false")
	s.isFine()
}

func TestSwarmBoss(t *testing.T) {
	skipIfShort(t)
	s := newRun(t)
	s.takesAll()
	s.set("SwarmDirector", "Time", number(598))
	assert.False(t, s.shown("Boss bar"))
	s.waits(180)
	assert.True(t, s.shown("Boss bar"))
	assert.Equal(t, "The Reaper has come for you", s.words("Banner"))
	s.fits("Boss bar")
	darts := 0
	for range 3600 {
		if s.part("Boss bar") < 0.5 {
			break
		}
		s.plays()
		darts = max(darts, len(s.all("Dart")))
	}
	assert.Less(t, s.part("Boss bar"), 0.5)
	assert.GreaterOrEqual(t, darts, 18, "it shoots to all sides")
	assert.False(t, s.shown("Banner"))
	assert.False(t, s.shown("End"), "it is not over yet")
	s.isFine()
}

// However many there are, the swarm stays on the map, out of the trees, and
// within its limit.
func TestSwarmStaysInPlace(t *testing.T) {
	skipIfShort(t)
	s := newRun(t)
	s.set("SwarmDirector", "Time", number(539))
	s.set("SwarmDirector", "Pace", number(0.1))
	s.set("Swarm", "Most", count(120))
	s.set("SwarmHero", "Health", number(1e6))
	s.set("SwarmGrowth", "Gain", number(0))
	tiles, ok := scriptEntity{named(s.g, "Map"), s.g}.Map()
	require.True(t, ok)
	s.waits(600)
	for range 60 {
		s.waits(10)
		enemies := s.enemies()
		require.LessOrEqual(t, len(enemies), 120)
		require.Greater(t, len(enemies), 80)
		for _, e := range enemies {
			at := e.Transform.Position
			require.True(t, at.X >= 24 && at.Y >= 24 && at.X <= 960-24 && at.Y <= 720-24, "%v", at)
			cell := tiles.CellAt(at)
			if flies := scene.ComponentsOf[scene.Sprite](e)[0].Image == "assets/bat.png"; !flies && tiles.In(cell, "solid") {
				middle := tiles.Center(cell)
				require.Greater(t, math.Hypot(at.X-middle.X, at.Y-middle.Y), 9.)
			}
		}
	}
	s.isFine()
}

// What the scripts know must survive a new version of the game.
func TestSwarmGoesOn(t *testing.T) {
	skipIfShort(t)
	s := newRun(t)
	s.set("SwarmDirector", "Time", number(70))
	for range 1500 {
		s.plays()
	}
	for s.shown("Choice") {
		s.plays()
	}
	tally, enemies, level := s.words("Tally"), len(s.enemies()), s.within("Level bar", "Level")
	require.Greater(t, enemies, 20)
	state, err := s.g.Save()
	require.NoError(t, err)
	require.NoError(t, s.g.Load(state))
	assert.Len(t, s.enemies(), enemies)
	before := s.enemies()[0].Transform.Position
	s.types()
	assert.Equal(t, level, s.within("Level bar", "Level"))
	assert.NotEqual(t, before, s.enemies()[0].Transform.Position)
	for range 300 {
		s.plays()
	}
	assert.NotEqual(t, tally, s.words("Tally"), "it still counts, and the weapons still fire")
	s.isFine()
}

// BenchmarkSwarm measures an update with a number of enemies, for a hero who has
// all weapons. The enemies have so much health that none dies, because otherwise
// there would soon be fewer.
func BenchmarkSwarm(b *testing.B) {
	for _, most := range []int{50, 100, 200, 300} {
		b.Run(fmt.Sprint(most), func(b *testing.B) {
			s := openSwarm(b, "main")
			defer b.Chdir("../../engine")
			s.seed(1)
			s.set("Swarm", "Most", count(most))
			s.takesAll()
			s.set("SwarmDirector", "Time", number(500))
			s.set("SwarmDirector", "Pace", number(0))
			s.set("SwarmDirector", "Tough", number(1e6))
			s.waits(1200)
			alive := 0
			b.ResetTimer()
			for range b.N {
				s.types()
				alive += len(s.enemies())
			}
			b.ReportMetric(float64(alive)/float64(b.N), "enemies")
			require.Empty(b, s.g.ScriptProblem())
		})
	}
}
