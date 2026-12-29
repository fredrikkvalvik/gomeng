package window

import (
	"log"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

func TestMain(m *testing.M) {
	code := 1
	if err := Beside(func() { code = m.Run() }); err != nil {
		log.Fatal(err)
	}
	os.Exit(code)
}

func TestBeside(t *testing.T) {
	var size bool
	assert.True(t, Do(func() { size = Size().X > 0 }))
	assert.True(t, size, "there is a window")
	Do(func() {
		poll()
		assert.Empty(t, Now().Pressed)
		assert.Empty(t, Now().Held)
	})
}

// The names are in package api, where the editor and the data find them too.
func TestEveryKeyHasAName(t *testing.T) {
	var named []string
	for _, name := range keys {
		named = append(named, string(name))
	}
	for _, name := range buttons {
		named = append(named, string(name))
	}
	for _, name := range either {
		if !slices.Contains(named, string(name)) {
			named = append(named, string(name))
		}
	}
	assert.ElementsMatch(t, api.Key("").Choices(), named)
}

// runs returns how many updates come with each picture, if those take this long.
func runs(count int, took time.Duration) (updates []int) {
	now := time.Now()
	p := pace{last: now}
	for range count {
		now = now.Add(took)
		now = now.Add(p.wait(now))
		updates = append(updates, p.due(now))
	}
	return updates
}

func TestPace(t *testing.T) {
	for _, updates := range [][]int{runs(100, tick+300*time.Microsecond)[:10], runs(100, tick-300*time.Microsecond)[:10], runs(10, time.Millisecond), runs(10, tick/2)} {
		assert.Equal(t, []int{1, 1, 1, 1, 1, 1, 1, 1, 1, 1}, updates)
	}
	assert.Equal(t, []int{2, 2, 2}, runs(3, 2*tick), "a slow display does not make the game slow")
	assert.Equal(t, []int{1, 1}, runs(2, time.Second), "a long pause is not made up for")

	p := pace{last: time.Now()}
	begin, updates := p.last, 0
	for now := begin; now.Before(begin.Add(10 * time.Second)); now = now.Add(tick + 300*time.Microsecond + p.wait(now)) {
		updates += p.due(now)
	}
	assert.InDelta(t, 600, updates, 2, "they add up")
}
