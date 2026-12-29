package script

import "github.com/fredrikkvalvik/gomeng/engine/api"

// Trajectory says how something gets from one place to another, such as a shot. It is
// drawn in the preview of the editor. An empty one goes straight, always at the same speed.
type Trajectory = api.Trajectory

// TrajectoryPoint is a place that a Trajectory goes through.
type TrajectoryPoint = api.TrajectoryPoint
