package scripts

import "github.com/fredrikkvalvik/gomeng/packages/random"

// diceOf returns the dice for one use. With the seed 0 they are different in every run, and
// with another one always the same, so that tests can count on them.
func diceOf(seed int, use string) random.Source {
	if seed == 0 {
		seed = random.NewSeed()
	}
	return random.New(seed, use)
}
