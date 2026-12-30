package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/gametest"
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/examples/defense/scripts"
)

func skipIfShort(t *testing.T) {
	if testing.Short() {
		t.Skip("slow")
	}
}

// defender plays the game with the pointer and the keyboard.
type defender struct {
	*gametest.Game
	t testing.TB
}

// newDefender starts the game in one of its scenes. Every run in it is the one of
// the seed.
func newDefender(t testing.TB, scene string, seed int) *defender {
	t.Helper()
	d := &defender{gametest.StartAt(t, scripts.Host(), scene), t}
	if scene == "main" {
		d.SetField(d.Find("Rules"), "Seed", seed)
		d.wait(1)
	}
	return d
}

func (d *defender) wait(seconds float64) {
	for range int(seconds * 60) {
		d.Step()
	}
}

// away moves the pointer to where nothing is.
func (d *defender) away() { d.MoveTo(script.Vec2{X: 1, Y: 1}) }

// words returns what an entity says.
func (d *defender) words(name string) string {
	d.t.Helper()
	return d.Find(name).Text()
}

func (d *defender) cardName(e script.Entity) string {
	label, _ := e.Child("Name")
	return label.Text()
}

// isThere says if there still is an entity.
func (d *defender) isThere(e script.Entity) bool {
	return slices.ContainsFunc(d.Entities(), func(other script.Entity) bool { return other.Ref() == e.Ref() })
}

// cards returns the names of the cards in the hand, from the left.
func (d *defender) cards() (names []string) {
	for _, e := range d.All("Card") {
		names = append(names, d.cardName(e))
	}
	return names
}

func (d *defender) card(name string) script.Entity {
	d.t.Helper()
	for _, e := range d.All("Card") {
		if d.cardName(e) == name {
			return e
		}
	}
	require.Fail(d.t, "no such card in the hand", name)
	return nil
}

// center is the middle of a cell of the map, and pixels where that is on the
// screen.
func center(x, y int) script.Vec2 { return script.Vec2{X: float64(x) + 0.5, Y: float64(y) + 0.5} }

func pixels(x, y int) script.Vec2 { return script.Vec2{X: float64(x)*16 + 8, Y: float64(y)*16 + 8} }

// holds drags a card over a cell, and drops does so and lets go. drops says if it
// was played.
func (d *defender) holds(card script.Entity, x, y int) {
	d.t.Helper()
	from, to := d.OnScreen(card), pixels(x, y)
	d.MoveTo(from)
	d.HoldMouse(true)
	d.MoveTo(script.Vec2{X: (from.X + to.X) / 2, Y: (from.Y + to.Y) / 2})
	d.MoveTo(to)
}

func (d *defender) drops(card script.Entity, x, y int) bool {
	d.t.Helper()
	d.holds(card, x, y)
	d.HoldMouse(false)
	d.wait(0.4)
	return !d.isThere(card)
}

func (d *defender) number(name string) int {
	d.t.Helper()
	var n int
	_, err := fmt.Sscanf(d.words(name), "%d", &n)
	require.NoError(d.t, err, d.words(name))
	return n
}

// health is the bar above an enemy.
func (d *defender) health(enemy script.Entity) script.Entity {
	d.t.Helper()
	bar, ok := enemy.Child("Health")
	require.True(d.t, ok)
	return bar
}

// fine says that no script has failed and nothing was logged.
func (d *defender) fine() {
	d.t.Helper()
	assert.Empty(d.t, d.Problem())
	assert.Empty(d.t, d.Logs())
}

// goodCells are where a sensible player builds: beside the road, where it turns.
var goodCells = [][2]int{
	{5, 5}, {3, 5}, {6, 5}, {5, 4}, {3, 4}, {7, 5}, {13, 5}, {5, 7}, {6, 7}, {15, 5},
	{5, 3}, {13, 4}, {4, 7}, {15, 3}, {16, 5}, {14, 3}, {8, 5}, {12, 5}, {13, 7}, {16, 3},
	{3, 6}, {3, 3}, {5, 2}, {7, 7}, {12, 7}, {15, 6}, {2, 3}, {3, 7}, {2, 1}, {4, 1},
}

// build plays the hand, the most expensive cards first.
func (d *defender) build() {
	for {
		var best script.Entity
		most := -1
		for _, card := range d.All("Card") {
			label, _ := card.Child("Cost")
			cost, err := strconv.Atoi(label.Text())
			require.NoError(d.t, err)
			if name := d.cardName(card); cost > d.number("Energy") || name == "Wall" {
				continue
			}
			if cost == 0 {
				cost = 10 // first of all
			}
			if cost > most {
				best, most = card, cost
			}
		}
		if best == nil {
			return
		}
		played := false
		switch d.cardName(best) {
		case "Supplies", "Feast", "2nd Wind":
			played = d.drops(best, 9, 3)
		case "Fireball", "Meteor":
			for x := 5; x < 9 && !played; x++ {
				played = d.drops(best, x, 6)
			}
		default:
			for _, cell := range goodCells {
				if played = d.drops(best, cell[0], cell[1]); played {
					break
				}
			}
		}
		if !played {
			return
		}
	}
}

// fight starts the wave and waits until it is over.
func (d *defender) fight() {
	d.t.Helper()
	d.Press("Space")
	for range 60 * 240 {
		d.Step()
		if d.Shown("Choice") || d.Shown("Ending") {
			return
		}
	}
	require.Fail(d.t, "the wave does not end", d.words("Hint"))
}

// choose takes the best of the three cards.
func (d *defender) choose() string {
	d.t.Helper()
	d.wait(0.7)
	liked := []string{"Ballista", "Blizzard", "Mortar", "Cannon", "Feast", "Archer", "Meteor", "Frost", "2nd Wind", "Supplies", "Fireball", "Wall"}
	best := slices.MinFunc([]string{"1", "2", "3"}, func(a, b string) int {
		return slices.Index(liked, d.cardName(d.Find(a))) - slices.Index(liked, d.cardName(d.Find(b)))
	})
	name := d.cardName(d.Find(best))
	d.Click(best)
	d.wait(0.7)
	return name
}

func TestQuit(t *testing.T) {
	d := newDefender(t, "menu", 0)
	d.Click("Quit")
	assert.True(t, d.Over())
}

// Plays a whole run from the main menu to the victory.
func TestIsWon(t *testing.T) {
	skipIfShort(t)
	d := newDefender(t, "menu", 0)
	d.away()
	d.Click("Continue")
	assert.Equal(t, "menu", d.Scene(), "there is no saved run")
	assert.False(t, d.Shown("Best"))
	d.Click("How to play")
	assert.True(t, d.Shown("Help"))
	d.Click("Got it")
	d.Click("New game")
	assert.Equal(t, "main", d.Scene())
	d.fine()

	d = newDefender(t, "main", 4) // the same run every time
	d.wait(1)
	d.Click("Speed")
	assert.Equal(t, "2x", d.words("Speed"))

	for wave := 1; wave <= 6; wave++ {
		require.Equal(t, fmt.Sprintf("Wave %d of 6", wave), d.words("Wave"))
		require.Len(t, d.All("Card"), 5)
		assert.Equal(t, "3 of 3", d.words("Energy"))
		towers := len(d.All("Tower"))
		d.build()
		assert.GreaterOrEqual(t, len(d.All("Tower")), towers, "they stay")
		d.fight()
		if wave < 6 {
			require.True(t, d.Shown("Choice"), "lost in wave %d", wave)
			taken := d.choose()
			assert.False(t, d.Shown("Choice"))
			assert.Contains(t, d.cards(), taken, "the new card is in the next hand")
		}
	}
	require.True(t, d.Shown("Ending"))
	assert.Equal(t, "You have won!", d.under("Ending", "Title").Text())
	d.wait(0.5)
	d.ClickAt(d.OnScreen(d.under("Ending", "Main menu")))
	d.away()
	assert.Equal(t, "Best: wave 6 of 6   Won: 1", d.words("Best"))
	assert.True(t, d.Find("Continue").Disabled(), "the run is over")
	d.fine()
}

// under returns something that moves with an entity, by its name.
func (d *defender) under(parent, name string) script.Entity {
	d.t.Helper()
	child, ok := d.Find(parent).Child(name)
	require.True(d.t, ok, "%s in %s", name, parent)
	return child
}

// Without any towers, everybody gets to the castle.
func TestIsLost(t *testing.T) {
	skipIfShort(t)
	d := newDefender(t, "main", 1)
	d.Press("F")
	for !d.Shown("Ending") {
		d.fight()
		if d.Shown("Choice") {
			assert.Less(t, d.number("Lives"), 10)
			d.choose()
		}
	}
	assert.Zero(t, d.number("Lives"))
	d.wait(0.5)
	d.Press("Escape")
	assert.False(t, d.Shown("Pause menu"), "there is nothing to pause")
	d.ClickAt(d.OnScreen(d.under("Ending", "Play again")))
	d.wait(1)
	assert.Equal(t, 10, d.number("Lives"))
	assert.Equal(t, "Wave 1 of 6", d.words("Wave"))
	d.fine()
}

// The 2nd Wind does two things.
func TestCardWithTwoEffects(t *testing.T) {
	skipIfShort(t)
	for seed := 1; seed <= 12; seed++ {
		d := newDefender(t, "main", seed)
		d.build()
		d.fight()
		d.wait(0.7)
		for _, button := range []string{"1", "2", "3"} {
			if d.cardName(d.Find(button)) != "2nd Wind" {
				continue
			}
			d.Click(button)
			d.wait(0.7)
			hand := len(d.cards())
			assert.True(t, d.drops(d.card("2nd Wind"), 9, 3))
			assert.Equal(t, "4 of 3", d.words("Energy"))
			assert.Len(t, d.cards(), hand, "another one has come for it")
			d.fine()
			return
		}
	}
	require.Fail(t, "no seed offers the card")
}

func TestDeck(t *testing.T) {
	skipIfShort(t)
	d := newDefender(t, "main", 9)
	deck := []string{"Archer", "Archer", "Archer", "Archer", "Cannon", "Fireball", "Frost", "Supplies", "Wall", "Wall"}
	require.Equal(t, []string{"Archer", "Supplies", "Wall", "Archer", "Wall"}, d.cards())
	assert.Equal(t, 5, d.number("Draw count"))

	home := d.card("Archer").Position()
	assert.False(t, d.drops(d.card("Archer"), 5, 9), "that is the hand, not the map")
	assert.Equal(t, home, d.card("Archer").Position(), "it goes back")
	assert.True(t, d.drops(d.card("Supplies"), 0, 1), "it does not matter where")
	first := d.cards()
	require.Len(t, first, 6)
	assert.Equal(t, 3, d.number("Draw count"))
	assert.Equal(t, 1, d.number("Discard count"))
	assert.Equal(t, "3 of 3", d.words("Energy"), "it is free")
	for i, card := range d.All("Card") {
		at := d.OnScreen(card)
		assert.True(t, at.X >= 24 && at.X <= 296, "card %d is at %v", i, at)
	}

	assert.True(t, d.drops(d.card("Archer"), 5, 5))
	assert.True(t, d.drops(d.card("Wall"), 6, 5))
	assert.True(t, d.drops(d.card("Wall"), 6, 4))
	assert.Equal(t, "0 of 3", d.words("Energy"))
	assert.False(t, d.drops(d.card("Archer"), 7, 5))
	assert.Equal(t, "Archer costs 1 energy, and you have 0", d.words("Hint"))
	d.wait(3)
	assert.Equal(t, "Next: 8 goblins", d.words("Hint"), "it has been read")

	left := d.cards()
	d.Press("Space")
	d.wait(0.1)
	assert.Empty(t, d.cards())
	assert.Equal(t, 7, d.number("Discard count"))
	d.fight()
	taken := d.choose()
	second := d.cards()
	assert.Len(t, second, 5)
	assert.Equal(t, 6, d.number("Draw count"), "the discard pile was shuffled")
	assert.Zero(t, d.number("Discard count"))
	assert.Contains(t, second, taken)

	// The first hand and what was drawn since are the whole deck.
	drawn := append(append([]string{"Supplies", "Archer", "Wall", "Wall"}, left...), second[1:4]...)
	slices.Sort(drawn)
	assert.Equal(t, deck, drawn)
	d.fine()
}

// Enemies cross the river in one of three places. Two are beside each other.
func TestKeepsAWayOpen(t *testing.T) {
	skipIfShort(t)
	d := newDefender(t, "main", 9)
	d.holds(d.card("Wall"), 6, 6)
	assert.True(t, d.Shown("Marker"))
	assert.Equal(t, center(6, 6), d.Find("Marker").Position())
	assert.Equal(t, "Build on free grass", d.words("Hint"), "it says so before the card is dropped")
	d.MoveTo(script.Vec2{X: pixels(10, 5).X + 5, Y: pixels(10, 5).Y - 5})
	assert.Equal(t, center(10, 5), d.Find("Marker").Position())
	assert.True(t, d.under("Marker", "Range").Hidden(), "a wall does not shoot")
	d.HoldMouse(false)
	d.wait(0.4)
	assert.False(t, d.Shown("Marker"))
	require.Len(t, d.All("Tower"), 1)
	assert.False(t, d.drops(d.card("Archer"), 10, 5))
	assert.Equal(t, "Something stands there already", d.words("Hint"))
	d.holds(d.card("Archer"), 10, 6)
	assert.InDelta(t, 2.6/4, d.under("Marker", "Range").Scale().X, 0.001)
	d.HoldMouse(false)
	d.wait(0.4)
	require.Len(t, d.All("Tower"), 2)
	assert.False(t, d.drops(d.card("Wall"), 10, 1))
	assert.Equal(t, "That would close the last way to the castle", d.words("Hint"))
	assert.Equal(t, "1 of 3", d.words("Energy"))

	d.Press("Space")
	crossed := false
	for range 60 * 20 {
		d.Step()
		for _, enemy := range d.All("Enemy") {
			at := enemy.Position()
			if at.X > 10 && at.X < 11 {
				assert.Less(t, at.Y, 2., "the other crossings are closed")
				crossed = true
			}
		}
	}
	assert.True(t, crossed)
	d.fine()
}

func TestTowers(t *testing.T) {
	skipIfShort(t)
	d := newDefender(t, "main", 4) // with a Frost and an Archer
	d.SetField(d.Find("Map"), "Coming", []string{"ogre", "wolf"})
	require.True(t, d.drops(d.card("Archer"), 13, 5))
	require.True(t, d.drops(d.card("Frost"), 13, 4))
	d.Press("Space")
	d.wait(1.5)
	enemies := d.All("Enemy")
	require.Len(t, enemies, 2)
	ogre, wolf := enemies[0], enemies[1]
	for d.isThere(wolf) && d.health(wolf).Hidden() {
		d.wait(1. / 60)
	}
	require.True(t, d.isThere(wolf))
	assert.Greater(t, wolf.Position().X, ogre.Position().X, "the wolf is faster")
	assert.True(t, d.health(ogre).Hidden(), "nobody shoots at who is behind")
	for d.isThere(wolf) {
		d.wait(0.1)
	}
	for d.health(ogre).Hidden() {
		d.wait(0.1)
	}
	assert.Greater(t, ogre.Position().X, 10., "it is its turn when it is in range")
	d.fine()
}

func TestACannonShootsInAnArc(t *testing.T) {
	skipIfShort(t)
	d := newDefender(t, "main", 4)
	d.SetField(d.Find("Map"), "Coming", []string{"ogre"})
	d.SetField(d.Spawn("tower", center(8, 5)), "Kind", "cannon")
	d.Step()
	d.Press("Space")
	d.WaitUntil("it shoots", 20, func() bool { return len(d.All("Shot")) > 0 })
	shot, ogre := d.All("Shot")[0], d.Find("Enemy")
	from, highest, last := shot.Position(), 0., shot.Position()
	for d.isThere(shot) {
		last = shot.Position()
		highest = max(highest, min(from.Y, ogre.Position().Y)-last.Y)
		d.Step()
	}
	assert.Greater(t, highest, 0.3, "it is above both of them on the way")
	assert.Less(t, last.Distance(ogre.Position()), 0.6, "and comes down where the ogre has gone")
	d.fine()
}

func TestDropsWhereThePointerIs(t *testing.T) {
	skipIfShort(t)
	d := newDefender(t, "main", 2)
	camera := d.Find("Camera")
	camera.SetPosition(script.Vec2{X: camera.Position().X + 1, Y: camera.Position().Y})
	require.True(t, d.drops(d.card("Archer"), 4, 5))
	require.Len(t, d.All("Tower"), 1)
	assert.Equal(t, center(5, 5), d.All("Tower")[0].Position())
	d.fine()
}

func TestSecondRefusalStays(t *testing.T) {
	skipIfShort(t)
	d := newDefender(t, "main", 2)
	d.drops(d.card("Archer"), 10, 2)
	refusal := d.words("Hint")
	d.wait(1.2)
	d.drops(d.card("Archer"), 10, 2)
	d.away()
	d.wait(1)
	assert.Equal(t, refusal, d.words("Hint"), "3 seconds after the first, but not after the second")
	d.wait(1.5)
	assert.NotEqual(t, refusal, d.words("Hint"))
	d.fine()
}

func TestFireball(t *testing.T) {
	skipIfShort(t)
	d := newDefender(t, "main", 2)
	d.SetField(d.Find("Map"), "Coming", []string{"goblin", "ogre", "goblin", "goblin"})
	require.True(t, d.drops(d.card("Fireball"), 3, 2))
	assert.False(t, d.drops(d.card("Archer"), 10, 2), "that is water")
	d.Press("Space")
	for len(d.All("Trap")) > 0 {
		d.wait(1. / 60)
	}
	d.wait(0.2)
	assert.Equal(t, "3 enemies left", d.words("Hint"), "the first has fallen")
	assert.NotEmpty(t, d.All("Burst"))
	d.wait(0.5)
	assert.Empty(t, d.All("Burst"))
	d.fine()
}

// Someone who makes a scene can put a tower or a trap in it, and say which kind it is.
func TestIsPlacedByHand(t *testing.T) {
	d := newDefender(t, "main", 2)
	for _, c := range []struct {
		template, kind string
		frame          int // from data/towers.toml
	}{{"tower", "frost", 2}, {"trap", "meteor", 9}} {
		placed := d.Spawn(c.template, center(3, 2))
		d.SetField(placed, "Kind", c.kind)
		d.Step()
		look, _ := script.Get[script.Sprite](placed)
		assert.Equal(t, c.frame, look.Frame, "a %s looks like its kind", c.kind)
	}
	d.fine()
}

func TestPauseAndSpeed(t *testing.T) {
	skipIfShort(t)
	d := newDefender(t, "main", 1)
	d.Press("Space")
	d.wait(1)
	goblin := d.Find("Enemy")
	walks := func() float64 {
		before := goblin.Position().X
		d.wait(1)
		return goblin.Position().X - before
	}
	assert.InDelta(t, 1.25, walks(), 0.06)
	d.Click("Speed")
	assert.InDelta(t, 2.5, walks(), 0.12)
	d.Press("Escape")
	assert.True(t, d.Shown("Pause menu"))
	assert.Zero(t, walks())
	d.Press("F")
	assert.Zero(t, walks())
	assert.Equal(t, "Resume", d.Selected())
	d.Press("Space")
	assert.False(t, d.Shown("Pause menu"))
	d.wait(0.1)
	assert.Equal(t, 2., d.Speed(), "it is as fast as before")
	d.fine()
}

// A saved run goes on with the same cards, offers and enemies, however often it is
// continued.
func TestContinues(t *testing.T) {
	skipIfShort(t)
	d := newDefender(t, "main", 9)
	require.True(t, d.drops(d.card("Archer"), 5, 5))
	hand := d.cards()
	leave := func() {
		d.Press("Escape")
		d.wait(0.3)
		d.Click("Main menu")
		d.away()
		require.Equal(t, "menu", d.Scene())
	}
	resume := func() {
		d.Click("Continue")
		d.MoveTo(script.Vec2{X: 1, Y: 20})
		d.wait(0.5)
	}
	leave()
	resume()
	assert.Equal(t, hand, d.cards())
	assert.Equal(t, "2 of 3", d.words("Energy"))
	assert.Len(t, d.All("Tower"), 1)
	assert.False(t, d.Shown("Pause menu"))

	d.Press("Space")
	d.wait(3)
	require.NotEmpty(t, d.All("Enemy"))
	leave()
	resume()
	assert.Empty(t, d.All("Enemy"), "the wave starts over")
	assert.Equal(t, hand, d.cards())
	assert.Len(t, d.All("Tower"), 1)

	future := func() (seen []string) {
		for range 2 {
			d.build()
			d.fight()
			d.wait(0.7)
			for _, n := range []string{"1", "2", "3"} {
				seen = append(seen, d.cardName(d.Find(n)))
			}
			d.choose()
			seen = append(append(seen, d.words("Lives"), d.words("Hint")), d.cards()...)
		}
		return seen
	}
	leave()
	file := filepath.Join(d.SaveDir(), "games", "run")
	kept, err := os.ReadFile(file)
	require.NoError(t, err)
	resume()
	first := future()
	leave()
	require.NoError(t, os.WriteFile(file, kept, 0o644))
	resume()
	assert.Equal(t, first, future())
	d.fine()
}

// A wave can be over before the next enemy would have been due.
func TestShortWave(t *testing.T) {
	skipIfShort(t)
	d := newDefender(t, "main", 2)
	d.SetField(d.Find("Map"), "Coming", []string{"goblin"})
	require.True(t, d.drops(d.card("Fireball"), 0, 2))
	d.fight()
	d.Click("1")
	d.wait(2)
	assert.Equal(t, "Wave 2 of 6", d.words("Wave"))
	assert.Empty(t, d.All("Enemy"), "nobody comes while the player builds")
	d.fine()
}

// In dev builds, a new version of the game can take over at any moment.
func TestMovesToANewVersion(t *testing.T) {
	skipIfShort(t)
	d := newDefender(t, "main", 5)
	d.build()
	d.Press("Space")
	d.wait(10)
	require.NotEmpty(t, d.All("Enemy"))
	left := d.words("Hint")
	d.Reload()
	assert.Equal(t, left, d.words("Hint"))
	d.fight()
	assert.True(t, d.Shown("Choice"))

	// The next card with the keyboard, after a pause
	d.wait(0.5)
	d.Press("ArrowRight")
	d.Press("ArrowRight")
	assert.Equal(t, "3", d.Selected())
	d.Press("Escape")
	assert.True(t, d.Shown("Pause menu"))
	assert.Equal(t, "Resume", d.Selected())
	d.Press("Escape")
	assert.False(t, d.Shown("Pause menu"))
	d.Press("Enter")
	assert.False(t, d.Shown("Choice"))
	d.fine()
}

// How long an update takes with 100 enemies and 30 towers that shoot at them, for
// a budget of 16 ms:
//
//	go test -tags dev ./examples/defense -run '^$' -bench .
func BenchmarkUpdate(b *testing.B) {
	d := &defender{gametest.StartAt(b, scripts.Host(), "main"), b}
	crowd := make([]string, 110) // some fall before all have come
	for i := range crowd {
		crowd[i] = "ogre-king" // the strongest, and the slowest
	}
	d.SetField(d.Find("Map"), "Coming", crowd)
	d.SetField(d.Find("Map"), "Pause", 0.25)
	for _, cell := range goodCells {
		d.SetField(d.Spawn("tower", center(cell[0], cell[1])), "Kind", "archer")
	}
	d.Step()
	d.Press("Space")
	d.wait(28) // until all are there, and are all along the road
	for len(d.All("Enemy")) > 100 {
		d.Step()
	}
	require.Len(b, d.All("Enemy"), 100)
	require.Len(b, d.All("Tower"), 30)
	var worst time.Duration
	shots := 0
	b.ResetTimer()
	for b.Loop() {
		start := time.Now()
		d.Step()
		worst = max(worst, time.Since(start))
		shots += len(d.All("Shot"))
	}
	b.ReportMetric(float64(len(d.All("Enemy"))), "enemies-left")
	b.ReportMetric(float64(shots)/float64(b.N), "shots/op")
	b.ReportMetric(float64(worst.Microseconds())/1000, "worst-ms")
}
