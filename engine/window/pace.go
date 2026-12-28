package window

import "time"

// UpdatesPerSecond is how often a game is updated. It has a fraction, so that
// 1 / UpdatesPerSecond is not 0.
const UpdatesPerSecond = 60.0

const (
	tick = time.Second / UpdatesPerSecond
	// early is how much too soon an update can come. A display that shows 60 pictures a
	// second is never exactly in time, and there must be one update for each picture,
	// not none and then two.
	early = tick / 4
	// mostBehind is how many updates are made up for after a long pause.
	mostBehind = 5
)

// pace says when updates are due.
type pace struct{ last time.Time } // when the last one was

// wait returns how long it takes until the next update.
func (p *pace) wait(now time.Time) time.Duration {
	passed := now.Sub(p.last)
	if passed >= tick-early {
		return 0
	}
	return tick - passed
}

// due returns how many updates there should be now.
func (p *pace) due(now time.Time) int {
	n := int((now.Sub(p.last) + early) / tick)
	if n > mostBehind {
		p.last = now
		return 1
	}
	p.last = p.last.Add(time.Duration(n) * tick)
	return n
}
