package scripts

// Started means that the bird has flapped for the first time.
type Started struct{}

// Passed means that the bird is in a gap.
type Passed struct{}

// Crashed means that the bird has flown into something.
type Crashed struct{}

// Again starts the game over.
type Again struct{}

// PipesDue is for the next pipes.
type PipesDue struct{}
