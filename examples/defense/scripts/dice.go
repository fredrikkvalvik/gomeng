package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

// dice makes random numbers. Unlike those of math/rand, they can be saved: a
// script keeps its dice in its state, and a saved run then goes on with the same
// luck. This is the generator SplitMix64.
type dice struct{ State uint64 }

// newDice returns dice for a run. Scripts of the same run differ in their use, so
// that they do not all roll the same.
func newDice(seed int, use string) dice {
	d := dice{State: uint64(seed)}
	for i := range len(use) {
		d.State = d.State*31 + uint64(use[i])
	}
	return d
}

// roll returns a number from 0 to sides-1.
func (d *dice) roll(sides int) int {
	d.State += 0x9e3779b97f4a7c15
	z := d.State
	z = (z ^ z>>30) * 0xbf58476d1ce4e5b9
	z = (z ^ z>>27) * 0x94d049bb133111eb
	return int((z ^ z>>31) % uint64(sides))
}

// shuffle returns the same cards in a random order.
func (d *dice) shuffle(cards []script.Ref[CardKind]) []script.Ref[CardKind] {
	mixed := append([]script.Ref[CardKind]{}, cards...)
	for i := len(mixed) - 1; i > 0; i-- {
		j := d.roll(i + 1)
		mixed[i], mixed[j] = mixed[j], mixed[i]
	}
	return mixed
}
