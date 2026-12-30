package main

import (
	"fmt"
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/gametest"
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/examples/swarm/scripts"
)

func skipIfShort(t *testing.T) {
	if testing.Short() {
		t.Skip("slow")
	}
}

// survivor plays the game.
type survivor struct {
	*gametest.Game
	t       testing.TB
	updates int
	learned []string // what it has chosen
}

func newSurvivor(t testing.TB, scene string) *survivor {
	return &survivor{Game: gametest.StartAt(t, scripts.Host(), scene), t: t}
}

// newRun begins a run that is the same every time, because the scripts get a
// seed.
func newRun(t testing.TB) *survivor {
	s := newSurvivor(t, "main")
	for _, name := range []string{"Swarm", "Gems", "Rules"} {
		s.set(name, "Seed", 1)
	}
	return s
}

// set changes a field of a script on the entity with a name.
func (s *survivor) set(entity, field string, to any) {
	s.t.Helper()
	s.SetField(s.Find(entity), field, to)
}

// types presses a key, or lets one update pass without one.
func (s *survivor) types(key ...script.Key) {
	s.updates++
	if len(key) == 0 {
		s.Step()
		return
	}
	s.Press(key[0])
}

func (s *survivor) waits(updates int) {
	for range updates {
		s.types()
	}
}

func (s *survivor) enemies() []script.Entity { return s.All("Enemy") }

func (s *survivor) words(name string) string {
	s.t.Helper()
	return s.Find(name).Text()
}

// within returns the text of what moves with an entity.
func (s *survivor) within(entity, name string) string {
	s.t.Helper()
	child, ok := s.Find(entity).Child(name)
	require.True(s.t, ok, name)
	return child.Text()
}

// plays lets one update pass the way a player would: it keeps away from
// enemies, collects gems and chooses upgrades.
func (s *survivor) plays() {
	if s.Shown("Choice") {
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
	s.types(script.Key("Digit" + key))
}

// thinks looks for the best of nine ways to go.
func (s *survivor) thinks() {
	hero := s.Find("Hero").Position()
	var enemies, darts, gems []script.Vec2
	for _, e := range s.Entities() {
		at := e.Position()
		if math.Hypot(at.X-hero.X, at.Y-hero.Y) > 9.4 {
			continue
		}
		switch e.Name() {
		case "Enemy":
			enemies = append(enemies, at)
		case "Dart":
			darts = append(darts, at)
		case "Gem", "Heart":
			gems = append(gems, at)
		}
	}
	best := math.Inf(-1)
	var keys []script.Key
	for x := -1.; x <= 1; x++ {
		for y := -1.; y <= 1; y++ {
			score := 0.
			for _, far := range []float64{0.75, 1.75} {
				length := max(math.Hypot(x, y), 1)
				// Behind the wall is no way out.
				at := script.Vec2{X: min(max(hero.X+x/length*far, 1.4), 58.6), Y: min(max(hero.Y+y/length*far, 1.4), 43.6)}
				for _, e := range enemies {
					d := math.Hypot(e.X-at.X, e.Y-at.Y)
					score -= 3.5 / (d*d + 0.12)
				}
				for _, e := range darts {
					d := math.Hypot(e.X-at.X, e.Y-at.Y)
					score -= 1.2 / (d*d + 0.08)
				}
				closest := 9.4
				for _, e := range gems {
					closest = min(closest, math.Hypot(e.X-at.X, e.Y-at.Y))
				}
				score -= closest * 0.48
				score -= math.Hypot(at.X-30, at.Y-22.5) * 0.064
				if at.X < 3.75 || at.Y < 3.75 || at.X > 56.25 || at.Y > 41.25 {
					score -= 5
				}
			}
			if score > best {
				best = score
				keys = nil
				for key, down := range map[script.Key]bool{"ArrowLeft": x < 0, "D": x > 0, "W": y < 0, "ArrowDown": y > 0} {
					if down {
						keys = append(keys, key)
					}
				}
			}
		}
	}
	s.Hold(keys...)
}

// isFine checks that no script has failed and that nothing is in the log.
func (s *survivor) isFine() {
	s.t.Helper()
	assert.Empty(s.t, s.Problem())
	assert.Empty(s.t, s.Logs())
}

// part returns how full a bar is, from 0 to 1.
func (s *survivor) part(bar string) float64 {
	s.t.Helper()
	fill, ok := s.Find(bar).Child("Fill")
	require.True(s.t, ok)
	var width float64
	s.Field(s.Find(bar), "Width", &width)
	inside, _ := script.Get[script.Panel](fill)
	return inside.Size.X / width
}

// fits checks that everything that belongs to an entity can be seen whole, and
// that the texts on a card are not wider than it.
func (s *survivor) fits(name string) {
	s.t.Helper()
	window := s.Find(name).ID()
	cards := map[string]bool{"1": true, "2": true, "3": true}
	for _, e := range s.Entities() {
		if !s.belongs(e, window) {
			continue
		}
		first, last := s.Covers(e)
		if first == last {
			continue // an empty text
		}
		assert.True(s.t, first.X >= 0 && first.Y >= 0 && last.X <= 320 && last.Y <= 180, "%s of %s is at %v to %v", e.Name(), name, first, last)
		if card, ok := e.Parent(); ok && cards[card.Name()] {
			least, most := s.Covers(card)
			assert.True(s.t, first.X >= least.X+3 && last.X <= most.X-3 && last.Y <= most.Y, "%q does not fit", e.Text())
		}
	}
}

// belongs says if an entity is another one or moves with it.
func (s *survivor) belongs(e script.Entity, to string) bool {
	if e.ID() == to {
		return true
	}
	parent, ok := e.Parent()
	return ok && s.belongs(parent, to)
}

// A whole run takes 36,000 updates. Here, the plan and the growth of the hero go
// eight times as fast, so all of it happens, but with fewer enemies in all. The
// player gets more health, because the two modes round numbers differently, and
// a run is soon a very different one.
func TestIsWon(t *testing.T) {
	skipIfShort(t)
	s := newSurvivor(t, "menu")
	s.waits(2)
	assert.False(t, s.Shown("Best"))
	s.fits("Main menu")
	s.Click("How to play")
	assert.True(t, s.Shown("Help"))
	s.fits("Help")
	s.Click("Got it")
	assert.False(t, s.Shown("Help"))
	s.Click("Play")
	require.Equal(t, "main", s.Scene())
	assert.EqualValues(t, "assets/music.wav", s.Music())

	s.set("Rules", "Pace", 8.)
	s.set("Rules", "Gain", 8.)
	s.set("Hero", "Health", 1500.)
	seen, most, sounds := map[string]bool{}, 0, map[string]bool{}
	for range 15000 {
		if s.Shown("End") {
			break
		}
		s.plays()
		enemies := s.enemies()
		most = max(most, len(enemies))
		for _, e := range enemies {
			sprite, _ := script.Get[script.Sprite](e)
			seen[sprite.Sheet.String()] = true
		}
		for _, sound := range s.Sounds() {
			sounds[sound.File.String()] = true
		}
	}
	require.True(t, s.Shown("End"))
	s.waits(20)
	s.fits("End")
	assert.Equal(t, "You have beaten the Reaper!", s.within("End", "Title"))
	assert.Equal(t, "That is your best run!", s.within("End", "Best"))
	assert.Len(t, seen, 6, "every kind of enemy came")
	assert.Greater(t, most, 40)
	assert.Greater(t, len(s.learned), 20)
	assert.Greater(t, len(sounds), 10)
	assert.Empty(t, s.enemies(), "the others flee")
	assert.Empty(t, s.All("Dart"))

	button, ok := s.Find("End").Child("Main menu")
	require.True(t, ok)
	s.ClickAt(s.OnScreen(button))
	s.waits(2)
	assert.True(t, s.Shown("Best"))
	assert.Contains(t, s.words("Best"), "Best: won in ") // how long the boss lasts is up to the dice
	s.isFine()
}

// A player who does nothing in the middle of the plan does not last long.
func TestIsLost(t *testing.T) {
	skipIfShort(t)
	s := newRun(t)
	dies := func(at float64) {
		s.set("Rules", "Time", at)
		s.set("Rules", "Gain", 0.)
		for range 6000 {
			if s.Shown("End") {
				break
			}
			s.types()
		}
		require.True(t, s.Shown("End"))
		assert.Zero(t, s.part("Health bar"))
		assert.Equal(t, "The swarm got you", s.within("End", "Title"))
		assert.Empty(t, s.All("Blades"))
	}
	dies(300)
	assert.Equal(t, "That is your best run!", s.within("End", "Best"))
	assert.Contains(t, s.within("End", "Result"), "Time 5:")
	assert.Contains(t, s.within("End", "Result"), "Level 1\nBeaten ")
	at := s.words("Clock")
	s.waits(60)
	assert.Equal(t, at, s.words("Clock"), "the time stands still")

	s.types("Enter")
	assert.False(t, s.Shown("End"), "it begins again")
	assert.Equal(t, 1., s.Speed())
	dies(200)
	assert.Contains(t, s.within("End", "Best"), "Best: 5:", "it was a worse run")
	s.isFine()
}

// The bolt goes to the closest enemy, which leaves a gem, which flies to the
// hero and brings the next level.
func TestBoltsAndGems(t *testing.T) {
	skipIfShort(t)
	s := newRun(t)
	hero := s.Find("Hero")
	bolts, gemsFlew := map[string]bool{}, false
	last := map[string]script.Vec2{}
	for range 3600 {
		if s.Shown("Choice") {
			break
		}
		closest, to := math.Inf(1), script.Vec2{}
		for _, e := range s.enemies() {
			at := e.Position()
			if d := math.Hypot(at.X-hero.Position().X, at.Y-hero.Position().Y); d < closest {
				closest, to = d, at
			}
		}
		from := hero.Position()
		s.plays()
		for _, bolt := range s.All("Bolt") {
			if bolts[bolt.ID()] {
				continue
			}
			bolts[bolt.ID()] = true
			aim := math.Atan2(to.Y-from.Y, to.X-from.X) * 180 / math.Pi
			off := math.Abs(math.Remainder(bolt.Rotation()-aim, 360))
			assert.Less(t, off, 5., "the bolt flies at the closest enemy")
			assert.Less(t, closest, 8.4)
		}
		for _, gem := range s.All("Gem") {
			at := gem.Position()
			if before, ok := last[gem.ID()]; ok && before != at {
				gemsFlew = true
				d := math.Hypot(before.X-from.X, before.Y-from.Y)
				assert.Less(t, d, 3.75, "only a hero who is near gets it")
			}
			last[gem.ID()] = at
		}
	}
	require.True(t, s.Shown("Choice"))
	assert.Greater(t, len(bolts), 5)
	assert.True(t, gemsFlew)
	assert.NotEqual(t, "0", s.words("Tally"))
	assert.Contains(t, s.within("Level bar", "Level"), "Level 2")

	// Nothing goes on until the player has chosen, and Escape does not help.
	s.waits(20)
	s.fits("Choice")
	time, enemy := s.words("Clock"), s.enemies()[0].Position()
	s.types("Escape")
	s.waits(90)
	assert.Zero(t, s.Speed())
	assert.False(t, s.Shown("Pause menu"))
	assert.Equal(t, time, s.words("Clock"))
	assert.Equal(t, enemy, s.enemies()[0].Position())
	s.Click("2")
	s.waits(1)
	assert.False(t, s.Shown("Choice"))
	assert.Equal(t, 1., s.Speed())

	s.types("Escape")
	s.waits(20)
	assert.True(t, s.Shown("Pause menu"))
	s.fits("Pause menu")
	s.types("Digit1")
	assert.Zero(t, s.Speed(), "there is nothing to choose")
	s.types("Escape")
	assert.False(t, s.Shown("Pause menu"))
	assert.Equal(t, 1., s.Speed())
	s.isFine()
}

// walks returns how far the hero comes to the right in half a second.
func (s *survivor) walks() float64 {
	from := s.Find("Hero").Position().X
	s.Hold("D")
	s.waits(30)
	s.Hold()
	return s.Find("Hero").Position().X - from
}

// The keys that walk also move between the upgrades.
func TestChoosesWhileWalking(t *testing.T) {
	skipIfShort(t)
	s := newRun(t)
	s.set("Rules", "Gain", 30.)
	for range 3000 {
		if s.Shown("Choice") {
			break
		}
		s.plays()
	}
	require.True(t, s.Shown("Choice"))
	s.Hold("ArrowRight")
	s.waits(20)
	assert.Equal(t, "2", s.Selected(), "it was pressed after the window had opened")
	s.types("ArrowLeft")
	assert.Equal(t, "1", s.Selected())
	s.types("ArrowRight")
	before := s.Find("Hero").Position()
	s.types("Enter")
	s.Hold()
	for s.Shown("Choice") {
		s.types("Enter")
	}
	s.waits(1)
	s.Hold("D")
	s.waits(30)
	assert.Greater(t, s.Find("Hero").Position().X, before.X+0.5)
	s.isFine()
}

// takesAll lets the first gem count for all levels there are, and returns how
// often each thing was chosen.
func (s *survivor) takesAll() map[string]int {
	s.set("Rules", "Gain", 30000.)
	s.set("Hero", "Health", 1e6)
	taken := map[string]int{}
	for range 6000 {
		if s.Shown("Choice") {
			break
		}
		s.plays()
	}
	s.set("Rules", "Gain", 0.)
	for s.Shown("Choice") {
		offers := []string{s.within("1", "Name"), s.within("2", "Name"), s.within("3", "Name")}
		s.fits("Choice")
		assert.True(s.t, offers[0] != offers[1] && offers[1] != offers[2] || offers[2] == "Rest", "%v", offers)
		taken[offers[0]]++
		s.types("Digit1")
	}
	return taken
}

func TestUpgrades(t *testing.T) {
	skipIfShort(t)
	s := newRun(t)
	s.waits(2)
	slow := s.walks()
	assert.InDelta(t, 2.1, slow, 0.125)
	taken := s.takesAll()
	assert.Positive(t, taken["Rest"], "there is nothing else left")
	delete(taken, "Rest")
	assert.Equal(t, map[string]int{
		"Bolt": 5, "Blades": 6, "Blast": 6, "Lightning": 6,
		"Boots": 4, "Heart": 5, "Magnet": 4, "Might": 5, "Haste": 5, "Shield": 4,
	}, taken, "each as often as there are levels, and the hero has the first bolt already")
	assert.Greater(t, s.walks(), slow*1.3)
	assert.Len(t, s.All("Blade"), 6)
	seen := map[string]bool{}
	for range 200 {
		s.types()
		for _, name := range []string{"Bolt", "Blast", "Lightning", "Number", "Poof"} {
			seen[name] = seen[name] || len(s.All(name)) > 0
		}
	}
	assert.Len(t, seen, 5)
	assert.NotContains(t, fmt.Sprint(seen), "false")
	s.isFine()
}

func TestBoss(t *testing.T) {
	skipIfShort(t)
	s := newRun(t)
	s.takesAll()
	s.set("Rules", "Time", 598.)
	assert.False(t, s.Shown("Boss bar"))
	s.waits(180)
	assert.True(t, s.Shown("Boss bar"))
	assert.Equal(t, "The Reaper has come for you", s.words("Banner"))
	s.fits("Boss bar")
	darts := 0
	for range 3600 {
		if s.part("Boss bar") < 0.5 {
			break
		}
		s.plays()
		darts = max(darts, len(s.All("Dart")))
	}
	assert.Less(t, s.part("Boss bar"), 0.5)
	assert.GreaterOrEqual(t, darts, 18, "it shoots to all sides")
	assert.False(t, s.Shown("Banner"))
	assert.False(t, s.Shown("End"), "it is not over yet")
	s.isFine()
}

// However many there are, the swarm stays on the map, out of the trees, and
// within its limit.
func TestStaysInPlace(t *testing.T) {
	skipIfShort(t)
	s := newRun(t)
	s.set("Rules", "Time", 539.)
	s.set("Rules", "Pace", 0.1)
	s.set("Swarm", "Most", 120)
	s.set("Hero", "Health", 1e6)
	s.set("Rules", "Gain", 0.)
	tiles, ok := s.Find("Map").Map()
	require.True(t, ok)
	s.waits(600)
	for range 60 {
		s.waits(10)
		enemies := s.enemies()
		require.LessOrEqual(t, len(enemies), 120)
		require.Greater(t, len(enemies), 80)
		for _, e := range enemies {
			at := e.Position()
			require.True(t, at.X >= 1.5 && at.Y >= 1.5 && at.X <= 60-1.5 && at.Y <= 45-1.5, "%v", at)
			cell := tiles.CellAt(at)
			if sprite, _ := script.Get[script.Sprite](e); sprite.Sheet.String() != "bat" && tiles.InGroup(cell, "solid") {
				middle := tiles.Center(cell)
				require.Greater(t, math.Hypot(at.X-middle.X, at.Y-middle.Y), 0.56)
			}
		}
	}
	s.isFine()
}

// What the scripts know must survive a new version of the game.
func TestGoesOn(t *testing.T) {
	skipIfShort(t)
	s := newRun(t)
	s.set("Rules", "Time", 70.)
	for range 1500 {
		s.plays()
	}
	for s.Shown("Choice") {
		s.plays()
	}
	tally, enemies, level := s.words("Tally"), len(s.enemies()), s.within("Level bar", "Level")
	require.Greater(t, enemies, 20)
	s.Reload()
	assert.Len(t, s.enemies(), enemies)
	before := s.enemies()[0].Position()
	s.types()
	assert.Equal(t, level, s.within("Level bar", "Level"))
	assert.NotEqual(t, before, s.enemies()[0].Position())
	for range 300 {
		s.plays()
	}
	assert.NotEqual(t, tally, s.words("Tally"), "it still counts, and the weapons still fire")
	s.isFine()
}

// BenchmarkUpdate measures an update with a number of enemies, for a hero who has
// all weapons. The enemies have so much health that none dies, because otherwise
// there would soon be fewer.
func BenchmarkUpdate(b *testing.B) {
	for _, most := range []int{50, 100, 200, 300} {
		b.Run(fmt.Sprint(most), func(b *testing.B) {
			s := newRun(b)
			s.set("Swarm", "Most", most)
			s.takesAll()
			s.set("Rules", "Time", 500.)
			s.set("Rules", "Pace", 0.)
			s.set("Rules", "Tough", 1e6)
			s.waits(1200)
			alive := 0
			b.ResetTimer()
			for range b.N {
				s.types()
				alive += len(s.enemies())
			}
			b.ReportMetric(float64(alive)/float64(b.N), "enemies")
			require.Empty(b, s.Problem())
		})
	}
}
