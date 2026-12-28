package soundfile

import "math"

// reach is how many frames of the file before and after a place count for it.
const reach = 8

// speed turns frames of one rate into those of another. A place between two frames gets
// the curve through all frames around it, which the function sinc describes: see
// https://en.wikipedia.org/wiki/Whittaker-Shannon_interpolation_formula.
type speed struct {
	from, to int64
	// weights says how much each frame counts, for every place between two frames that
	// there can be. They repeat, so there are few of them.
	weights [][]float64
}

func newSpeed(from, to int) *speed {
	divisor := gcd(from, to)
	s := &speed{from: int64(from / divisor), to: int64(to / divisor)}
	s.weights = make([][]float64, s.to)
	return s
}

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// at returns the first frame of the file that counts for a new frame, and how much that
// and the next ones do.
func (s *speed) at(n int64) (first int64, weights []float64) {
	place, part := n*s.from/s.to, n*s.from%s.to
	if s.weights[part] == nil {
		s.weights[part] = make([]float64, 2*reach+1)
		for i := range s.weights[part] {
			s.weights[part][i] = weight(float64(part)/float64(s.to) - float64(i-reach))
		}
	}
	return place - reach, s.weights[part]
}

// weight returns how much a frame counts at a distance from it.
func weight(distance float64) float64 {
	if math.Abs(distance) < 1e-8 {
		return 1
	}
	sinc := math.Sin(math.Pi*distance) / (math.Pi * distance)
	return sinc * (0.5 + 0.5*math.Cos(2*math.Pi*distance/(2*reach+1))) // so that it ends softly
}
