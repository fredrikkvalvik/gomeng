package scripts

import "fmt"

// bestResult is the name of a stored Result.
const bestResult = "best"

// Result is how a run went.
type Result struct {
	Won     bool
	Seconds int
	Level   int
	Beaten  int // enemies
}

// betterThan says if a result is better than another: a win is, then a quicker
// win, or else a longer life.
func (r Result) betterThan(other Result) bool {
	if r.Won != other.Won {
		return r.Won
	}
	if r.Won {
		return r.Seconds < other.Seconds
	}
	return r.Seconds > other.Seconds
}

// clock writes seconds as minutes and seconds.
func clock(seconds int) string { return fmt.Sprintf("%d:%02d", seconds/60, seconds%60) }

// words describes a result in one line.
func (r Result) words() string {
	if r.Won {
		return fmt.Sprintf("won in %s, level %d, %d beaten", clock(r.Seconds), r.Level, r.Beaten)
	}
	return fmt.Sprintf("%s, level %d, %d beaten", clock(r.Seconds), r.Level, r.Beaten)
}
