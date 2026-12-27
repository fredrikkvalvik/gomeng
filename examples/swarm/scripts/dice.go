package scripts

import "math/rand"

// dice are random numbers that go on where they were after a reload, and come
// out the same every time for the same seed, so that tests can count on them.
type dice struct{ State uint64 }

// newDice takes any seed if it is 0.
func newDice(seed int) dice {
	if seed == 0 {
		seed = rand.Int()
	}
	return dice{State: uint64(seed)*2654435761 + 1}
}

// roll returns a number from 0 up to 1, but never 1.
func (d *dice) roll() float64 {
	d.State ^= d.State << 13
	d.State ^= d.State >> 7
	d.State ^= d.State << 17
	return float64(d.State>>11) / (1 << 53)
}

// upTo returns a whole number from 0 up to n, but never n.
func (d *dice) upTo(n int) int { return int(d.roll() * float64(n)) }
