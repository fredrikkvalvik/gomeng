package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.RegisterData("streams", func() Stream { return Stream{Every: 1, Count: 1} })
	script.RegisterData("surprises", func() Surprise { return Surprise{Count: 1} })
}

// Stream is a kind of enemy that keeps coming for a part of the run. They are in
// data/streams.toml, and can overlap. Those that go on for longer than the boss needs to
// come are there during the fight with it.
type Stream struct {
	Enemy    script.Ref[EnemyKind]
	From, To float64 // seconds since the start
	Every    float64 // seconds from one group to the next
	Count    int     // how many are in a group
}

// Surprise is something that happens once. They are in data/surprises.toml. The boss
// is the last one.
type Surprise struct {
	At    float64 // seconds since the start
	Enemy script.Ref[EnemyKind]
	Count int
	Words string
}

// toughAt says how many times their health enemies have at a time.
func toughAt(seconds float64) float64 {
	return 1 + seconds/150 + seconds*seconds/80000
}
