// Package random makes random numbers that can be repeated: the same seed always gives the
// same ones, and a script that keeps its Source in its state goes on with the same luck
// after a reload and in a saved game.
//
//	seed := random.NewSeed()              // once for each run
//	d.state.Luck = random.New(seed, "deck")
//	d.state.Draw = d.state.Luck.Shuffle(cards)
//
// For what nobody needs to repeat, such as the pitch of a sound, Go's math/rand is enough.
package random

import (
	"fmt"
	"hash/fnv"
	"math/rand/v2"
)

// Source is where random numbers come from. A copy of one gives the same numbers again, so
// hand it on as a pointer.
type Source struct {
	// State is where it is in its row of numbers. It is only exported to be saved.
	State int64
}

// New returns the Source for one use in a run, such as "deck" or "rewards". Those with the
// same seed and another use have nothing to do with each other, so one more card drawn does
// not change the next reward. Any number is a seed, 0 too.
func New(seed int, use string) Source {
	h := fnv.New64a()
	fmt.Fprintf(h, "%d %s", seed, use)
	return Source{State: int64(h.Sum64())}
}

// NewSeed returns a seed that is different every time.
func NewSeed() int { return rand.Int() }

// next returns 64 random bits. This is the generator SplitMix64.
func (s *Source) next() uint64 {
	z := uint64(s.State) + 0x9e3779b97f4a7c15
	s.State = int64(z)
	z = (z ^ z>>30) * 0xbf58476d1ce4e5b9
	z = (z ^ z>>27) * 0x94d049bb133111eb
	return z ^ z>>31
}

// Int returns a whole number from 0 up to n, but never n. So a die shows 1+Int(6).
func (s *Source) Int(n int) int {
	if n <= 0 {
		panic(fmt.Sprintf("random: there is no whole number from 0 up to %d", n))
	}
	return int(s.next() % uint64(n))
}

// Float returns a number from 0 up to 1, but never 1.
func (s *Source) Float() float64 { return float64(s.next()>>11) / (1 << 53) }

// Between returns a number from low up to high.
func (s *Source) Between(low, high float64) float64 { return low + (high-low)*s.Float() }

// Chance says if something happens that does so this part of the time: never with 0, and
// always with 1.
func (s *Source) Chance(part float64) bool { return s.Float() < part }

// Pick returns one of a list. All are equally likely.
func (s *Source) Pick[T any](from []T) T {
	if len(from) == 0 {
		panic("random: there is nothing to pick from")
	}
	return from[s.Int(len(from))]
}

// PickWeighted returns one of a list. One with twice the weight is twice as likely, and one
// with the weight 0 never comes.
func (s *Source) PickWeighted[T any](from []T, weight func(T) float64) T {
	total := 0.0
	for _, each := range from {
		total += max(weight(each), 0)
	}
	if total == 0 {
		panic("random: there is nothing to pick from that has a weight")
	}
	at, last := s.Float()*total, 0
	for i, each := range from {
		w := max(weight(each), 0)
		if w == 0 {
			continue
		}
		if at < w {
			return each
		}
		at -= w
		last = i // rounding may leave a little at the end
	}
	return from[last]
}

// Shuffle returns the same things in a random order. The list itself stays as it is.
func (s *Source) Shuffle[T any](list []T) []T {
	mixed := append([]T{}, list...)
	for i := len(mixed) - 1; i > 0; i-- {
		j := s.Int(i + 1)
		mixed[i], mixed[j] = mixed[j], mixed[i]
	}
	return mixed
}
