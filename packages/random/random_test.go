package random_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/random"
)

// rolls returns some numbers of a source.
func rolls(s random.Source) (numbers []int) {
	for range 8 {
		numbers = append(numbers, s.Int(100))
	}
	return numbers
}

// The numbers of a seed are a promise: with others, a kept Source would go on differently
// after an update.
func TestNumbersOfASeed(t *testing.T) {
	assert.Equal(t, []int{15, 50, 28, 86, 93, 30, 5, 51}, rolls(random.New(1, "deck")))
	assert.Equal(t, []int{94, 35, 70, 21, 50, 68, 60, 69}, rolls(random.New(0, "")))
}

func TestUsesHaveNothingToDoWithEachOther(t *testing.T) {
	assert.NotEqual(t, rolls(random.New(1, "deck")), rolls(random.New(1, "rewards")))
	assert.NotEqual(t, rolls(random.New(3, "Aa")), rolls(random.New(3, "BB")))
	assert.NotEqual(t, rolls(random.New(1, "deck")), rolls(random.New(2, "deck")))
	assert.NotEqual(t, random.NewSeed(), random.NewSeed())
}

func TestNumbersAreSpreadEvenly(t *testing.T) {
	s := random.New(1, "")
	const times = 60_000
	sides, lucky, sum := map[int]int{}, 0, 0.0
	for range times {
		sides[s.Int(6)]++
		if s.Chance(0.25) {
			lucky++
		}
		n := s.Between(-1, 3)
		assert.True(t, n >= -1 && n < 3)
		sum += n
		if s.Chance(0) || !s.Chance(1) {
			t.Fatal("never and always must be so")
		}
	}
	assert.Len(t, sides, 6)
	for side, count := range sides {
		assert.InDelta(t, times/6, count, times/100, "side %d", side)
	}
	assert.InDelta(t, times/4, lucky, times/100)
	assert.InDelta(t, 1, sum/times, 0.03)
}

func TestLists(t *testing.T) {
	s := random.New(1, "")
	cards := []string{"fire", "ice", "rock"}
	mixed := s.Shuffle(cards)
	assert.ElementsMatch(t, cards, mixed)
	assert.Equal(t, []string{"fire", "ice", "rock"}, cards, "the list itself stays")
	assert.Empty(t, s.Shuffle([]string{}))

	orders, picked := map[string]int{}, map[string]int{}
	for range 6000 {
		m := s.Shuffle(cards)
		orders[m[0]+m[1]+m[2]]++
		picked[s.Pick(cards)]++
	}
	assert.Len(t, orders, 6)
	for order, count := range orders {
		assert.InDelta(t, 1000, count, 150, order)
	}
	for card, count := range picked {
		assert.InDelta(t, 2000, count, 200, card)
	}
}

func TestPickWeighted(t *testing.T) {
	s := random.New(1, "")
	weights := map[string]float64{"common": 3, "rare": 1, "never": 0}
	picked := map[string]int{}
	for range 4000 {
		picked[s.PickWeighted([]string{"never", "common", "rare", "never"}, func(card string) float64 { return weights[card] })]++
	}
	assert.Len(t, picked, 2)
	assert.InDelta(t, 3000, picked["common"], 150)
}

func TestNothingToPick(t *testing.T) {
	s := random.New(1, "")
	assert.PanicsWithValue(t, "random: there is nothing to pick from", func() { s.Pick([]int{}) })
	assert.PanicsWithValue(t, "random: there is nothing to pick from that has a weight", func() {
		s.PickWeighted([]int{1, 2}, func(int) float64 { return 0 })
	})
	assert.PanicsWithValue(t, "random: there is no whole number from 0 up to 0", func() { s.Int(0) })
}

func TestASavedSourceGoesOn(t *testing.T) {
	type state struct{ Luck random.Source }
	s := state{Luck: random.New(7, "deck")}
	rolls(s.Luck)
	s.Luck.Float()
	data, err := script.Encode(s)
	assert.NoError(t, err)
	var back state
	assert.NoError(t, script.Decode(data, &back))
	assert.Equal(t, rolls(s.Luck), rolls(back.Luck))
}
